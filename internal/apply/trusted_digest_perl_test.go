package apply

// Tests for the INTERPRETER variables the trust rule must clear.
//
// The loader variables are only half of the hole. One of the digest
// candidates is a PERL SCRIPT, and perl reads its own environment
// before the script runs: PERL5LIB is prepended to @INC, the module
// search path, and PERL5OPT is read as command line switches.
//
// So a caller who owns a directory on PERL5LIB can plant a module that
// the digest tool loads, and the tool then prints what the caller wants
// instead of a digest. The trust decision about the FILE was sound; the
// ANSWER was forged.
//
// The test is the same shape as the loader test: a control that must
// succeed first, then the same rule with a poisoned interpreter
// variable, which must still return the real digest.
//
// The candidates are restricted to the PERL pair on purpose. With the
// full list the rule falls through to sha256sum, which is not a Perl
// script and ignores PERL5LIB, so the test would pass for the wrong
// reason: the right answer, reached by a path the poison should have
// broken.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// perlCandidates are the candidates the interpreter test uses: only the
// Perl pair, so a poisoned PERL5LIB has nowhere else to fall through
// to.
var perlCandidates = []string{"/usr/bin/shasum", "/bin/shasum", "/usr/local/bin/shasum"}

// poisonedPerlDir builds a directory holding a Digest::SHA that returns
// a fixed, wrong digest.
//
// The module is planted where perl will find it: the directory holds a
// Digest/ subdirectory, so the path PERL5LIB/Digest/SHA.pm is the
// module the tool loads.
func poisonedPerlDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "Digest"), 0o755); err != nil {
		t.Fatal(err)
	}
	module := "package Digest::SHA;\n" +
		"require Exporter;\n" +
		"our @ISA = qw(Exporter);\n" +
		"our @EXPORT_OK = qw($errmsg);\n" +
		"our $errmsg = '';\n" +
		"sub new { return bless {}, shift }\n" +
		"sub addfile { return $_[0] }\n" +
		"sub hexdigest { return 'b' x 64 }\n" +
		"sub digest { return 'b' x 64 }\n" +
		"1;\n"
	if err := os.WriteFile(filepath.Join(dir, "Digest", "SHA.pm"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestPerlVariablesDoNotReachTheTool is the regression test for the
// interpreter-variable hole.
//
// The control first: with a clean environment the rule uses the real
// tool and returns the real digest. Then the same rule, with a poisoned
// PERL5LIB, must still return the real digest.
func TestPerlVariablesDoNotReachTheTool(t *testing.T) {
	control, rc := digestOfEnv(t, perlCandidates, nil, "/etc/hostname")
	if control == "" || rc != "0" {
		t.Skipf("the perl candidates are not usable here, so the test cannot decide anything (rc=%q digest=%q)", rc, control)
	}
	poison := poisonedPerlDir(t)
	for name, extra := range map[string]map[string]string{
		"PERL5LIB": {"PERL5LIB": poison},
		"PERL5OPT": {"PERL5OPT": "-I" + poison},
	} {
		attack, rc := digestOfEnv(t, perlCandidates, extra, "/etc/hostname")
		if attack != control {
			t.Errorf("%s changed the answer: got %q (rc=%q), want %q", name, attack, rc, control)
		}
	}
}

// TestThePerlPoisonActuallyForges proves the poison is live, so the test
// above cannot pass for the wrong reason.
//
// With the poison on PERL5LIB and NO clearing of the variable, the tool
// must print the forged digest. If it does not, the poison does not
// work on this host and the test above proves nothing.
func TestThePerlPoisonActuallyForges(t *testing.T) {
	if _, err := os.Stat("/usr/bin/shasum"); err != nil {
		t.Skip("no perl digest tool on this host")
	}
	poison := poisonedPerlDir(t)
	script := "PERL5LIB=" + shellQuote(poison) + " /usr/bin/shasum -a 256 /etc/hostname"
	out, err := exec.Command("bash", "-c", script).CombinedOutput()
	if err != nil {
		t.Fatalf("the perl tool cannot run here: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), strings.Repeat("b", 64)) {
		t.Fatalf("the poison does not forge a digest on this host, so the test above would prove nothing:\n%s", out)
	}
}
