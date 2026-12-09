package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// staleLinkFixture runs the real link.sh against a fake t3 CLI that
// records every CLI call, so a test can see whether the stale link was
// dropped before the new one was made.
type staleLinkFixture struct {
	dir   string
	home  string
	state string
	bin   string
	calls string
}

func newStaleLinkFixture(t *testing.T, listOutput string) *staleLinkFixture {
	t.Helper()
	f := &staleLinkFixture{dir: t.TempDir()}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	f.calls = filepath.Join(f.dir, "calls")
	for _, d := range []string{f.home, filepath.Join(f.state, "client-links", "t3")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "t3")
	body := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >> \"" + f.calls + "\"\n" +
		"case \"$1 $2\" in\n" +
		"  \"environment link\") echo \"linked\"; exit 0 ;;\n" +
		"  \"environment unlink\") echo \"unlinked\"; exit 0 ;;\n" +
		"  \"environment list\") printf '%s\\n' '" + listOutput + "'; exit 0 ;;\n" +
		"esac\nexit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// record writes a link record for a machine, as a previous link would.
func (f *staleLinkFixture) record(t *testing.T, machine, id, url string) {
	t.Helper()
	path := filepath.Join(f.state, "client-links", "t3", machine+".json")
	body := `{"environment_id":"` + id + `","url":"` + url + `","label":"dev-box"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// run executes link.sh with a pairing line on stdin.
func (f *staleLinkFixture) run(t *testing.T, machine string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/t3/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", "dev-box", "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("https://pair.example\tTOKEN123\t2026-12-09\n")
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), code
}

// cliCalls returns the CLI invocations the fake t3 CLI was asked for.
func (f *staleLinkFixture) cliCalls(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(f.calls)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var calls []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line != "" {
			calls = append(calls, line)
		}
	}
	return calls
}

// TestLinkDropsTheStaleLinkBeforeLinkingTheNewAddress: T3 refuses to
// move a link, so a machine whose address changed must have its old
// link dropped first. Without that, every address change was a manual
// fleet step.
func TestLinkDropsTheStaleLinkBeforeLinkingTheNewAddress(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-old","label":"dev-box","urls":["https://old.example"]}]`)
	f.record(t, "dev-box", "env-old", "https://old.example")

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}

	calls := f.cliCalls(t)
	unlinkAt, linkAt := -1, -1
	for i, c := range calls {
		if strings.HasPrefix(c, "environment unlink env-old") && unlinkAt < 0 {
			unlinkAt = i
		}
		if strings.HasPrefix(c, "environment link https://pair.example") && linkAt < 0 {
			linkAt = i
		}
	}
	if unlinkAt < 0 {
		t.Fatalf("the stale link was not dropped: %v", calls)
	}
	if linkAt < 0 {
		t.Fatalf("the new link was not made: %v", calls)
	}
	if unlinkAt > linkAt {
		t.Fatalf("the stale link was dropped after the new link was made: %v", calls)
	}
}

// TestLinkKeepsTheLinkAtTheSameAddress: a link that already answers at
// the address being linked is not stale. Dropping it would unlink a
// working environment for nothing.
func TestLinkKeepsTheLinkAtTheSameAddress(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)
	f.record(t, "dev-box", "env-9", "https://pair.example")

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	for _, c := range f.cliCalls(t) {
		if strings.HasPrefix(c, "environment unlink") {
			t.Fatalf("a link at the same address was dropped: %v", f.cliCalls(t))
		}
	}
}

// TestLinkDropsNoStaleLinkWithoutARecord: a link made outside stratum
// is the documented blind spot. Without a record there is nothing to
// name the stale link, so nothing is dropped.
func TestLinkDropsNoStaleLinkWithoutARecord(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"]}]`)

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	for _, c := range f.cliCalls(t) {
		if strings.HasPrefix(c, "environment unlink") {
			t.Fatalf("a link was dropped without a record to name it: %v", f.cliCalls(t))
		}
	}
}

// TestLinkDropsNoStaleLinkWithoutAnEnvironmentID: a record that names no
// environment id cannot be unlinked by id, so nothing is dropped and
// the link attempt is left to report the address conflict itself.
func TestLinkDropsNoStaleLinkWithoutAnEnvironmentID(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"label":"dev-box","urls":["https://old.example"]}]`)
	path := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	if err := os.WriteFile(path, []byte(`{"environment_id":"","url":"https://old.example"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	for _, c := range f.cliCalls(t) {
		if strings.HasPrefix(c, "environment unlink") {
			t.Fatalf("a link was dropped without an environment id: %v", f.cliCalls(t))
		}
	}
}

// TestLinkFailsWhenTheStaleLinkCannotBeDropped: if the old link
// cannot be dropped, the address conflict is still there, so the link
// must fail loudly instead of reporting a misleading pairing error.
func TestLinkFailsWhenTheStaleLinkCannotBeDropped(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-old","label":"dev-box","urls":["https://old.example"]}]`)
	f.record(t, "dev-box", "env-old", "https://old.example")

	// The unlink half of the fake CLI fails.
	shim := filepath.Join(f.bin, "t3")
	body := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >> \"" + f.calls + "\"\n" +
		"case \"$1 $2\" in\n" +
		"  \"environment unlink\") echo \"busy\" >&2; exit 1 ;;\n" +
		"  \"environment list\") printf '%s\\n' '[{\"environmentId\":\"env-old\",\"label\":\"dev-box\",\"urls\":[\"https://old.example\"]}]'; exit 0 ;;\n" +
		"esac\nexit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	_, errb, code := f.run(t, "dev-box")
	if code != 7 {
		t.Fatalf("link.sh exited %d, want 7: %s", code, errb)
	}
	if !strings.Contains(errb, "could not drop the stale link") {
		t.Fatalf("the failure does not name the stale link: %s", errb)
	}
	// The token must not be spent on a link that cannot happen.
	for _, c := range f.cliCalls(t) {
		if strings.HasPrefix(c, "environment link") {
			t.Fatalf("the link was attempted after the stale link failed to drop: %v", f.cliCalls(t))
		}
	}
}

// TestLinkClearsTheRecordWhenTheRelinkFails: the stale link was
// dropped, so the record that described it is wrong now. If it stayed,
// the kit would see a record whose hash still matches the config and
// skip the next apply, reporting a link that does not exist.
func TestLinkClearsTheRecordWhenTheRelinkFails(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-old","label":"dev-box","urls":["https://old.example"]}]`)
	f.record(t, "dev-box", "env-old", "https://old.example")
	recordPath := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	hashPath := filepath.Join(f.state, "client-links", "t3", "dev-box.hash")
	if err := os.WriteFile(hashPath, []byte("hashvalue\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// The unlink half of the fake CLI works; the link half fails.
	shim := filepath.Join(f.bin, "t3")
	body := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >> \"" + f.calls + "\"\n" +
		"case \"$1 $2\" in\n" +
		"  \"environment unlink\") echo \"unlinked\"; exit 0 ;;\n" +
		"  \"environment link\") echo \"pairing rejected\" >&2; exit 1 ;;\n" +
		"esac\nexit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	_, errb, code := f.run(t, "dev-box")
	if code != 7 {
		t.Fatalf("link.sh exited %d, want 7: %s", code, errb)
	}
	if _, err := os.Stat(recordPath); !os.IsNotExist(err) {
		t.Fatalf("the stale record survived a dropped link: %v", err)
	}
	if _, err := os.Stat(hashPath); !os.IsNotExist(err) {
		t.Fatalf("the hash sidecar survived a dropped link: %v", err)
	}
}

// TestLinkDropsAnExpiredLinkAtTheSameAddress: T3 links expire after 30
// days of inactivity, and the CLI leaves a link that is already at the
// address alone ("already linked ... left as it is"). An expired link at
// the same address therefore cannot be re-minted without dropping it
// first, so a fleet left idle past the window would stay dead forever.
func TestLinkDropsAnExpiredLinkAtTheSameAddress(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-old","label":"dev-box","urls":["https://pair.example"],"expiresAt":"2020-01-01T00:00:00Z"}]`)
	// The record carries the expiry the previous link recorded.
	body := `{"environment_id":"env-old","url":"https://pair.example","label":"dev-box","expires_at":"2020-01-01T00:00:00Z"}`
	if err := os.WriteFile(filepath.Join(f.state, "client-links", "t3", "dev-box.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	calls := f.cliCalls(t)
	unlinkAt, linkAt := -1, -1
	for i, c := range calls {
		if strings.HasPrefix(c, "environment unlink env-old") && unlinkAt < 0 {
			unlinkAt = i
		}
		if strings.HasPrefix(c, "environment link https://pair.example") && linkAt < 0 {
			linkAt = i
		}
	}
	if unlinkAt < 0 {
		t.Fatalf("the expired link was not dropped: %v", calls)
	}
	if linkAt < 0 {
		t.Fatalf("the link was not re-made: %v", calls)
	}
	if unlinkAt > linkAt {
		t.Fatalf("the expired link was dropped after the new link was made: %v", calls)
	}
}

// TestLinkKeepsALinkTheCLIStillConsidersLive: the record's expires_at is
// a snapshot from link time, and use slides the real expiry forward. A
// snapshot in the past must not end the sessions of a link the CLI still
// considers live, so the live list decides.
func TestLinkKeepsALinkTheCLIStillConsidersLive(t *testing.T) {
	future := time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339)
	f := newStaleLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"],"expiresAt":"`+future+`"}]`)
	path := filepath.Join(f.state, "client-links", "t3", "dev-box.json")
	body := `{"environment_id":"env-9","url":"https://pair.example","label":"dev-box","expires_at":"2020-01-01T00:00:00Z"}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	for _, c := range f.cliCalls(t) {
		if strings.HasPrefix(c, "environment unlink") {
			t.Fatalf("a link the CLI still considers live was dropped: %v", f.cliCalls(t))
		}
	}
}

// TestLinkRecordsTheExpiry: the expiry the CLI reports is stored in the
// record, so apply can tell a lapsed link from a live one without asking
// the CLI on every run.
func TestLinkRecordsTheExpiry(t *testing.T) {
	f := newStaleLinkFixture(t, `[{"environmentId":"env-9","label":"dev-box","urls":["https://pair.example"],"expiresAt":"2027-01-07T21:32:46.823Z"}]`)

	out, _, code := f.run(t, "dev-box")
	if code != 0 {
		t.Fatalf("link.sh exited %d: %s", code, out)
	}
	data, err := os.ReadFile(filepath.Join(f.state, "client-links", "t3", "dev-box.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"expires_at": "2027-01-07T21:32:46.823Z"`) {
		t.Fatalf("the expiry was not recorded: %s", data)
	}
}
