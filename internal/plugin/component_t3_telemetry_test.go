package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component decides whether the T3 server sends product
// telemetry. Upstream enables analytics by default outside CI, so a
// stratum-provisioned VM would phone home unless the kit says not to.
// These tests run the real script against a fake home directory, so the
// contract is enforced by the script itself and not by a description of
// it.

// telemetryScript returns the path of the t3 component's telemetry script.
func telemetryScript(t *testing.T) string {
	t.Helper()
	script, err := filepath.Abs("../../config/components/t3/telemetry.sh")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("the t3 telemetry script is not present: %v", err)
	}
	return script
}

// telemetryEnv is the environment name upstream reads the flag from.
const telemetryEnv = "T3CODE_TELEMETRY_ENABLED"

// runTelemetry runs the telemetry script with a given STRATUM_COMPONENT_TELEMETRY
// value against a fresh fake home, and returns the home directory.
func runTelemetry(t *testing.T, value string) (string, string, error) {
	t.Helper()
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=" + value,
	}
	out, err := cmd.CombinedOutput()
	return home, string(out), err
}

// serviceEnv returns the content of the service env file in a fake home.
func serviceEnv(t *testing.T, home string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(home, ".t3", "service.env"))
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(data)
}

// The default has to be OFF: a fleet of unattended machines should not
// report events to the vendor unless the operator asked for it.
func TestT3TelemetryIsOffByDefault(t *testing.T) {
	home, out, err := runTelemetry(t, "")
	if err != nil {
		t.Fatalf("the telemetry script failed: %v\n%s", err, out)
	}
	env := serviceEnv(t, home)
	if !strings.Contains(env, telemetryEnv+"=false") {
		t.Errorf("telemetry is not off by default; service.env:\n%s", env)
	}
}

// The value has to be one upstream parses. AnalyticsService.ts reads the
// flag with effect's Config.Boolean, which accepts only "true" and
// "false" - "off" would be an invalid value, the config would fall back
// to "absent", and the server would use its default, which is ON.
func TestT3TelemetryWritesAValueUpstreamCanParse(t *testing.T) {
	home, out, err := runTelemetry(t, "off")
	if err != nil {
		t.Fatalf("the telemetry script failed: %v\n%s", err, out)
	}
	env := serviceEnv(t, home)
	for _, line := range strings.Split(strings.TrimSpace(env), "\n") {
		if !strings.HasPrefix(line, telemetryEnv+"=") {
			continue
		}
		value := strings.TrimPrefix(line, telemetryEnv+"=")
		if value != "true" && value != "false" {
			t.Errorf("%s=%q is not a value upstream's Config.Boolean reads; "+
				"an invalid value falls back to upstream's default, which is ON",
				telemetryEnv, value)
		}
	}
}

// "on" has to reach the file as the same grammar upstream reads, so a
// fleet that opts IN is not silently left on the default path.
func TestT3TelemetryOnWritesTrue(t *testing.T) {
	home, out, err := runTelemetry(t, "on")
	if err != nil {
		t.Fatalf("the telemetry script failed: %v\n%s", err, out)
	}
	if env := serviceEnv(t, home); !strings.Contains(env, telemetryEnv+"=true") {
		t.Errorf("telemetry=on did not write %s=true; service.env:\n%s", telemetryEnv, env)
	}
}

// A value nobody defined is refused rather than guessed: a typo that
// silently left telemetry on is the failure this key exists to prevent.
func TestT3TelemetryRefusesAnUnknownValue(t *testing.T) {
	_, out, err := runTelemetry(t, "maybe")
	if err == nil {
		t.Fatalf("an unknown telemetry value was accepted:\n%s", out)
	}
	if !strings.Contains(out, "STRATUM_COMPONENT_TELEMETRY") {
		t.Errorf("the failure does not name the setting:\n%s", out)
	}
}

// "unset" has to leave upstream's default in place, which means the key
// stratum owns is removed - otherwise the old value keeps deciding the
// flag and "unset" is a lie.
func TestT3TelemetryUnsetRemovesTheKeyStratumOwns(t *testing.T) {
	home, out, err := runTelemetry(t, "off")
	if err != nil {
		t.Fatalf("the telemetry script failed: %v\n%s", err, out)
	}
	if env := serviceEnv(t, home); !strings.Contains(env, telemetryEnv+"=false") {
		t.Fatalf("telemetry=off did not write the key; service.env:\n%s", env)
	}

	home2, out2, err := runTelemetryWithHome(t, home, "unset")
	if err != nil {
		t.Fatalf("the telemetry script failed on unset: %v\n%s", err, out2)
	}
	_ = home2
	if env := serviceEnv(t, home); strings.Contains(env, telemetryEnv+"=") {
		t.Errorf("telemetry=unset left the key in service.env:\n%s", env)
	}
}

// A key the operator set themselves is not ours to remove.
func TestT3TelemetryUnsetKeepsTheOperatorsOwnKey(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(t3dir, "service.env")
	if err := os.WriteFile(envPath, []byte(telemetryEnv+"=true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=unset",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the telemetry script failed: %v\n%s", err, out)
	}
	data, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), telemetryEnv+"=true") {
		t.Errorf("the operator's own key was removed; service.env:\n%s", data)
	}
}

// runTelemetryWithHome runs the telemetry script against an EXISTING home,
// so a second deploy can be observed against a host the first one changed.
func runTelemetryWithHome(t *testing.T, home, value string) (string, string, error) {
	t.Helper()
	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=" + value,
	}
	out, err := cmd.CombinedOutput()
	return home, string(out), err
}

// A telemetry key that is in service.env but NOT in the ownership file
// was set by the operator. The fleet asked for telemetry off, and
// silently leaving it on would report success for a privacy default
// that is not in effect.
func TestT3RefusesAnUnownedTelemetryKey(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The operator set the key themselves: present in service.env, and
	// NOT in the ownership file.
	serviceEnvPath := filepath.Join(t3dir, "service.env")
	if err := os.WriteFile(serviceEnvPath, []byte(telemetryEnv+"=true\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script accepted an unowned telemetry key and reported success:\n%s", out)
	}
	if !strings.Contains(string(out), telemetryEnv) {
		t.Errorf("the failure does not name the key: %s", out)
	}
	// The operator's value must not be silently overwritten.
	if got := serviceEnv(t, home); !strings.Contains(got, "true") {
		t.Errorf("the operator's value was changed: %s", got)
	}
}

// A duplicated key in service.env is resolved LAST-wins by systemd and
// by readServiceEnvironment, so the effective assignment is the last
// one. If the check reads the first match instead, it can report
// "already set to the value the fleet asked for, left as is" - a
// success - while the value the server actually sees is the other one,
// and telemetry stays on.
func TestT3ReadsTheEffectiveTelemetryAssignment(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The key appears twice. The fleet asked for telemetry off, which
	// is the FIRST assignment; the effective one is the second.
	serviceEnvPath := filepath.Join(t3dir, "service.env")
	content := telemetryEnv + "=false\n" + telemetryEnv + "=true\n"
	if err := os.WriteFile(serviceEnvPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the script accepted a key whose effective value is not the requested one:\n%s", out)
	}
	// The operator's effective value must not be silently overwritten.
	if got := serviceEnv(t, home); !strings.Contains(got, "true") {
		t.Errorf("the operator's effective value was changed: %s", got)
	}
}

// A service.env whose last line has no newline must not get the flag
// glued onto it, or readServiceEnvironment never sees the flag and
// telemetry stays on.
func TestT3AppendsAfterANewlineLessFile(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	serviceEnvPath := filepath.Join(t3dir, "service.env")
	if err := os.WriteFile(serviceEnvPath, []byte("OPERATOR_VALUE=keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the script failed: %v\n%s", err, out)
	}
	got := serviceEnv(t, home)
	if !strings.Contains(got, "OPERATOR_VALUE=keep") {
		t.Errorf("the operator's value was damaged:\n%s", got)
	}
	// The flag must start a line of its own: glued onto the operator's
	// value it is part of that value and is never read.
	for _, line := range strings.Split(got, "\n") {
		if strings.Contains(line, telemetryEnv) && !strings.HasPrefix(line, telemetryEnv+"=") {
			t.Errorf("the flag was glued onto another value:\n%s", got)
		}
	}
	if !strings.Contains(got, "\n"+telemetryEnv+"=false") {
		t.Errorf("the flag was not written on its own line:\n%s", got)
	}
}

// The ownership file records which keys stratum owns. If its last line
// has no newline, the key is appended onto the previous entry, and
// `grep -qx` then never matches it: the kit stops recognising the key
// as its own, and remove_owned cannot delete it. Telemetry would stay
// ON after `unset`.
func TestT3GuardsTheOwnershipFileAppend(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The ownership file's last line has no newline.
	keysPath := filepath.Join(home, ".rb-t3-service-env")
	if err := os.WriteFile(keysPath, []byte("OTHERKEY"), 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the script failed: %v\n%s", err, out)
	}

	keys, err := os.ReadFile(keysPath)
	if err != nil {
		t.Fatal(err)
	}
	// The key must be a line of its own.
	if !strings.Contains(string(keys), "\n"+telemetryEnv) {
		t.Fatalf("the key was glued onto the previous entry:\n%s", keys)
	}
	if strings.Contains(string(keys), "OTHERKEY"+telemetryEnv) {
		t.Fatalf("the key was glued onto the previous entry:\n%s", keys)
	}

	// The removal path must still be able to find the key and take it
	// back out of service.env.
	cmd = exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=unset",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the removal failed: %v\n%s", err, out)
	}
	if got := serviceEnv(t, home); strings.Contains(got, telemetryEnv) {
		t.Fatalf("the telemetry key survived the removal:\n%s", got)
	}
}
