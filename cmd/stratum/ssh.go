package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

// sshArgs is one parsed `stratum ssh` invocation.
type sshArgs struct {
	Dir   string
	Host  string
	Print bool
	Args  []string // options for ssh itself, after "--"
}

// runSSH opens an interactive session on a machine.
//
// The machine's origin hands out the ssh_config block; the operator's own
// ssh client reads it and owns the session. The block goes into a file of
// its own, readable by its owner only, and that file is removed when ssh
// exits. ssh inherits this process's streams, so the terminal is the
// operator's own tty: stratum is not in the byte path and holds no
// session.
func runSSH(args []string) error {
	a, err := parseSSHArgs(args)
	if err != nil {
		return err
	}
	doc, err := loadValidatedDoc(a.Dir)
	if err != nil {
		return err
	}
	block, err := apply.SSH(doc, a.Host)
	if err != nil {
		return err
	}
	if a.Print {
		if _, err := os.Stdout.WriteString(block.Block + "\n"); err != nil {
			return fmt.Errorf("write the ssh config block: %w", err)
		}
		return nil
	}
	return sshSession(block, a.Args)
}

// sshSession runs the system ssh against the block.
//
// The block lives in a file of its own for the length of the session and
// is removed with it.
func sshSession(block apply.SSHBlock, options []string) error {
	dir, err := os.MkdirTemp("", "stratum-ssh-")
	if err != nil {
		return fmt.Errorf("create a directory for the ssh config: %w", err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte(block.Block+"\n"), 0o600); err != nil {
		return fmt.Errorf("write the ssh config file: %w", err)
	}
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return fmt.Errorf("no ssh client on PATH: %w", err)
	}
	argv := sshArgv(path, block.Host, options)
	cmd := exec.Command(ssh, argv...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code := ee.ExitCode()
			if code < 0 {
				return fmt.Errorf("the ssh session ended without an exit status")
			}
			// No message: ssh's own stderr already says why it ended.
			return exitStatus{Code: code}
		}
		return fmt.Errorf("run ssh: %w", err)
	}
	return nil
}

// sshArgv builds the ssh command line: the config file, then the
// operator's own options, then the destination. The options come before
// the destination because that is where ssh reads its own options from -
// the same word after the destination would be a remote command.
func sshArgv(configPath, host string, options []string) []string {
	argv := append([]string{"-F", configPath}, options...)
	return append(argv, host)
}

// parseSSHArgs reads `[dir] --host NAME [--print] [-- SSH OPTION...]`.
// The first literal `--` ends the flags, and every word after it goes to
// ssh unchanged, even when it starts with a dash.
func parseSSHArgs(args []string) (sshArgs, error) {
	var a sshArgs
	var rest []string
	a.Dir, rest = splitDir(args)
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		if arg == "--" {
			a.Args = rest[i+1:]
			break
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		// value returns the flag's value from "--flag=VALUE" or from the
		// next word. A next word that looks like a flag is refused, so
		// "--host --print" cannot swallow a flag as a machine name.
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if i+1 >= len(rest) || strings.HasPrefix(rest[i+1], "-") {
				return "", fmt.Errorf("%s needs a value", name)
			}
			i++
			return rest[i], nil
		}
		switch name {
		case "--host":
			v, err := value()
			if err != nil {
				return a, err
			}
			if v == "" {
				return a, fmt.Errorf("--host needs a machine name")
			}
			a.Host = v
		case "--print":
			a.Print = true
		default:
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if a.Host == "" {
		return a, fmt.Errorf("ssh needs --host NAME")
	}
	return a, nil
}
