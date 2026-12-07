// Live status: the same read-only report as Status, plus probes run ON the
// machine. It is opt-in (--live) because it makes remote calls, and it never
// prints a secret value.
//
// A probe is a component's `probe` string - a shell command the component
// declares it is healthy when it exits 0. The kit runs it through the
// origin's exec verb and reports pass/fail. It does not interpret the output.

package status

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// Live returns Status's config-level lines, then probes each selected
// machine's components over its origin.
//
// A machine that cannot be reached is a Problem, not a fatal error: one dead
// host must not hide the state of the others.
func Live(d *config.Doc, host string) (*Report, error) {
	r, err := Status(d, host)
	if err != nil {
		return nil, err
	}

	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		m := d.Config.Machines[name]
		if m.Origin == nil {
			r.Lines = append(r.Lines, "  live    skipped (no origin; ssh machines are not probed)")
			continue
		}
		if err := probeMachine(d, name, m, r); err != nil {
			r.Problems = append(r.Problems, name+": "+err.Error())
		}
	}
	return r, nil
}

// probeMachine runs each component's probe on one machine.
func probeMachine(d *config.Doc, name string, m config.Machine, r *Report) error {
	ordered, err := plan.OrderComponents(d, m.Components)
	if err != nil {
		return err
	}

	script, env, err := originFor(d, m)
	if err != nil {
		return err
	}

	// One reachability check first: if the machine is down, every probe would
	// fail the same way and say nothing useful.
	if code, err := runOrigin(script, []string{"exec", name, "--", "true"}, env); err != nil {
		return fmt.Errorf("unreachable: %w", err)
	} else if code != 0 {
		return fmt.Errorf("unreachable: origin exec exited %d", code)
	}

	for _, compName := range ordered {
		c := d.Components[compName]
		if c == nil || c.Probe == "" {
			continue
		}
		code, err := runOrigin(script, []string{"exec", name, "--", "bash", "-lc", c.Probe}, env)
		if err != nil {
			r.Problems = append(r.Problems, fmt.Sprintf("%s/%s: probe error: %v", name, compName, err))
			continue
		}
		if code == 0 {
			r.Lines = append(r.Lines, fmt.Sprintf("  probe   %s: ok (%s)", compName, c.Probe))
		} else {
			r.Problems = append(r.Problems, fmt.Sprintf("%s/%s: probe failed (%s) exit %d", name, compName, c.Probe, code))
		}
	}
	return nil
}

// originFor resolves the origin adapter script and its environment for a
// machine, without creating a context (status must not mutate anything).
func originFor(d *config.Doc, m config.Machine) (string, map[string]string, error) {
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return "", nil, fmt.Errorf("origin %q is not declared", *m.Origin)
	}
	script := filepath.Join(d.PluginDir("origins", inst.Type), "origin.sh")
	if _, err := os.Stat(script); err != nil {
		return "", nil, fmt.Errorf("origin %s adapter missing: %w", inst.Type, err)
	}

	env := map[string]string{}
	auth, err := loadAuth(d.Dir)
	if err != nil {
		return "", nil, err
	}
	if instAuth, ok := auth.Origins[*m.Origin]; ok {
		for k, v := range instAuth {
			if s, ok := v.(string); ok && s != "" {
				env[strings.ToUpper(inst.Type)+"_"+envKey(k)] = s
			}
		}
	}
	for k, v := range config.MergeOriginSettings(inst, m.OriginSettings) {
		env["STRATUM_ORIGIN_"+envKey(k)] = v
	}
	return script, env, nil
}

// envKey mirrors the apply package's secret-safe env naming.
func envKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '-' || r == '.' || r == ' ':
			b.WriteByte('_')
		case r >= 'a' && r <= 'z':
			b.WriteByte(byte(r - 'a' + 'A'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// runOrigin runs an origin verb and returns its exit code.
func runOrigin(script string, args []string, env map[string]string) (int, error) {
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// A probe must not hang forever on a wedged machine.
	_ = cmd.Start()
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			return 0, nil
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), nil
		}
		return -1, err
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		return -1, fmt.Errorf("timed out after 30s")
	}
}
