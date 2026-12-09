package apply

// A provider cooldown is not a failure: it is the provider saying "not
// until T". The kit already records that state for CREATES (see
// creategate.go). This file extends the same treatment to the verbs that
// reach an existing machine, which is where a cooldown actually strands a
// fleet: an idle sandbox answers a push with HTTP 409, and apply used to
// abort on the first one.
//
// A cooldown is treated as a DEFER: the machine is skipped for now, the
// rest of the fleet still runs, and the run reports what was deferred and
// when it may be retried. The run still fails, because a machine that was
// not applied is not a machine that was applied.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
)

// cooldownErr is a machine whose work was deferred because its origin is
// in a provider cooldown.
//
// It is a distinct type so the apply loop can tell a deferral from a real
// failure. A deferral must not stop the fleet; a failure may.
type cooldownErr struct {
	// Machine is the machine that was deferred.
	Machine string
	// Instance is the origin instance the cooldown belongs to.
	Instance string
	// Scope is "machine" when one sandbox is asleep and "instance" when
	// the account is locked. The record is written at that scope.
	Scope string
	// What is the verb that hit the cooldown ("push", "exec"), so the
	// operator knows which step was deferred.
	What string
	// RetryAt is when the provider says the machine may be retried.
	RetryAt time.Time
	// Reason is the provider's own wording, when it gave one.
	Reason string
}

func (e *cooldownErr) Error() string {
	what := e.What
	if what == "" {
		what = "work"
	}
	var msg string
	if e.Scope == "machine" {
		// One sandbox is asleep. The account is fine, so the message
		// must not name the account.
		msg = fmt.Sprintf("machine %s: %s deferred, machine is cooling down until %s",
			e.Machine, what, e.RetryAt.UTC().Format(time.RFC3339))
	} else {
		msg = fmt.Sprintf("machine %s: %s deferred, origin %s is cooling down until %s",
			e.Machine, what, e.Instance, e.RetryAt.UTC().Format(time.RFC3339))
	}
	if e.Reason != "" {
		msg += ": " + e.Reason
	}
	return msg
}

// deferMachine reports a deferred machine to the operator.
//
// An empty instance means the cooldown is one machine's: the message
// names the machine and stays silent about the account, because the
// account is not locked.
func deferMachine(machine, instance string, at time.Time, reason string) {
	var line string
	if instance == "" {
		line = fmt.Sprintf("[deferred] machine %s: cooling down until %s",
			machine, at.UTC().Format(time.RFC3339))
	} else {
		line = fmt.Sprintf("[deferred] machine %s: origin %s is cooling down until %s",
			machine, instance, at.UTC().Format(time.RFC3339))
	}
	if reason != "" {
		line += ": " + reason
	}
	fmt.Println(line)
}

// asCooldown reports whether err is a provider cooldown and, if so,
// when the machine may be retried and at which scope.
//
// It recognises two shapes:
//
//   - the STRATUM_COOLDOWN marker an origin plugin prints, which is the
//     plugin's structured answer and is trusted on its own;
//   - the provider's own error text, which is what an origin that predates
//     the marker prints.
//
// The marker wins when both are present: it names the wake time the
// provider actually reported, while the text may carry a stale or unrelated
// timestamp. A marker without a scope is machine-scoped, and so is the
// provider-text fallback: the codes that reach this path on push and exec
// are the per-sandbox ones.
func asCooldown(err error, now time.Time) (time.Time, string, string, bool) {
	if err == nil {
		return time.Time{}, "", "", false
	}
	var ce *cooldownErr
	if errors.As(err, &ce) {
		return ce.RetryAt, ce.Reason, ce.Scope, true
	}
	out := err.Error()
	if at, scope, ok := parseCooldownMarker(out, now); ok {
		return at, cooldownReason(out), scope, true
	}
	if at, ok := parseCooldown(out, now); ok {
		return at, cooldownReason(out), cooldownScopeOf(out), true
	}
	return time.Time{}, "", "", false
}

// cooldownScopeOf names the scope a provider-text cooldown belongs to.
// machine_cooldown is one sandbox asleep; the lockstep codes are the
// account. The marker path carries the scope itself; this is the
// fallback for origins that print only the provider's error text.
func cooldownScopeOf(out string) string {
	if strings.Contains(strings.ToLower(out), "machine_cooldown") {
		return "machine"
	}
	return "instance"
}

// cooldownReason is the provider's own wording for the cooldown, if the
// output carried one. It is the message the provider gave, not a guess.
//
// The kit's own marker line is skipped: it is the kit's summary of the
// provider's answer, not the provider's answer.
func cooldownReason(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		l := strings.TrimSpace(lines[i])
		if l == "" {
			continue
		}
		if strings.HasPrefix(l, "STRATUM_COOLDOWN") || strings.HasPrefix(l, "STRATUM_INSTANCE_COOLDOWN") {
			continue
		}
		low := strings.ToLower(l)
		for _, m := range cooldownMarkers {
			if strings.Contains(low, m) {
				// A provider that answers with a JSON error body
				// carries its wording in error.message; surface
				// that, not the raw blob.
				if msg := jsonErrorMessage(l); msg != "" {
					return msg
				}
				return l
			}
		}
	}
	return ""
}

// jsonErrorMessage pulls error.message out of a one-line JSON error
// body, when the line is one.
func jsonErrorMessage(line string) string {
	if !strings.HasPrefix(line, "{") {
		return ""
	}
	var body struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(line), &body); err != nil {
		return ""
	}
	return strings.TrimSpace(body.Error.Message)
}

// recordMachineCooldown writes the cooldown state for a machine, so a
// later run knows the provider is asleep instead of trying and failing
// the same way.
//
// The record is at MACHINE scope: an idle sandbox is one machine
// sleeping, not an account the provider locked.
func recordMachineCooldown(d *config.Doc, machine, reason string, until time.Time) error {
	return cooldownstate.SaveMachine(d.Dir, machine, reason, until)
}
