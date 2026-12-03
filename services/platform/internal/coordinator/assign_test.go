package coordinator_test

import (
	"testing"

	"github.com/rluders/amaru/services/platform/internal/coordinator/coordtest"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/ports/fakes"
	"github.com/rluders/amaru/services/platform/internal/worker/inproc"
)

func newFake(*testing.T) ports.ExecutionStore { return fakes.NewExecutionStore() }

func TestAssignmentOverInProcessLink(t *testing.T) {
	coordtest.AssignmentSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestCommandsIdempotent(t *testing.T) { coordtest.CommandSuite(t, newFake, nil) }

func TestLimitsOverInProcessLink(t *testing.T) {
	coordtest.LimitsSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestDefinitionPinned(t *testing.T) { coordtest.DefinitionSuite(t, newFake, nil) }

func TestTimeoutsOverInProcessLink(t *testing.T) {
	coordtest.TimeoutSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() }, nil)
}

func TestCancelOverInProcessLink(t *testing.T) {
	coordtest.CancelSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() }, nil)
}

func TestRemoteJobOverInProcessLink(t *testing.T) {
	coordtest.RemoteJobSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() }, nil)
}

func newFakes(*testing.T) (ports.ExecutionStore, ports.GrantStore) {
	e, g := fakes.NewExecutionStore(), fakes.NewGrantStore()
	fakes.LinkAudit(e, g)
	return e, g
}

// newTrustStores returns fake stores that share one audit log.
func newTrustStores(*testing.T) (ports.ExecutionStore, ports.TrustStore, ports.ProjectStore) {
	e, p := fakes.NewExecutionStore(), fakes.NewProjectStore()
	tr := fakes.NewTrustStore(p)
	fakes.LinkTrustAudit(e, tr)
	return e, tr, p
}

func TestTrustOverInProcessLink(t *testing.T) {
	coordtest.TrustSuite(t, newTrustStores, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func newSkillStores(*testing.T) coordtest.SkillStores {
	e, p := fakes.NewExecutionStore(), fakes.NewProjectStore()
	tr := fakes.NewTrustStore(p)
	fakes.LinkTrustAudit(e, tr)
	return coordtest.SkillStores{Executions: e, Trust: tr, Projects: p, Skills: fakes.NewSkillStore(), Contexts: fakes.NewContextStore()}
}

func TestContextAssembly(t *testing.T) { coordtest.ContextSuite(t, newSkillStores) }

func TestEvidenceBoundApprovals(t *testing.T) {
	coordtest.EvidenceBindingSuite(t, newSkillStores, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestSkillOverInProcessLink(t *testing.T) {
	coordtest.SkillSuite(t, newSkillStores, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestApprovalOverInProcessLink(t *testing.T) {
	coordtest.ApprovalSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() }, nil)
}

func TestPolicyOverInProcessLink(t *testing.T) {
	coordtest.PolicySuite(t, newFakes, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestEveryCommandIdempotent(t *testing.T) {
	factory := func(*testing.T) coordtest.CommandStores {
		e, p, g := fakes.NewExecutionStore(), fakes.NewProjectStore(), fakes.NewGrantStore()
		tr := fakes.NewTrustStore(p)
		fakes.LinkAudit(e, g)
		fakes.LinkTrustAudit(e, tr)
		return coordtest.CommandStores{Executions: e, Projects: p, Grants: g, Trust: tr}
	}
	coordtest.IdempotencySuite(t, factory)
	t.Run("atomicity", func(t *testing.T) { coordtest.CommandAtomicitySuite(t, factory) })
}

func TestUsageCapture(t *testing.T) { coordtest.UsageSuite(t, newFake) }

func TestMultiStepEvidenceWalkthrough(t *testing.T) {
	coordtest.EvidenceWalkthrough(t, newSkillStores, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestTerminalOverInProcessLink(t *testing.T) {
	coordtest.TerminalSuite(t, newFake, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}

func TestAgentBinding(t *testing.T) {
	coordtest.AgentBindingSuite(t, func(*testing.T) coordtest.AgentStores {
		e := fakes.NewExecutionStore()
		return coordtest.AgentStores{Executions: e, Projects: fakes.NewProjectStore(), Skills: fakes.NewSkillStore(), Contexts: e.Contexts(), Agents: fakes.NewAgentStore(e)}
	}, func(*testing.T) (ports.PlatformLink, ports.WorkerLink) { return inproc.Pair() })
}
