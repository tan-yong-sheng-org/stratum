package clientcheck

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/version"
)

// Side values for a preflight check. The zero value is local.
const (
	// SideLocal runs the check on the operator's machine.
	SideLocal = "local"
	// SideRemote runs the check on the target.
	SideRemote = "remote"
)

// Runner runs one read-only shell command on the target machine. It
// returns the command's combined output, its exit code, and a transport
// error when the command could not be run at all (the host is down, the
// exec channel failed, the login shell never started). A non-zero exit
// code is NOT an error: it is the check's answer.
type Runner func(cmd string) (string, int, error)

// RemoteFindings runs the checks a client declares for the remote side
// of a link, through run. It returns the findings in declaration order.
//
// The checks run in ONE remote invocation: a script that runs each check
// and prints a marker around it. One SSH round trip per client keeps
// `status --live` and `apply` from paying a hop per declared check, and
// one transport error then means the whole batch did not run.
//
// A transport error aborts the run and is returned: the target could not
// be asked, so the checks did not run and are unknown rather than
// passed. Callers map the error to the unreachable exit code.
func RemoteFindings(c *config.ClientPlugin, run Runner) ([]Finding, error) {
	checks := remoteChecks(c)
	if len(checks) == 0 {
		return nil, nil
	}
	// A bin that is not a bare command name is refused before it reaches
	// a shell: it is not run at all, and its finding says so.
	var runnable []config.ClientPreflight
	for _, p := range checks {
		if (p.Kind == "binary" || p.Kind == "min_version") && !validCommandName(p.Bin) {
			continue
		}
		runnable = append(runnable, p)
	}
	if len(runnable) == 0 {
		findings := make([]Finding, 0, len(checks))
		for _, p := range checks {
			findings = append(findings, remoteFinding(p, ""))
		}
		return findings, nil
	}
	script, starts, ends := remoteScript(runnable)
	out, _, err := run(script)
	if err != nil {
		return nil, err
	}
	sections := splitRemoteOutput(out, starts, ends)
	// Sections are matched to checks by position, not by ID: a config
	// with duplicate IDs still gets each check's own result.
	findings := make([]Finding, 0, len(checks))
	ri := 0
	for _, p := range checks {
		if (p.Kind == "binary" || p.Kind == "min_version") && !validCommandName(p.Bin) {
			findings = append(findings, remoteFinding(p, ""))
			continue
		}
		findings = append(findings, remoteFinding(p, sections[ri]))
		ri++
	}
	return findings, nil
}

// remoteChecks returns the client's remote checks, in declaration order.
func remoteChecks(c *config.ClientPlugin) []config.ClientPreflight {
	var out []config.ClientPreflight
	for _, p := range c.Preflight {
		if p.Side != SideRemote {
			continue
		}
		out = append(out, p)
	}
	return out
}

// RemotePathExport is the PATH prefix a remote preflight command runs
// under, so a binary the client's remote-link.sh installs into is one the
// checks find too. Callers run checks through a login shell (`bash -lc`),
// which already sources the target's profile; this covers install
// locations the profile does not.
const RemotePathExport = `export PATH="$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH"; `

// remoteNonce is a random token per batch. The markers carry it, so a
// check's own output cannot contain a marker-shaped line that passes
// for the wrapper's record.
func remoteNonce() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// remoteMarker names one check's section in the batch's output. The
// start and end markers are distinct strings, so the sections can be
// told apart, and the end marker carries the check's exit code.
func remoteMarker(nonce string, i int, end bool) string {
	if end {
		return fmt.Sprintf("__stratum_%s_check_%d_end__ rc=", nonce, i)
	}
	return fmt.Sprintf("__stratum_%s_check_%d_start__", nonce, i)
}

// remoteCheckOutputCap is how much of one check's output the batch keeps
// on the target. Every check is bounded before its markers are printed,
// so a noisy check cannot push an earlier check's markers past the
// caller's combined capture limit.
//
// A probe keeps its TAIL, because the cause of a failure is at the end
// of its output. A binary and a min_version check keep their HEAD,
// because that is where the answer is: a `--version` that prints a
// banner before the version still has the version in its head, and a
// local version check reads the head of the output too, so the two
// sides agree on what a version check sees.
func remoteCheckOutputCap(checks int) int {
	const budget = 48 * 1024
	const markerOverhead = 128
	if checks < 1 {
		checks = 1
	}
	c := budget/checks - markerOverhead
	if c > 4096 {
		c = 4096
	}
	if c < probeDetailBytes+64 {
		c = probeDetailBytes + 64
	}
	return c
}

// remoteScript builds the one command that runs every remote check.
//
// Each check's output is bounded on the target and then bracketed by its
// own markers, so its output and exit code can be told apart from the
// others'. Every check runs under `timeout`, so a probe that hangs on
// the target is reported as a failure instead of holding the link or the
// doctor open.
//
// The bounding differs by kind. A probe keeps a tail, through `tail -c`,
// because the cause of a failure is at the end of its output; a binary
// and a min_version check keep a head, through the shell function below,
// because that is where their answer is.
//
// The head is kept in the shell rather than with `head -c` for two
// reasons. `head` closes the pipe as soon as it has its bytes, which
// makes the check's writer die of SIGPIPE and turns a successful check
// into exit 141. And it would add a second binary the target may not
// have, next to the one the tail already needs.
//
// The tail IS a dependency, so the batch checks for it and fails the
// probe explicitly when it is missing: a check whose output could not
// be bounded is a check that did not run, and it must not read as a
// pass.
func remoteScript(checks []config.ClientPreflight) (string, []string, []string) {
	var b strings.Builder
	nonce := remoteNonce()
	starts := make([]string, len(checks))
	ends := make([]string, len(checks))
	perCheck := remoteCheckOutputCap(len(checks))

	// __t_head keeps the first N bytes of a stream. It reads the whole
	// stream and prints only the head, so the writer never meets a
	// closed pipe.
	b.WriteString(`__t_head() { __t_budget=$1; __t_used=0; ` +
		`while IFS= read -r __t_line || [ -n "$__t_line" ]; do ` +
		`__t_len=${#__t_line}; ` +
		`if [ $((__t_used + __t_len + 1)) -gt "$__t_budget" ]; then ` +
		`__t_room=$((__t_budget - __t_used)); ` +
		`if [ "$__t_room" -gt 0 ]; then printf %s "${__t_line:0:$__t_room}"; fi; break; fi; ` +
		`printf '%s\n' "$__t_line"; __t_used=$((__t_used + __t_len + 1)); done; return 0; }; `)

	for i, p := range checks {
		starts[i] = remoteMarker(nonce, i, false)
		ends[i] = remoteMarker(nonce, i, true)
		fmt.Fprintf(&b, "printf '%%s\\n' %s\n", shellQuote(starts[i]))
		if p.Kind == "probe" {
			// The tail is the dependency here, so its absence is named
			// instead of being papered over.
			fmt.Fprintf(&b, "if ! command -v tail >/dev/null 2>&1; then "+
				"printf '%%s\\n' 'tail is not available on the target, the probe output could not be bounded'; "+
				"rc=127; else { %s; } 2>&1 | tail -c %d; "+
				"__t_st=(${PIPESTATUS[@]}); rc=${__t_st[0]}; __t_frame=${__t_st[1]}; "+
				"if [ \"$__t_frame\" != \"0\" ]; then rc=127; fi; fi\n",
				remoteSnippet(p), perCheck)
		} else {
			fmt.Fprintf(&b, "{ %s; } 2>&1 | __t_head %d; "+
				"__t_st=(${PIPESTATUS[@]}); rc=${__t_st[0]}; __t_frame=${__t_st[1]}; "+
				"if [ \"$__t_frame\" != \"0\" ]; then rc=127; fi\n",
				remoteSnippet(p), perCheck)
		}
		fmt.Fprintf(&b, "printf '\\n%%s%%s\\n' %s \"$rc\"\n", shellQuote(ends[i]))
	}
	return b.String(), starts, ends
}

// remoteSnippet is the shell body that runs one check; its exit status
// is the check's answer.
func remoteSnippet(p config.ClientPreflight) string {
	switch p.Kind {
	case "probe":
		return fmt.Sprintf("timeout -k 5 %d bash -c %s",
			remoteProbeSeconds(), shellQuote(p.Command))
	case "binary":
		if !validCommandName(p.Bin) {
			// A bin that is not a bare command name never reaches the
			// shell: the check is refused, not run.
			return "exit 1"
		}
		return fmt.Sprintf("command -v %s", shellQuote(p.Bin))
	case "min_version":
		if !validCommandName(p.Bin) {
			return "exit 1"
		}
		bin := shellQuote(p.Bin)
		return fmt.Sprintf(
			"if command -v %s >/dev/null 2>&1; then "+
				"timeout -k 5 %d %s --version; "+
				"else printf '%%s\\n' %s; exit 127; fi",
			bin, remoteProbeSeconds(), bin, shellQuote(remoteMissingMarker))
	default:
		return "exit 1"
	}
}

// remoteMissingMarker is printed by the min_version check when the
// binary is absent, so a missing binary is told apart from a version
// that could not be read. It is a single line that no real version
// output contains.
const remoteMissingMarker = "__stratum_remote_missing__"

// splitRemoteOutput splits a batch's output into one section per check.
// A check whose end marker is missing did not finish: it gets an empty
// section and the code -1, so it is reported as not answered rather than
// as passed. The end marker is searched from the end of the output, so
// the wrapper's own final record is the one that counts.
func splitRemoteOutput(out string, starts, ends []string) []string {
	sections := make([]string, len(starts))
	lines := strings.Split(out, "\n")
	for i := range starts {
		start := -1
		for j, l := range lines {
			if strings.TrimRight(l, "\r") == starts[i] {
				start = j
				break
			}
		}
		if start < 0 {
			continue
		}
		end := -1
		rc := -1
		for j := len(lines) - 1; j > start; j-- {
			l := strings.TrimRight(lines[j], "\r")
			if !strings.HasPrefix(l, ends[i]) {
				continue
			}
			if code := remoteRC(strings.TrimPrefix(l, ends[i])); code >= 0 {
				end = j
				rc = code
				break
			}
		}
		if end < 0 {
			continue
		}
		sections[i] = fmt.Sprintf("%d\n%s", rc, strings.Join(lines[start+1:end], "\n"))
	}
	return sections
}

// remoteRC reads the exit code out of a check's end marker line.
func remoteRC(s string) int {
	if s == "" {
		return -1
	}
	rc := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return -1
		}
		rc = rc*10 + int(r-'0')
	}
	return rc
}

// remoteFinding turns one check's section of the batch output into a
// finding.
func remoteFinding(p config.ClientPreflight, section string) Finding {
	severity := p.Severity
	if severity == "" {
		severity = Blocking
	}
	f := Finding{ID: p.ID, Kind: p.Kind, Severity: severity, OK: true,
		Failure: p.Failure}
	if f.Kind == "probe" && f.Failure == "" {
		f.Failure = FailureWrongMode
	}

	rc, out := splitSection(section)
	switch p.Kind {
	case "probe":
		if rc == 0 {
			return f
		}
		f.OK = false
		if rc < 0 {
			f.Detail = fmt.Sprintf("probe %q did not answer on the target", p.Command)
		} else {
			f.Detail = fmt.Sprintf("probe %q exited %d on the target: %s", p.Command, rc,
				tail(out, probeDetailBytes))
		}
	case "binary":
		if !validCommandName(p.Bin) {
			f.OK = false
			f.Detail = fmt.Sprintf("%s is not a command name; a bin must be looked up on PATH", p.Bin)
			break
		}
		if rc != 0 {
			f.OK = false
			f.Detail = fmt.Sprintf("%s is not on PATH on the target", p.Bin)
			break
		}
		f.Detail = strings.TrimSpace(out)
	case "min_version":
		if !validCommandName(p.Bin) {
			f.OK = false
			f.Detail = fmt.Sprintf("%s is not a command name; a bin must be looked up on PATH", p.Bin)
			break
		}
		if strings.Contains(out, remoteMissingMarker) {
			f.OK = false
			f.Detail = fmt.Sprintf("%s is not on PATH on the target", p.Bin)
			break
		}
		if rc != 0 {
			f.OK = false
			if rc < 0 {
				f.Detail = fmt.Sprintf("could not read the version of %s on the target", p.Bin)
			} else {
				f.Detail = fmt.Sprintf("could not read the version of %s on the target (exit %d)", p.Bin, rc)
			}
			break
		}
		found, err := version.Parse(out)
		if err != nil {
			f.OK = false
			f.Detail = fmt.Sprintf("could not read a version from %s on the target", p.Bin)
			break
		}
		cmp, cerr := version.Compare(found.String(), p.MinVersion)
		if cerr != nil {
			f.OK = false
			f.Detail = fmt.Sprintf("could not compare %s version %q with required %q",
				p.Bin, found.String(), p.MinVersion)
			break
		}
		if cmp < 0 {
			f.OK = false
			f.Detail = fmt.Sprintf("%s is %s on the target, older than required %s",
				p.Bin, found.String(), p.MinVersion)
			break
		}
		f.Detail = fmt.Sprintf("%s is %s on the target (requires >= %s)",
			p.Bin, found.String(), p.MinVersion)
	default:
		f.OK = false
		f.Detail = fmt.Sprintf("unknown preflight kind %q", p.Kind)
	}
	if !f.OK && p.Reason != "" {
		f.Detail += " (" + p.Reason + ")"
	}
	return f
}

// splitSection splits a check's section into its exit code and its
// output.
func splitSection(section string) (int, string) {
	if section == "" {
		return -1, ""
	}
	parts := strings.SplitN(section, "\n", 2)
	rc := 0
	for _, r := range parts[0] {
		if r < '0' || r > '9' {
			rc = -1
			break
		}
		rc = rc*10 + int(r-'0')
	}
	out := ""
	if len(parts) > 1 {
		out = parts[1]
	}
	return rc, out
}

// remoteProbeSeconds is the per-check bound handed to `timeout` on the
// target, in whole seconds. It mirrors probeTimeout, which bounds the
// same checks when they run locally.
func remoteProbeSeconds() int {
	secs := int(probeTimeout / time.Second)
	if secs < 1 {
		secs = 1
	}
	return secs
}

// validCommandName reports whether s is a bare command name: letters,
// digits and the punctuation real binaries use (. _ + -), with no path
// separator, whitespace or shell metacharacter, and not starting with a
// dash. Anything else is refused before it reaches a shell.
func validCommandName(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '_' || r == '+' || r == '-':
		default:
			return false
		}
	}
	return true
}

// shellQuote quotes s for a POSIX shell: wrap in single quotes and escape
// embedded single quotes as '\”. The result is safe to embed in a
// command line the kit builds.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
