package clientcheck

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/version"
)

// The remote side of a preflight check.
//
// A client pairs a machine by running a CLI ON the target: t3's
// remote-link.sh needs `t3` on the host, orca's needs `orca-ide`. When
// the CLI is missing or too old, the link fails inside the shell script
// after the kit has already pushed files and started the pairing flow.
//
// A remote check runs the same two questions the local check asks - is the
// binary there, and is it new enough - on the target, before the link
// script runs. It is read-only: it looks a binary up and asks it for its
// version. Nothing here starts a service or mints a token.

// Runner runs a read-only shell command on the target and returns what it
// printed and the exit code. It is the seam that keeps this package free
// of the origin transport.
type Runner func(cmd string) (string, int)

// RemoteFindings runs the checks a client declares for the remote side
// and returns one finding per check, in declaration order.
//
// A client that declares no remote check returns nil, which callers read
// as "nothing to check" rather than "all passed".
func RemoteFindings(c *config.ClientPlugin, run Runner) []Finding {
	var out []Finding
	for _, p := range c.Preflight {
		if p.Side != SideRemote {
			continue
		}
		out = append(out, remoteOne(p, run))
	}
	return out
}

// Side names where a check runs.
const (
	// SideLocal runs the check on the operator's machine.
	SideLocal = "local"
	// SideRemote runs the check on the target.
	SideRemote = "remote"
)

func remoteOne(p config.ClientPreflight, run Runner) Finding {
	severity := p.Severity
	if severity == "" {
		severity = Blocking
	}
	f := Finding{ID: p.ID, Kind: p.Kind, Severity: severity, OK: true}

	if p.Kind == "probe" {
		return remoteProbe(p, f, run)
	}

	// The same rule as the local check: a bin is a NAME to look up on
	// PATH, not a path to run. A value carrying a separator would let
	// a plugin name any file on the target and have it executed.
	if p.Bin == "" || strings.ContainsRune(p.Bin, '/') || strings.ContainsRune(p.Bin, '\\') {
		f.OK = false
		f.Detail = fmt.Sprintf("%q is not a command name; a bin must be looked up on PATH", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}

	// The lookup runs in a login shell, so the PATH the install scripts
	// export is in effect - the same PATH the link script will see.
	out, code := run("command -v " + p.Bin + " >/dev/null 2>&1")
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is not on PATH on the target", p.Bin)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	if p.Kind == "binary" {
		f.Detail = strings.TrimSpace(out)
		return f
	}

	// min_version: ask the binary and compare, with the same grammar
	// the local check uses.
	out, code = run(p.Bin + " --version")
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s on the target: exited %d", p.Bin, code)
		return f
	}
	found, err := version.Parse(out)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not read the version of %s on the target: %v", p.Bin, err)
		return f
	}
	cmp, err := version.Compare(found.String(), p.MinVersion)
	if err != nil {
		f.OK = false
		f.Detail = fmt.Sprintf("could not compare %s version %q with required %q", p.Bin,
			found.String(), p.MinVersion)
		return f
	}
	if cmp < 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("%s is %s on the target, older than required %s", p.Bin, found.String(), p.MinVersion)
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("%s is %s on the target (requires >= %s)", p.Bin, found.String(), p.MinVersion)
	return f
}

// remoteProbe runs a declared read-only command on the target. It passes
// when the command exits 0; the command's own test decides what "ready"
// means (a service active, an address reachable, a flag the CLI supports).
// The command runs through the runner's login shell, so it sees the PATH
// the install scripts export.
func remoteProbe(p config.ClientPreflight, f Finding, run Runner) Finding {
	f.Failure = p.Failure
	if f.Failure == "" {
		f.Failure = FailureWrongMode
	}
	out, code := run(p.Command)
	if code != 0 {
		f.OK = false
		f.Detail = fmt.Sprintf("probe %q exited %d on the target: %s", p.Command, code, tail(out, probeDetailBytes))
		if p.Reason != "" {
			f.Detail += " (" + p.Reason + ")"
		}
		return f
	}
	f.Detail = fmt.Sprintf("probe %q passed on the target", p.Command)
	return f
}
