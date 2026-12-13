package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component decides which permission mode agents start in on a
// fleet machine. Upstream defaults to "full-access" (bypass approvals),
// so the operator had no way to lower it. These tests run the real
// script against a fake home directory, so the contract is enforced by
// the script itself and not by a description of it.

// permissionModeScript returns the path of the t3 component's
// permission-mode script.
func permissionModeScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3/permission-mode.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 permission-mode script is not present: %v", err)
	}
	return script
}

// runtimeModeKey is the settings.json key upstream reads the default
// agent permission mode from.
const runtimeModeKey = "default" + "Runtime" + "Mode"

// runPermissionMode runs permission-mode.sh with a given
// STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE value against a fake home,
// and returns the home directory and the command output.
func runPermissionMode(t *testing.T, value string) (string, string, error) {
	t.Helper()
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=" + value,
	}
	out, err := cmd.CombinedOutput()
	return home, string(out), err
}

// ownedFilePath returns the path of the ownership sidecar in a fake
// home: the record of what stratum wrote into settings.json.
func ownedFilePath(t *testing.T, home string) string {
	t.Helper()
	return filepath.Join(home, ".t3", "userdata", ".stratum-default-runtime-mode")
}

// settingsJSON returns the parsed settings.json in a fake home.
func settingsJSON(t *testing.T, home string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".t3", "userdata", "settings.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}
	return settings
}

// The default has to leave the setting alone: a fleet operator who has
// not opted in keeps upstream's behaviour.
//
// The value comes from the shipped manifest, not from a literal here:
// if the component's default ever changes, this test has to follow it
// rather than keep asserting the old one.
func TestPermissionModeDefaultIsUnset(t *testing.T) {
	doc := readT3Manifest(t)
	cfg, ok := doc["config"].(map[string]any)
	if !ok {
		t.Fatal("the t3 manifest has no [config] table")
	}
	shipped, ok := cfg["default_runtime_mode"].(string)
	if !ok {
		t.Fatal("the t3 manifest has no default_runtime_mode in [config]")
	}

	home, out, err := runPermissionMode(t, shipped)
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}
	if _, ok := settingsJSON(t, home)[runtimeModeKey]; ok {
		t.Fatalf("%s wrote %s to settings.json", shipped, runtimeModeKey)
	}
}

// A configured mode has to land in settings.json under the key upstream
// reads it from, and the file has to stay valid JSON.
func TestPermissionModeWritesConfiguredMode(t *testing.T) {
	home, out, err := runPermissionMode(t, "approval-required")
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}
	settings := settingsJSON(t, home)
	if settings[runtimeModeKey] != "approval-required" {
		t.Fatalf("settings.json[%s] = %v, want approval-required", runtimeModeKey, settings[runtimeModeKey])
	}
}

// An unknown mode has to fail loudly rather than write a value upstream
// would reject (which would make the whole file fall back to defaults).
func TestPermissionModeRejectsUnknownValue(t *testing.T) {
	_, out, err := runPermissionMode(t, "supervised")
	if err == nil {
		t.Fatalf("permission-mode.sh accepted an unknown mode\n%s", out)
	}
	if !strings.Contains(out, "must be one of") {
		t.Fatalf("the failure did not name the accepted values\n%s", out)
	}
}

// "unset" has to remove the key stratum owns so upstream's default
// applies again, without touching the rest of the file.
func TestPermissionModeUnsetRemovesOwnedKey(t *testing.T) {
	home, _, err := runPermissionMode(t, "full-access")
	if err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".t3", "userdata", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	// Add another key the operator set, to prove it survives.
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	settings["someOtherSetting"] = true
	out, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, out, 0o600); err != nil {
		t.Fatal(err)
	}

	// Run the script again against the SAME home, with unset.
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=unset",
	}
	out2, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out2)
	}
	settings = settingsJSON(t, home)
	if _, ok := settings[runtimeModeKey]; ok {
		t.Fatalf("unset left %s in settings.json", runtimeModeKey)
	}
	if settings["someOtherSetting"] != true {
		t.Fatalf("unset removed an unrelated key: %v", settings)
	}
}

// An unreadable settings.json must never be replaced with a document
// holding only the mode. The operator's providerInstances, projects and
// other keys live in that file; overwriting it destroys them.
func TestPermissionModeRefusesToClobberAnUnreadableSettingsFile(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content string
	}{
		{"not json", "{ this is not json"},
		{"not an object", `["a", "list"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t3dir := filepath.Join(home, ".t3", "userdata")
			if err := os.MkdirAll(t3dir, 0o755); err != nil {
				t.Fatal(err)
			}
			settingsPath := filepath.Join(t3dir, "settings.json")
			if err := os.WriteFile(settingsPath, []byte(tc.content), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("bash", permissionModeScript(t))
			cmd.Env = []string{
				"HOME=" + home,
				"PATH=" + os.Getenv("PATH"),
				"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
			}
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("the script accepted an unusable settings.json and reported success:\n%s", out)
			}
			// The refusal has to be the deliberate one. Any non-zero
			// exit would do for a test that only checks the status - an
			// unhandled Python traceback exits non-zero too, and would
			// still leave the file alone.
			if !strings.Contains(string(out), "refusing to overwrite") {
				t.Fatalf("the script did not refuse deliberately:\n%s", out)
			}
			if strings.Contains(string(out), "Traceback") {
				t.Fatalf("the script crashed instead of refusing:\n%s", out)
			}
			data, readErr := os.ReadFile(settingsPath)
			if readErr != nil {
				t.Fatal(readErr)
			}
			if string(data) != tc.content {
				t.Fatalf("the operator's settings.json was overwritten:\n%s", data)
			}
		})
	}
}

// A settings.json the operator cannot read (EACCES) must also be left
// alone rather than replaced.
func TestPermissionModeRefusesToClobberAnUnreadableFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions, so EACCES cannot be produced")
	}
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3", "userdata")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(t3dir, "settings.json")
	if err := os.WriteFile(settingsPath, []byte(`{"projects":["keep"]}`), 0o000); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script accepted an unreadable settings.json and reported success:\n%s", out)
	}
	// The file is unreadable, so check that it was not replaced by
	// looking at its size: the original was 21 bytes, a replacement
	// holding only the mode would be shorter and would be readable.
	info, statErr := os.Stat(settingsPath)
	if statErr != nil {
		t.Fatal(statErr)
	}
	if info.Size() != int64(len(`{"projects":["keep"]}`)) {
		t.Fatalf("the operator's settings.json was overwritten: it is now %d bytes", info.Size())
	}
}

// The settings directory is best-effort: install.sh warns and continues
// when it cannot create it. The permission mode must not turn that
// warning into a failed install.
func TestPermissionModeToleratesAMissingSettingsDirectory(t *testing.T) {
	home := t.TempDir()
	// No .t3/userdata directory at all.
	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh aborted on a missing settings directory: %v\n%s", err, out)
	}
	// Exiting 0 is right - install.sh treats the directory as
	// best-effort - but only if the message says the mode was NOT
	// applied. A line that reads like "nothing to do" lets the caller
	// believe the requested mode is in force when the host is still on
	// upstream's full-access default.
	if !strings.Contains(string(out), "NOT applied") {
		t.Errorf("the message does not say the requested mode was not applied:\n%s", out)
	}
	if !strings.Contains(string(out), "full-access") {
		t.Errorf("the message does not say what the server will actually run:\n%s", out)
	}
}

// The only thing that makes the permission mode apply on a provisioned
// machine is the invocation in install.sh. Every other test spawns
// permission-mode.sh directly, so deleting the wiring would leave them
// all green while the mode never applies. This test takes the
// invocation out of install.sh and runs it, so the wiring itself is
// falsifiable - including the settings-directory hand-off.
func TestInstallScriptWiresThePermissionMode(t *testing.T) {
	installPath, err := filepath.Abs("../../config/components/t3/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(installPath)
	if err != nil {
		t.Skipf("the t3 install script is not present: %v", err)
	}
	lines := strings.Split(string(data), "\n")

	// Find the line that runs permission-mode.sh, then walk back over
	// the continuation lines of the same command so the extracted block
	// is the whole invocation.
	callIdx := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		// The invocation runs the script; a comment mentioning it does
		// not count.
		if strings.HasPrefix(trimmed, "bash ") && strings.Contains(trimmed, "permission-mode.sh") {
			callIdx = i
			break
		}
	}
	if callIdx < 0 {
		t.Fatalf("install.sh never calls permission-mode.sh")
	}
	start := callIdx
	for start > 0 && strings.HasSuffix(strings.TrimSpace(lines[start-1]), "\\") {
		start--
	}
	block := strings.Join(lines[start:callIdx+1], "\n")

	// The hand-off of the settings directory has to be part of it.
	if !strings.Contains(block, "STRATUM_T3_SETTINGS_DIR") {
		t.Fatalf("install.sh does not hand the settings directory to permission-mode.sh:\n%s", block)
	}

	// Run the invocation as install.sh writes it, against a settings
	// directory that is NOT under $HOME/.t3 - that is what proves the
	// hand-off works and is not just the default path.
	home := t.TempDir()
	settingsDir := filepath.Join(home, "elsewhere", "userdata")
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	scriptDir := filepath.Dir(installPath)
	cmd := exec.Command("bash", "-c", block)
	// The script's own directory lookup resolves against the working
	// directory, so the real permission-mode.sh is the one that runs.
	cmd.Dir = scriptDir
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		// install.sh computes the settings directory and hands it to
		// the script; STRATUM_T3_SETTINGS_DIR is deliberately NOT set
		// here, so the hand-off in the extracted block is what carries
		// the directory across.
		"SETTINGS_DIR=" + settingsDir,
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the invocation taken from install.sh failed: %v\n%s", err, out)
	}
	settings, err := os.ReadFile(filepath.Join(settingsDir, "settings.json"))
	if err != nil {
		t.Fatalf("the invocation did not write settings.json: %v\n%s", err, out)
	}
	var doc map[string]any
	if err := json.Unmarshal(settings, &doc); err != nil {
		t.Fatal(err)
	}
	if doc[runtimeModeKey] != "approval-required" {
		t.Fatalf("the mode was not applied through the install.sh wiring: %v", doc)
	}
}

// The permission mode has to land in the settings.json the server
// actually reads.
//
// Upstream reads {baseDir}/userdata/settings.json, and the base dir is
// T3CODE_HOME when the operator set one, else ~/.t3. A write to a
// hardcoded $HOME/.t3/userdata therefore lands in a settings.json
// upstream never opens whenever T3CODE_HOME is set: the install reports
// success and the machine stays on upstream's full-access default with
// no approval gate.
//
// So with T3CODE_HOME set, the key and the ownership sidecar must land
// under that base dir - and NOT under $HOME/.t3/userdata.
func TestPermissionModeWritesWhereTheServerReads(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "t3home")
	userdata := filepath.Join(base, "userdata")
	if err := os.MkdirAll(userdata, 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", permissionModeScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
		"STRATUM_COMPONENT_DEFAULT_RUNTIME_MODE=approval-required",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("permission-mode.sh failed: %v\n%s", err, out)
	}

	// The settings the server reads must carry the key.
	data, err := os.ReadFile(filepath.Join(userdata, "settings.json"))
	if err != nil {
		t.Fatalf("the mode did not land in the settings the server reads (%s): %v", userdata, err)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}
	if settings[runtimeModeKey] != "approval-required" {
		t.Fatalf("the server's settings hold %v, not approval-required", settings[runtimeModeKey])
	}

	// And the ownership sidecar must be next to it, or a later unset
	// cannot tell stratum's own value from the operator's.
	if _, err := os.Stat(filepath.Join(userdata, ".stratum-default-runtime-mode")); err != nil {
		t.Fatalf("the ownership sidecar did not land beside the server's settings: %v", err)
	}

	// The path the server does NOT read must be untouched.
	if _, err := os.Stat(filepath.Join(home, ".t3", "userdata", "settings.json")); err == nil {
		t.Fatalf("the mode was written to %s, which the server never reads when T3CODE_HOME is set",
			filepath.Join(home, ".t3", "userdata", "settings.json"))
	}
}

// install.sh has to compute the settings directory the server reads,
// not a hardcoded one.
//
// permission-mode.sh's own default follows T3CODE_HOME, so the script
// alone cannot catch install.sh pointing at the wrong directory: the
// hand-off overrides the script's resolution. This test takes the
// directory computation out of install.sh and runs it, so the directory
// install.sh computes is itself falsifiable.
//
// The bug it catches: install.sh hardcoded $HOME/.t3/userdata, so on a
// host deployed with T3CODE_HOME set the key and the sidecar landed in
// a settings.json upstream never opens - the install printed "[OK]" and
// the machine stayed on upstream's full-access default with no approval
// gate.
func TestInstallScriptComputesTheSettingsDirectoryTheServerReads(t *testing.T) {
	installPath, err := filepath.Abs("../../config/components/t3/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(installPath)
	if err != nil {
		t.Skipf("the t3 install script is not present: %v", err)
	}
	script := string(data)

	// Take two pieces out of install.sh: the base-dir resolution (with
	// the ~ expansion upstream also applies) and the settings-dir
	// assignment. The rest of the script - the service.env migration
	// and the unit install - is not what is under test.
	baseStart := strings.Index(script, "\nSERVICE_ENV_DIR=")
	baseEnd := strings.Index(script, "\nSERVICE_ENV=")
	setStart := strings.Index(script, "\nSETTINGS_DIR=")
	setEnd := strings.Index(script, "\nSETTINGS=\"$SETTINGS_DIR/settings.json\"")
	if baseStart < 0 || baseEnd <= baseStart || setStart < 0 || setEnd <= setStart {
		t.Fatalf("could not find the directory computation in install.sh")
	}
	block := script[baseStart+1:baseEnd] + "\n" + script[setStart+1:setEnd]

	home := t.TempDir()
	base := filepath.Join(home, "t3home")
	cmd := exec.Command("bash", "-c", block+"\necho \"RESOLVED=$SETTINGS_DIR\"")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the directory computation from install.sh failed: %v\n%s", err, out)
	}

	// The directory it computes must be the one the server reads: the
	// base dir upstream resolves, plus /userdata.
	want := filepath.Join(base, "userdata")
	if !strings.Contains(string(out), "RESOLVED="+want) {
		t.Fatalf("install.sh computes %q, but the server reads %q:\n%s",
			strings.TrimSpace(string(out)), want, script)
	}
}
