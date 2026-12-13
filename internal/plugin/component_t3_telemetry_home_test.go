package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The telemetry flag only reaches upstream's environment if it is
// written into the service.env that upstream READS. Upstream reads
// {T3CODE_HOME}/service.env, and the base dir is T3CODE_HOME when the
// operator set one.
//
// telemetry.sh's own default has to agree with install.sh's. When it
// did not, running the script on its own with T3CODE_HOME set wrote
// the key into ~/.t3/service.env - a file upstream never reads - so
// telemetry stayed ON while the log printed "[OK] ... in service.env".
func TestTelemetryScriptFollowsT3CodeHome(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "t3code")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"T3CODE_HOME=" + base,
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("telemetry.sh failed: %v\n%s", err, out)
	}

	// The key has to be in the file upstream reads.
	data, err := os.ReadFile(filepath.Join(base, "service.env"))
	if err != nil {
		t.Fatalf("the flag was not written to {T3CODE_HOME}/service.env: %v\n%s", err, out)
	}
	if !strings.Contains(string(data), telemetryEnv+"=false") {
		t.Fatalf("the flag is not in {T3CODE_HOME}/service.env:\n%s", data)
	}

	// And it must NOT be in the file upstream does not read.
	wrong := filepath.Join(home, ".t3", "service.env")
	if data, err := os.ReadFile(wrong); err == nil {
		t.Fatalf("the flag was also written to %s, which upstream never reads:\n%s", wrong, data)
	}
}

// A key the operator set that ALREADY equals what the fleet asked for
// is not a conflict. The install runs under `set -euo pipefail`, so
// aborting here would leave the host with no unit at all - after the
// legacy unit was already removed and before the service is installed -
// over a key that was already correct.
//
// The only pre-existing way to turn telemetry off by hand is to put the
// key in service.env, so this is the common case, not an edge case.
func TestTelemetryAcceptsAnOperatorValueThatAlreadyMatches(t *testing.T) {
	home := t.TempDir()
	t3dir := filepath.Join(home, ".t3")
	if err := os.MkdirAll(t3dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// The operator set the key themselves: present in service.env, NOT
	// in the ownership file, and already the value the fleet wants.
	serviceEnvPath := filepath.Join(t3dir, "service.env")
	if err := os.WriteFile(serviceEnvPath, []byte(telemetryEnv+"=false\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", telemetryScript(t))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_TELEMETRY=off",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("telemetry.sh aborted over a key whose value already matches: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), telemetryEnv) {
		t.Fatalf("the run did not report the key\n%s", out)
	}
}
