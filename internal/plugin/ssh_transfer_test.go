package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The kit calls the transfer verbs with the machine name first
// ("push <name> <local> <remote>"), so the origin must consume it.
// An origin that reads $1 as the source path sends the machine name to
// the far side instead of the file.
//
// The whole argv is asserted, not only the two path operands: scp spells
// the port option -P, while ssh spells it -p, and in scp a lowercase -p
// means "preserve times and modes". Handing scp the ssh flag list turns
// the port into an extra source operand, so the paths still look right
// in the tail of the command line and the transfer is broken.
func TestSshPushAndPullConsumeTheMachineName(t *testing.T) {
	cases := []struct {
		verb     string
		argv     []string
		address  string
		wantArgs []string
	}{
		{
			verb:    "push",
			argv:    []string{"push", "box", "/tmp/local.txt", "/remote/target.txt"},
			address: "user@host",
			wantArgs: []string{
				"-P", "22",
				"-o", "BatchMode=yes",
				"-o", "ConnectTimeout=10",
				"-o", "StrictHostKeyChecking=accept-new",
				"-r", "/tmp/local.txt", "user@host:/remote/target.txt",
			},
		},
		{
			verb:    "pull",
			argv:    []string{"pull", "box", "/remote/source.txt", "/tmp/local.txt"},
			address: "user@host",
			wantArgs: []string{
				"-P", "22",
				"-o", "BatchMode=yes",
				"-o", "ConnectTimeout=10",
				"-o", "StrictHostKeyChecking=accept-new",
				"-r", "user@host:/remote/source.txt", "/tmp/local.txt",
			},
		},
		{
			// A non-default port has to reach scp as well, or the
			// transfer lands on port 22 and fails there.
			verb:    "push",
			argv:    []string{"push", "box", "/tmp/local.txt", "/remote/target.txt"},
			address: "user@host:2222",
			wantArgs: []string{
				"-P", "2222",
				"-o", "BatchMode=yes",
				"-o", "ConnectTimeout=10",
				"-o", "StrictHostKeyChecking=accept-new",
				"-r", "/tmp/local.txt", "user@host:/remote/target.txt",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.verb+"/"+tc.address, func(t *testing.T) {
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
				"STRATUM_MACHINE_ADDRESS="+tc.address,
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
			if !slices.Equal(args, tc.wantArgs) {
				t.Fatalf("ssh origin %s built the wrong scp command:\n got %v\nwant %v", tc.verb, args, tc.wantArgs)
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
