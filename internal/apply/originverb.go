// Asking an origin plugin about a machine that already exists.
//
// The apply loop asks an origin to make a machine match the config. The
// web surface asks an origin about a machine that is already there: what
// its screen looks like, who holds it, how to watch it. Both go through
// the same plugin script with the same credentials, so they share one
// runner.

package apply

import (
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// OriginHasVerb says whether the origin plugin that owns a machine
// implements a verb. The kit refuses a verb a plugin does not declare, and
// the surface uses this to say so plainly instead of failing later.
func OriginHasVerb(d *config.Doc, machine, verb string) bool {
	m, ok := d.Config.Machines[machine]
	if !ok || m.Origin == nil {
		return false
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return false
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return false
	}
	return hasVerb(plugin.Verbs, verb)
}

// OriginVerb runs one canonical verb on the origin plugin that owns a
// machine and returns what the plugin printed on stdout.
//
// The account key never leaves this function: it is handed to the plugin
// as an environment variable, and only stdout crosses back. A plugin that
// fails reports on stderr, and that text becomes the error.
func OriginVerb(d *config.Doc, machine, verb string, timeout time.Duration, args ...string) (string, error) {
	m, ok := d.Config.Machines[machine]
	if !ok {
		return "", fmt.Errorf("machine %q is not in the fleet", machine)
	}
	if m.Origin == nil {
		return "", fmt.Errorf("machine %q has no origin to ask", machine)
	}
	inst, ok := d.Config.Origins[*m.Origin]
	if !ok {
		return "", fmt.Errorf("origin %q is not declared in config.toml [origins]", *m.Origin)
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return "", fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	if !hasVerb(plugin.Verbs, verb) {
		return "", fmt.Errorf("origin %s (%s) does not support the %q verb", *m.Origin, inst.Type, verb)
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return "", err
	}
	env, err := originEnv(d, *m.Origin, inst, m)
	if err != nil {
		return "", err
	}
	stdout, stderr, code, err := runCaptureSplit(script, append([]string{verb}, args...), env, timeout)
	if err != nil {
		return "", fmt.Errorf("origin %s: %w", inst.Type, err)
	}
	if code != 0 {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = fmt.Sprintf("the %q verb exited %d", verb, code)
		}
		return "", fmt.Errorf("origin %s: %s", inst.Type, msg)
	}
	return strings.TrimSpace(stdout), nil
}
