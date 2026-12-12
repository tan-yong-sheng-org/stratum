package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
)

// A client-preflight failure keeps its own exit code, so an operator or
// a wrapper script can tell a missing binary from an unreachable target
// without reading the message. Everything else stays exit 1.
func TestExitCodeKeepsPreflightOutcomesDistinct(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"unreachable", clientcheck.Unreachable("t3", errors.New("origin exec exited 255")), clientcheck.CodeUnreachable},
		{"missing binary", &clientcheck.Error{Code: clientcheck.CodeMissingBinary, Client: "t3"}, clientcheck.CodeMissingBinary},
		{"incompatible", &clientcheck.Error{Code: clientcheck.CodeIncompatible, Client: "t3"}, clientcheck.CodeIncompatible},
		{"wrong mode", &clientcheck.Error{Code: clientcheck.CodeWrongMode, Client: "t3"}, clientcheck.CodeWrongMode},
		{"no link", &clientcheck.Error{Code: clientcheck.CodeNoLink, Client: "t3"}, clientcheck.CodeNoLink},
		{"wrapped", fmt.Errorf("client t3 remote preflight failed: %w", clientcheck.Unreachable("t3", errors.New("down"))), clientcheck.CodeUnreachable},
		{"other", errors.New("boom"), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := exitCode(tc.err); got != tc.want {
				t.Errorf("exitCode = %d, want %d", got, tc.want)
			}
		})
	}
}
