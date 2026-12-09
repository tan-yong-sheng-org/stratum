package status

import (
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/cooldown"
)

// doctorCooldownCheck reports the machines and origin instances that are
// cooling down.
//
// A cooldown is not a broken config and not a broken host, so it is DRIFT,
// not a failure: doctor still exits zero. The operator learns the wake
// time before running apply, instead of discovering it from a failed
// apply.
//
// The two scopes are reported apart, because they mean different things:
//
//   - a machine cooldown is one sandbox asleep on a healthy account;
//   - an instance cooldown is the account itself locked, so every machine
//     on it waits.
//
// The check only covers the machines the operator selected: a cooldown on
// an origin instance the selection does not use is not their problem.
//
// It returns false when nothing the operator selected is cooling down, so
// the report does not carry an empty check.
func doctorCooldownCheck(d *config.Doc, machines []string) (Check, bool) {
	selected := map[string]bool{}
	for _, name := range machines {
		selected[name] = true
	}

	now := time.Now()
	c := Check{Subject: "cooldowns", State: StateOK}
	var details []string

	// Machine cooldowns: one sandbox asleep.
	for _, m := range cooldown.Machines(d.Dir, now) {
		if !selected[m.Machine] {
			continue
		}
		details = append(details, cooldownLine("machine "+m.Machine, m.RetryAt, m.Record.Reason))
	}

	// Instance cooldowns: the account is locked, so every machine on it
	// waits.
	for _, i := range cooldown.Instances(d.Dir, now) {
		var names []string
		for _, name := range machines {
			m := d.Config.Machines[name]
			if m.Origin != nil && *m.Origin == i.Instance {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		details = append(details, cooldownLine("origin "+i.Instance+" ("+strings.Join(names, ", ")+")", i.RetryAt, i.Record.Reason))
	}

	if len(details) == 0 {
		return Check{}, false
	}
	c.State = StateDrift
	c.Summary = fmt.Sprintf("%d cooling down", len(details))
	c.Details = details
	return c, true
}

// cooldownLine is one line of the cooldown check.
func cooldownLine(what string, at time.Time, reason string) string {
	line := fmt.Sprintf("%s is cooling down until %s", what, at.UTC().Format(time.RFC3339))
	if reason != "" {
		line += ": " + reason
	}
	return line
}
