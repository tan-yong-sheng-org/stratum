package clientcheck

import (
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
// A transport error aborts the run and is returned with the findings
// gathered so far: the target could not be asked, so the checks that did
// not run are unknown rather than passed. Callers map the error to the
// unreachable exit code.
func RemoteFindings(c *config.ClientPlugin, run Runner) ([]Finding, error) {
	var out []Finding
	for _, p := range c.Preflight {
		if p.Side != SideRemote {
			continue
		}
		f, err := remoteOne(p, run)
		if err != nil {
			return out, err
		}
		out = append(out, f)
	}
	return out, nil
}

// RemotePathExport is the PATH prefix a remote preflight command runs
// under, so a binary the client's remote-link.sh installs into is one the
// checks find too. Callers run checks through a login shell (`bash -lc`),
// which already sources the target's profile; this covers install
// locations the profile does not.
const RemotePathExport = `export PATH="$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH"; `

// remoteMissingMarker is printed by the min_version probe when the binary
// is absent, so a missing binary is told apart from a version that could
// not be read. It is a single line that no real version output contains.
const remoteMissingMarker = "__stratum_remote_missing__"

func remoteOne(p config.ClientPreflight, run Runner) (Finding, error) {
	severity := p.Severity
	if severity == "" {
		severity = Blocking
	}
	f := Finding{ID: p.ID, Kind: p.Kind, Severity: severity, OK: true,
		Failure: p.Failure}

	switch p.Kind {
	case "probe":
		return remoteProbe(p, f, run)
	case "binary":
		return remoteBinary(p, f, run)
	case "min_version":
		return remoteMinVersion(p, f, run)
	default:
		f.OK = false
		f.Detail = fmt.Sprintf("unknown preflight kind %q", p.Kind)
		return f, nil
	}
}

// remoteProbe runs a declared read-only command on the target. The
// command runs under `timeout` so a probe that hangs is reported as a
// failure instead of holding the link or the doctor open, and its output
// is capped by the caller's capture.
func remoteProbe(p config.ClientPreflight, f Finding, run Runner) (Finding, error) {
	if f.Failure == "" {
		f.Failure = FailureWrongMode
	}
	cmd := fmt.Sprintf("timeout -k 5 %d bash -c %s",
		remoteProbeSeconds(), shellQuote(p.Command))
	out, code, err := run(cmd)
	if err != nil {
		return f, err
	}
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("probe %q exited %d on the target: %s", p.Command, code,
			tail(out, probeDetailBytes))
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
	}
	return f, nil
}

// remoteBinary checks that the binary is on the target's PATH and records
// where it was found. `command -v` prints the resolved path, which the
// finding keeps as its detail.
func remoteBinary(p config.ClientPreflight, f Finding, run Runner) (Finding, error) {
	if !validCommandName(p.Bin) {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not a command name; a bin must be looked up on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	out, code, err := run(fmt.Sprintf("command -v %s", shellQuote(p.Bin)))
	if err != nil {
		return f, err
	}
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not on PATH on the target", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	f.Detail = strings.TrimSpace(out)
	return f, nil
}

// remoteMinVersion asks the binary for its version on the target and
// compares it with the declared minimum. One round trip does both the
// presence check and the version read: when the binary is missing the
// probe prints remoteMissingMarker and exits 127, which is reported as
// "not on PATH" rather than "could not read a version".
func remoteMinVersion(p config.ClientPreflight, f Finding, run Runner) (Finding, error) {
	if !validCommandName(p.Bin) {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not a command name; a bin must be looked up on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	bin := shellQuote(p.Bin)
	cmd := fmt.Sprintf(
		"command -v %s >/dev/null 2>&1 || { printf '%%s\\n' %s; exit 127; }; "+
			"timeout -k 5 %d %s --version",
		bin, shellQuote(remoteMissingMarker), remoteProbeSeconds(), bin)
	out, code, err := run(cmd)
	if err != nil {
		return f, err
	}
	if strings.Contains(out, remoteMissingMarker) {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not on PATH on the target", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s on the target (exit %d)", p.Bin, code)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	found, err := version.Parse(out)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read a version from %s on the target", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	cmp, err := version.Compare(found.String(), p.MinVersion)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not compare %s version %q with required %q", p.Bin, found.String(), p.MinVersion)
		return f, nil
	}
	if cmp < 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is %s on the target, older than required %s", p.Bin, found.String(), p.MinVersion)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f, nil
	}
	f.Detail = fmt.Sprintf("%s is %s on the target (requires >= %s)", p.Bin, found.String(), p.MinVersion)
	return f, nil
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
