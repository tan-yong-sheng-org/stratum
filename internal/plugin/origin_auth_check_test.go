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
	dir := t.TempDir()
	shim := filepath.Join(dir, "curl")
	writeScript(t, shim, `#!/usr/bin/env bash
out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
if [ -n "$out" ]; then
  printf '%s' "$FAKE_BODY" > "$out"
fi
printf '%s' "$FAKE_CODE"
`)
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
