package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

// A namespaced component reference (a user plugin or a sourced plugin)
// must still name a component that exists. Skipping every name with a
// "/" let a missing or misspelled plugin pass validation and fail later,
// during apply.
func TestValidateRejectsMissingNamespacedComponent(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines.pi-box]
origin = "work"
components = ["pi", "user/ghost"]
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "user/ghost") && strings.Contains(p.Msg, "does not exist") {
			found = true
		}
	}
	if !found {
		t.Errorf("a missing namespaced component must be a config error, got %v", problems)
	}
}

// The same holds for clients.
func TestValidateRejectsMissingNamespacedClient(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines.pi-box]
origin = "work"
clients = ["t3", "user/ghost"]
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "user/ghost") && strings.Contains(p.Msg, "does not exist") {
			found = true
		}
	}
	if !found {
		t.Errorf("a missing namespaced client must be a config error, got %v", problems)
	}
}

// A machine whose default_agent names an installed agent still has its
// secret_env, client references and overrides checked. The installed
// agent used to skip the rest of the machine's validation.
func TestValidateChecksMachineAfterInstalledDefaultAgent(t *testing.T) {
	dir := fixture(t)
	appendTOML(t, filepath.Join(dir, "config.toml"), `
[machines.pi-box]
origin = "work"
components = ["pi"]
clients = ["t3"]
default_agent = "pi"

[machines.pi-box.secret_env]
GH_TOKEN = "ghost"
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "secret_env.GH_TOKEN references") {
			found = true
		}
	}
	if !found {
		t.Errorf("an installed default_agent must not skip the rest of the machine's checks, got %v", problems)
	}
}

// A client may list the keys it accepts but does not use, so they stay
// out of the link hash. It must not list a key the linker itself reads:
// that key is deleted after the override merge, so the linker would fall
// back to its default AND the value would be missing from the hash.
func TestValidateRejectsAnIgnoredOverrideTheLinkerReads(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink"]
ignored_overrides = ["ttl", "project_path"]

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)

	problems := Validate(dir)
	found := false
	for _, p := range problems {
		if strings.Contains(p.Msg, "the linker reads that key") {
			found = true
		}
	}
	if !found {
		t.Errorf("ignoring a key the linker reads must be a config error, got %v", problems)
	}
}

// The same list, naming only keys the linker does not read, is fine:
// that is the whole point of the field.
func TestValidateAcceptsIgnoredOverridesTheLinkerDoesNotRead(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "clients", "t3", "client.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
local_bin = "t3"
verbs = ["link", "unlink"]
ignored_overrides = ["project_path", "project_title"]

[scripts]
link = "link.sh"
unlink = "unlink.sh"
`)

	for _, p := range Validate(dir) {
		if strings.Contains(p.Msg, "ignored_overrides") {
			t.Errorf("ignoring keys the linker does not read must not be an error, got %v", p)
		}
	}
}
