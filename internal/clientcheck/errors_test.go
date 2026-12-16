package clientcheck

import (
	"errors"
	"strings"
	"testing"
)

// Each blocking failure maps to its own exit code, so an operator or a
// wrapper script can tell a missing binary from a protocol mismatch
// without reading the message.
func TestFromFindingsMapsEachKindToItsCode(t *testing.T) {
	for _, tc := range []struct {
		name     string
		finding  Finding
		wantCode int
	}{
		{"binary", Finding{ID: "b", Kind: "binary", Severity: Blocking}, CodeMissingBinary},
		{"min_version", Finding{ID: "v", Kind: "min_version", Severity: Blocking}, CodeIncompatible},
		{"probe incompatible", Finding{ID: "p", Kind: "probe", Severity: Blocking, Failure: FailureIncompatible}, CodeIncompatible},
		{"probe wrong_mode", Finding{ID: "p", Kind: "probe", Severity: Blocking, Failure: FailureWrongMode}, CodeWrongMode},
		{"probe no_link", Finding{ID: "p", Kind: "probe", Severity: Blocking, Failure: FailureNoLink}, CodeNoLink},
		{"probe default", Finding{ID: "p", Kind: "probe", Severity: Blocking}, CodeWrongMode},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := FromFindings("t3", []Finding{tc.finding})
			if err == nil {
				t.Fatal("a blocking failure must produce an error")
			}
			code, ok := ExitCode(err)
			if !ok {
				t.Fatalf("ExitCode(%v) = _, false, want a preflight code", err)
			}
			if code != tc.wantCode {
				t.Errorf("code = %d, want %d", code, tc.wantCode)
			}
		})
	}
}

// With several blocking failures the first one's kind decides the code,
// and the detail names every failure so one run says everything wrong.
func TestFromFindingsNamesEveryFailure(t *testing.T) {
	err := FromFindings("t3", []Finding{
		{ID: "one", Kind: "binary", Severity: Blocking, Detail: "t3 is not on PATH"},
		{ID: "two", Kind: "probe", Severity: Blocking, Failure: FailureIncompatible, Detail: "probe exited 1"},
		{ID: "warn", Kind: "binary", Severity: Warning, Detail: "ignored"},
		{ID: "ok", Kind: "binary", Severity: Blocking, OK: true, Detail: "fine"},
	})
	if err == nil {
		t.Fatal("blocking failures must produce an error")
	}
	code, _ := ExitCode(err)
	if code != CodeMissingBinary {
		t.Errorf("code = %d, want the first failure's %d", code, CodeMissingBinary)
	}
	for _, want := range []string{"one", "two"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to name %q", err.Error(), want)
		}
	}
	if strings.Contains(err.Error(), "warn") || strings.Contains(err.Error(), "ok") {
		t.Errorf("error = %q, want only the blocking failures", err.Error())
	}
}

// A warning and a pass produce no error: the link continues.
func TestFromFindingsIgnoresWarningsAndPasses(t *testing.T) {
	if err := FromFindings("t3", []Finding{
		{ID: "w", Kind: "binary", Severity: Warning},
		{ID: "o", Kind: "binary", Severity: Blocking, OK: true},
	}); err != nil {
		t.Fatalf("FromFindings = %v, want nil", err)
	}
}

// An error that is not a preflight error has no code, so the caller
// keeps its generic exit.
func TestExitCodeIsFalseForOtherErrors(t *testing.T) {
	if code, ok := ExitCode(errors.New("boom")); ok || code != 0 {
		t.Errorf("ExitCode = %d, %v, want 0, false", code, ok)
	}
}
