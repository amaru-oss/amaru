//go:build linux

package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"runtime/debug"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rluders/amaru/services/platform/internal/adapter/operational"
	"github.com/rluders/amaru/services/platform/internal/platform"
)

// databaseSetting names the ADR-0045 connection string (ADR-0073). Its value is
// a secret: it is never printed, logged or published.
const databaseSetting = "AMARU_DATABASE_URL"

// diagnosticsJoin bounds the final drain of lifecycle diagnostics after Run returns.
const diagnosticsJoin = 2 * time.Second

// serve runs the compact Platform in the foreground (ADR-0073). Lane owns SIGINT
// and SIGTERM; no other signal handler is installed for this command. Only static
// messages are written to stderr outside the structured operational logs.
func serve(getenv func(string) string, stderr io.Writer) int {
	dsn := getenv(databaseSetting)
	if strings.TrimSpace(dsn) == "" {
		fmt.Fprintln(stderr, "amaru: "+databaseSetting+" is not set; set it to a PostgreSQL 16 or newer connection string")
		return 1
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		fmt.Fprintln(stderr, "amaru: "+databaseSetting+" is not a valid PostgreSQL connection string")
		return 1
	}
	logger, err := operational.New(stderr)
	if err != nil {
		fmt.Fprintln(stderr, "amaru: operational logging is unavailable")
		return 1
	}
	instanceID := rand.Text()
	diagnostics := make(chan operational.Record, 64)
	identity := operational.WithIdentity(context.Background(), operational.Identity{InstanceID: instanceID, CorrelationID: rand.Text()})
	consume, abandon := context.WithCancel(identity)
	defer abandon()
	consumed := make(chan error, 1)
	go func() { consumed <- logger.ConsumeLifecycle(consume, diagnostics) }()

	compact, err := platform.NewCompact(platform.CompactConfig{
		Connector: stdlib.GetConnector(*config), Version: version(), InstanceID: instanceID,
		Logger: logger, OnLogError: func(error) {}, Diagnostics: diagnostics,
	})
	runErr := err
	if err == nil {
		runErr = compact.Run(context.Background())
	}
	// Lifecycle producers have joined once Run returns; drain what they queued.
	close(diagnostics)
	select {
	case <-consumed:
	case <-time.After(diagnosticsJoin):
		abandon()
	}
	if runErr != nil {
		fmt.Fprintln(stderr, "amaru: the Platform stopped after a failure")
		return 1
	}
	return 0
}

// version is the main module version from build info, or "devel" without one.
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "devel"
}
