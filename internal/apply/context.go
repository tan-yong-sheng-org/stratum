// Talking to the machine: the remote context and the few verbs the kit
// needs on the far side - make a directory, push a file, run a command,
// capture its output.

package apply

import (
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

type ctx struct {
	d      *config.Doc
	name   string
	m      config.Machine
	script string
	env    map[string]string
}

func newCtx(d *config.Doc, name string, m config.Machine) (*ctx, error) {
	if m.Origin == nil {
		return nil, fmt.Errorf("machine %s has no origin; apply supports origin-backed machines only", name)
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return nil, fmt.Errorf("origin %q is not declared in config.toml [origins]", *m.Origin)
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return nil, err
	}
	env, err := originEnv(d, *m.Origin, inst, m)
	if err != nil {
		return nil, err
	}
	return &ctx{d: d, name: name, m: m, script: script, env: env}, nil
}

func (c *ctx) mkdir(dirs []string) error {
	var quoted []string
	for _, dir := range dirs {
		quoted = append(quoted, "'"+dir+"'")
	}
	return c.exec("mkdir -p "+strings.Join(quoted, " "), nil)
}

func (c *ctx) push(local, remote string) error {
	// The origin's files API is eventually consistent with `mkdir -p`:
	// a push issued right after the mkdir can 404 with missing_parent.
	// The PUT is idempotent, so retry briefly rather than fail the whole
	// apply on a race.
	var code int
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
		_, code, err = runCapture(c.script, []string{"push", c.name, local, remote}, c.env)
		if err == nil && code == 0 {
			return nil
		}
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("origin push exited %d", code)
}

func (c *ctx) exec(cmd string, extraEnv map[string]string) error {
	env := c.env
	if len(extraEnv) > 0 {
		env = map[string]string{}
		for k, v := range c.env {
			env[k] = v
		}
		for k, v := range extraEnv {
			env[k] = v
		}
	}
	args := []string{"exec", c.name, "--", "bash", "-c", cmd}
	out, code, err := runCapture(c.script, args, env)
	if out != "" {
		fmt.Print(out)
		if !strings.HasSuffix(out, "\n") {
			fmt.Println()
		}
	}
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("remote command exited %d", code)
	}
	return nil
}

// capture runs a remote command and returns its combined output.
func (c *ctx) capture(cmd string) (string, error) {
	out, code, err := runCapture(c.script, []string{"exec", c.name, "--", "bash", "-c", cmd}, c.env)
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", fmt.Errorf("remote command exited %d", code)
	}
	return out, nil
}

// probe runs a component's probe command on the machine and reports whether
// it passed, with its output. It uses a login shell so the PATH the install
// scripts export is in effect, matching how the probe is meant to be read.
func (c *ctx) probe(comp *config.Component) (bool, string, error) {
	if comp.Probe == "" {
		return false, "", fmt.Errorf("component %s has no probe", comp.Name)
	}
	cmd := "export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"; " + comp.Probe
	out, code, err := runCapture(c.script, []string{"exec", c.name, "--", "bash", "-lc", cmd}, c.env)
	if err != nil {
		return false, "", err
	}
	return code == 0, out, nil
}

// scratchCleanup removes a scratch directory apply created on the machine.
// It is best effort: callers decide whether failure matters.
func (c *ctx) scratchCleanup(dir string) error {
	return c.exec("rm -rf '"+dir+"'", nil)
}
