// Starting a command on a machine and keeping its pipes open.
//
// This is the streaming counterpart of ctx.exec: the same origin plugin,
// the same credentials, the same "exec <machine> -- <argv...>" contract.
// The difference is that the caller keeps the pipes, so a session can be
// read while it runs and written to while it lives.

package apply

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// Stream starts argv on the machine and returns the process without
// waiting for it. The caller owns the pipes: set cmd.Stdin, cmd.Stdout and
// cmd.Stderr before calling Start.
//
// The credentials of the origin instance go into the child's environment.
// They never pass through the caller, and never through a page.
func Stream(d *config.Doc, machine string, argv ...string) (*exec.Cmd, error) {
	m, ok := d.Config.Machines[machine]
	if !ok {
		return nil, fmt.Errorf("machine %q is not in the fleet", machine)
	}
	c, err := newCtx(d, machine, m)
	if err != nil {
		return nil, err
	}
	args := append([]string{"exec", machine, "--"}, argv...)
	cmd := exec.Command("bash", append([]string{c.script}, args...)...)
	cmd.Env = os.Environ()
	for k, v := range c.env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	return cmd, nil
}
