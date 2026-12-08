package status

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// doctorAgentHomesCheck reports agents whose home a client isolates while
// stratum writes that agent's configuration to the user's home.
//
// The gap is drift, not a failure: the fleet is configured and reachable,
// but the agent the user talks to reads a different home than the one
// stratum wrote. Doctor says so once, with the two paths, so the operator
// can decide which side to move. The check is absent when no client
// isolates anything, which is the common case.
func doctorAgentHomesCheck(d *config.Doc, machines []string) (Check, bool) {
	check := Check{Subject: "agent homes", State: StateOK}
	found := false

	for _, machine := range machines {
		m := d.Config.Machines[machine]
		for _, gap := range d.AgentHomeGaps(m) {
			found = true
			if check.State == StateOK {
				check.State = StateDrift
			}
			check.Details = append(check.Details, describeAgentHomeGap(machine, gap))
		}
	}

	if !found {
		return Check{}, false
	}
	check.Summary = fmt.Sprintf("%d agent home(s) isolated by a client", len(check.Details))
	return check, true
}

// describeAgentHomeGap states the two homes in the agent's own terms, so
// the reader can see which one stratum wrote and which one the client runs.
func describeAgentHomeGap(machine string, gap config.AgentHomeGap) string {
	return fmt.Sprintf(
		"%s: T3 enables %s with isolated home %s; stratum configures it at %s, "+
			"so the agent reads T3's copy",
		machine, gap.Agent, gap.Isolated, gap.Written,
	)
}
