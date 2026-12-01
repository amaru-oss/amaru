package platform

import (
	"context"
	"database/sql/driver"
	"errors"
	"net/http"
	"time"

	"github.com/rluders/amaru/services/platform/internal/adapter/httpapi"
	"github.com/rluders/amaru/services/platform/internal/adapter/localauth"
	"github.com/rluders/amaru/services/platform/internal/adapter/operational"
	"github.com/rluders/amaru/services/platform/internal/adapter/projectfiles"
	"github.com/rluders/amaru/services/platform/internal/attach"
	"github.com/rluders/amaru/services/platform/internal/coordinator"
	"github.com/rluders/amaru/services/platform/internal/domain"
	"github.com/rluders/amaru/services/platform/internal/ports"
	"github.com/rluders/amaru/services/platform/internal/store/postgres"
	"github.com/rluders/amaru/services/platform/internal/worker/osproc"
	"github.com/rluders/lane/v2"
)

// ADR-0068 default budgets. They are composition constants, not settings (ADR-0073).
const (
	DefaultStartupTimeout  = 60 * time.Second
	DefaultShutdownTimeout = 30 * time.Second
)

// CompactConfig supplies the deployment values of one compact Platform process.
// Connector, Version, InstanceID, Logger and OnLogError are required. The other
// fields have production defaults and exist for internal callers such as tests.
type CompactConfig struct {
	// Connector reaches an operator-provided PostgreSQL 16+ server. The bundled
	// PostgreSQL child owner is not implemented yet (ADR-0073).
	Connector           driver.Connector
	Version, InstanceID string
	Logger              *operational.Logger
	OnLogError          func(error)
	// Diagnostics receives lifecycle records; nil drops them.
	Diagnostics chan<- operational.Record
	// StateDir empty selects the per-user discovery location (ADR-0072).
	StateDir string
	// Inspector nil selects the hardened read-only Git inspection of attach.Attacher.
	Inspector ports.ProjectInspector
	// RecoveryOptions run after the wired PostgreSQL stores and may replace them.
	RecoveryOptions []coordinator.Option
	// Zero durations select the ADR-0068 defaults.
	StartupTimeout, ShutdownTimeout time.Duration
	// DefinitionRescanInterval zero selects DefaultDefinitionRescanInterval (ADR-0074 §4).
	DefinitionRescanInterval time.Duration
}

// Compact is the composition root of the compact Platform (ADR-0073). It wires
// the implemented ADR-0068 owners in stage order: Storage, Schema, Recovery,
// then HTTP with private discovery. Messaging, background consumers, Execution
// and the bundled PostgreSQL child are not implemented, so this process is not
// production-ready. Construct it immediately before Run: the startup deadline
// starts at construction. It is single-use.
type Compact struct {
	Lifecycle   *Lifecycle
	Storage     *Storage
	Recovery    *Recovery
	Definitions *DefinitionRescan
	HTTP        *HTTP
	stages      [][]lane.Runner
}

func NewCompact(config CompactConfig) (*Compact, error) {
	if config.Connector == nil {
		return nil, errors.New("compact Platform requires a PostgreSQL connector")
	}
	startup, shutdown := config.StartupTimeout, config.ShutdownTimeout
	if startup == 0 {
		startup = DefaultStartupTimeout
	}
	if shutdown == 0 {
		shutdown = DefaultShutdownTimeout
	}
	if startup < 0 || shutdown < 0 || config.DefinitionRescanInterval < 0 {
		return nil, errors.New("compact Platform budgets must be positive")
	}
	inspector := config.Inspector
	if inspector == nil {
		inspector = attach.Attacher{Runner: osproc.Runner{}, Resolver: osproc.Resolver{}}
	}
	deadline := time.Now().Add(startup)
	lifecycle, err := NewLifecycle(deadline, shutdown, config.Diagnostics)
	if err != nil {
		return nil, err
	}
	storage, err := NewStorage(config.Connector, deadline)
	if err != nil {
		return nil, err
	}
	schema, err := NewSchema(storage)
	if err != nil {
		return nil, err
	}
	recovery, err := NewRecovery(storage, config.RecoveryOptions...)
	if err != nil {
		return nil, err
	}
	interval := config.DefinitionRescanInterval
	if interval == 0 {
		interval = DefaultDefinitionRescanInterval
	}
	definitions, err := NewDefinitionRescan(storage, projectfiles.Agents{}, projectfiles.Workflows{}, interval, config.Diagnostics)
	if err != nil {
		return nil, err
	}
	h, err := NewHTTP(HTTPConfig{
		StateDir: config.StateDir, Version: config.Version, InstanceID: config.InstanceID,
		Lifecycle: lifecycle, Logger: config.Logger, OnLogError: config.OnLogError,
		Handler: func(auth *localauth.Auth) (http.Handler, error) {
			// Earlier stages are ready, so these return at once; the deadline bounds a fault.
			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()
			db, err := storage.DB(ctx)
			if err != nil {
				return nil, err
			}
			c, err := recovery.Coordinator(ctx)
			if err != nil {
				return nil, err
			}
			defs, err := definitions.Agents(ctx)
			if err != nil {
				return nil, err
			}
			flows, err := definitions.Workflows(ctx)
			if err != nil {
				return nil, err
			}
			// Work links Workflows through the same rescanned definitions the API serves.
			work, err := coordinator.NewWorkService(postgres.NewWorkStore(db), flows, time.Now, nil)
			if err != nil {
				return nil, err
			}
			return httpapi.ProductHandler(auth, httpapi.ProductConfig{
				Coordinator: c, Projects: postgres.NewProjectStore(db), Inspector: inspector,
				Events: postgres.NewExecutionStore(db), ReplayWindow: domain.CompactReplayWindow, Agents: defs, Workflows: flows, Work: work,
				Evidence: postgres.NewEvidenceReader(db),
				Version:  config.Version, Stream: httpapi.StreamOptions{Diagnose: streamDiagnostics(config.Diagnostics)},
				AuthorizedProject: func(ctx context.Context, key domain.ProjectKey) { operational.NoteProject(ctx, string(key)) },
			})
		},
	})
	if err != nil {
		return nil, err
	}
	return &Compact{Lifecycle: lifecycle, Storage: storage, Recovery: recovery, HTTP: h,
		Definitions: definitions,
		stages:      [][]lane.Runner{{storage}, {schema}, {recovery}, {definitions}, {h}}}, nil
}

// Run starts the stages and blocks until shutdown. Lane owns SIGINT and SIGTERM:
// a signal or ctx cancellation returns nil only after a clean, bounded teardown.
func (c *Compact) Run(ctx context.Context) error {
	return c.Lifecycle.Run(ctx, c.stages...)
}

// streamDiagnostics reports the events stream's fixed outcome and cause without blocking it.
func streamDiagnostics(out chan<- operational.Record) func(outcome, cause string) {
	return func(outcome, cause string) {
		select {
		case out <- operational.Record{Operation: "events.stream", Outcome: outcome, Cause: cause}:
		default: // a nil or full queue drops the record; it must never block a stream
		}
	}
}
