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

// DefaultAgentRescanInterval is the ADR-0074 §4 default period of the Agent file rescan.
const DefaultAgentRescanInterval = 2 * time.Second

// AgentRescan is the Background-stage owner that keeps recorded Agent revisions in step with
// each attached Project's .amaru/agents files (ADR-0074 §4). It passes once at start and then
// every interval. A failed pass is reported, not fatal: one unreadable clone must not stop the
// Platform. Diagnostics carry fixed causes only, never a Project, path or file content.
type AgentRescan struct {
	storage     *Storage
	files       ports.AgentFiles
	interval    time.Duration
	diagnostics chan<- operational.Record

	ready   chan struct{}
	initErr error
	defs    *coordinator.AgentDefinitions
	stop    chan struct{}
	once    sync.Once
	done    chan struct{}
}

func NewAgentRescan(storage *Storage, files ports.AgentFiles, interval time.Duration, diagnostics chan<- operational.Record) (*AgentRescan, error) {
	if storage == nil || files == nil || interval <= 0 {
		return nil, errors.New("agent rescan requires storage, files and a positive interval")
	}
	return &AgentRescan{storage: storage, files: files, interval: interval, diagnostics: diagnostics,
		ready: make(chan struct{}), initErr: errors.New("agent rescan initialization did not complete"),
		stop: make(chan struct{}), done: make(chan struct{})}, nil
}

func (*AgentRescan) Name() string { return "agent-rescan" }

func (r *AgentRescan) report(cause string) {
	select {
	case r.diagnostics <- operational.Record{Operation: "agent.definitions", Outcome: "error", Cause: cause}:
	default: // a nil or full queue drops the record; it must never block the rescan
	}
}

func (r *AgentRescan) Start(ctx context.Context) error {
	defer close(r.done)
	init := func() error {
		ctx, cancel := context.WithDeadline(ctx, r.storage.deadline)
		defer cancel()
		db, err := r.storage.DB(ctx)
		if err != nil {
			return err
		}
		r.defs, err = coordinator.NewAgentDefinitions(postgres.NewAgentStore(db), r.files, postgres.NewProjectStore(db), time.Now,
			func(domain.ProjectKey, string) { r.report("invalid_definition") })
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
		err := r.defs.RescanAll(run)
		if run.Err() != nil {
			return nil
		}
		// Report a failing pass once, until a pass succeeds again.
		if err != nil && !failing {
			r.report("rescan_failed")
		}
		failing = err != nil
		select {
		case <-run.Done():
			return nil
		case <-ticker.C:
		}
	}
}

// Definitions returns the reconciler once initialized; the Agent API must use this instance so
// API writes and rescans share one Project lock.
func (r *AgentRescan) Definitions(ctx context.Context) (*coordinator.AgentDefinitions, error) {
	if err := r.WaitReady(ctx); err != nil {
		return nil, err
	}
	return r.defs, nil
}

func (r *AgentRescan) WaitReady(ctx context.Context) error {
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
func (r *AgentRescan) Stop(ctx context.Context) error {
	r.once.Do(func() { close(r.stop) })
	select {
	case <-r.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
