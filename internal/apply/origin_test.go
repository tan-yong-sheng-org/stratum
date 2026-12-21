package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestStripStartupEnv pins what the strip keeps and what it drops.
func TestStripStartupEnv(t *testing.T) {
	in := []string{
		"PATH=/usr/bin:/bin",
		"BASH_ENV=/tmp/startup.sh",
		"ENV=/tmp/startup.sh",
		"HOME=/home/u",
		"NOTBASH_ENV=keepme",
		"NO_EQUALS",
	}
	out := stripStartupEnv(in)
	want := []string{"PATH=/usr/bin:/bin", "HOME=/home/u", "NOTBASH_ENV=keepme", "NO_EQUALS"}
	if strings.Join(out, "\n") != strings.Join(want, "\n") {
		t.Errorf("stripStartupEnv = %v, want %v", out, want)
	}
}

// TestOriginLaunchIgnoresTheShellStartupFiles proves a startup file
// cannot reach the plugin. Bash sources $BASH_ENV before the script's
// first line, so a file that survived into the launch environment would
// run there, ahead of the plugin. The marker the startup file prints
// must not show up in the plugin's output, whether the path came from
// the CLI's own environment or from an extra entry.
func TestOriginLaunchIgnoresTheShellStartupFiles(t *testing.T) {
	dir := t.TempDir()
	startup := filepath.Join(dir, "startup.sh")
	writeStartupMarkerFile(t, startup, "echo STARTUP-RAN >&2\n")
	plugin := filepath.Join(dir, "plugin.sh")
	writeStartupMarkerFile(t, plugin, "echo PLUGIN-RAN >&2\n")

	cases := []struct {
		name     string
		extraEnv map[string]string
	}{
		{"the CLI's own environment", nil},
		{"an extra entry", map[string]string{"BASH_ENV": startup, "ENV": startup}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("BASH_ENV", startup)
			t.Setenv("ENV", startup)

			stdout, stderr, code, err := runCaptureSplit(plugin, []string{}, tc.extraEnv, 30*time.Second)
			if err != nil {
				t.Fatalf("runCaptureSplit: %v", err)
			}
			if code != 0 {
				t.Fatalf("the plugin exited %d, want 0", code)
			}
			if strings.Contains(stdout+stderr, "STARTUP-RAN") {
				t.Errorf("the startup file ran: stdout %q, stderr %q", stdout, stderr)
			}
			if !strings.Contains(stderr, "PLUGIN-RAN") {
				t.Errorf("the plugin did not run: stdout %q, stderr %q", stdout, stderr)
			}
		})
	}
}

func writeStartupMarkerFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// TestOriginEnvCarriesTheMachineAddress proves the machine's address
// reaches the origin. An origin that reaches the machine directly (the
// ssh one) has no other way to learn it: the address is in the machine
// entry, not in the origin settings.
func TestOriginEnvCarriesTheMachineAddress(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &config.Doc{Dir: dir}
	inst := config.Origin{Type: "ssh", Settings: map[string]any{"port": "2222"}}

	env, err := originEnv(d, "work1", inst, config.Machine{Address: "user@host"})
	if err != nil {
		t.Fatalf("originEnv: %v", err)
	}
	if got := env["STRATUM_MACHINE_ADDRESS"]; got != "user@host" {
		t.Errorf("STRATUM_MACHINE_ADDRESS = %q, want %q", got, "user@host")
	}
	if got := env["STRATUM_ORIGIN_PORT"]; got != "2222" {
		t.Errorf("STRATUM_ORIGIN_PORT = %q, want %q", got, "2222")
	}

	// A machine with no address has nothing to hand over.
	env, err = originEnv(d, "work1", inst, config.Machine{})
	if err != nil {
		t.Fatalf("originEnv: %v", err)
	}
	if _, ok := env["STRATUM_MACHINE_ADDRESS"]; ok {
		t.Error("STRATUM_MACHINE_ADDRESS was set for a machine with no address")
	}
}
