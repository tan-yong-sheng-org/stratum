package plugin

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/remoteexec"
)

// The exec verb joins argv into one shell string that the REMOTE shell
// re-parses. The remote shell may be a POSIX sh (dash), which does not
// understand bash's $'...' ANSI-C quoting that printf %q emits for control
// characters. These tests run the real origin scripts with a shim on PATH,
// take the joined command they produce, and run it through sh to prove the
// argv arrives intact - including a multiline argument and an argument
// with a single quote, inside the issue #109 loader-clearing program.

// sq returns s as a POSIX single-quoted shell word.
func sq(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// joinProbeArgv is the argv shape the kit sends for a shell-parsed origin,
// built by the same remoteexec.Argv the kit calls: the @program@ marker
// plus the program that turns on POSIX mode, unsets the loader variables
// and execs bash running a script that prints its own arguments, one per
// line.
func joinProbeArgv(originType string) []string {
	hostile := []string{
		"it's", "multi\nline", "a b", "", "dollar$HOME", "star*",
		"~tilde", "semi;colon", "back`tick", `quote"'mix`,
	}
	words := make([]string, 0, len(hostile))
	for _, h := range hostile {
		words = append(words, sq(h))
	}
	script := "printf '%s\\n' " + strings.Join(words, " ")
	return remoteexec.Argv(originType, script)
}

// joinProbeWant is the output the probe script prints when every argument
// survives the join and the POSIX sh re-parse unchanged.
const joinProbeWant = `it's
multi
line
a b

dollar$HOME
star*
~tilde
semi;colon
back` + "`" + `tick
quote"'mix
`

func originScript(t *testing.T, elem ...string) string {
	t.Helper()
	script, err := filepath.Abs(filepath.Join(append([]string{"../../config/origins"}, elem...)...))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Skipf("origin script not present: %v", err)
	}
	return script
}

// runThroughSh runs a joined command string through sh and returns its
// stdout. sh is dash on the test host, the POSIX shell the quoting must
// survive.
func runThroughSh(t *testing.T, joined string) string {
	t.Helper()
	cmd := exec.Command("sh", "-c", joined)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sh -c <joined> failed: %v\njoined=%q\nout=%s", err, joined, out)
	}
	return string(out)
}

func TestSshExecJoinSurvivesPosixSh(t *testing.T) {
	dir := t.TempDir()
	capture := filepath.Join(dir, "cmd.txt")
	// The fake ssh records the remote command string it was handed: the
	// last argument of the ssh invocation.
	shim := `#!/usr/bin/env bash
printf '%s' "${@: -1}" > "$SSH_CAPTURE"
`
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	script := originScript(t, "ssh", "origin.sh")

	argv := append([]string{"exec", "box", "--"}, joinProbeArgv("ssh")...)
	cmd := exec.Command("bash", append([]string{script}, argv...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"STRATUM_MACHINE_ADDRESS=box",
		"SSH_CAPTURE="+capture,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ssh origin exec failed: %v\n%s", err, out)
	}

	b, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("fake ssh captured nothing: %v", err)
	}
	joined := string(b)
	// The origin must consume the @program@ marker and send the program
	// verbatim: it leads with the POSIX-mode assignment and the unset of
	// the loader variables, with no eval word and no @program@ left.
	if !strings.HasPrefix(joined, "POSIXLY_CORRECT=1; unset LD_ASSUME_KERNEL") {
		t.Fatalf("joined command does not lead with the loader-clearing program: %q", joined)
	}
	if strings.Contains(joined, "@program@") || strings.Contains(joined, "\neval ") {
		t.Fatalf("joined command still carries the marker or an eval word: %q", joined)
	}
	if !strings.Contains(joined, "; exec 'bash' '--noprofile' '--norc' '-p' '-c'") {
		t.Fatalf("joined command does not carry the issue #109 exec program: %q", joined)
	}
	if strings.Contains(joined, "$'") {
		t.Fatalf("joined command contains bash ANSI-C quoting a POSIX sh cannot parse: %q", joined)
	}
	if got := runThroughSh(t, joined); got != joinProbeWant {
		t.Fatalf("argv did not survive the join:\ngot  %q\nwant %q", got, joinProbeWant)
	}
}

func TestInstaboxExecJoinSurvivesPosixSh(t *testing.T) {
	dir := t.TempDir()
	capture := filepath.Join(dir, "body.json")
	// The fake curl records the --data body and answers the exec endpoint
	// with a successful empty result.
	shim := `#!/usr/bin/env bash
out=""
prev=""
data=""
for a in "$@"; do
  case "$prev" in
    -o) out="$a" ;;
    --data) data="$a" ;;
  esac
  prev="$a"
done
printf '%s' "$data" > "$CURL_CAPTURE"
printf '%s' '{"stdout":"","stderr":"","exitCode":0}' > "$out"
printf '200'
`
	if err := os.WriteFile(filepath.Join(dir, "curl"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	script := originScript(t, "instabox", "origin.sh")

	argv := append([]string{"exec", "box", "--"}, joinProbeArgv("instabox")...)
	cmd := exec.Command("bash", append([]string{script}, argv...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"INSTABOX_API_KEY=test-key",
		"STRATUM_ORIGIN_API_URL=http://127.0.0.1:1",
		"CURL_CAPTURE="+capture,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("instabox origin exec failed: %v\n%s", err, out)
	}

	b, err := os.ReadFile(capture)
	if err != nil {
		t.Fatalf("fake curl captured nothing: %v", err)
	}
	var body struct {
		Cmd string `json:"cmd"`
	}
	if err := json.Unmarshal(b, &body); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, b)
	}
	joined := body.Cmd
	if !strings.HasPrefix(joined, "POSIXLY_CORRECT=1; unset LD_ASSUME_KERNEL") {
		t.Fatalf("cmd does not lead with the loader-clearing program: %q", joined)
	}
	if strings.Contains(joined, "@program@") {
		t.Fatalf("cmd still carries the marker: %q", joined)
	}
	if !strings.Contains(joined, "; exec 'bash' '--noprofile' '--norc' '-p' '-c'") {
		t.Fatalf("cmd does not carry the issue #109 exec program: %q", joined)
	}
	if strings.Contains(joined, "$'") {
		t.Fatalf("cmd contains bash ANSI-C quoting a POSIX sh cannot parse: %q", joined)
	}
	if got := runThroughSh(t, joined); got != joinProbeWant {
		t.Fatalf("argv did not survive the join:\ngot  %q\nwant %q", got, joinProbeWant)
	}
}

// The altare origin reaches machines through `altr ssh <name> <command>`,
// so it has the same two obligations as the ssh origin: a @program@ argv
// is sent verbatim as one argument, and any other argv is joined into one
// POSIX-quoted command instead of being handed to the remote shell word by
// word.
func TestAltareExecSendsProgramVerbatimAndJoinsQuoted(t *testing.T) {
	dir := t.TempDir()
	capture := filepath.Join(dir, "args.txt")
	// The fake altr records every argument it receives, NUL-separated so
	// a program containing newlines stays one argument.
	shim := `#!/usr/bin/env bash
printf '%s\0' "$@" > "$ALTR_CAPTURE"
`
	if err := os.WriteFile(filepath.Join(dir, "altr"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	script := originScript(t, "altare", "origin.sh")

	run := func(argv ...string) ([]byte, error) {
		cmd := exec.Command("bash", append([]string{script}, argv...)...)
		cmd.Env = append(os.Environ(),
			"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
			"ALTR_CAPTURE="+capture,
			// Pin the cli and clear a host team so the recorded argv is
			// exactly ssh <name> <command> regardless of the host shell.
			"STRATUM_ORIGIN_CLI=altr",
			"STRATUM_ORIGIN_TEAM=",
		)
		return cmd.CombinedOutput()
	}

	t.Run("program verbatim", func(t *testing.T) {
		argv := append([]string{"exec", "box", "--"}, joinProbeArgv("altare")...)
		if out, err := run(argv...); err != nil {
			t.Fatalf("altare origin exec failed: %v\n%s", err, out)
		}
		b, err := os.ReadFile(capture)
		if err != nil {
			t.Fatalf("fake altr captured nothing: %v", err)
		}
		lines := strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
		if len(lines) != 3 || lines[0] != "ssh" || lines[1] != "box" {
			t.Fatalf("altr argv = %q, want ssh box <program>", lines)
		}
		if got := lines[2]; got != joinProbeArgv("altare")[1] {
			t.Fatalf("program not sent verbatim:\ngot  %q\nwant %q", got, joinProbeArgv("altare")[1])
		}
		if got := runThroughSh(t, lines[2]); got != joinProbeWant {
			t.Fatalf("program did not survive the join:\ngot  %q\nwant %q", got, joinProbeWant)
		}
	})

	t.Run("plain argv joined", func(t *testing.T) {
		out, err := run("exec", "box", "--", "echo", "a b", "it's")
		if err != nil {
			t.Fatalf("altare origin exec failed: %v\n%s", err, out)
		}
		b, err := os.ReadFile(capture)
		if err != nil {
			t.Fatalf("fake altr captured nothing: %v", err)
		}
		lines := strings.Split(strings.TrimSuffix(string(b), "\x00"), "\x00")
		if len(lines) != 3 {
			t.Fatalf("altr argv = %q, want ssh box <joined command>", lines)
		}
		if got := runThroughSh(t, lines[2]); got != "a b it's\n" {
			t.Fatalf("plain argv did not survive the join: got %q", got)
		}
	})

	t.Run("program with extra args fails", func(t *testing.T) {
		out, err := run("exec", "box", "--", "@program@", "program", "extra")
		if err == nil {
			t.Fatalf("expected failure for @program@ with extra args, got success:\n%s", out)
		}
		if !strings.Contains(string(out), "exactly one program argument") {
			t.Fatalf("failure does not name the marker contract: %s", out)
		}
	})
}
