package apply

// A quota refusal is not a cooldown: the provider is not pausing, the
// account is full. A create that would exceed the account's machine
// limit cannot succeed until a machine is deleted or the limit is
// raised, so apply defers the machine and continues with the fleet
// instead of aborting the run.
//
// The refusal is typed so the apply loop can tell it from a real
// failure. It is NOT recorded as a cooldown: a cooldown expires on its
// own, a quota does not. The next run checks quota again.

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// quotaUsageTimeout bounds the usage preflight. A usage call that
// hangs must not hang the apply run.
//
// It is a var, not a const, so a test can shorten it. The bound the
// fleet actually runs with is the 30s below; a test that has to wait
// the whole production budget out to observe a timeout pays that cost
// on every run of the suite, and a test that waits it out with a loose
// upper bound cannot tell a 30s timeout from a 60s one.
var quotaUsageTimeout = 30 * time.Second

// quotaErr is a machine whose create was refused because the origin's
// account is at its machine limit.
//
// It is a distinct type so the apply loop can tell a deferral from a
// real failure. A deferral must not stop the fleet; a failure may.
type quotaErr struct {
	// Machine is the machine that was deferred.
	Machine string
	// Instance is the origin instance whose account is full.
	Instance string
	// Machines is the current usage reported by the origin's usage verb.
	Machines int
	// MaxMachines is the account's machine limit. Zero means the limit
	// is unknown or unlimited, in which case the preflight does not
	// refuse.
	MaxMachines int
	// Reason is the provider's own wording, when it gave one.
	Reason string
}

func (e *quotaErr) Error() string {
	var msg string
	if e.MaxMachines > 0 {
		msg = fmt.Sprintf("origin %s is at its machine limit (%d/%d)",
			e.Instance, e.Machines, e.MaxMachines)
	} else {
		msg = fmt.Sprintf("origin %s is at its machine limit (%d)",
			e.Instance, e.Machines)
	}
	if e.Reason != "" {
		msg += ": " + e.Reason
	}
	return msg
}

// deferQuota reports a machine deferred because the origin's account is
// at its machine limit.
//
// It is deliberately not deferMachine: a cooldown has a wake time and
// this has none, so it must not be printed as "cooling down until ...".
func deferQuota(machine, instance string, reason string) {
	var line string
	if instance == "" {
		line = fmt.Sprintf("[deferred] machine %s: quota exceeded", machine)
	} else {
		line = fmt.Sprintf("[deferred] machine %s: origin %s is at its machine limit", machine, instance)
	}
	if reason != "" {
		line += ": " + reason
	}
	fmt.Println(line)
}

// asQuota reports whether err is a quota refusal, and if so returns the
// typed error. The apply loop uses it to defer the machine instead of
// aborting the run.
func asQuota(err error) (*quotaErr, bool) {
	if err == nil {
		return nil, false
	}
	var qe *quotaErr
	if errors.As(err, &qe) {
		return qe, true
	}
	return nil, false
}

// usageReport is the normalized shape an origin's usage verb prints.
// The kit reads only machines and limits.maxMachines for the preflight;
// the rest is for the status display.
type usageReport struct {
	Machines         int   `json:"machines"`
	Snapshots        int   `json:"snapshots"`
	StoredBytes      int64 `json:"storedBytes"`
	AllocatedDiskGiB int   `json:"allocatedDiskGiB"`
	Limits           struct {
		MaxMachines  int `json:"maxMachines"`
		MaxSnapshots int `json:"maxSnapshots"`
		MaxStoredGiB int `json:"maxStoredGiB"`
		MaxRunning   int `json:"maxRunning"`
	} `json:"limits"`
}

// checkQuota reads the origin's usage verb and refuses when the account
// is at its machine limit. It returns nil when the create can proceed:
// the origin has no usage verb, the usage call fails, the limit is zero
// (unlimited or unknown), or the account has room.
//
// A usage call failure is not a refusal: the preflight is best-effort,
// and a stuck usage endpoint must not block a create that might succeed.
// The create itself will fail with the provider's own error if the
// account really is full.
func checkQuota(d *config.Doc, instance, pluginType, script string, env map[string]string, machine string) error {
	// A stuck usage endpoint must not hang the apply run. The preflight
	// is best-effort, so a timeout is treated like any other failure to
	// answer: the create proceeds.
	out, code, err := runCaptureTimeout(script, []string{"usage", "--json"}, env, quotaUsageTimeout)
	if err != nil {
		// The usage verb failed to run at all. Do not block the create:
		// the provider's own error on create is the fallback.
		fmt.Printf("[warn] origin %s usage preflight failed: %v\n", instance, err)
		return nil
	}
	if code != 0 {
		// The usage verb ran but reported an error. Same reasoning:
		// do not block the create on a preflight that could not answer.
		fmt.Printf("[warn] origin %s usage preflight exited %d: %s\n", instance, code, lastLine(out))
		return nil
	}

	var report usageReport
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &report); err != nil {
		fmt.Printf("[warn] origin %s usage preflight returned unparseable output: %v\n", instance, err)
		return nil
	}

	// maxMachines == 0 means either unlimited (paid plan) or unknown
	// (older server). Neither is a refusal.
	if report.Limits.MaxMachines <= 0 {
		return nil
	}
	if report.Machines < report.Limits.MaxMachines {
		return nil
	}

	return &quotaErr{
		Machine:     machine,
		Instance:    instance,
		Machines:    report.Machines,
		MaxMachines: report.Limits.MaxMachines,
	}
}
