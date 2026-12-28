package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// Tests for what the link hash is made of: the public URL the origin
// hands out, the SSH config it filters, and the client's own scripts.

func TestClientPortURL(t *testing.T) {
	mc := func(script string) *ctx { return &ctx{script: script, env: map[string]string{}} }

	// No port configured: never calls the origin.
	if got := clientPortURL(mc(fakeOrigin(t, "https://x", 0)), ""); got != "" {
		t.Fatalf("empty port: got %q", got)
	}

	// Origin answers: first line of stdout wins, whitespace trimmed.
	script := fakeOrigin(t, "https://3774-abc.instabox.tech", 0)
	if got := clientPortURL(mc(script), "3774"); got != "https://3774-abc.instabox.tech" {
		t.Fatalf("url verb: got %q", got)
	}

	// Origin without the verb (exit 2): no URL, tailscale fallback stays.
	script = fakeOrigin(t, "", 2)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("unsupported verb: got %q", got)
	}

	// Origin errors: no URL.
	script = fakeOrigin(t, "", 1)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("failing verb: got %q", got)
	}
}

func TestSSHConfigBlockDropsCLINoise(t *testing.T) {
	// An origin wraps a vendor CLI, and that CLI prints its own notices
	// on stdout. ssh refuses a config file containing them, so they must
	// not reach the file.
	out := `# instabox sandbox build-runner
# Certificate expires 2026-12-05T21:16:47+08:00.
Host instabox-build-runner
  HostName ssh.instabox.sh
  Port 2222
  User m_example
  IdentityFile /home/u/.config/instabox/ssh/id_ed25519
  CertificateFile /home/u/.config/instabox/ssh/m_example-cert.pub
  IdentitiesOnly yes
  UserKnownHostsFile /home/u/.config/instabox/ssh/known_hosts
  StrictHostKeyChecking yes
  UpdateHostKeys no
instabox 0.8.474+a532e673d is outdated (latest 0.8.532): run instabox update
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "is outdated") {
		t.Fatalf("the CLI notice survived:\n%s", got)
	}
	for _, want := range []string{
		"Host instabox-build-runner",
		"HostName ssh.instabox.sh",
		"Port 2222",
		"User m_example",
		"IdentityFile /home/u/.config/instabox/ssh/id_ed25519",
		"StrictHostKeyChecking yes",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("block missing %q:\n%s", want, got)
		}
	}
}

// TestSSHConfigBlockKeepsTabSeparatedDirectives: ssh_config allows a tab
// between a keyword and its value. Cutting the key on a single space
// dropped those lines, so the link lost its connection settings. The
// fixture uses a tab as the separator, not as indentation, so the test
// fails against the old cut-on-space code.
func TestSSHConfigBlockKeepsTabSeparatedDirectives(t *testing.T) {
	out := "Host\tone\nHostName\tone.example\nPort\t2222\nUser\tm_example\n"
	got := sshConfigBlock(out)
	for _, want := range []string{"Host one", "HostName one.example", "Port 2222", "User m_example"} {
		if !strings.Contains(strings.Join(strings.Fields(got), " "), want) {
			t.Errorf("block missing %q:\n%s", want, got)
		}
	}
}

func TestSSHConfigBlockKeepsOnlyTheFirstHost(t *testing.T) {
	out := `Host one
  HostName one.example
Host two
  HostName two.example
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "two.example") {
		t.Fatalf("a second Host block leaked in:\n%s", got)
	}
	if !strings.Contains(got, "one.example") {
		t.Fatalf("the first Host block was dropped:\n%s", got)
	}
}

func TestSSHConfigBlockDropsTextBeforeTheHost(t *testing.T) {
	// A banner printed before the block is not part of the config.
	out := `some CLI banner
Host one
  HostName one.example
`
	got := sshConfigBlock(out)
	if strings.Contains(got, "banner") {
		t.Fatalf("the banner survived:\n%s", got)
	}
}

// TestClientScriptHashUsesDefaultScriptNames: applyClient runs link.sh
// and remote-link.sh when [scripts] is unset, so an edit to either must
// change the hash. Hashing only declared names made the edit invisible
// and apply skipped the re-link.
func TestClientScriptHashUsesDefaultScriptNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"link.sh", "remote-link.sh"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("echo original\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c := &config.ClientPlugin{Name: "default-scripts"}
	prev := clientScriptHash(dir, c)
	if prev == "none" {
		t.Fatal("the hash is 'none' although applyClient runs the default scripts")
	}
	for _, name := range []string{"link.sh", "remote-link.sh"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("echo edited\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		got := clientScriptHash(dir, c)
		if got == prev {
			t.Fatalf("editing the default %s did not change the hash", name)
		}
		prev = got
	}
}

// TestClientScriptHashCoversAuxHelpers: a client script may source a
// helper (a lock library, a JSON parser). The link behaviour is then in
// the helper, so an edit to it must change the hash - otherwise the
// changed helper reaches the host only on --force.
func TestClientScriptHashCoversAuxHelpers(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"link.sh", "remote-link.sh", "helper.sh"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("echo original\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c := &config.ClientPlugin{Name: "with-helper",
		Scripts: config.ClientScripts{Aux: []string{"helper.sh"}}}
	prev := clientScriptHash(dir, c)
	if err := os.WriteFile(filepath.Join(dir, "helper.sh"), []byte("echo edited\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := clientScriptHash(dir, c); got == prev {
		t.Fatal("editing the helper did not change the hash")
	}
}

// TestClientSSHConfigHonoursTheDeclaredVerbs: the kit refuses a verb an
// origin does not declare rather than calling a script that fails, and
// an origin without ssh-config links without a block. A declared verb
// that fails is unknown state, so it still errors.
func TestClientSSHConfigHonoursTheDeclaredVerbs(t *testing.T) {
	dir := t.TempDir()
	called := filepath.Join(dir, "called")
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\ntouch '" + called + "'\nexit 2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDoc(t)
	mc := &ctx{
		d: d, name: "build-runner", m: d.Config.Machines["build-runner"],
		script: script, env: map[string]string{},
	}

	// The origin plugin in the fixture declares no verbs.
	if got, err := clientSSHConfig(mc); err != nil || got != "" {
		t.Fatalf("origin without ssh-config: got %q, err %v", got, err)
	}
	if _, err := os.Stat(called); err == nil {
		t.Fatal("the ssh-config verb was called although the origin does not declare it")
	}

	// Declared: the verb runs, and its failure is not swallowed.
	d.Origins["instabox"].Verbs = []string{"ssh-config"}
	if _, err := clientSSHConfig(mc); err == nil {
		t.Fatal("a declared ssh-config verb that fails must error")
	}
	if _, err := os.Stat(called); err != nil {
		t.Fatal("the ssh-config verb was not called although the origin declares it")
	}
}

// TestClientSSHConfigRefusesABlockThatLeavesTheHostKeyUnverified: the
// client writes the block into a file it hands to ssh, so the same rule
// as the ssh path applies here - a block that turns the host key check
// off is refused by name.
func TestClientSSHConfigRefusesABlockThatLeavesTheHostKeyUnverified(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\n" +
		"printf 'Host fake-box\\n'\n" +
		"printf '  HostName 10.0.0.1\\n'\n" +
		"printf '  StrictHostKeyChecking %s\\n' "
	if err := os.WriteFile(script, []byte(body+"no\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDoc(t)
	d.Origins["instabox"].Verbs = []string{"ssh-config"}
	mc := &ctx{
		d: d, name: "build-runner", m: d.Config.Machines["build-runner"],
		script: script, env: map[string]string{}, originType: "instabox",
	}

	_, err := clientSSHConfig(mc)
	if err == nil {
		t.Fatal("a block that leaves the host key unverified must be refused")
	}
	if !strings.Contains(err.Error(), "stricthostkeychecking") {
		t.Errorf("clientSSHConfig error = %q, want it to name the directive", err.Error())
	}
	if !strings.Contains(err.Error(), "instabox") {
		t.Errorf("clientSSHConfig error = %q, want it to name the origin", err.Error())
	}
	if !strings.Contains(err.Error(), "build-runner") {
		t.Errorf("clientSSHConfig error = %q, want it to name the machine", err.Error())
	}

	// The same block with the value a shipped origin sends is kept.
	if err := os.WriteFile(script, []byte(body+"yes\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := clientSSHConfig(mc)
	if err != nil {
		t.Fatalf("clientSSHConfig failed: %v", err)
	}
	if !strings.Contains(got, "StrictHostKeyChecking yes") {
		t.Errorf("clientSSHConfig = %q, want it to hold the block", got)
	}
}

// TestClientSSHConfigRefusesAQuotedNullKnownHostsFile: the client path
// reads the block the same way the ssh path does, so a known hosts file
// named in quotes is caught as well.
func TestClientSSHConfigRefusesAQuotedNullKnownHostsFile(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\n" +
		"printf 'Host fake-box\\n'\n" +
		"printf '  HostName 10.0.0.1\\n'\n" +
		"printf '  UserKnownHostsFile \"/dev/null\"\\n'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDoc(t)
	d.Origins["instabox"].Verbs = []string{"ssh-config"}
	mc := &ctx{
		d: d, name: "build-runner", m: d.Config.Machines["build-runner"],
		script: script, env: map[string]string{}, originType: "instabox",
	}

	_, err := clientSSHConfig(mc)
	if err == nil {
		t.Fatal("a block that turns a known hosts source off must be refused")
	}
	if !strings.Contains(err.Error(), "userknownhostsfile") {
		t.Errorf("clientSSHConfig error = %q, want it to name the directive", err.Error())
	}
}

// TestClientSSHConfigRefusesAHostAliasThatIsNotAPlainName: the client
// passes the Host alias on the ssh command line, where ssh reads an
// alias that starts with a dash as an option. The ssh path refuses such
// an alias; the link path refuses it the same way.
func TestClientSSHConfigRefusesAHostAliasThatIsNotAPlainName(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\n" +
		"printf 'Host -oStrictHostKeyChecking=no\\n'\n" +
		"printf '  HostName 10.0.0.1\\n'\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	d := testDoc(t)
	d.Origins["instabox"].Verbs = []string{"ssh-config"}
	mc := &ctx{
		d: d, name: "build-runner", m: d.Config.Machines["build-runner"],
		script: script, env: map[string]string{}, originType: "instabox",
	}

	_, err := clientSSHConfig(mc)
	if err == nil {
		t.Fatal("a Host alias that ssh would read as an option must be refused")
	}
	if !strings.Contains(err.Error(), "Host alias") {
		t.Errorf("clientSSHConfig error = %q, want it to mention the alias", err.Error())
	}
}

// The override table for a name that is both a component and a client
// feeds both sides, so the client has to ACCEPT the component's keys.
// But the client never reads them, so they must stay out of the merged
// config that the link hash is made of: otherwise a component-only
// change - a new project_path - forces the environment to pair again.
func TestClientConfigDropsTheIgnoredOverrides(t *testing.T) {
	dir := t.TempDir()
	d := &config.Doc{Dir: dir, Clients: map[string]*config.ClientPlugin{
		"t3": {
			Name: "t3",
			PerMachine: []string{
				"access", "ttl", "label", "port", "public_url",
				"project_path", "project_title", "project_tracks",
			},
			IgnoredOverrides: []string{"project_path", "project_title", "project_tracks"},
		},
	}}
	m := config.Machine{
		Overrides: map[string]map[string]any{
			"t3": {
				"port":          "3774",
				"project_path":  "/srv/app",
				"project_title": "app",
			},
		},
	}

	merged, err := clientConfig(d, m, d.Clients["t3"])
	if err != nil {
		t.Fatalf("clientConfig: %v", err)
	}
	if _, ok := merged["project_path"]; ok {
		t.Errorf("the ignored override project_path reached the merged config")
	}
	if _, ok := merged["project_title"]; ok {
		t.Errorf("the ignored override project_title reached the merged config")
	}
	// A key the client does use stays.
	if got := merged["port"]; got != "3774" {
		t.Errorf("merged[port] = %v, want 3774", got)
	}
}

// The hash is what decides whether the environment has to pair again,
// so a component-only change must not move it.
func TestClientLinkHashIgnoresTheComponentOnlyOverrides(t *testing.T) {
	d := &config.Doc{Dir: t.TempDir(), Clients: map[string]*config.ClientPlugin{
		"t3": {
			Name:             "t3",
			PerMachine:       []string{"project_path", "project_title"},
			IgnoredOverrides: []string{"project_path", "project_title"},
		},
	}}
	m := config.Machine{
		Overrides: map[string]map[string]any{
			"t3": {"project_path": "/srv/app", "project_title": "app"},
		},
	}
	merged, err := clientConfig(d, m, d.Clients["t3"])
	if err != nil {
		t.Fatalf("clientConfig: %v", err)
	}
	hash := lockfile.ConfigHash(merged)
	if hash != lockfile.ConfigHash(map[string]any{}) {
		t.Errorf("the component-only overrides moved the config hash: %s", hash)
	}
}
