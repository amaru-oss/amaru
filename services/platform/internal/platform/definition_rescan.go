package platform

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/operational"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
)

// DefaultDefinitionRescanInterval is the ADR-0074 §4 default period of the definition rescan.
const DefaultDefinitionRescanInterval = 2 * time.Second

// DefinitionRescan is the Background-stage owner that keeps recorded Agent and Workflow
// revisions in step with each attached Project's .amaru/agents and .amaru/workflows files
// (ADR-0074 §4). It passes once at start and then every interval. A failed pass is reported, not
// fatal: one unreadable clone must not stop the Platform. Diagnostics carry fixed causes only,
// never a Project, path or file content.
type DefinitionRescan struct {
	storage     *Storage
	agentFiles  ports.AgentFiles
	flowFiles   ports.WorkflowFiles
	interval    time.Duration
	diagnostics chan<- operational.Record

	ready     chan struct{}
	initErr   error
	agents    *coordinator.AgentDefinitions
	workflows *coordinator.WorkflowDefinitions
	stop      chan struct{}
	once      sync.Once
	done      chan struct{}
}

func NewDefinitionRescan(storage *Storage, agentFiles ports.AgentFiles, flowFiles ports.WorkflowFiles, interval time.Duration, diagnostics chan<- operational.Record) (*DefinitionRescan, error) {
	if storage == nil || agentFiles == nil || flowFiles == nil || interval <= 0 {
		return nil, errors.New("definition rescan requires storage, files and a positive interval")
	}
	return &DefinitionRescan{storage: storage, agentFiles: agentFiles, flowFiles: flowFiles, interval: interval, diagnostics: diagnostics,
		ready: make(chan struct{}), initErr: errors.New("agent rescan initialization did not complete"),
		stop: make(chan struct{}), done: make(chan struct{})}, nil
}

func (*DefinitionRescan) Name() string { return "definition-rescan" }

func (r *DefinitionRescan) report(operation, cause string) {
	select {
	case r.diagnostics <- operational.Record{Operation: operation, Outcome: "error", Cause: cause}:
	default: // a nil or full queue drops the record; it must never block the rescan
	}
}

func (r *DefinitionRescan) Start(ctx context.Context) error {
	defer close(r.done)
	init := func() error {
		ctx, cancel := context.WithDeadline(ctx, r.storage.deadline)
		defer cancel()
		db, err := r.storage.DB(ctx)
		if err != nil {
			return err
		}
		clones := postgres.NewProjectStore(db)
		r.agents, err = coordinator.NewAgentDefinitions(postgres.NewAgentStore(db), r.agentFiles, clones, time.Now,
			func(domain.ProjectKey, string) { r.report("agent.definitions", "invalid_definition") })
		if err != nil {
			return err
		}
		r.workflows, err = coordinator.NewWorkflowDefinitions(postgres.NewWorkflowStore(db), r.flowFiles, clones, time.Now,
			func(domain.ProjectKey, string) { r.report("workflow.definitions", "invalid_definition") })
		return err
	}
	r.initErr = init()
	close(r.ready)
	if r.initErr != nil {
		return r.initErr
	}
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-r.stop:
			cancel()
		case <-run.Done():
		}
	}()
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	failing := false
	for {
		err := errors.Join(r.agents.RescanAll(run), r.workflows.RescanAll(run))
		if run.Err() != nil {
			return nil
		}
		// Report a failing pass once, until a pass succeeds again.
		if err != nil && !failing {
			r.report("definitions", "rescan_failed")
		}
		failing = err != nil
		select {
		case <-run.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// Agents and Workflows return the reconcilers once initialized; the API must use these
// instances so API writes and rescans share one Project lock.
func (r *DefinitionRescan) Agents(ctx context.Context) (*coordinator.AgentDefinitions, error) {
	if err := r.WaitReady(ctx); err != nil {
		return nil, err
	}
	return r.agents, nil
}

func (r *DefinitionRescan) Workflows(ctx context.Context) (*coordinator.WorkflowDefinitions, error) {
	if err := r.WaitReady(ctx); err != nil {
		return nil, err
	}
	return r.workflows, nil
}

func (r *DefinitionRescan) WaitReady(ctx context.Context) error {
	select {
	case <-r.ready:
		if err := ctx.Err(); err != nil {
			return err
		}
		return r.initErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Stop ends the loop after the current pass; a pass never leaves a partial revision.
func (r *DefinitionRescan) Stop(ctx context.Context) error {
	r.once.Do(func() { close(r.stop) })
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
