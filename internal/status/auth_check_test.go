package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// authCheckFixture writes a config directory with one origin instance
// whose plugin declares the auth-check verb. The adapter script is the
// stub the test provides, so the check can be driven without a vendor.
func authCheckFixture(t *testing.T, script string, verbs string) string {
	t.Helper()
	return authCheckFixtureWithAuth(t, script, verbs, `{
  "secrets": {"gateway-key": "fake-secret-value-1"},
  "origins": {"box": {"api_key": "fake-key-value-1234"}}
}`)
}

// authCheckFixtureWithAuth is authCheckFixture with a caller-chosen
// auth.json, so a test can leave the credential out.
func authCheckFixtureWithAuth(t *testing.T, script string, verbs string, authJSON string) string {
	t.Helper()
	// The fixture's plugin declares FAKE_API_KEY as an env credential, so
	// a value inherited from the caller's environment would decide
	// whether the instance counts as credentialed. Pin it.
	t.Setenv("FAKE_API_KEY", "")
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.box]
type = "fake"

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[machines.box]
address = "operator@example"
components = []
`)
	write(t, filepath.Join(dir, "origins", "fake", "origin.toml"), `
name = "fake"
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "list"`+verbs+`]

[auth]
env = ["FAKE_API_KEY"]
login = "fake login"
keys = ["api_key"]
`)
	write(t, filepath.Join(dir, "origins", "fake", "origin.sh"), script)
	write(t, filepath.Join(dir, "auth.json"), authJSON)
	for _, axis := range []string{"components", "clients"} {
		if err := os.MkdirAll(filepath.Join(dir, axis, "placeholder"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestDoctorAuthCheckAcceptsALiveCredential: a credential the vendor
// still accepts must not be reported as a problem.
func TestDoctorAuthCheckAcceptsALiveCredential(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho \"box: credential accepted\"\nexit 0\n", `, "auth-check"`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	if check.State != StateOK {
		t.Fatalf("state = %q, want ok", check.State)
	}
	if !strings.Contains(check.Summary, "1 accepted") {
		t.Fatalf("summary = %q", check.Summary)
	}
}

// TestDoctorAuthCheckFailsOnARejectedCredential: an expired or revoked
// credential must fail the check, so the operator sees it before an apply
// needs it.
func TestDoctorAuthCheckFailsOnARejectedCredential(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho '    [FAIL] box: the API key was rejected (HTTP 401)' >&2\nexit 1\n", `, "auth-check"`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	if check.State != StateFailed {
		t.Fatalf("state = %q, want fail", check.State)
	}
	if !strings.Contains(check.Summary, "1 rejected") {
		t.Fatalf("summary = %q", check.Summary)
	}
	if !strings.Contains(strings.Join(check.Details, "\n"), "credential rejected") {
		t.Fatalf("details = %v", check.Details)
	}
}

// TestDoctorAuthCheckKeepsAnUnverifiableCredentialGreen: a vendor that
// cannot be reached must not look like an expired key. The check stays
// green and the reason is a detail. An inconclusive answer is not an
// accepted credential either, so it must not be counted as one.
func TestDoctorAuthCheckKeepsAnUnverifiableCredentialGreen(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho '    [FAIL] box: could not verify the API key (HTTP 000)' >&2\nexit 2\n", `, "auth-check"`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	if check.State != StateOK {
		t.Fatalf("state = %q, want ok", check.State)
	}
	if !strings.Contains(strings.Join(check.Details, "\n"), "could not verify") {
		t.Fatalf("details = %v", check.Details)
	}
	if strings.Contains(check.Summary, "accepted") {
		t.Fatalf("summary = %q, an unverifiable credential was counted as accepted", check.Summary)
	}
	if !strings.Contains(check.Summary, "1 unverifiable") {
		t.Fatalf("summary = %q", check.Summary)
	}
}

// TestDoctorAuthCheckNamesAnInstanceWithoutACredential: an instance with
// no credential has nothing to ask the vendor about, but it must still be
// named, so the gap is never silent.
func TestDoctorAuthCheckNamesAnInstanceWithoutACredential(t *testing.T) {
	dir := authCheckFixtureWithAuth(t, "#!/usr/bin/env bash\necho should-not-run >&2\nexit 1\n", `, "auth-check"`, `{
  "secrets": {"gateway-key": "fake-secret-value-1"},
  "origins": {"box": {}}
}`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	if check.State != StateOK {
		t.Fatalf("state = %q, want ok", check.State)
	}
	if !strings.Contains(strings.Join(check.Details, "\n"), "no credential configured") {
		t.Fatalf("details = %v", check.Details)
	}
	if !strings.Contains(check.Summary, "without a credential") {
		t.Fatalf("summary = %q", check.Summary)
	}
}

// TestDoctorAuthCheckIgnoresAnUndeclaredKey: an entry in auth.json that
// the plugin does not declare as a credential is not a credential, so the
// instance has nothing to check.
func TestDoctorAuthCheckIgnoresAnUndeclaredKey(t *testing.T) {
	dir := authCheckFixtureWithAuth(t, "#!/usr/bin/env bash\necho should-not-run >&2\nexit 1\n", `, "auth-check"`, `{
  "secrets": {"gateway-key": "fake-secret-value-1"},
  "origins": {"box": {"other_key": "fake-key-value-1234"}}
}`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	if !strings.Contains(strings.Join(check.Details, "\n"), "no credential configured") {
		t.Fatalf("details = %v", check.Details)
	}
}

// TestDoctorAuthCheckRedactsTheCredential: what the plugin prints can
// quote the credential, so the detail must never carry it.
func TestDoctorAuthCheckRedactsTheCredential(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho \"rejected key $FAKE_API_KEY\" >&2\nexit 1\n", `, "auth-check"`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	joined := strings.Join(check.Details, "\n")
	if strings.Contains(joined, "fake-key-value-1234") {
		t.Fatalf("the credential leaked into the report: %v", check.Details)
	}
	if !strings.Contains(joined, "[redacted]") {
		t.Fatalf("details = %v", check.Details)
	}
}

// TestDoctorAuthCheckRedactsAShortCredential: a short credential is
// still a credential, so it must not survive into the report either.
func TestDoctorAuthCheckRedactsAShortCredential(t *testing.T) {
	dir := authCheckFixtureWithAuth(t, "#!/usr/bin/env bash\necho \"rejected key $FAKE_API_KEY\" >&2\nexit 1\n", `, "auth-check"`, `{
  "origins": {"box": {"api_key": "k9x2"}}
}`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	joined := strings.Join(check.Details, "\n")
	if strings.Contains(joined, "k9x2") {
		t.Fatalf("the credential leaked into the report: %v", check.Details)
	}
	if !strings.Contains(joined, "[redacted]") {
		t.Fatalf("details = %v", check.Details)
	}
}

// TestDoctorAuthCheckRedactsAnUndeclaredSecret: the runner hands the
// whole auth.json entry to the adapter, so a plugin can print a secret
// the instance holds but does not declare. That secret must not reach
// the report either.
func TestDoctorAuthCheckRedactsAnUndeclaredSecret(t *testing.T) {
	dir := authCheckFixtureWithAuth(t, "#!/usr/bin/env bash\necho \"bad key $FAKE_OTHER_SECRET\" >&2\nexit 1\n", `, "auth-check"`, `{
  "origins": {"box": {"api_key": "fake-key-value-1234", "other_secret": "fake-secret-value-1"}}
}`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	joined := strings.Join(check.Details, "\n")
	if strings.Contains(joined, "fake-secret-value-1") {
		t.Fatalf("the secret leaked into the report: %v", check.Details)
	}
	if !strings.Contains(joined, "[redacted]") {
		t.Fatalf("details = %v", check.Details)
	}
}

// TestDoctorAuthCheckRedactionIsNotRewritten: a redaction marker must
// survive redaction - the value "ed" appears inside "[redacted]", and a
// second pass would turn it into "[r[redacted]acted]".
func TestDoctorAuthCheckRedactionIsNotRewritten(t *testing.T) {
	dir := authCheckFixtureWithAuth(t, "#!/usr/bin/env bash\necho \"bad key $FAKE_API_KEY\" >&2\nexit 1\n", `, "auth-check"`, `{
  "origins": {"box": {"api_key": "ed"}}
}`)
	check, found := doctorAuthCheck(load(t, dir))
	if !found {
		t.Fatal("the auth check did not run")
	}
	joined := strings.Join(check.Details, "\n")
	if !strings.Contains(joined, "[redacted]") {
		t.Fatalf("details = %v", check.Details)
	}
	if strings.Contains(joined, "[r[redacted]acted]") {
		t.Fatalf("the redaction marker was rewritten: %v", check.Details)
	}
}

// TestDoctorAuthCheckSkipsAPluginWithoutTheVerb: a plugin that cannot
// answer the question must not produce a check.
func TestDoctorAuthCheckSkipsAPluginWithoutTheVerb(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho should-not-run\nexit 0\n", "")
	if _, found := doctorAuthCheck(load(t, dir)); found {
		t.Fatal("the auth check ran for a plugin without the auth-check verb")
	}
}

// TestDoctorShowsTheAuthCheck: doctor must carry the check into its
// report, so the operator sees a rejected credential.
func TestDoctorShowsTheAuthCheck(t *testing.T) {
	dir := authCheckFixture(t, "#!/usr/bin/env bash\necho 'rejected' >&2\nexit 1\n", `, "auth-check"`)
	r, err := Doctor(dir, "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range r.Checks {
		if c.Subject == "origin auth" {
			found = true
			if c.State != StateFailed {
				t.Fatalf("state = %q, want fail", c.State)
			}
		}
	}
	if !found {
		t.Fatal("doctor did not report the origin auth check")
	}
	if !r.Failed() {
		t.Fatal("doctor did not fail on a rejected credential")
	}
}
