package apply

// Tests for the environment the rule runs its helpers and the digest
// tool in.
//
// The trust decision is made about a FILE, but the ANSWER comes from a
// PROCESS. Pinning the absolute path and checking the file's owner and
// mode does not help if the loader variables still reach the program:
// LD_PRELOAD makes the dynamic loader run a library the caller chose
// BEFORE the program starts, and LD_LIBRARY_PATH changes which library
// the program gets. The rule therefore clears the loader variables
// before any helper runs.
//
// The test uses a POISONED LD_LIBRARY_PATH rather than a compiled
// interposer. That is deliberate: a poisoned library path breaks the
// digest tool (which links libcrypto) while leaving the shell alone (it
// does not), so the test needs no compiler, no source file, and no
// network.
//
// The candidates are restricted to the sha256sum pair on purpose. With
// the full list, a LATER candidate that does not link libcrypto (shasum
// is a Perl script) survives the poison, the rule falls through to it,
// and the test passes for the wrong reason: the rule produced a correct
// digest, but by a path the poison should have broken.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// poisonedLibDir builds a directory holding a broken libcrypto.so.3.
//
// The digest tool links libcrypto, so the loader fails to start it when
// this directory is on LD_LIBRARY_PATH. The shell does not link
// libcrypto, so the shell still runs, which is what makes the test
// discriminating: the failure is the TOOL failing, not the test harness
// failing.
func poisonedLibDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "libcrypto.so.3"), []byte("not an elf file"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// sha256sumCandidates are the candidates the loader test uses: only the
// sha256sum pair, so that a poisoned loader path has nowhere else to
// fall through to.
var sha256sumCandidates = []string{"/usr/bin/sha256sum", "/bin/sha256sum"}

// TestLoaderVariablesDoNotReachTheTool is the regression test for the
// loader-variable hole.
//
// The control first: with a clean environment the rule uses the real
// tool and returns the real digest. Then the same rule, with a poisoned
// LD_LIBRARY_PATH, must still return the real digest - because the rule
// clears the variable before the tool runs.
//
// If the rule stopped clearing LD_LIBRARY_PATH, the tool would fail to
// start, the rule would print nothing, and this test would go red.
func TestLoaderVariablesDoNotReachTheTool(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; the reference principal cannot be told apart")
	}
	poison := poisonedLibDir(t)

	// The control: a clean environment. This must succeed, or the test
	// is measuring a broken setup rather than the fix.
	control, rc := digestOfEnv(t, sha256sumCandidates, nil, "/etc/hostname")
	if rc != "0" || control == "" {
		t.Skipf("the sha256sum candidates are not usable here, so the test cannot decide anything (rc=%q digest=%q)", rc, control)
	}

	// The attack: the loader variable points at a broken library.
	attack, rc := digestOfEnv(t, sha256sumCandidates, map[string]string{"LD_LIBRARY_PATH": poison}, "/etc/hostname")
	if attack != control {
		t.Errorf("a poisoned LD_LIBRARY_PATH changed the answer: got %q (rc=%q), want %q", attack, rc, control)
	}
}

// TestPreloadedLibraryDoesNotReachTheTool is the same hole through
// LD_PRELOAD.
//
// The preloaded library here is not compiled: the test uses the loader
// itself. A path that is not a library makes the loader warn and ignore
// it, so this test only proves the rule did not let the variable reach
// the loader in a way that CHANGED the tool's behaviour. It is paired
// with the LD_LIBRARY_PATH test above, which is the decisive one on a
// stock system.
func TestPreloadedLibraryDoesNotReachTheTool(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("the caller is root here; the reference principal cannot be told apart")
	}
	control, rc := digestOfEnv(t, sha256sumCandidates, nil, "/etc/hostname")
	if rc != "0" || control == "" {
		t.Skipf("the sha256sum candidates are not usable here, so the test cannot decide anything (rc=%q digest=%q)", rc, control)
	}
	empty := t.TempDir()
	attack, rc := digestOfEnv(t, sha256sumCandidates, map[string]string{"LD_PRELOAD": filepath.Join(empty, "nothing.so")}, "/etc/hostname")
	if attack != control {
		t.Errorf("LD_PRELOAD changed the answer: got %q (rc=%q), want %q", attack, rc, control)
	}
}

// digestOfEnv runs the trust rule over the given candidates with an
// extra environment and returns whatever digest it produced and its exit
// status.
func digestOfEnv(t *testing.T, candidates []string, extra map[string]string, file string) (string, string) {
	t.Helper()
	script := trustedDigestRule(candidates) +
		"stratum_digest " + shellQuote(file) + " 2>/dev/null; echo \"rc=$?\"\n"
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	env := []string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH")}
	for k, v := range extra {
		env = append(env, k+"="+v)
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("rule: %v\n%s", err, out)
	}
	text := string(out)
	digest := ""
	rc := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "rc=") {
			rc = strings.TrimPrefix(line, "rc=")
			continue
		}
		if digest == "" && len(line) == 64 && isSHA256(line) {
			digest = line
		}
	}
	return digest, rc
}
