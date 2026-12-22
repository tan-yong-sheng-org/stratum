package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// sshOriginScript is a fake origin that answers the ssh-config verb with
// an ssh_config block. It prints a line that is not a directive, so the
// test proves the block is sanitized, and it fails the way a vendor fails
// when the machine cannot be reached. The other machines answer with a
// block that carries a command, a Host alias that is not a host, or a
// directive the kit does not know.
const sshOriginScript = `#!/usr/bin/env bash
case "$1" in
  ssh-config)
    case "$2" in
      broken)
        echo "vendor: no such machine" >&2
        exit 3
        ;;
      empty)
        exit 0
        ;;
      commanded)
        printf 'Host fake-%s\n' "$2"
        printf '  HostName 10.0.0.1\n'
        printf '  ProxyCommand vendor-cli ssh %s --stdio\n' "$2"
        exit 0
        ;;
      renamed)
        printf 'Host -oProxyCommand=x\n'
        printf '  HostName 10.0.0.1\n'
        exit 0
        ;;
      star)
        printf 'Host *\n'
        printf '  HostName 10.0.0.1\n'
        exit 0
        ;;
      unverified)
        printf 'Host fake-%s\n' "$2"
        printf '  HostName 10.0.0.1\n'
        printf '  User root\n'
        printf '  StrictHostKeyChecking no\n'
        exit 0
        ;;
      extra)
        printf 'Host fake-%s\n' "$2"
        printf '  HostName 10.0.0.1\n'
        printf '  User root\n'
        printf '  CanonicalDomains example.com\n'
        exit 0
        ;;
    esac
    echo "connecting to $2 ..."
    printf 'Host fake-%s\n' "$2"
    printf '  HostName 10.0.0.1\n'
    printf '  User root\n'
    printf '  StrictHostKeyChecking accept-new\n'
    ;;
esac
exit 0
`

// sshDoc builds a document whose machines run on a fake origin that
// answers ssh-config. The plugin declares the verbs it is given, so a
// test can ask for an origin without the verb.
func sshDoc(t *testing.T, verbs ...string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(sshOriginScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	instance := "work1"
	return &config.Doc{
		Dir:    dir,
		KitDir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{
				"box":        {Origin: &instance},
				"broken":     {Origin: &instance},
				"empty":      {Origin: &instance},
				"commanded":  {Origin: &instance},
				"renamed":    {Origin: &instance},
				"star":       {Origin: &instance},
				"extra":      {Origin: &instance},
				"unverified": {Origin: &instance},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
}

// TestSSHReturnsTheBlockAndItsAlias: the block an origin hands out is
// returned as it stands, with the alias the block names - not the machine
// name, which an origin may prefix - and the lines that are not
// ssh_config directives are dropped.
func TestSSHReturnsTheBlockAndItsAlias(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	block, err := SSH(d, "box")
	if err != nil {
		t.Fatalf("SSH failed: %v", err)
	}
	if block.Host != "fake-box" {
		t.Errorf("SSH Host = %q, want %q", block.Host, "fake-box")
	}
	if !strings.Contains(block.Block, "Host fake-box") {
		t.Errorf("SSH Block = %q, want it to hold the Host line", block.Block)
	}
	if !strings.Contains(block.Block, "HostName 10.0.0.1") {
		t.Errorf("SSH Block = %q, want it to hold the directives", block.Block)
	}
	if strings.Contains(block.Block, "connecting to") {
		t.Errorf("SSH Block = %q, want the banner dropped", block.Block)
	}
}

// TestSSHRefusesAnOriginWithoutTheVerb: the local origin has no ssh
// entry point, so the kit says which origin cannot be reached instead of
// calling a script that would fail.
func TestSSHRefusesAnOriginWithoutTheVerb(t *testing.T) {
	d := sshDoc(t, "exec", "list")
	_, err := SSH(d, "box")
	if err == nil {
		t.Fatal("an origin without the ssh-config verb must be refused")
	}
	want := `does not support the "ssh-config" verb`
	if !strings.Contains(err.Error(), want) {
		t.Errorf("SSH error = %q, want it to contain %q", err.Error(), want)
	}
}

// TestSSHFailuresAreReported: a machine the origin cannot reach, and a
// block without a Host line, are each their own error, and the origin's
// own message travels with it.
func TestSSHFailuresAreReported(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	_, err := SSH(d, "broken")
	if err == nil {
		t.Fatal("a failing ssh-config must error")
	}
	if !strings.Contains(err.Error(), "vendor: no such machine") {
		t.Errorf("SSH error = %q, want it to carry the origin's message", err.Error())
	}
	_, err = SSH(d, "empty")
	if err == nil {
		t.Fatal("a block without a Host line must error")
	}
	if !strings.Contains(err.Error(), "no Host block") {
		t.Errorf("SSH error = %q, want it to mention the missing Host block", err.Error())
	}
	_, err = SSH(d, "nope")
	if err == nil {
		t.Fatal("an unknown machine must error")
	}
	if !strings.Contains(err.Error(), "no machine named") {
		t.Errorf("SSH error = %q, want it to name the unknown machine", err.Error())
	}
}

// TestSSHRefusesABlockThatCarriesACommand: ssh runs the command in a
// ProxyCommand through the shell, so a block that carries one is refused
// instead of being written into the config the operator's ssh client
// reads. The text in it comes from the origin, not from the operator.
func TestSSHRefusesABlockThatCarriesACommand(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	_, err := SSH(d, "commanded")
	if err == nil {
		t.Fatal("a block that carries a command must be refused")
	}
	want := `"proxycommand"`
	if !strings.Contains(err.Error(), want) {
		t.Errorf("SSH error = %q, want it to name the directive %q", err.Error(), want)
	}
	if !strings.Contains(err.Error(), "fake") {
		t.Errorf("SSH error = %q, want it to name the origin", err.Error())
	}
}

// TestSSHRefusesAnAliasThatIsNotAHost: ssh reads an alias that starts
// with a dash as an option, and a pattern is not a host, so neither is
// used as the destination.
func TestSSHRefusesAnAliasThatIsNotAHost(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	for _, machine := range []string{"renamed", "star"} {
		_, err := SSH(d, machine)
		if err == nil {
			t.Fatalf("the Host alias of %q must be refused", machine)
		}
		if !strings.Contains(err.Error(), "Host alias") {
			t.Errorf("SSH error = %q, want it to mention the alias", err.Error())
		}
	}
}

// TestSSHDropsADirectiveItDoesNotKnow: a directive that runs no command
// and is not a plain terminal need is dropped, not refused.
func TestSSHDropsADirectiveItDoesNotKnow(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	block, err := SSH(d, "extra")
	if err != nil {
		t.Fatalf("SSH failed: %v", err)
	}
	if !strings.Contains(block.Block, "Host fake-extra") {
		t.Errorf("SSH Block = %q, want it to hold the Host line", block.Block)
	}
	if strings.Contains(block.Block, "CanonicalDomains") {
		t.Errorf("SSH Block = %q, want the unknown directive dropped", block.Block)
	}
}

// TestSSHRefusesABlockThatLeavesTheHostKeyUnverified: the block is handed
// to ssh as the only config ssh reads, so a directive in it decides
// whether the operator's session is checked at all. A block that turns
// the check off is refused by name, before the block reaches ssh.
func TestSSHRefusesABlockThatLeavesTheHostKeyUnverified(t *testing.T) {
	d := sshDoc(t, "ssh-config")
	_, err := SSH(d, "unverified")
	if err == nil {
		t.Fatal("a block that leaves the host key unverified must be refused")
	}
	if !strings.Contains(err.Error(), "stricthostkeychecking") {
		t.Errorf("SSH error = %q, want it to name the directive", err.Error())
	}
	if !strings.Contains(err.Error(), "fake") {
		t.Errorf("SSH error = %q, want it to name the origin", err.Error())
	}
}

// TestSSHHostKeyValues: the kit refuses the values that leave the host
// key unverified and keeps the ones a shipped origin sends. The check
// runs on the block as the origin printed it, so a value written as
// "Keyword=value" is refused too.
func TestSSHHostKeyValues(t *testing.T) {
	refused := []string{
		"  StrictHostKeyChecking no",
		"  StrictHostKeyChecking off",
		"  StrictHostKeyChecking=no",
		"  StrictHostKeyChecking",
		"  UserKnownHostsFile /dev/null",
		"  UserKnownHostsFile none",
		"  GlobalKnownHostsFile /dev/null",
	}
	for _, line := range refused {
		block := "Host fake-box\n  HostName 10.0.0.1\n" + line + "\n"
		if err := sshHostKeysVerified(block); err == nil {
			t.Errorf("a block with %q must be refused", line)
		}
	}

	kept := []string{
		"  StrictHostKeyChecking yes",
		"  StrictHostKeyChecking YES",
		"  StrictHostKeyChecking ask",
		"  StrictHostKeyChecking accept-new",
		"  UserKnownHostsFile /home/op/.ssh/known_hosts",
		"  GlobalKnownHostsFile /etc/ssh/ssh_known_hosts",
		"  IdentityFile /home/op/.ssh/id_ed25519",
		"  # StrictHostKeyChecking no",
	}
	for _, line := range kept {
		block := "Host fake-box\n  HostName 10.0.0.1\n" + line + "\n"
		if err := sshHostKeysVerified(block); err != nil {
			t.Errorf("a block with %q must be kept: %v", line, err)
		}
	}
}
