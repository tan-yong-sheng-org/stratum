// Interactive access to a machine.
//
// The kit does not speak ssh itself. An origin that can be reached over
// ssh already hands out the ssh_config block for a machine through its
// ssh-config verb - the same block a client link carries. SSH asks for
// that block and returns it, so the caller's own ssh client does the
// connecting. No origin verb is added, and stratum owns no terminal: the
// session belongs to the operator's ssh process and ends with it.

package apply

import (
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// sshConfigTimeout bounds one ssh-config call. It is a query against a
// vendor's control plane, so it is quick or it is broken.
var sshConfigTimeout = 30 * time.Second

// SSHBlock is what an origin hands out for one machine: the ssh_config
// block an ssh client reads, and the Host alias inside it. The alias is
// not always the machine name - an origin may prefix it - so a caller
// connects to Host, not to the name it asked for.
type SSHBlock struct {
	Block string // the ssh_config directives: only the first Host block
	Host  string // the alias inside that block
}

// SSH asks the machine's origin for the ssh_config block of host.
//
// An origin that does not declare the ssh-config verb is refused by
// name: the local origin is one, and a machine reached without ssh has
// no endpoint to hand out.
func SSH(d *config.Doc, host string) (SSHBlock, error) {
	mc, err := machineCtx(d, host, "ssh-config")
	if err != nil {
		return SSHBlock{}, err
	}
	stdout, stderr, code, err := runCaptureSplit(mc.script, []string{"ssh-config", mc.name}, mc.env, sshConfigTimeout)
	if err != nil {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config failed: %w", mc.name, err)
	}
	if code != 0 {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = fmt.Sprintf("exit %d", code)
		}
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config exited %d: %s", mc.name, code, msg)
	}
	block := sshConfigBlock(stdout)
	alias := sshConfigHost(block)
	if alias == "" {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config printed no Host block", mc.name)
	}
	return SSHBlock{Block: block, Host: alias}, nil
}

// sshConfigHost returns the Host alias inside an ssh_config block. The
// alias is the name to connect to, and it is not always the machine
// name: the altare origin prints "altare-<name>", so the block is the
// source of truth rather than the name that was asked for.
func sshConfigHost(block string) string {
	for _, line := range strings.Split(block, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "host") {
			continue
		}
		return fields[1]
	}
	return ""
}
