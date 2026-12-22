package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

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
// is removed with it. A signal that reaches stratum is passed on to ssh
// and then waited for, so the file is removed however the session ends.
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
	cmd := exec.Command(ssh, sshArgv(path, block.Host, options)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// A terminal sends a signal to the whole foreground group, so ssh
	// sees it as well. stratum catches it, passes it on and waits, so
	// the config file is removed and the exit status is ssh's.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigs)
	done := make(chan struct{})
	go func() {
		select {
		case sig := <-sigs:
			if cmd.Process != nil {
				_ = cmd.Process.Signal(sig)
			}
		case <-done:
		}
	}()
	err = cmd.Run()
	close(done)
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code := ee.ExitCode()
			if code < 0 {
				// ssh was killed by a signal. A shell reports that as
				// 128 plus the signal number.
				if sig, ok := sshExitSignal(ee); ok {
					return exitStatus{Code: 128 + int(sig)}
				}
				return fmt.Errorf("the ssh session ended without an exit status")
			}
			// No message: ssh's own stderr already says why it ended.
			return exitStatus{Code: code}
		}
		return fmt.Errorf("run ssh: %w", err)
	}
	return nil
}

// sshExitSignal reports the signal that killed the ssh process.
func sshExitSignal(ee *exec.ExitError) (syscall.Signal, bool) {
	ws, ok := ee.Sys().(syscall.WaitStatus)
	if !ok || !ws.Signaled() {
		return 0, false
	}
	return ws.Signal(), true
}

// sshArgv builds the ssh command line: the config file, then the
// operator's own options, then the destination. The options come before
// the destination because that is where ssh reads its own options from -
// the same word after the destination would be a remote command.
func sshArgv(configPath, host string, options []string) []string {
	argv := append([]string{"-F", configPath}, options...)
	return append(argv, host)
}

// sshValueOptions are the ssh options that take a value of their own, so
// the word after one of them is a value and not a destination. An option
// ssh has and this table does not know is refused with its value, which
// is the safe way to be wrong.
var sshValueOptions = map[string]bool{
	"-b": true, "-c": true, "-e": true, "-E": true, "-F": true, "-I": true,
	"-i": true, "-J": true, "-L": true, "-l": true, "-m": true, "-o": true,
	"-p": true, "-Q": true, "-R": true, "-S": true, "-w": true, "-W": true,
}

// sshOptionsOnly refuses a word that ssh would read as its destination.
//
// ssh takes the first word that is not an option as the destination, so a
// bare word after "--" would take the machine's place and the machine
// would become a remote command. Only ssh options are passed on.
func sshOptionsOnly(options []string) error {
	for i := 0; i < len(options); i++ {
		arg := options[i]
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if i > 0 && sshValueOptions[options[i-1]] {
			continue
		}
		return fmt.Errorf("the argument %q after -- would be the ssh destination; stratum passes only ssh options after --", arg)
	}
	return nil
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
			if hasInline {
				return a, fmt.Errorf("--print takes no value")
			}
			a.Print = true
		default:
			return a, fmt.Errorf("unexpected argument %q", arg)
		}
	}
	if a.Host == "" {
		return a, fmt.Errorf("ssh needs --host NAME")
	}
	if err := sshOptionsOnly(a.Args); err != nil {
		return a, err
	}
	return a, nil
}
