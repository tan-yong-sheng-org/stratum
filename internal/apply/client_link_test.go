package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestHerdrAppLinkUsesMachineName proves the herdr-app client gives each
// host its own Herdr machine name.
//
// Herdr keeps one flat namespace of machine names, and link.sh removes any
// machine already holding the name before adding its own. A shared default
// label therefore means every link replaces the previous one, and a fleet
// of N hosts ends up with a single Herdr entry. The script must fall back
// to the machine name the kit passes as $4.
func TestHerdrAppLinkUsesMachineName(t *testing.T) {
	script := findKitScript(t, "clients", "herdr-app", "link.sh")

	for _, tc := range []struct {
		name    string
		label   string
		machine string
		want    string
	}{
		{name: "machine name when no label given", machine: "work3", want: "work3"},
		{name: "explicit label wins", label: "my-host", machine: "work3", want: "my-host"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			registry := filepath.Join(dir, "machines.json")
			// A stub `hc` that records every machine it is asked to add, and
			// answers `machine ls` with the registry so far.
			hc := filepath.Join(dir, "hc")
			stub := "#!/usr/bin/env bash\n" +
				"REG=" + registry + "\n" +
				"case \"$1\" in\n" +
				"  machine)\n" +
				"    case \"$2\" in\n" +
				"      ls) cat \"$REG\" 2>/dev/null || echo '{\"machines\":[]}' ;;\n" +
				"      add)\n" +
				"        name=\"\"; target=\"\"\n" +
				"        while [ $# -gt 0 ]; do\n" +
				"          case \"$1\" in --name) name=\"$2\"; shift 2;; --via) target=\"$2\"; shift 2;; *) shift;; esac\n" +
				"        done\n" +
				"        echo \"ADD $name $target\" >> " + filepath.Join(dir, "calls.log") + "\n" +
				"        exit 0 ;;\n" +
				"    esac ;;\n" +
				"esac\n" +
				"exit 0\n"
			if err := os.WriteFile(hc, []byte(stub), 0o755); err != nil {
				t.Fatal(err)
			}

			sshBlock := "Host instabox-work3\n  User user\n"

			// The script reads the ssh config from its own state dir, so the
			// block is written there by the script itself. Feed one in.
			cmd := exec.Command("bash", script,
				"full-access", tc.label, sshBlock, tc.machine)
			// The script prepends "$HOME/.local/bin" to PATH, so a real hc
			// there would win. Point HOME at the temp dir so only the stub
			// is reachable.
			cmd.Env = append(os.Environ(),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"HOME="+dir,
				"STRATUM_STATE_DIR="+dir,
			)
			cmd.Stdin = strings.NewReader("HC_READY: 0.1.23\n")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("link.sh failed: %v: %s", err, out)
			}

			calls, err := os.ReadFile(filepath.Join(dir, "calls.log"))
			if err != nil {
				t.Fatalf("no machine was added: %v: %s", err, out)
			}
			if !strings.Contains(string(calls), "ADD "+tc.want+" ") {
				t.Fatalf("expected a machine named %q, got %q", tc.want, strings.TrimSpace(string(calls)))
			}
			// The SSH config file is per-label, so a shared label would make
			// two hosts fight over one file.
			if _, err := os.Stat(filepath.Join(dir, "client-ssh", tc.want+".config")); err != nil {
				t.Fatalf("expected an ssh config named after the label: %v", err)
			}
		})
	}
}

// findKitScript locates a script in the kit directory of this repository.
func findKitScript(t *testing.T, parts ...string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// Walk up to the repository root (the directory holding go.mod).
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Skip("repository root not found")
		}
		dir = parent
	}
	p := filepath.Join(append([]string{dir, "config"}, parts...)...)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("kit script not found at %s: %v", p, err)
	}
	return p
}
