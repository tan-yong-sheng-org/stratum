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
