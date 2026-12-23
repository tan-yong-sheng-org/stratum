package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFile creates a file and its parent directories.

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

// A client may declare the checks it needs before it is linked. The
// fixture's t3 client gets one of each kind, and the real schema must
// accept them.
func TestValidateAcceptsClientPreflight(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "clients", "t3", "client.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(data)+`
[[preflight]]
id = "t3-cli"
kind = "binary"
bin = "t3"

[[preflight]]
id = "t3-version"
kind = "min_version"
bin = "t3"
min_version = "0.1.0"
severity = "warning"
reason = "0.1.1 regressed t3 service status"
`)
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
			name: "component runtime the host does not have",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`components = ["pi"]`, `components = ["pi", "browser"]`+"\n"+`runtime = "docker"`, 1))
				writeFile(t, filepath.Join(dir, "components", "browser", "component.toml"), `
name = "browser"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "podman"
per_machine = []
daemon = false
install = "install.sh"
install_version = "0.1.0"
`)
			},
			wantSub: `machines.box.runtime = "docker" but component "browser" requires "podman"`,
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
			name: "invalidates names an unknown component",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "components", "pi", "component.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`install_version = "latest"`,
					"install_version = \"latest\"\ninvalidates = [\"ghost\"]", 1))
			},
			wantSub: `invalidates names "ghost", which is not a component`,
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
			name: "sync destination names a config file",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "pi"
destination = "{target.config_path}"
mode = "mirror"
`)
			},
			wantSub: `{target.config_path}, which is a file; the destination must be a directory`,
		},
		{
			name: "sync receipt names a config file",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "pi"
destination = "{target.extensions_dir}"
receipt = "{target.config_path}"
mode = "copy"
`)
			},
			wantSub: `sync receipt names {target.config_path}, which is the agent's own configuration file; the receipt must be a file of its own`,
		},
		{
			name: "sync backup names a config file",
			mutate: func(t *testing.T, dir string) {
				writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "pi"
destination = "{target.extensions_dir}"
backup = "{target.config_path}"
mode = "copy"
`)
			},
			wantSub: `sync backup names {target.config_path}, which is a file; the backup must be a directory`,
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
		{
			name: "preflight check with an unknown kind",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "clients", "t3", "client.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, string(data)+`
[[preflight]]
id = "cli"
kind = "service"
bin = "t3"
`)
			},
			wantSub: "which is not binary, min_version or probe",
		},
		{
			name: "min_version check with no min_version",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "clients", "t3", "client.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, string(data)+`
[[preflight]]
id = "cli"
kind = "min_version"
bin = "t3"
`)
			},
			wantSub: "no min_version",
		},
		{
			name: "preflight check with an unreadable min_version",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "clients", "t3", "client.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, string(data)+`
[[preflight]]
id = "cli"
kind = "min_version"
bin = "t3"
min_version = "banana"
`)
			},
			wantSub: "not an X.Y.Z version",
		},
		{
			name: "preflight check with a bad severity",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "clients", "t3", "client.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, string(data)+`
[[preflight]]
id = "cli"
kind = "binary"
bin = "t3"
severity = "fatal"
`)
			},
			wantSub: "not blocking or warning",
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

// TestValidateAllowsRuntimeTheHostHas: the refusal is for a mismatch, not
// for declaring a runtime. A component that runs in the engine the host
// has is fine, and so is one that runs bare on a host with an engine.
func TestValidateAllowsRuntimeTheHostHas(t *testing.T) {
	for _, tc := range []struct {
		name      string
		component string
	}{
		{name: "same engine", component: "podman"},
		{name: "bare on a host with an engine", component: "bare"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := fixture(t)
			path := filepath.Join(dir, "config.toml")
			data, _ := os.ReadFile(path)
			writeFile(t, path, strings.Replace(string(data),
				`components = ["pi"]`, `components = ["pi", "browser"]`+"\n"+`runtime = "podman"`, 1))
			writeFile(t, filepath.Join(dir, "components", "browser", "component.toml"), `
name = "browser"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "`+tc.component+`"
per_machine = []
daemon = false
install = "install.sh"
install_version = "0.1.0"
`)
			if problems := Validate(dir); len(problems) != 0 {
				t.Fatalf("expected no problems, got %v", problems)
			}
		})
	}
}

// A sync with no target agent uses its destination as written, so a
// directory whose name happens to contain the config_path placeholder is
// a directory like any other. The refusal is only for a sync that would
// actually substitute the placeholder.
func TestValidateAllowsATargetlessSyncDestinationNamedAfterAConfigFile(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
destination = "/srv/{target.config_path}"
mode = "mirror"
`)
	if problems := Validate(dir); len(problems) != 0 {
		t.Fatalf("expected no problems, got %v", problems)
	}
}

// A wildcard sync resolves to the agents installed on the machine at
// apply time, so it does substitute the placeholder and must be refused.
func TestValidateCatchesAWildcardSyncDestinationNamedAfterAConfigFile(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "*"
destination = "{target.config_path}"
mode = "mirror"
`)
	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "{target.config_path}, which is a file") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a problem about {target.config_path}, got %v", problems)
	}
}

// givePiAConfigPath rewrites the fixture's pi agent so that it declares the
// configuration file it keeps in its config directory.
func givePiAConfigPath(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "components", "pi", "component.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, strings.Replace(string(data),
		`config_dir = "~/.pi/agent"`,
		"config_dir = \"~/.pi/agent\"\nconfig_path = \"~/.pi/agent/config.json\"", 1))
}

// A sync path does not have to spell out "{target.config_path}" to land on
// the agent's own configuration file: that file usually sits in the agent's
// config directory, so "{target.config_dir}/config.json" names it.
//
// A named target is resolved here, because the agent is known.
func TestValidateCatchesASyncPathThatResolvesToTheAgentsConfigFile(t *testing.T) {
	dir := fixture(t)
	givePiAConfigPath(t, dir)
	writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "pi"
destination = "{target.config_dir}/config.json"
mode = "mirror"
`)
	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, `resolves to "~/.pi/agent/config.json" for agent "pi"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a problem about the resolved path, got %v", problems)
	}
}

// The same file written with "$HOME" instead of "~" is the same file.
func TestValidateCatchesASyncReceiptThatResolvesToTheAgentsConfigFile(t *testing.T) {
	dir := fixture(t)
	givePiAConfigPath(t, dir)
	writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "pi"
destination = "{target.config_dir}/skills"
receipt = "$HOME/.pi/agent/config.json"
mode = "copy"
`)
	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, `sync receipt "$HOME/.pi/agent/config.json" resolves to "$HOME/.pi/agent/config.json" for agent "pi"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a problem about the resolved path, got %v", problems)
	}
}

// The wildcard resolves to the agents installed on the machine at apply
// time, so it is checked here against every agent in the doc.
func TestValidateCatchesAWildcardSyncPathThatResolvesToTheAgentsConfigFile(t *testing.T) {
	dir := fixture(t)
	givePiAConfigPath(t, dir)
	writeFile(t, filepath.Join(dir, "components", "extensions", "component.toml"), `
name = "extensions"
version = "1.0.0"
min_kit_version = 1
kind = "sync"
source = "archive:extensions"
targets = "*"
destination = "{target.config_dir}/config.json"
mode = "mirror"
`)
	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, `for agent "pi", which is that agent's own configuration file`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a problem about the resolved path, got %v", problems)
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

// A manifest that declares a skills_dir must validate against the schema:
// the agent block sets additionalProperties false, so a field the schema
// does not know is a hard error, not an ignored extra.
//
// The check is on the WHOLE result, not on a message that mentions
// skills_dir: a problem the schema words differently, or an unrelated
// problem in the same fixture, would pass a substring check without
// ever exercising the acceptance of the field.
func TestValidateAcceptsSkillsDirInAgentContract(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "components", "pi", "component.toml"), `
skills_dir = "~/.pi/agent/skills"
`)
	// The appended line lands inside the [agent] block, since the fixture
	// ends there.
	problems := Validate(dir)
	if len(problems) != 0 {
		t.Fatalf("expected no problems, got %d: %v", len(problems), problems)
	}
}
