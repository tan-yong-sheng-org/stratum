// The cases config validate has to catch.

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
			name: "component runtime is not bare",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data),
					`components = ["pi"]`, `components = ["pi", "browser"]`, 1))
				writeFile(t, filepath.Join(dir, "components", "browser", "component.toml"), `
name = "browser"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "chroot"
per_machine = []
daemon = false
install = "install.sh"
install_version = "0.1.0"
`)
			},
			wantSub: "value must be 'bare'",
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
			name: "runtime other than bare",
			mutate: func(t *testing.T, dir string) {
				path := filepath.Join(dir, "config.toml")
				data, _ := os.ReadFile(path)
				writeFile(t, path, strings.Replace(string(data), "version = 1", "version = 1\ndefault_runtime = \"chroot\"", 1))
			},
			wantSub: "value must be 'bare'",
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
