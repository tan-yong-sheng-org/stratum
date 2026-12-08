package status

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
runtime = "podman"
components = ["pi", "magpie", "routing"]
clients = ["t3"]

[machines.box.secret_env]
GH_TOKEN = "github-token"

[secrets.github-token]
source = "auth.json://secrets.github-token"
`)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
cli = "pi"
config_dir = "~/.pi/agent"
capabilities = ["route", "packages", "mcp"]
package = "pi install {source}"
route = "pi route {group}"
dotfiles_dir = "~/.pi/agent"
`)
	write(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
after = ["tailscale"]
install_version = "latest"
install = "install.sh"

[secret_bindings.gateway-key]
env = "MAGPIE_GATEWAY_KEY"
file = "magpie/gateway_key"
`)
	write(t, filepath.Join(dir, "components", "routing", "component.toml"), `
name = "routing"
version = "1.0.0"
min_kit_version = 1
kind = "configure"
program = "magpie"
after = ["magpie"]
after_optional = ["pi"]
install = "install.sh"
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link"]
`)
	return dir
}

func load(t *testing.T, dir string) *config.Doc {
	t.Helper()
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestGraphOrdersComponentsAndShowsEdges(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Graph(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Graph) != 1 {
		t.Fatalf("graph rows = %d, want 1", len(r.Graph))
	}
	steps := r.Graph[0].Steps
	byName := map[string]GraphStep{}
	for _, s := range steps {
		byName[s.Name] = s
	}
	// The graph is the ordered apply sequence: components in topological
	// order (magpie, pi, routing here), then the machine's clients appended.
	// Assert the sequence itself, not just the edges, so a reorder or a
	// duplicated/misplaced client fails.
	wantNames := []string{"magpie", "pi", "routing", "t3"}
	if len(steps) != len(wantNames) {
		t.Fatalf("graph steps = %d, want %d: %v", len(steps), len(wantNames), steps)
	}
	for i, want := range wantNames {
		if steps[i].Name != want || steps[i].Index != i+1 {
			t.Errorf("step %d = {Name: %q, Index: %d}, want {Name: %q, Index: %d}",
				i, steps[i].Name, steps[i].Index, want, i+1)
		}
	}
	if got := byName["magpie"].Edges; len(got) != 1 || got[0] != "after=tailscale" {
		t.Errorf("magpie edges = %v, want after=tailscale", got)
	}
	if got := byName["routing"].Edges; len(got) != 2 || got[0] != "after=magpie" || got[1] != "after_optional=pi" {
		t.Errorf("routing edges = %v, want after=magpie, after_optional=pi", got)
	}
	if got := byName["t3"].Detail; got != "client" {
		t.Errorf("client detail = %q, want client", got)
	}
}

func TestStatusReportsSecretsWithoutValues(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Machines) != 1 {
		t.Fatalf("machines = %d, want 1", len(r.Machines))
	}
	m := r.Machines[0]
	if m.Runtime != "podman" {
		t.Errorf("runtime = %q, want podman", m.Runtime)
	}
	if m.Components != 3 {
		t.Errorf("components = %d, want 3", m.Components)
	}
	if len(m.SecretEnv) != 1 || m.SecretEnv[0] != "GH_TOKEN->github-token" {
		t.Errorf("secret_env = %v, want GH_TOKEN->github-token", m.SecretEnv)
	}
	want := []string{"gateway-key", "github-token"}
	if strings.Join(m.Missing, ",") != strings.Join(want, ",") {
		t.Errorf("missing secrets = %v, want %v", m.Missing, want)
	}
	if m.State != StateBlocked {
		t.Errorf("state = %q, want blocked", m.State)
	}
}

// TestStatusShowsAgentCapabilities covers the ADR-009 surface: status
// reports which capabilities the machine's agents declare and which agent
// provides each.
func TestStatusShowsAgentCapabilities(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	m := r.Machines[0]
	joined := strings.Join(m.Capabilities, " ")
	if !strings.Contains(joined, "mcp:pi") || !strings.Contains(joined, "route:pi") {
		t.Errorf("capabilities = %v, want mcp:pi and route:pi", m.Capabilities)
	}
}

// TestStatusOmitsCapabilitiesWithoutAgents covers the negative: a machine
// whose components include no agent gets no capabilities line.
func TestStatusOmitsCapabilitiesWithoutAgents(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1
default_runtime = "bare"

[machines.plain]
origin = "local"
components = ["magpie"]
`)
	write(t, filepath.Join(dir, "origins", "local", "origin.toml"), `
name = "local"
version = "1.0.0"
min_kit_version = 1
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install_version = "latest"
install = "install.sh"
`)
	d := load(t, dir)
	r, err := Status(d, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].Capabilities; len(got) != 0 {
		t.Errorf("a machine with no agents must not report capabilities: %v", got)
	}
}

func TestDoctorRejectsMissingConfig(t *testing.T) {
	r, err := Doctor(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Failed() {
		t.Fatal("expected validation problems for an empty config dir")
	}
	if len(r.Checks) == 0 || r.Checks[0].State != StateFailed {
		t.Fatalf("checks = %+v, want a failed config check", r.Checks)
	}
}

func writeT3List(t *testing.T, output string) {
	t.Helper()
	binDir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' '" + output + "'\n"
	path := filepath.Join(binDir, "t3")
	write(t, path, script)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// writeT3FailingList puts a t3 on PATH that fails, the way a missing,
// slow or broken client behaves: the recorded link cannot be checked.
func writeT3FailingList(t *testing.T) {
	t.Helper()
	binDir := t.TempDir()
	path := filepath.Join(binDir, "t3")
	write(t, path, "#!/bin/sh\necho 'list failed' >&2\nexit 1\n")
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func writeT3LinkRecord(t *testing.T, dir, environmentID string) {
	t.Helper()
	write(t, filepath.Join(dir, "client-links", "t3", "box.json"), `{"environment_id":"`+environmentID+`"}`)
}

func firstClientLink(t *testing.T, r *Report) ClientLinkHealth {
	t.Helper()
	if len(r.Machines) != 1 || len(r.Machines[0].ClientLinks) != 1 {
		t.Fatalf("client link rows = %+v", r.Machines)
	}
	return r.Machines[0].ClientLinks[0]
}

func TestStatusReportsT3MachineThatIsNotLinked(t *testing.T) {
	d := load(t, fixture(t))
	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkNotLinked || link.Client != "t3" {
		t.Fatalf("link = %+v, want t3 not_linked", link)
	}
	if r.Failed() {
		t.Fatalf("an unlinked client should be reported without failing status: %+v", r.Problems)
	}
}

func TestStatusReportsRecordedT3EnvironmentPresence(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"reachable","lastError":null}]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkPresent || link.EnvironmentID != "env-123" {
		t.Fatalf("link = %+v, want env-123 present", link)
	}
	if link.EnvironmentStatus != "" || link.LastError != "" {
		t.Fatalf("plain status exposed live fields: %+v", link)
	}
}

// TestStatusKeepsAnUnreadableLinkRecordAsADetail pins the rule that an
// unverifiable link is not a wrong link: a record file that cannot be
// read stays a detail, so status does not exit nonzero over it.
func TestStatusKeepsAnUnreadableLinkRecordAsADetail(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	// A directory where the record file should be: unreadable as a file.
	record := filepath.Join(dir, "client-links", "t3", "box.json")
	if err := os.MkdirAll(record, 0o755); err != nil {
		t.Fatal(err)
	}

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkUnknown {
		t.Fatalf("link = %+v, want unknown", link)
	}
	if r.Failed() {
		t.Fatalf("an unreadable link record must not fail status: %+v", r.Problems)
	}
}

// TestStatusKeepsAMissingLinkAsDrift pins that a missing environment
// stays drift through every settle pass: the row must not settle back to
// ok just because the lockfile had nothing to compare. The fixture has no
// missing secrets, so nothing else claims the row.
func TestStatusKeepsAMissingLinkAsDrift(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Machines[0].State; got != StateDrift {
		t.Fatalf("row state = %q, want %q", got, StateDrift)
	}
}

// TestSettleKeepsLinkDrift pins the mechanism directly: a row that knows
// a client link is missing settles to drift, not ok, whatever the
// lockfile had to say.
func TestSettleKeepsLinkDrift(t *testing.T) {
	row := MachineRow{Name: "box", linkDrift: true}
	row.settle()
	if row.State != StateDrift {
		t.Fatalf("row state = %q, want %q", row.State, StateDrift)
	}
	// A live failure still stands over the drift.
	row = MachineRow{Name: "box", linkDrift: true, State: StateFailed}
	row.settle()
	if row.State != StateFailed {
		t.Fatalf("row state = %q, want %q", row.State, StateFailed)
	}
}

// TestRedactT3ErrorHidesAPairingCodeInAPath pins that a pairing code
// travelling in a URL path is redacted: the documented "credential-shaped
// text redacted" guarantee has to hold for the shape pairing links use.
func TestRedactT3ErrorHidesAPairingCodeInAPath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"visit https://host/pair/ABCD1234 to link", "visit https://host/pair/[redacted] to link"},
		{"https://host/pairing/xYzQ9876543210AbCd", "https://host/pairing/[redacted]"},
		{"https://host/code/1234", "https://host/code/[redacted]"},
	}
	for _, c := range cases {
		if got := redactT3Error(c.in); got != c.want {
			t.Errorf("redactT3Error(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestRedactT3ErrorKeepsOrdinaryURLParts pins the other half: a path that
// holds ids and names is not redacted, or the operator loses the context.
func TestRedactT3ErrorKeepsOrdinaryURLParts(t *testing.T) {
	in := "https://host/api/v1/env/abc123"
	if got := redactT3Error(in); got != in {
		t.Errorf("redactT3Error(%q) = %q, want it unchanged", in, got)
	}
}

func TestStatusReportsT3EnvironmentMissingFromList(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkMissing || !r.Failed() {
		t.Fatalf("link=%+v problems=%v; want a missing link reported as a problem", link, r.Problems)
	}
}

func TestLiveReportsT3StatusAndRedactsCredentialLikeErrors(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	machine := d.Config.Machines["box"]
	machine.Origin = nil
	d.Config.Machines["box"] = machine
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[{"environmentId":"env-123","status":"unreachable","lastError":"Authorization: Bearer bearer-secret https://example.test/?token=pair-secret"}]`)

	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.EnvironmentStatus != "unreachable" || link.LastError == "" || !r.Failed() {
		t.Fatalf("link=%+v problems=%v; want live failure details", link, r.Problems)
	}
	for _, secret := range []string{"bearer-secret", "pair-secret"} {
		if strings.Contains(link.LastError, secret) {
			t.Fatalf("lastError leaked %q: %q", secret, link.LastError)
		}
	}
}

// TestStatusKeepsUnverifiableClientLinkAsDetail: a client that cannot be
// asked (CLI missing, slow or broken) leaves the link unverified, not
// missing. status reports it but does not fail, because nothing is known
// to be wrong.
func TestStatusKeepsUnverifiableClientLinkAsDetail(t *testing.T) {
	dir := fixture(t)
	d := load(t, dir)
	writeT3LinkRecord(t, dir, "env-123")
	writeT3FailingList(t)

	r, err := Status(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	link := firstClientLink(t, r)
	if link.State != ClientLinkUnknown {
		t.Fatalf("link = %+v, want unknown", link)
	}
	if link.Detail == "" {
		t.Error("unknown link has no detail explaining why")
	}
	if r.Failed() {
		t.Fatalf("an unverifiable link should not fail status: %+v", r.Problems)
	}
}

func TestDoctorWarnsWhenRecordedT3EnvironmentIsMissing(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", filepath.Join(kitDir, "config"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	writeT3LinkRecord(t, dir, "env-123")
	writeT3List(t, `[]`)

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, check := range r.Checks {
		if check.Subject == "client links" {
			found = true
			if check.State != StateFailed {
				t.Fatalf("client links check = %+v, want failed", check)
			}
		}
	}
	if !found || !r.Failed() {
		t.Fatalf("doctor checks = %v, problems = %v; want failed client links check", r.Checks, r.Problems)
	}
}

// TestDoctorKeepsUnverifiableClientLinkAsDetail: doctor fails only on a link
// that is known to be gone. A transient CLI failure is a detail, so a healthy
// fleet does not exit nonzero because the client could not be asked.
func TestDoctorKeepsUnverifiableClientLinkAsDetail(t *testing.T) {
	kitDir, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("STRATUM_KIT_DIR", filepath.Join(kitDir, "config"))
	dir := t.TempDir()
	write(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins]

[secrets.gateway-key]
source = "auth.json://secrets/gateway-key"

[secrets.hub-key]
source = "auth.json://secrets/hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets/tailscale-auth-key"

[machines.box]
address = "operator@example"
clients = ["t3"]
`)
	write(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink", "status"]
`)
	if err := os.Symlink(filepath.Join(kitDir, "config", "schema"), filepath.Join(dir, "schema")); err != nil {
		t.Fatal(err)
	}
	writeT3LinkRecord(t, dir, "env-123")
	writeT3FailingList(t)

	r, err := Doctor(dir, "box")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, check := range r.Checks {
		if check.Subject != "client links" {
			continue
		}
		found = true
		if check.State == StateFailed {
			t.Fatalf("client links check = %+v, want a detail rather than a failure", check)
		}
		if len(check.Details) == 0 {
			t.Error("client links check lost the reason the link is unverified")
		}
	}
	if !found {
		t.Fatalf("doctor checks = %v, want a client links check", r.Checks)
	}
	if r.Failed() {
		t.Fatalf("an unverifiable client link must not fail doctor: %+v", r.Problems)
	}
}
