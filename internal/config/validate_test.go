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
