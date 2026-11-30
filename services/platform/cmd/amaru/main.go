package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
)

const usage = "Usage: amaru open | amaru serve"

func main() {
	// Lane owns signals for serve (ADR-0068, ADR-0073); install no handler before it.
	if len(os.Args) == 2 && os.Args[1] == "serve" {
		os.Exit(serve(os.Getenv, os.Stderr))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stderr, openBrowser)
	stop()
	os.Exit(code)
}

// run handles the client commands and usage errors; serve never reaches it with
// valid arguments.
func run(ctx context.Context, args []string, stderr io.Writer, open func(context.Context, string) error) int {
	if len(args) != 1 || args[0] != "open" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if err := openInstance(ctx, open); err != nil {
		fmt.Fprintln(stderr, "amaru:", err)
		return 1
	}
	return 0
}
