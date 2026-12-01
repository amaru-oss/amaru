package fakes

import (
	"testing"

	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/porttest"
)

func TestProjectStoreConformance(t *testing.T) {
	porttest.ProjectStore(t, func(*testing.T) ports.ProjectStore { return NewProjectStore() })
}

func TestExecutionStoreConformance(t *testing.T) {
	porttest.ExecutionStore(t, func(*testing.T) ports.ExecutionStore { return NewExecutionStore() }, nil)
}

func TestFakeApprovalStore(t *testing.T) {
	porttest.ApprovalStore(t, func(*testing.T) ports.ExecutionStore { return NewExecutionStore() }, nil)
}

func TestFakeTrustStore(t *testing.T) {
	porttest.TrustStore(t, func(*testing.T) (ports.TrustStore, ports.ProjectStore) {
		p := NewProjectStore()
		return NewTrustStore(p), p
	})
}

func TestFakeBlobStore(t *testing.T) {
	porttest.BlobStore(t, func(*testing.T) ports.BlobStore { return NewBlobStore() })
}

func TestFakeArtifactIndex(t *testing.T) {
	porttest.ArtifactIndex(t, func(*testing.T) ports.ArtifactIndex { return NewArtifactIndex() })
}

func TestFakeSkillStore(t *testing.T) {
	porttest.SkillStore(t, func(*testing.T) ports.SkillStore { return NewSkillStore() })
}

func TestFakeContextStore(t *testing.T) {
	porttest.ContextStore(t, func(*testing.T) (ports.ContextStore, func(string, string)) {
		return NewContextStore(), func(string, string) {}
	})
}

func TestFakeExecutionEvidence(t *testing.T) {
	porttest.ExecutionEvidence(t, func(*testing.T) porttest.EvidenceStores {
		return porttest.EvidenceStores{Executions: NewExecutionStore(), Contexts: NewContextStore(), Artifacts: NewArtifactIndex()}
	})
}

func TestFakeAgentStore(t *testing.T) {
	porttest.AgentStore(t, func(*testing.T) (ports.AgentStore, ports.EventStream) {
		journal := NewExecutionStore()
		return NewAgentStore(journal), journal
	})
}

func TestFakeWorkflowStore(t *testing.T) {
	porttest.WorkflowStore(t, func(*testing.T) (ports.WorkflowStore, ports.EventStream) {
		journal := NewExecutionStore()
		return NewWorkflowStore(journal), journal
	})
}

func TestFakeWorkStore(t *testing.T) {
	porttest.WorkStore(t, func(*testing.T) porttest.WorkHarness {
		journal := NewExecutionStore()
		s := NewWorkStore(journal)
		return porttest.WorkHarness{Store: s, Stream: journal,
			SetPrefixCounter: func(_ *testing.T, n int64) { s.SetPrefixCounter(n) },
			SetLastItem:      func(_ *testing.T, p domain.ProjectKey, n int) { s.SetLastItem(p, n) }}
	})
}
