package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The instabox origin script's `auth-check` verb is how the kit learns
// that an origin instance's API key is still accepted. Its exit code is
// the whole contract: 0 accepted, 1 rejected, 2 could not tell.
//
// These tests run the real script with a `curl` shim on PATH, so the
// contract is enforced by the script itself.

// authCheckWith runs the instabox script's auth-check verb against a fake
// curl that answers every request with body and HTTP code. It returns
// stdout, stderr and the exit code.
func authCheckWith(t *testing.T, body string, code int) (string, string, int) {
	t.Helper()
	return authCheckRun(t, []string{"auth-check", "box"}, body, code)
}

// authCheckRun runs the instabox script with the given arguments against
// a fake curl that answers every request with body and HTTP code. It
// returns stdout, stderr and the exit code.
func authCheckRun(t *testing.T, args []string, body string, code int) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	writeCurlShim(t, filepath.Join(dir, "curl"))
	cmd := exec.Command("bash", append([]string{instaboxScript(t)}, args...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=fake-key-for-the-auth-check-test",
		"FAKE_BODY="+body,
		"FAKE_CODE="+itoa(code),
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("running the auth-check verb: %v", err)
		}
		exit = ee.ExitCode()
	}
	return stdout.String(), stderr.String(), exit
}

// authCheckRunWithCurl runs the instabox script against a fake curl that
// reports the given version.
func authCheckRunWithCurl(t *testing.T, curlVersion string, body string, code int) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	writeCurlShimWithVersion(t, filepath.Join(dir, "curl"), curlVersion)
	cmd := exec.Command("bash", instaboxScript(t), "auth-check", "box")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY=fake-key-for-the-auth-check-test",
		"FAKE_BODY="+body,
		"FAKE_CODE="+itoa(code),
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("running the auth-check verb: %v", err)
		}
		exit = ee.ExitCode()
	}
	return stdout.String(), stderr.String(), exit
}

// TestInstaboxAuthCheckRefusesAnOldCurl: reading headers from stdin
// needs curl 7.55.0. An older curl would take "@-" for a literal header
// name and answer unauthenticated, which would look like a rejected
// credential. The verb must say it could not tell instead.
func TestInstaboxAuthCheckRefusesAnOldCurl(t *testing.T) {
	_, stderr, exit := authCheckRunWithCurl(t, "7.54.0", `{"id":"acct_1"}`, 200)
	if exit != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "too old") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestInstaboxAuthCheckAcceptsTheOldestSupportedCurl: 7.55.0 is the
// floor, so it must work.
func TestInstaboxAuthCheckAcceptsTheOldestSupportedCurl(t *testing.T) {
	stdout, _, exit := authCheckRunWithCurl(t, "7.55.0", `{"id":"acct_1"}`, 200)
	if exit != 0 {
		t.Fatalf("exit = %d, want 0 (stdout %q)", exit, stdout)
	}
}

// writeCurlShim writes the fake curl. It records the arguments it was
// called with when FAKE_ARGV_FILE is set, so a test can prove what the
// credential did not travel in, and it records what arrived on stdin
// when FAKE_STDIN_FILE is set, so a test can prove the header did.
func writeCurlShim(t *testing.T, path string) {
	t.Helper()
	writeCurlShimWithVersion(t, path, "8.5.0")
}

// writeCurlShimWithVersion writes a fake curl that reports the given
// version when it is asked for it.
func writeCurlShimWithVersion(t *testing.T, path string, version string) {
	t.Helper()
	writeScript(t, path, `#!/usr/bin/env bash
if [ "${1:-}" = "--version" ]; then
  echo "curl `+version+` (x86_64-pc-linux-gnu) libcurl/`+version+` OpenSSL/3.0.13"
  exit 0
fi
out=""
prev=""
stdin_header=false
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  if [ "$a" = "@-" ]; then stdin_header=true; fi
  prev="$a"
done
if [ -n "${FAKE_ARGV_FILE:-}" ]; then
  printf '%s\n' "$@" > "$FAKE_ARGV_FILE"
fi
if [ "$stdin_header" = true ] && [ -n "${FAKE_STDIN_FILE:-}" ]; then
  cat > "$FAKE_STDIN_FILE"
fi
if [ -n "$out" ]; then
  printf '%s' "$FAKE_BODY" > "$out"
fi
printf '%s' "$FAKE_CODE"
`)
}

// writeScript writes an executable script file.
func writeScript(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// TestInstaboxAuthCheckAcceptsAValidKey: a 200 that carries an account
// means the key works.
func TestInstaboxAuthCheckAcceptsAValidKey(t *testing.T) {
	stdout, _, exit := authCheckWith(t, `{"id":"acct_1","plans":[]}`, 200)
	if exit != 0 {
		t.Fatalf("exit = %d, want 0 (stdout %q)", exit, stdout)
	}
	if !strings.Contains(stdout, "box: credential accepted") {
		t.Fatalf("stdout = %q", stdout)
	}
}

// TestInstaboxAuthCheckRejectsARefusedKey: a 401 means the credential is
// the problem, so the exit code must say "rejected" (1) and not "could
// not tell" (2).
func TestInstaboxAuthCheckRejectsARefusedKey(t *testing.T) {
	_, stderr, exit := authCheckWith(t, `{"error":"unauthorized"}`, 401)
	if exit != 1 {
		t.Fatalf("exit = %d, want 1 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "rejected") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestInstaboxAuthCheckTreatsAServerErrorAsUnknown: a vendor that is
// broken is not an expired key.
func TestInstaboxAuthCheckTreatsAServerErrorAsUnknown(t *testing.T) {
	_, stderr, exit := authCheckWith(t, `{"error":"boom"}`, 500)
	if exit != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "could not verify") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestInstaboxAuthCheckDoesNotTrustAnEmptyAccount: a 200 that carries no
// account is not proof that the key works, so the verb says it could not
// tell instead of claiming the key is fine.
func TestInstaboxAuthCheckDoesNotTrustAnEmptyAccount(t *testing.T) {
	_, stderr, exit := authCheckWith(t, `{}`, 200)
	if exit != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "could not be verified") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestInstaboxAuthCheckDoesNotTrustAnErrorEnvelope: an error envelope can
// carry a nested "id" that a loose match would take for an account, so a
// 200 that carries an error is not an accepted credential.
func TestInstaboxAuthCheckDoesNotTrustAnErrorEnvelope(t *testing.T) {
	_, stderr, exit := authCheckWith(t, `{"error":{"id":"err_1","message":"nope"}}`, 200)
	if exit != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "could not be verified") {
		t.Fatalf("stderr = %q", stderr)
	}
}

// TestInstaboxAuthCheckKeepsTheCredentialOutOfArgv: a credential in a
// command line is readable by every other process on the machine and
// shows up in process listings, so the Authorization header travels on
// curl's standard input instead.
func TestInstaboxAuthCheckKeepsTheCredentialOutOfArgv(t *testing.T) {
	const key = "fake-key-for-the-auth-check-test"
	dir := t.TempDir()
	writeCurlShim(t, filepath.Join(dir, "curl"))
	argvFile := filepath.Join(dir, "argv")
	stdinFile := filepath.Join(dir, "stdin")
	cmd := exec.Command("bash", instaboxScript(t), "auth-check", "box")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"INSTABOX_API_KEY="+key,
		"FAKE_ARGV_FILE="+argvFile,
		"FAKE_STDIN_FILE="+stdinFile,
		"FAKE_BODY="+`{"id":"acct_1"}`,
		"FAKE_CODE=200",
	)
	if err := cmd.Run(); err != nil {
		t.Fatalf("running the auth-check verb: %v", err)
	}
	argv, err := os.ReadFile(argvFile)
	if err != nil {
		t.Fatalf("reading the recorded curl arguments: %v", err)
	}
	if strings.Contains(string(argv), key) {
		t.Fatalf("the credential reached curl's command line: %q", argv)
	}
	hdr, err := os.ReadFile(stdinFile)
	if err != nil {
		t.Fatalf("reading the recorded curl input: %v", err)
	}
	if !strings.Contains(string(hdr), "Authorization: Bearer "+key) {
		t.Fatalf("the header did not arrive on stdin: %q", hdr)
	}
}

// TestInstaboxAuthCheckLeavesNoFileBehind: the header must not be
// written to a file either. A file would survive a timeout that kills
// the script, leaving the key on disk.
func TestInstaboxAuthCheckLeavesNoFileBehind(t *testing.T) {
	const key = "fake-key-for-the-auth-check-test"
	dir := t.TempDir()
	writeCurlShim(t, filepath.Join(dir, "curl"))
	tmpDir := filepath.Join(dir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", instaboxScript(t), "auth-check", "box")
	cmd.Env = append(os.Environ(),
		"PATH="+dir+":"+os.Getenv("PATH"),
		"TMPDIR="+tmpDir,
		"INSTABOX_API_KEY="+key,
		"FAKE_BODY="+`{"id":"acct_1"}`,
		"FAKE_CODE=200",
	)
	if err := cmd.Run(); err != nil {
		t.Fatalf("running the auth-check verb: %v", err)
	}
	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(tmpDir, e.Name()))
		if err != nil {
			continue
		}
		if strings.Contains(string(data), key) {
			t.Fatalf("the credential was left in %s", e.Name())
		}
	}
}

// TestInstaboxAuthCheckNeedsAnInstance: a missing argument is a usage
// error, and it must not exit 1 - for this verb exit 1 means the
// credential was rejected.
func TestInstaboxAuthCheckNeedsAnInstance(t *testing.T) {
	_, stderr, exit := authCheckRun(t, []string{"auth-check"}, "", 200)
	if exit != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", exit, stderr)
	}
	if !strings.Contains(stderr, "usage: auth-check") {
		t.Fatalf("stderr = %q", stderr)
	}
}
