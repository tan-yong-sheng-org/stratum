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
	"regexp"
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
// no endpoint to hand out. A block that carries a command of its own is
// refused too, and so is a Host alias that ssh would read as an option:
// the block is written into a file ssh reads, so what it holds is what
// the operator's machine would run.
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
	// The block is handed to an ssh client, and ssh runs the command in a
	// ProxyCommand through the shell. The text in it comes from the
	// origin's control plane, so the kit keeps only the directives a
	// plain terminal needs and refuses a block that carries a command.
	safe, err := sshSafeBlock(block)
	if err != nil {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config for %s %w", mc.originType, host, err)
	}
	// A block that leaves the host key unverified is refused too: the
	// session the operator opens would belong to whoever answers. The
	// check runs on the block ssh will read, so it is the directives the
	// kit kept that are read.
	if err := sshHostKeysVerified(safe); err != nil {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config for %s %w", mc.originType, host, err)
	}
	alias := sshConfigHost(safe)
	if alias == "" {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config printed no Host block", mc.name)
	}
	if !sshHostAlias.MatchString(alias) {
		return SSHBlock{}, fmt.Errorf("origin %s ssh-config for %s named a Host alias %q that stratum will not connect to", mc.originType, host, alias)
	}
	return SSHBlock{Block: safe, Host: alias}, nil
}

// sshSafeDirectives are the ssh_config directives the kit is willing to
// write into the config it hands to ssh: what a plain terminal needs,
// and nothing that runs a command, loads another config, opens a tunnel
// or hands the environment to the far side.
var sshSafeDirectives = map[string]bool{
	"host": true, "hostname": true, "user": true, "port": true,
	"identityfile": true, "certificatefile": true, "identitiesonly": true,
	"userknownhostsfile": true, "globalknownhostsfile": true,
	"stricthostkeychecking": true, "updatehostkeys": true,
	"pubkeyauthentication": true, "passwordauthentication": true,
	"preferredauthentications": true, "batchmode": true,
	"connecttimeout": true, "serveraliveinterval": true,
	"serveralivecountmax": true, "compression": true, "loglevel": true,
}

// sshCommandDirectives are the directives the kit refuses. ssh runs a
// ProxyCommand or a LocalCommand through the shell, an Include or a
// Match block loads another config, a forward opens a tunnel, and
// SetEnv hands the environment over. The text in them comes from the
// origin, so the kit will not pass it to a shell on the operator's
// machine: a vendor's control plane answer is not a command the
// operator asked for.
var sshCommandDirectives = map[string]bool{
	"proxycommand": true, "proxyjump": true, "remotecommand": true,
	"localcommand": true, "permitlocalcommand": true, "match": true,
	"include": true, "setenv": true, "sendenv": true,
	"localforward": true, "remoteforward": true, "dynamicforward": true,
	"identityagent": true, "forwardagent": true,
}

// sshSafeBlock rebuilds an origin's block from the directives the kit is
// willing to hand to ssh, and refuses a block that carries one it will
// not. A directive the kit does not know is dropped, the way the client
// link path drops it.
//
// The keyword is read the way ssh reads it, so "ProxyCommand=..." is
// refused as the command it is.
func sshSafeBlock(block string) (string, error) {
	var kept []string
	for _, line := range strings.Split(block, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		d, ok := sshParseLine(trimmed)
		if !ok {
			continue
		}
		if sshCommandDirectives[d.Keyword] {
			return "", fmt.Errorf("carries %q, which stratum does not pass to the ssh client", d.Keyword)
		}
		if !sshSafeDirectives[d.Keyword] {
			continue
		}
		kept = append(kept, trimmed)
	}
	return strings.Join(kept, "\n"), nil
}

// sshHostAlias is what an origin may name a host in an ssh_config block.
// ssh reads the alias as an option when it starts with a dash, and a
// pattern is not a host, so the alias is a plain name and nothing else.
var sshHostAlias = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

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
