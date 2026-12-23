package apply

// Tests for the fail-closed behaviour of the trust rule.
//
// When the rule cannot reach a decision - no candidate, a missing helper,
// an unreadable principal - it must fail rather than report a digest.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuleFailsClosedWithNoCandidates(t *testing.T) {
	got, rc := digestOf(t, nil, "/etc/hostname")
	if rc == "0" {
		t.Errorf("with no candidate the rule must fail, but it produced %q", got)
	}
	if got != "" {
		t.Errorf("with no candidate the rule must print no digest, got %q", got)
	}
}

// TestRuleRefusesWhenTheCallerIsTheReferencePrincipal: a caller that owns
// the trusted tools can rewrite them, so their content proves nothing.
//
// The candidate is a REAL system tool, not a scratch file. A scratch
// candidate under /tmp would be refused by the ancestor walk before the
// caller check is reached, and the test would pass without exercising
// the guard. With a trusted candidate the ancestor and owner checks all
// pass, so the caller == reference check is the only thing that can
// refuse the rule.
func TestRuleRefusesWhenTheCallerIsTheReferencePrincipal(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("this needs the caller to be the reference principal")
	}
	systemDigestCandidate(t)
	got, rc := digestOf(t, trustedDigestCandidates, "/etc/hostname")
	if rc == "0" {
		t.Errorf("a root caller must be refused, but it produced %q", got)
	}
	if got != "" {
		t.Errorf("a root caller must print no digest, got %q", got)
	}
}

// TestRuleIgnoresPathForTheDecision plants a lying helper first on PATH. The
// rule must not consult PATH for anything the decision depends on.
func TestRuleIgnoresPathForTheDecision(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root is refused as the reference principal")
	}
	planted := t.TempDir()
	lyingLs := "#!/bin/sh\n" +
		"while [ $# -gt 0 ]; do case \"$1\" in -*) shift;; *) break;; esac; done\n" +
		"printf -- '-rwxr-xr-x 1 root root 4096 Jan 1 00:00 %s\\n' \"${1:-/}\"\n"
	for _, name := range []string{"ls", "find", "dirname", "id", "awk", "readlink", "cut"} {
		if err := os.WriteFile(filepath.Join(planted, name), []byte(lyingLs), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(file, []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script := trustedDigestRule(trustedDigestCandidates) +
		"stratum_digest " + shellQuote(file) + " 2>/dev/null; echo \"rc=$?\"\n"
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + t.TempDir(), "PATH=" + planted + ":" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	text := string(out)
	if !strings.Contains(text, "rc=0") {
		t.Errorf("a clean candidate must still be used with lying helpers on PATH\n%s", text)
	}
}
