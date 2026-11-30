//go:build !linux

package main

import (
	"fmt"
	"io"
)

// serve is Linux-only in M3 (ADR-0073).
func serve(_ func(string) string, stderr io.Writer) int {
	fmt.Fprintln(stderr, "amaru: serve is not supported on this platform")
	return 1
}
