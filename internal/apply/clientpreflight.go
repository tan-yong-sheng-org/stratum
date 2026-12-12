package apply

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// checkClientPreflight runs the checks a client declares for the LOCAL
// side and reports each one. A blocking failure is returned as an error
// naming every failure, so one run says what is wrong instead of stopping
// at the first; a warning is printed and the link continues.
//
// It runs before pushClient, so a client whose binary is missing or too
// old is refused before anything is written on the target and before the
// link script can spend a pairing code.
func checkClientPreflight(c *config.ClientPlugin) error {
	return reportPreflight(c.Name, clientcheck.Check(c))
}

// checkClientRemotePreflight runs the checks a client declares for the
// REMOTE side, on the target.
//
// It runs before pushClient too, so a host that is missing the runtime
// the link script needs is refused before anything is written there and
// before a pairing token is minted. The checks are read-only: they look
// a binary up on PATH and ask it for its version.
func checkClientRemotePreflight(mc *ctx, c *config.ClientPlugin) error {
	remote := false
	for _, p := range c.Preflight {
		if p.Side == clientcheck.SideRemote {
			remote = true
			break
		}
	}
	if !remote {
		return nil
	}

	// Reachability first. A host that cannot run `true` is unreachable,
	// and an unreachable host is not a failed check: the checks did not
	// run. It gets its own exit code and is never read as a pass or as a
	// missing binary.
	if _, code, err := mc.captureOutput("true"); err != nil {
		return clientcheck.Unreachable(c.Name, err)
	} else if code != 0 {
		return clientcheck.Unreachable(c.Name, fmt.Errorf("origin exec exited %d", code))
	}

	// A transport failure after the reachability probe is the same
	// outcome: the checks did not run. It is recorded once and turned
	// into the unreachable code, so it can never read as a missing
	// binary or as a pass.
	var transport error
	findings := clientcheck.RemoteFindings(c, func(cmd string) (string, int) {
		if transport != nil {
			return "", 1
		}
		out, code, err := mc.captureOutput(cmd)
		if err != nil {
			transport = err
			return "", 1
		}
		return out, code
	})
	if transport != nil {
		fmt.Printf("[preflight] SKIPPED %s: target unreachable: %v\n", c.Name, transport)
		return clientcheck.Unreachable(c.Name, transport)
	}
	return reportPreflight(c.Name, findings)
}

// reportPreflight prints each finding and returns an error naming every
// blocking failure.
func reportPreflight(client string, findings []clientcheck.Finding) error {
	if len(findings) == 0 {
		return nil
	}
	for _, f := range findings {
		state := "ok"
		if !f.OK {
			state = "FAIL"
			if !f.Blocking() {
				state = "WARN"
			}
		}
		fmt.Printf("[preflight] %s %s: %s\n", state, f.ID, f.Detail)
	}
	return clientcheck.FromFindings(client, findings)
}
