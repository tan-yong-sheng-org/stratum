package status

import (
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
	"github.com/tan-yong-sheng/stratum/internal/usage"
)

// State is the verdict for one row. The CLI colours it, counts it, and the
// exit code follows the report's Problems, not the state word.
type State string

const (
	StateOK      State = "ok"
	StateDrift   State = "drift"
	StateBlocked State = "blocked"
	StateMissing State = "missing"
	StateSkipped State = "skipped"
	StateFailed  State = "fail"
)

// Observed says how much of a machine the surface actually saw. It is a
// separate axis from State on purpose: "the hosting provider did not answer"
// is not the same fact as "the machine is gone", and the two must never be
// collapsed into one word on screen.
const (
	// ObservedNotProbed means nobody asked the machine yet.
	ObservedNotProbed = "not_probed"
	// ObservedSeen means the machine answered and was probed.
	ObservedSeen = "observed"
	// ObservedUnreachable means the hosting provider did not answer.
	ObservedUnreachable = "unreachable"
	// ObservedProbeFailed means the machine answered but a probe failed.
	ObservedProbeFailed = "probe_failed"
)

// Probe is one component health check run on the machine.
type Probe struct {
	Component string `json:"component"`
	OK        bool   `json:"ok"`
	Command   string `json:"command,omitempty"`
	// Detail says what the check found, for a probe whose result needs
	// more than the command it ran.
	Detail string `json:"detail,omitempty"`
	// Advisory marks a check that reports a degraded capability rather
	// than a broken component. An advisory check that fails is a Note,
	// not a Problem: the machine is up and its components are healthy,
	// it just cannot do one extra thing.
	Advisory bool `json:"advisory,omitempty"`
}

// ClientLinkState describes whether a recorded client link is reflected in
// the client's local environment list.
type ClientLinkState string

const (
	ClientLinkNotLinked ClientLinkState = "not_linked"
	ClientLinkPresent   ClientLinkState = "present"
	ClientLinkMissing   ClientLinkState = "missing"
	ClientLinkUnknown   ClientLinkState = "unknown"
)

// ClientLinkHealth is the safe, displayable health of one control-plane link.
// It deliberately excludes pairing codes, environment IDs and the full client record.
type ClientLinkHealth struct {
	Client            string          `json:"client"`
	State             ClientLinkState `json:"state"`
	EnvironmentStatus string          `json:"environment_status,omitempty"`
	LastError         string          `json:"last_error,omitempty"`
	// ExpiresAt is the expiry the client reported, as a date; Expired says
	// that date has passed. Both are empty/false when the client did not
	// report one, which is unknown rather than expired.
	ExpiresAt string `json:"expires_at,omitempty"`
	Expired   bool   `json:"expired,omitempty"`
	Detail    string `json:"detail,omitempty"`
}

// MachineRow is one machine in the summary table. The cheap columns answer
// "which machine, what state"; Notes, Drift, Missing and Probes answer
// "why" and stay out of the default table.
type MachineRow struct {
	Name       string `json:"name"`
	Origin     string `json:"origin"`
	Runtime    string `json:"runtime"`
	Components int    `json:"components"`
	State      State  `json:"state"`
	// Observed says how much of the machine was actually seen. It travels
	// next to State and never replaces it.
	Observed string   `json:"observed"`
	Remote   string   `json:"remote,omitempty"`
	Missing  []string `json:"missing_secrets,omitempty"`
	Drift    []string `json:"drift,omitempty"`
	// Unapplied is config that was never applied: no lockfile, or a
	// component missing from it. Kept apart from Drift so "never ran"
	// and "ran, then config changed" read differently.
	Unapplied   []string           `json:"unapplied,omitempty"`
	Probes      []Probe            `json:"probes,omitempty"`
	ClientLinks []ClientLinkHealth `json:"client_links,omitempty"`
	Notes       []string           `json:"notes,omitempty"`

	// linkDrift records that a client link is known to be missing. It is
	// kept apart from Drift so the drift survives every settle pass: a
	// missing link is drift even when the lockfile has nothing to
	// compare against.
	linkDrift bool

	// Wide-only fields. They are collected once and rendered only on
	// --wide so the default table stays scannable.
	Clients []string `json:"clients,omitempty"`
	// OriginCapabilities are the capabilities the machine's origin plugin
	// declares (e.g. "snapshots"), so a fleet that mixes origins is
	// visible in one report.
	OriginCapabilities []string `json:"origin_capabilities,omitempty"`
	// OriginVersion is the version the machine's origin plugin declares, so a
	// fleet that mixes adapter versions is visible in one report.
	OriginVersion string   `json:"origin_version,omitempty"`
	Env           []string `json:"env,omitempty"`
	SecretEnv     []string `json:"secret_env,omitempty"`
	Capabilities  []string `json:"capabilities,omitempty"`
	// ComponentCapabilities are the capabilities the machine's components
	// declare (e.g. "device:agent-device"). They are kept apart from
	// Capabilities, which stays the agent contract's capabilities.
	ComponentCapabilities []string `json:"component_capabilities,omitempty"`
}

// Orphan is a machine the provider account has but the config does not
// declare under that origin.
type Orphan struct {
	Origin string `json:"origin"`
	Name   string `json:"name"`
	State  string `json:"state,omitempty"`
}

// GraphStep is one node of the ordered component graph.
type GraphStep struct {
	Index  int      `json:"index"`
	Name   string   `json:"name"`
	Detail string   `json:"detail,omitempty"`
	Edges  []string `json:"edges,omitempty"`

	// Kind is the component's kind: install, agent, sync, configure or
	// package. It is the manifest's own word, so a reader does not have to
	// parse the detail to know what this step is. A client entry says
	// "client".
	Kind string `json:"kind,omitempty"`
	// App marks an agent-kind component: an app the machine runs, not a
	// plain component. It is always stated, so a reader never has to guess
	// whether an absent field means "not an app" or "old data".
	App bool `json:"app"`
	// Depends names the components this one needs: the hard ordering and
	// presence edges, deduplicated and in name order.
	Depends []string `json:"depends,omitempty"`
	// Optional names the components this one must go after when they are
	// present, in name order. An optional edge is not a need.
	Optional []string `json:"optional,omitempty"`
	// Invalidates names the components whose cached state this one
	// invalidates, in name order.
	Invalidates []string `json:"invalidates,omitempty"`
	// Targets names the agent this component acts on.
	Targets string `json:"targets,omitempty"`
	// Packages names the package components this app installs, in name
	// order. The packages belong to the app, not to the machine.
	Packages []string `json:"packages,omitempty"`
	// Owner names the app that installs this package component.
	Owner string `json:"owner,omitempty"`
}

// GraphRow is the graph for one machine.
type GraphRow struct {
	Machine string `json:"machine"`
	// Origin reads the same way as MachineRow.Origin (type/instance, or the
	// address) so `graph` and `status` name a machine's origin identically.
	Origin string      `json:"origin,omitempty"`
	Steps  []GraphStep `json:"steps"`
}

// Check is one doctor subject: config, tools, secrets or machines.
type Check struct {
	Subject string   `json:"subject"`
	State   State    `json:"state"`
	Summary string   `json:"summary"`
	Details []string `json:"details,omitempty"`
}

// Report is the result of a read-only verb. It is data, not text: the CLI
// renders it once, as a table, as JSON, or as a one-line summary.
type Report struct {
	Verb     string       `json:"verb"`
	Machines []MachineRow `json:"machines,omitempty"`
	Orphans  []Orphan     `json:"orphans,omitempty"`
	Graph    []GraphRow   `json:"graph,omitempty"`
	Checks   []Check      `json:"checks,omitempty"`
	// OriginUsage counts the origin verbs the fleet invoked, per origin
	// instance. It is the number a partner prices an upkeep arrangement on.
	OriginUsage []usage.Tally `json:"origin_usage,omitempty"`
	// Steps carries the ordered plan for `plan`, so its JSON is the same
	// envelope as every other read-only verb instead of a bare array.
	Steps    []plan.Step `json:"steps,omitempty"`
	Summary  string      `json:"summary"`
	Next     string      `json:"next,omitempty"`
	Problems []string    `json:"problems,omitempty"`
}

// attachOriginUsage puts the origin verb tallies on the report. The field
// stays nil when nothing has been tallied, so the section stays out of the
// JSON until there is something to show.
func attachOriginUsage(r *Report, d *config.Doc) {
	if r == nil || d == nil {
		return
	}
	tallies, err := usage.Read(d.Dir)
	if err != nil || len(tallies) == 0 {
		return
	}
	r.OriginUsage = tallies
}

// Failed reports whether the verb found a problem. A machine-scoped failure
// is a Problem; doctor's failures are failing checks. The CLI turns either
// into a nonzero exit.
func (r *Report) Failed() bool {
	if len(r.Problems) > 0 {
		return true
	}
	for _, c := range r.Checks {
		if c.State == StateFailed {
			return true
		}
	}
	return false
}

// settle computes the row's state from the facts collected about it, in
// order of what blocks a deploy soonest: absent, then unapplied input, then
// drift.
func (m *MachineRow) settle() {
	switch {
	case m.State == StateFailed:
		// A probe or other live failure stands over config-side facts.
	case m.Remote == "missing":
		m.State = StateMissing
	case m.State == StateMissing:
		// A caller already established that the machine is absent.
	case len(m.Missing) > 0:
		m.State = StateBlocked
	case hasFailedProbe(m.Probes):
		m.State = StateBlocked
	case m.State == StateBlocked:
		// Preserve blockers established before the report was settled,
		// such as a component-order error.
	case len(m.Drift) > 0 || len(m.Unapplied) > 0 || m.linkDrift:
		m.State = StateDrift
	case m.State == "":
		m.State = StateOK
	}
}

// settleLinks folds the recorded client links into the row verdict. A link
// the control plane no longer lists is drift: the config still declares it,
// the app no longer has it. A live probe that cannot reach the peer is a
// failure, the same as a failed component probe. A config-side verdict that
// is already worse (blocked, missing) wins in settle.
func (m *MachineRow) settleLinks(live bool) {
	for _, link := range m.ClientLinks {
		// A live peer that cannot be reached is a failure, and it outranks
		// drift: an expired link whose peer is also unreachable is broken
		// now, not merely out of date. Check it before the drift cases so
		// the worse verdict is not hidden behind the milder one.
		if live && link.State == ClientLinkPresent &&
			LinkUnreachable(link.EnvironmentStatus) {
			m.State = StateFailed
			continue
		}
		switch {
		case link.State == ClientLinkMissing || link.Expired:
			// Remember the drift; settle applies it after higher-priority
			// missing, blocked, and failed states. An expired link is
			// drift for the same reason a missing one is: apply re-links
			// it, so the recorded link no longer matches what apply would
			// produce.
			m.linkDrift = true
		}
	}
}

func hasFailedProbe(probes []Probe) bool {
	for _, p := range probes {
		if !p.OK && !p.Advisory {
			return true
		}
	}
	return false
}

// countStates returns the count of machines per state, and the number with
// unapplied config drift.
func countStates(machines []MachineRow) map[State]int {
	out := map[State]int{}
	for _, m := range machines {
		out[m.State]++
	}
	return out
}
