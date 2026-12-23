package apply

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
)

func TestParseCooldownMarkerReadsTheWakeTime(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	out := "    [COOLDOWN] instabox API exec on work1 -> HTTP 409\n" +
		"STRATUM_COOLDOWN 712\t2026-12-08T21:08:06Z\n"

	at, scope, ok := parseCooldownMarker(out, now)
	if !ok {
		t.Fatal("the marker line was not recognized")
	}
	if scope != "machine" {
		t.Errorf("scope = %q, want %q", scope, "machine")
	}
	want := time.Date(2026, 12, 8, 21, 8, 6, 0, time.UTC)
	if !at.Equal(want) {
		t.Errorf("wake time = %s, want %s", at, want)
	}
}

// STRATUM_INSTANCE_COOLDOWN is the account-scoped form: an abuse lock
// cools every machine on the instance, not one sandbox.
func TestParseCooldownMarkerReadsTheInstanceScope(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	out := "STRATUM_INSTANCE_COOLDOWN 712\t2026-12-08T21:08:06Z\n"

	_, scope, ok := parseCooldownMarker(out, now)
	if !ok {
		t.Fatal("the instance marker was not recognized")
	}
	if scope != "instance" {
		t.Errorf("scope = %q, want %q", scope, "instance")
	}
}

// A marker whose fields straddle two lines is not a marker: the
// separators are spaces and tabs, never newlines.
func TestParseCooldownMarkerDoesNotCrossALine(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	out := "STRATUM_COOLDOWN 712\n2026-12-08T21:08:06Z\n"

	at, _, ok := parseCooldownMarker(out, now)
	if !ok {
		t.Fatal("the retry count alone was not recognized")
	}
	// The wake time on the next line must not be read: the retry count
	// is the fallback.
	want := now.Add(712 * time.Second)
	if !at.Equal(want) {
		t.Errorf("wake time = %s, want the retry-count fallback %s", at, want)
	}
}

func TestParseCooldownMarkerFallsBackToTheRetryCount(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	out := "STRATUM_COOLDOWN 712\t\n"

	at, _, ok := parseCooldownMarker(out, now)
	if !ok {
		t.Fatal("the marker line was not recognized")
	}
	want := now.Add(712 * time.Second)
	if !at.Equal(want) {
		t.Errorf("retry time = %s, want %s", at, want)
	}
}

func TestParseCooldownMarkerIgnoresOtherOutput(t *testing.T) {
	now := time.Now()
	for _, out := range []string{
		"",
		"[FAIL] instabox API exec on work1 -> HTTP 409\n",
		"STRATUM_COOLDOWN\n",
		"STRATUM_COOLDOWN 0\t\n",
		"STRATUM_COOLDOWN abc\tnot-a-time\n",
	} {
		if _, _, ok := parseCooldownMarker(out, now); ok {
			t.Errorf("output %q was read as a cooldown", out)
		}
	}
}

// The marker is the plugin's structured answer, so it is trusted on its
// own: a plugin that prints it has already decided this is a cooldown.
func TestAsCooldownTrustsTheMarkerWithoutAProviderCode(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	err := errors.New("origin push exited 3\nSTRATUM_COOLDOWN 60\t2026-12-08T21:01:00Z\n")

	at, _, _, ok := asCooldown(err, now)
	if !ok {
		t.Fatal("the marker was not recognized as a cooldown")
	}
	want := time.Date(2026, 12, 8, 21, 1, 0, 0, time.UTC)
	if !at.Equal(want) {
		t.Errorf("wake time = %s, want %s", at, want)
	}
}

// An origin that predates the marker still reports the provider's own
// error text, and that must still be recognised.
func TestAsCooldownFallsBackToTheProviderText(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	err := errors.New(`origin push exited 2: {"error":{"code":"machine_cooldown","retryAfterSeconds":712}}`)

	at, _, scope, ok := asCooldown(err, now)
	if !ok {
		t.Fatal("the provider text was not recognized as a cooldown")
	}
	want := now.Add(712 * time.Second)
	if !at.Equal(want) {
		t.Errorf("wake time = %s, want %s", at, want)
	}
	// The scope is the whole point of the fallback: a per-sandbox code
	// must not be recorded as an account lock, which would defer every
	// machine on the origin.
	if scope != "machine" {
		t.Errorf("scope = %q, want %q", scope, "machine")
	}

	// An account lock in the provider text is the instance scope.
	instanceErr := errors.New(`origin push exited 2: {"error":{"code":"abuse_lockstep","retryAfterSeconds":712}}`)
	_, _, instanceScope, instanceOK := asCooldown(instanceErr, now)
	if !instanceOK {
		t.Fatal("the instance-scoped provider text was not recognized as a cooldown")
	}
	if instanceScope != "instance" {
		t.Errorf("scope = %q, want %q", instanceScope, "instance")
	}
}

func TestAsCooldownIgnoresAnOrdinaryFailure(t *testing.T) {
	now := time.Now()
	for _, err := range []error{
		errors.New("origin push exited 2"),
		errors.New("remote command exited 1"),
		errors.New(`{"error":{"code":"insufficient_quota"}}`),
	} {
		if _, _, _, ok := asCooldown(err, now); ok {
			t.Errorf("error %q was read as a cooldown", err)
		}
	}
}

// A cooldownErr already carries its wake time, so it is recognised
// without re-parsing its message.
func TestAsCooldownReadsACooldownErr(t *testing.T) {
	at := time.Date(2026, 12, 8, 21, 8, 6, 0, time.UTC)
	err := &cooldownErr{Machine: "work1", Instance: "work", RetryAt: at}

	got, _, _, ok := asCooldown(err, time.Now())
	if !ok {
		t.Fatal("a cooldownErr was not recognized")
	}
	if !got.Equal(at) {
		t.Errorf("wake time = %s, want %s", got, at)
	}
}

// --- the origin script side ------------------------------------------------

// cooldownOrigin writes a fake origin plugin whose push and exec fail with
// a cooldown, and whose marker line is configurable.
func cooldownOrigin(t *testing.T, d *config.Doc, marker string) {
	t.Helper()
	dir := filepath.Join(d.Dir, "origins", "instabox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := fmt.Sprintf(`#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec|push)
        echo "    [COOLDOWN] instabox API $1 on $2 -> HTTP 409" >&2
        echo '    {"error":{"code":"machine_cooldown","message":"this sandbox has been on a while without much activity"}}' >&2
        printf '%%s\n' '%s' >&2
        exit 3 ;;
esac
exit 0
`, marker)
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	d.PluginDirs["origins/instabox"] = dir
}

func cooldownDoc(t *testing.T) (*config.Doc, config.Machine) {
	t.Helper()
	d := &config.Doc{
		Dir: t.TempDir(),
		Config: &config.Config{
			Machines: map[string]config.Machine{},
			Origins:  map[string]config.Origin{},
		},
		Origins: map[string]*config.OriginPlugin{
			"instabox": {Name: "instabox", Verbs: []string{"exists", "exec", "push"}},
		},
		PluginDirs: map[string]string{},
	}
	inst := "work"
	m := config.Machine{Origin: &inst}
	d.Config.Machines["work1"] = m
	d.Config.Origins[inst] = config.Origin{Type: "instabox"}
	if err := os.WriteFile(filepath.Join(d.Dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return d, m
}

// A push that fails with a cooldown must produce a cooldown error, not a
// bare exit code: the reason the provider is refusing is the point.
func TestPushReportsACooldownAsACooldown(t *testing.T) {
	d, m := cooldownDoc(t)
	cooldownOrigin(t, d, "STRATUM_COOLDOWN 712\t2026-12-08T21:08:06Z")

	c, err := newCtx(d, "work1", m)
	if err != nil {
		t.Fatal(err)
	}

	err = c.push("/tmp/does-not-matter", "/remote/file")
	if err == nil {
		t.Fatal("the push succeeded")
	}
	var ce *cooldownErr
	if !errors.As(err, &ce) {
		t.Fatalf("the failure is %T, want a cooldown: %v", err, err)
	}
	if ce.Instance != "work" {
		t.Errorf("instance = %q, want %q", ce.Instance, "work")
	}
	want := time.Date(2026, 12, 8, 21, 8, 6, 0, time.UTC)
	if !ce.RetryAt.Equal(want) {
		t.Errorf("wake time = %s, want %s", ce.RetryAt, want)
	}
}

// The cooldown is recognised and returned as a deferral. The state
// record is written by applyMachines when it defers the machine, not
// here: classifying an error must not write state as a side effect.
func TestPushReportsTheCooldown(t *testing.T) {
	d, m := cooldownDoc(t)
	// A wake time in the future: a cooldown that already expired is
	// not one a later run needs to know about.
	cooldownOrigin(t, d, "STRATUM_COOLDOWN 712\t2099-12-08T21:08:06Z")

	c, err := newCtx(d, "work1", m)
	if err != nil {
		t.Fatal(err)
	}
	err = c.push("/tmp/x", "/remote/file")
	if err == nil {
		t.Fatal("the push succeeded")
	}
	var ce *cooldownErr
	if !errors.As(err, &ce) {
		t.Fatalf("the cooldown was not reported as one: %v", err)
	}
	want := time.Date(2099, 12, 8, 21, 8, 6, 0, time.UTC)
	if !ce.RetryAt.Equal(want) {
		t.Errorf("reported wake time = %s, want %s", ce.RetryAt, want)
	}
}

// A cooldown must not be retried three times: the provider will not
// accept the push until it wakes up, so retrying only wastes the attempt.
func TestPushDoesNotRetryACooldown(t *testing.T) {
	d, m := cooldownDoc(t)
	dir := filepath.Join(d.Dir, "origins", "instabox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(d.Dir, "pushes")
	script := fmt.Sprintf(`#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  push) echo x >> %s
        echo "    [COOLDOWN] instabox API push on $2 -> HTTP 409" >&2
        echo "STRATUM_COOLDOWN 712\t2026-12-08T21:08:06Z" >&2
        exit 3 ;;
esac
exit 0
`, marker)
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	c, err := newCtx(d, "work1", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.push("/tmp/x", "/remote/file"); err == nil {
		t.Fatal("the push succeeded")
	}
	b, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(b), "x\n"); n != 1 {
		t.Errorf("the origin was called %d times, want 1: a cooldown must not be retried", n)
	}
}

// An ordinary failure stays an ordinary failure: it must not be recorded
// as a cooldown, or the next run would skip a machine for no reason.
func TestAnOrdinaryPushFailureIsNotRecordedAsACooldown(t *testing.T) {
	d, m := cooldownDoc(t)
	dir := filepath.Join(d.Dir, "origins", "instabox")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 0 ;;\n  push) echo 'boom' >&2; exit 2 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	c, err := newCtx(d, "work1", m)
	if err != nil {
		t.Fatal(err)
	}
	err = c.push("/tmp/x", "/remote/file")
	if err == nil {
		t.Fatal("the push succeeded")
	}
	var ce *cooldownErr
	if errors.As(err, &ce) {
		t.Fatalf("an ordinary failure was read as a cooldown: %v", err)
	}
	if _, _, ok := cooldownstate.ActiveMachine(d.Dir, "work1", time.Now()); ok {
		t.Error("an ordinary failure was recorded as a cooldown")
	}
}
