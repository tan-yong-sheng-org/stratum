package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The kit calls the transfer verbs with the machine name first
// ("push <name> <local> <remote>"), so the origin must consume it.
// An origin that reads $1 as the source path sends the machine name to
// the far side instead of the file.
func TestSshPushAndPullConsumeTheMachineName(t *testing.T) {
	cases := []struct {
		verb    string
		argv    []string
		wantIn  string
		wantOut string
	}{
		{
			verb:    "push",
			argv:    []string{"push", "box", "/tmp/local.txt", "/remote/target.txt"},
			wantIn:  "/tmp/local.txt",
			wantOut: "user@host:/remote/target.txt",
		},
		{
			verb:    "pull",
			argv:    []string{"pull", "box", "/remote/source.txt", "/tmp/local.txt"},
			wantIn:  "user@host:/remote/source.txt",
			wantOut: "/tmp/local.txt",
		},
	}
	for _, tc := range cases {
		t.Run(tc.verb, func(t *testing.T) {
			dir := t.TempDir()
			capture := filepath.Join(dir, "scp.txt")
			// The fake scp records the arguments it was handed, one per
			// line, so the test can see which path went where.
			shim := `#!/usr/bin/env bash
printf '%s\n' "$@" > "$SCP_CAPTURE"
`
			if err := os.WriteFile(filepath.Join(dir, "scp"), []byte(shim), 0o755); err != nil {
				t.Fatal(err)
			}
			script := originScript(t, "ssh", "origin.sh")

			cmd := exec.Command("bash", append([]string{script}, tc.argv...)...)
			cmd.Env = append(startupFreeEnv(os.Environ()),
				"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
				"STRATUM_MACHINE_ADDRESS=user@host",
				"SCP_CAPTURE="+capture,
			)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("ssh origin %s failed: %v\n%s", tc.verb, err, out)
			}

			b, err := os.ReadFile(capture)
			if err != nil {
				t.Fatalf("fake scp captured nothing: %v", err)
			}
			args := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
			if len(args) < 2 {
				t.Fatalf("fake scp got too few arguments: %v", args)
			}
			gotIn, gotOut := args[len(args)-2], args[len(args)-1]
			if gotIn != tc.wantIn {
				t.Fatalf("ssh origin %s sent the wrong source: got %q, want %q", tc.verb, gotIn, tc.wantIn)
			}
			if gotOut != tc.wantOut {
				t.Fatalf("ssh origin %s sent the wrong destination: got %q, want %q", tc.verb, gotOut, tc.wantOut)
			}
			for _, a := range args {
				if a == "box" {
					t.Fatalf("ssh origin %s left the machine name in the scp arguments: %v", tc.verb, args)
				}
			}
		})
	}
}

// startupFreeEnv drops the variables that make a shell run a startup file
// of its own. BASH_ENV is sourced by bash before the first instruction of
// the script it was asked to run, and ENV by the POSIX shells, so a
// variable left in the environment of a test would decide what the origin
// script does and the test would be measuring the caller's shell instead
// of the origin. The kit strips the same two for the same reason.
func startupFreeEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		switch {
		case strings.HasPrefix(kv, "BASH_ENV="), strings.HasPrefix(kv, "ENV="):
			continue
		}
		out = append(out, kv)
	}
	return out
}
