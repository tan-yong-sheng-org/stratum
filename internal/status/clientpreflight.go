package status

import (
	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The remote side of a client's preflight checks, reported by
// `stratum status --live`.
//
// A client declares what the TARGET needs for the link to work: a
// runtime that must be on PATH, at a version at least some minimum. The
// checks are read-only, so they run here next to the component probes,
// and a failing one is a named problem instead of a surprise inside a
// shell script at link time.

// clientRemoteProbes runs the remote preflight checks of every client the
// machine links, and reports one probe per check.
func clientRemoteProbes(d *config.Doc, script, name string, env map[string]string, m config.Machine) []Probe {
	var out []Probe
	for _, clientName := range m.Clients {
		c := d.Clients[clientName]
		if c == nil {
			continue
		}
		findings := clientcheck.RemoteFindings(c, func(cmd string) (string, int) {
			out, code, err := runOriginCapture(script, []string{"exec", name, "--", "bash", "-lc", cmd}, env)
			if err != nil {
				return "", 1
			}
			return out, code
		})
		for _, f := range findings {
			out = append(out, Probe{
				Component: clientName + " preflight " + f.ID,
				OK:        f.OK,
				Command:   f.Detail,
				// A warning check that fails reports a degraded
				// capability, not a broken machine: the host is up
				// and everything on it works, it just cannot do one
				// extra thing.
				Advisory: !f.OK && !f.Blocking(),
			})
		}
	}
	return out
}
