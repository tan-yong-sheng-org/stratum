package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile creates a file and its parent directories.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fixture writes a minimal but valid config directory and returns its path.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	writeFile(t, filepath.Join(dir, "config.toml"), `
[kit]
version = 1

[origins.work]
type = "instabox"

[machines.box]
origin = "work"
components = ["pi"]
clients = ["t3"]

[secrets]
`)
	writeFile(t, filepath.Join(dir, "origins", "instabox", "origin.toml"), `
name = "instabox"
version = "1.0.0"
min_kit_version = 1
cli = "instabox"
verbs = ["exists", "create"]
`)
	writeFile(t, filepath.Join(dir, "components", "pi", "component.toml"), `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
per_machine = []
install_version = "latest"
install = "install.sh"

[agent]
config_dir = "~/.pi/agent"
route = "magpie pi {group}"
`)
	writeFile(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink"]

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)
	writeFile(t, filepath.Join(dir, "clients", "t3", "link.sh"), "#!/bin/sh\n")
	writeFile(t, filepath.Join(dir, "clients", "t3", "unlink.sh"), "#!/bin/sh\n")

	copySchemas(t, dir)
	return dir
}

// copySchemas copies schema/*.json from the repo into the fixture, so the
// test exercises the real contract instead of a paraphrase of it.
func copySchemas(t *testing.T, dir string) {
	t.Helper()
	src := repoSchemaDir(t)
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("read schema dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "schema", e.Name()), string(data))
	}
}

// repoSchemaDir walks up from the test's directory to the repo root.
func repoSchemaDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for range 6 {
		candidate := filepath.Join(dir, "config", "schema")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("cannot find config/schema")
	return ""
}

// appendTOML adds text to a fixture file.
func appendTOML(t *testing.T, path, block string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(data)+block)
}

func TestValidateCleanFixture(t *testing.T) {
	dir := fixture(t)
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %d: %v", len(problems), problems)
	}
}

func TestValidateCatches(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(t *testing.T, dir string)
		wantSub string
	}{
		{
			name: "origin type with no plugin",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `type = "instabox"`, `type = "digitalocean"`, 1))
			},
			wantSub: "has no origins/digitalocean/origin.toml",
		},
		{
			name: "component that does not exist",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `components = ["pi"]`, `components = ["pi", "ghost"]`, 1))
			},
			wantSub: "components/ghost/component.toml does not exist",
		},
		{
			name: "machine with neither origin nor address",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `origin = "work"`, "", 1))
			},
			wantSub: "has neither origin nor address",
		},
		{
			name: "machine with both origin and address",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `origin = "work"`, "origin = \"work\"\naddress = \"me@host\"", 1))
			},
			wantSub: "sets both origin and address",
		},
		{
			name: "unknown origin instance",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `origin = "work"`, `origin = "other"`, 1))
			},
			wantSub: "is not an origin instance",
		},
		{
			name: "secret not in the registry",
			mutate: func(t *testing.T, dir string) {
				appendTOML(t, filepath.Join(dir, "config.toml"), "\n")
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `components = ["pi"]`, "components = [\"pi\"]\nsecrets = [\"ghost\"]", 1))
			},
			wantSub: `lists "ghost" which is not in [secrets]`,
		},
		{
			name: "kit version from the future",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), "version = 1", "version = 99", 1))
			},
			wantSub: "newer than this kit understands",
		},
		{
			name: "manifest name does not match its directory",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "components", "pi", "component.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), `name = "pi"`, `name = "other"`, 1))
			},
			wantSub: "does not match its directory",
		},
		{
			name: "bad enum value",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), "version = 1", "version = 1\ndefault_runtime = \"chroot\"", 1))
			},
			wantSub: "value must be one of",
		},
		{
			name: "origin lifecycle is not owned or adopted",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					"[origins.work]\ntype = \"instabox\"",
					"[origins.work]\ntype = \"instabox\"\nlifecycle = \"borrowed\"", 1))
			},
			wantSub: `lifecycle = "borrowed" must be "owned" or "adopted"`,
		},
		{
			name: "default_agent names a non-agent component",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
per_machine = []
install_version = "latest"
install = "install.sh"
`)
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`components = ["pi"]`, `components = ["pi", "magpie"]
default_agent = "magpie"`, 1))
			},
			wantSub: `is a "install" component, not an agent`,
		},
		{
			name: "default_agent names nothing at all",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`components = ["pi"]`, `components = ["pi"]
default_agent = "ghost"`, 1))
			},
			wantSub: `does not name an agent on this machine`,
		},
		{
			name: "default_agent names a component the machine does not install",
			mutate: func(t *testing.T, dir string) {
				// magpie exists but is not on this machine's list.
				writeFile(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
per_machine = []
install_version = "latest"
install = "install.sh"
`)
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`components = ["pi"]`, `components = ["pi"]
default_agent = "magpie"`, 1))
			},
			wantSub: `but that agent is not in machines.box.components`,
		},
		{
			name: "after names an unknown component",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "components", "pi", "component.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`install_version = "latest"`,
					"install_version = \"latest\"\nafter = [\"ghost\"]", 1))
			},
			wantSub: `after names "ghost", which is not a component`,
		},
		{
			name: "sync targets a non-agent",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
per_machine = []
install_version = "latest"
install = "install.sh"
`)
				writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "magpie"
destination = "{target.extensions_dir}"
mode = "mirror"
`)
			},
			wantSub: `is a "install" component, not an agent`,
		},
		{
			name: "configure lists an unknown agent",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "routing", "component.toml"), `
name = "routing"
version = "1.0.0"
min_kit_version = 1
kind = "configure"
program = "magpie"

[config]
agents = ["ghost"]
`)
			},
			wantSub: `config.agents names "ghost", which is not a component`,
		},
		{
			name: "configure may not carry an install version",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "routing", "component.toml"), `
name = "routing"
version = "1.0.0"
min_kit_version = 1
kind = "configure"
program = "magpie"
install_version = "latest"
`)
			},
			wantSub: "install_version",
		},
		{
			name: "configure may not declare update",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "routing", "component.toml"), `
name = "routing"
version = "1.0.0"
min_kit_version = 1
kind = "configure"
program = "magpie"
update = "update.sh"
`)
			},
			wantSub: `kind = "configure" cannot declare update`,
		},
		{
			name: "sync may not declare update",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "dotfiles", "component.toml"), `
name = "dotfiles"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:dotfiles"
targets = "pi"
destination = "{target.dotfiles_dir}"
mode = "mirror"
update = "update.sh"
`)
			},
			wantSub: `kind = "sync" cannot declare update`,
		},
		{
			name: "sync copy needs a receipt",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "dotfiles", "component.toml"), `
name = "dotfiles"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:dotfiles"
targets = "pi"
destination = "{target.dotfiles_dir}"
mode = "copy"
`)
			},
			wantSub: "receipt",
		},
		{
			name: "package needs a source",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "pkg", "component.toml"), `
name = "pkg"
version = "1.0.0"
min_kit_version = 1
kind = "package"
runtime = "bare"
targets = "pi"
install = "install.sh"
`)
			},
			wantSub: `needs a source`,
		},
		{
			name: "package needs an agent target",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "magpie", "component.toml"), `
name = "magpie"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
per_machine = []
install_version = "latest"
install = "install.sh"
`)
				writeFile(t, filepath.Join(dir, "components", "pkg", "component.toml"), `
name = "pkg"
version = "1.0.0"
min_kit_version = 1
kind = "package"
runtime = "bare"
targets = "magpie"
source = "git:https://example.com/repo"
install = "install.sh"
`)
			},
			wantSub: `is a "install" component, not an agent`,
		},
		{
			name: "package may not carry an install version",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "pkg", "component.toml"), `
name = "pkg"
version = "1.0.0"
min_kit_version = 1
kind = "package"
runtime = "bare"
targets = "pi"
source = "git:https://example.com/repo"
install_version = "1.0.0"
install = "install.sh"
`)
			},
			wantSub: "install_version",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := fixture(t)
			tc.mutate(t, dir)
			problems := Validate(dir)
			if len(problems) == 0 {
				t.Fatalf("expected a problem containing %q, got none", tc.wantSub)
			}
			found := false
			for _, p := range problems {
				if strings.Contains(p.Msg, tc.wantSub) {
					found = true
				}
			}
			if !found {
				t.Fatalf("expected a problem containing %q, got: %v", tc.wantSub, problems)
			}
		})
	}
}

func TestValidateCatchesUnknownKey(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "config.toml")
	data, _ := os.ReadFile(path)
	writeFile(t, path, strings.Replace(string(data), "[kit]", "[kit]\nnot_a_real_key = true", 1))

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "not_a_real_key") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the unknown key to be reported, got: %v", problems)
	}
}

func TestLoadReadsAxes(t *testing.T) {
	dir := fixture(t)
	doc, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Components["pi"].Kind != KindAgent {
		t.Errorf("pi kind = %q, want %q", doc.Components["pi"].Kind, KindAgent)
	}
	if doc.Components["pi"].Agent == nil || doc.Components["pi"].Agent.ConfigDir != "~/.pi/agent" {
		t.Errorf("pi agent contract not loaded: %+v", doc.Components["pi"].Agent)
	}
	if doc.Clients["t3"].LocalBin != "t3" {
		t.Errorf("client local_bin = %q, want t3", doc.Clients["t3"].LocalBin)
	}
	if doc.Origins["instabox"].CLI != "instabox" {
		t.Errorf("origin cli = %q, want instabox", doc.Origins["instabox"].CLI)
	}
}

func TestMergeOriginSettingsMachineWins(t *testing.T) {
	inst := Origin{
		Type:     "instabox",
		Region:   "auto",
		Template: "agent-browser",
		Team:     "personal",
		Settings: map[string]any{"org": "acme", "region": "eu"},
	}
	got := MergeOriginSettings(inst, map[string]any{"template": "minimal", "size": 4})

	if got["template"] != "minimal" {
		t.Errorf("machine origin_settings must win over the instance: got %q", got["template"])
	}
	if got["region"] != "auto" {
		t.Errorf("named instance field must win over [settings]: got %q", got["region"])
	}
	if got["org"] != "acme" {
		t.Errorf("instance [settings] must survive: got %q", got["org"])
	}
	if got["team"] != "personal" {
		t.Errorf("instance team missing: got %q", got["team"])
	}
	if got["size"] != "4" {
		t.Errorf("machine-only key missing: got %q", got["size"])
	}
}

func TestValidateRejectsOriginSettingsWithoutOrigin(t *testing.T) {
	dir := fixture(t)
	cfgPath := filepath.Join(dir, "config.toml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data),
		`origin = "work"`,
		`address = "me@host"`, 1)
	if edited == string(data) {
		t.Fatalf("fixture does not contain origin = \"work\"")
	}
	edited += "\n[machines.dev-box.origin_settings]\ntemplate = \"minimal\"\n"
	if err := os.WriteFile(cfgPath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "origin_settings needs origin") {
			found = true
		}
	}
	if !found {
		t.Errorf("origin_settings on a machine without origin must be a config error, got %v", problems)
	}
}

func TestValidateRejectsSecretEnvUnknownSecret(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[machines.box.secret_env]\nGH_TOKEN = \"github-token\"\n")

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "secret_env.GH_TOKEN references") {
			found = true
		}
	}
	if !found {
		t.Errorf("secret_env referencing an unregistered secret must be a config error, got %v", problems)
	}
}

func TestValidateRejectsSecretEnvBadName(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[secrets.github-token]\n\n[machines.box.secret_env]\n\"1BAD\" = \"github-token\"\n")

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "secret_env key") {
			found = true
		}
	}
	if !found {
		t.Errorf("secret_env with an invalid env var name must be a config error, got %v", problems)
	}
}

func TestLoadReadsSecretEnv(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[secrets.github-token]\n\n[machines.box.secret_env]\nGH_TOKEN = \"github-token\"\n")

	doc, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Config.Machines["box"].SecretEnv["GH_TOKEN"]; got != "github-token" {
		t.Errorf("SecretEnv not loaded: got %q", got)
	}
}

// TestDefaultAgentAcceptsNamespacedPlugin covers the case where a machine
// installs an ejected user plugin: the agent is named by its component key
// ("user/pi") but default_agent names the agent by its CLI name ("pi"),
// because that is what the agent's identity is.
func TestDefaultAgentAcceptsNamespacedPlugin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("STRATUM_USER_HOME", home)

	// A user plugin that installs the same executable as the built-in.
	writeFile(t, filepath.Join(home, "components", "mypi", "component.toml"), `
name = "mypi"
version = "1.0.0"
min_kit_version = 1
kind = "agent"
runtime = "bare"
install_version = "latest"
install = "install.sh"

[agent]
cli = "pi"
`)

	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines.pi-box]
origin = "work"
components = ["user/mypi"]
default_agent = "pi"
`)

	problems := Validate(dir)
	for _, p := range problems {
		if strings.Contains(p.String(), "default_agent") {
			t.Errorf("default_agent must accept the agent's CLI name: %s", p)
		}
	}
}

// TestDefaultAgentRejectsUnknownName covers the negative: a name that is
// neither a component key nor an installed agent's CLI name is an error.
func TestDefaultAgentRejectsUnknownName(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines.pi-box]
origin = "work"
components = ["pi"]
default_agent = "notanagent"
`)

	problems := Validate(dir)
	var found bool
	for _, p := range problems {
		if strings.Contains(p.String(), "default_agent") {
			found = true
		}
	}
	if !found {
		t.Error("an unknown default_agent must be a config error")
	}
}

func TestValidateRejectsJSONShapedMachineNames(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[machines.\"[]\"]\norigin = \"box\"\n")

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "create guard's list parser") {
			found = true
		}
	}
	if !found {
		t.Errorf("a machine named [] must be a config error, got %v", problems)
	}
}

// The record files are named after the machine, and the filesystem is
// not case-sensitive on every platform (macOS APFS and HFS+ are by
// default). Two machine names that differ only in case would share one
// record file, so the second machine would read the first one's record
// and skip its link.
func TestValidateRejectsCaseOnlyMachineNameCollisions(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[machines.dev]\norigin = \"work\"\n\n[machines.Dev]\norigin = \"work\"\n")

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "only in case") {
			found = true
		}
	}
	if !found {
		t.Errorf("machines dev and Dev must be a config error, got %v", problems)
	}
}

// The record directory is named after the client segment, so two
// clients whose segments differ only in case share one directory.
func TestValidateRejectsCaseOnlyClientSegmentCollisions(t *testing.T) {
	dir := fixture(t)
	clientDir := filepath.Join(dir, "clients", "T3")
	if err := os.MkdirAll(clientDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clientDir, "client.toml"), []byte("name = \"T3\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	appendTOML(t, filepath.Join(dir, "config.toml"),
		"\n[machines.dev]\norigin = \"box\"\nclients = [\"T3\"]\n")

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "would collide") {
			found = true
		}
	}
	if !found {
		t.Errorf("clients t3 and T3 must be a config error, got %v", problems)
	}
}

// A machine or client name becomes a file name under client-links/, so a
// name with a path separator would escape the record directory. The
// config rejects it rather than letting the record write do so.
func TestValidateRejectsNonPlainNames(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines."../escape"]
origin = "box"
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "not a plain file name") {
			found = true
		}
	}
	if !found {
		t.Errorf("a machine named ../escape must be a config error, got %v", problems)
	}
}
