package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
)

// A client-preflight failure keeps its own exit code, so an operator or
// a wrapper script can tell a missing binary from an unreachable target
// without reading the message. The wants are the literal codes (20
// unreachable, 21 missing binary, 22 incompatible, 23 wrong mode, 24 no
// link) so a change to the constants cannot silently move the CLI
// contract. Everything else stays exit 1.
func TestExitCodeKeepsPreflightOutcomesDistinct(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want int
	}{
		{"unreachable", clientcheck.Unreachable("t3", errors.New("origin exec exited 255")), 20},
		{"missing binary", &clientcheck.Error{Code: 21, Client: "t3"}, 21},
		{"incompatible", &clientcheck.Error{Code: 22, Client: "t3"}, 22},
		{"wrong mode", &clientcheck.Error{Code: 23, Client: "t3"}, 23},
		{"no link", &clientcheck.Error{Code: 24, Client: "t3"}, 24},
		{"wrapped", fmt.Errorf("client t3 remote preflight failed: %w", clientcheck.Unreachable("t3", errors.New("down"))), 20},
		// stratum exec passes the remote's own exit code through (7), uses
		// 124 for a timeout, and keeps both when wrapped.
		{"exec remote exit", exitStatus{Code: 7}, 7},
		{"exec timeout", exitStatus{Code: 124, Msg: "remote command timed out after 30s"}, 124},
		{"exec wrapped", fmt.Errorf("exec: %w", exitStatus{Code: 124}), 124},
		{"other", errors.New("boom"), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := exitCode(tc.err); got != tc.want {
				t.Errorf("exitCode = %d, want %d", got, tc.want)
			}
		})
	}
}
