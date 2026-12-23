package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func readT3Manifest(t *testing.T) map[string]any {
	t.Helper()
	path, err := filepath.Abs("../../config/components/t3/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the t3 manifest is not present: %v", err)
	}
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("the t3 manifest does not parse: %v", err)
	}
	return doc
}

// The manifest has to ship a default the script accepts, and the
// component's own fallback has to agree with it.

// The manifest has to ship a default the script accepts, and the
// component's own fallback has to agree with it.
func TestT3ManifestDefaultRuntimeModeMatchesTheScriptFallback(t *testing.T) {
	doc := readT3Manifest(t)
	cfg, ok := doc["config"].(map[string]any)
	if !ok {
		t.Fatal("the t3 manifest has no [config] table")
	}
	shipped, ok := cfg["default_runtime_mode"].(string)
	if !ok {
		t.Fatal("the t3 manifest has no default_runtime_mode in [config]")
	}
	if shipped != "unset" {
		t.Fatalf("the shipped default_runtime_mode is %q; the script's fallback and the "+
			"docs assume %q", shipped, "unset")
	}
	// The script's fallback is what runs when the operator sets nothing:
	// the environment variable is absent altogether, which is not the
	// same as an empty value.
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed with no mode set: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(t3dir, "settings.json")); err == nil {
		t.Fatalf("the script's fallback wrote settings.json\n%s", out)
	}
}

// An EMPTY mode is a mistake, not a request to unset. Collapsing the
// two would keep the fleet on upstream's full-access default with a
// happy log line - the exact silent failure this key exists to
// prevent - and would put the empty value on the delete path.
//
// The empty value is reachable: the component's config is turned into
// STRATUM_COMPONENT_* environment variables, and a config value of ""
// becomes an empty environment variable.

// An EMPTY mode is a mistake, not a request to unset. Collapsing the
// two would keep the fleet on upstream's full-access default with a
// happy log line - the exact silent failure this key exists to
// prevent - and would put the empty value on the delete path.
//
// The empty value is reachable: the component's config is turned into
// STRATUM_COMPONENT_* environment variables, and a config value of ""
// becomes an empty environment variable.
func TestPermissionModeRejectsAnEmptyValue(t *testing.T) {
	home, out, err := runPermissionMode(t, "")
	if err == nil {
		t.Fatalf("permission-mode.sh accepted an empty mode\n%s", out)
	}
	if !strings.Contains(out, "must be one of") {
		t.Fatalf("the failure did not name the accepted values\n%s", out)
	}
	// A failed run must not have written anything.
	if _, err := os.Stat(filepath.Join(home, ".t3", "userdata", "settings.json")); err == nil {
		t.Fatalf("a rejected mode still wrote settings.json\n%s", out)
	}
}

// "unset" must only remove a value stratum wrote. A mode the operator
// set in the T3 Code app is theirs: deleting it would silently return
// the fleet to upstream's full-access default, with no approval gate,
// which is the exact failure this key exists to prevent.

// "unset" must only remove a value stratum wrote. A mode the operator
// set in the T3 Code app is theirs: deleting it would silently return
// the fleet to upstream's full-access default, with no approval gate,
// which is the exact failure this key exists to prevent.
func TestPermissionModeUnsetLeavesAnOperatorSetValueAlone(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(t3dir, "settings.json")
	// A mode the operator set, with no record of stratum writing it.
	settings := map[string]any{runtimeModeKey: "approval-required", "someOtherSetting": true}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, data, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}

	after := settingsJSON(t, home)
	if after[runtimeModeKey] != "approval-required" {
		t.Fatalf("unset removed a value the operator set: %v", after[runtimeModeKey])
	}
	if after["someOtherSetting"] != true {
		t.Fatalf("unset removed an unrelated key: %v", after)
	}
	// A sidecar that outlives the decision that produced it is a
	// hazard, not a leftover: a later unset compares the current value
	// against the record, so a stale record that matches an operator's
	// later choice makes stratum delete a value it never wrote. There is
	// no record here to keep, and none may be invented.
	if _, err := os.Stat(ownedFilePath(t, home)); !os.IsNotExist(err) {
		t.Fatalf("unset left an ownership sidecar behind: %v", err)
	}
}

// A value stratum wrote is stratum's to remove. The round trip has to
// work: write, then unset, then the key is gone and the record of it
// is gone too.

// The manifest ships the fleet-owned settings as a TABLE, so an operator
// can add the documented [config.settings.defaultModelSelection] sub-table
// without the manifest failing to parse.
//
// The assertion is about SHAPE, not about a value. A TOML table header
// re-parents every key that FOLLOWS it, so putting the sub-table where
// `settings = {}` used to stand would silently move `telemetry` and
// `default_runtime_mode` inside it - they would stop being fleet-level
// config keys and become per-machine settings content, and every parser
// would accept that. A check that only asks "does the sub-table exist"
// passes on that broken shape too. So this asserts that the sibling
// scalars are still TOP LEVEL and that the settings table holds nothing
// but the operator's own keys.
func TestT3ManifestSettingsIsATableThatDoesNotCaptureItsSiblings(t *testing.T) {
	doc := readT3Manifest(t)
	cfg, ok := doc["config"].(map[string]any)
	if !ok {
		t.Fatal("the t3 manifest has no [config] table")
	}

	settings, ok := cfg["settings"]
	if !ok {
		t.Fatal("the t3 manifest has no settings key in [config]")
	}
	settingsTable, ok := settings.(map[string]any)
	if !ok {
		t.Fatalf("the t3 manifest's settings is %T, not a table; an operator "+
			"cannot add a documented sub-table to it", settings)
	}

	// The sibling scalars must still be fleet-level keys.
	for key, want := range map[string]string{
		"default_runtime_mode": "unset",
		"telemetry":            "off",
	} {
		got, ok := cfg[key].(string)
		if !ok {
			t.Fatalf("the t3 manifest has no %s in [config]; a settings "+
				"sub-table has captured it", key)
		}
		if got != want {
			t.Fatalf("the t3 manifest's %s is %q, want %q", key, got, want)
		}
	}

	// The settings table must hold nothing but the operator's own keys.
	// The fleet-owned keys are siblings, not children.
	for key := range settingsTable {
		switch key {
		case "defaultModelSelection":
			// The documented example sub-table; nothing to assert about
			// its contents.
		default:
			t.Errorf("the t3 manifest's settings table holds %q; only the "+
				"operator's own sub-tables belong there", key)
		}
	}

	// And the documented operator form has to parse. This is the whole
	// point of shipping a table.
	withSelection := strings.Replace(string(mustReadT3Manifest(t)),
		"[config.settings]\n",
		"[config.settings]\n\n[config.settings.defaultModelSelection]\nprovider = \"codex\"\nmodel = \"gpt-5\"\n",
		1)
	if !strings.Contains(withSelection, "[config.settings.defaultModelSelection]") {
		t.Fatal("the manifest does not declare a [config.settings] table to extend")
	}
	var extended map[string]any
	if err := toml.Unmarshal([]byte(withSelection), &extended); err != nil {
		t.Fatalf("the documented [config.settings.defaultModelSelection] does not "+
			"parse against the shipped manifest: %v", err)
	}
	extCfg := extended["config"].(map[string]any)
	extSettings := extCfg["settings"].(map[string]any)
	sel, ok := extSettings["defaultModelSelection"].(map[string]any)
	if !ok {
		t.Fatalf("the documented sub-table is %T, not a table", extSettings["defaultModelSelection"])
	}
	if len(sel) != 2 {
		t.Errorf("the documented sub-table holds %d keys (%v), want exactly "+
			"provider and model", len(sel), sel)
	}
	// The sibling scalars must survive the extension too.
	if got, ok := extCfg["default_runtime_mode"].(string); !ok || got != "unset" {
		t.Errorf("the documented sub-table captured default_runtime_mode: %v", extCfg["default_runtime_mode"])
	}
	if got, ok := extCfg["telemetry"].(string); !ok || got != "off" {
		t.Errorf("the documented sub-table captured telemetry: %v", extCfg["telemetry"])
	}
}

func mustReadT3Manifest(t *testing.T) []byte {
	t.Helper()
	path, err := filepath.Abs("../../config/components/t3/component.toml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the t3 manifest is not present: %v", err)
	}
	return data
}
