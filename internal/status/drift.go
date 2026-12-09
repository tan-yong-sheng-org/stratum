// Drift: telling "the config changed" apart from "the host changed".
//
// The lockfile records what Stratum applied. Comparing it against the
// current config answers one question - would a re-apply change anything?
// - and it answers it without touching the machine.
//
// What it does NOT answer is whether the host still matches the lockfile.
// That needs a live probe, which `status --live` does separately. Keeping
// the two apart is the point: "you edited the config" and "someone
// changed the host behind your back" are different problems with
// different fixes.

package status

import (
	"fmt"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// DriftKind is what kind of drift was found.
type DriftKind string

const (
	// DriftConfig means the config no longer matches the lockfile: the
	// operator changed something and a re-apply would change the host.
	DriftConfig DriftKind = "config"
	// DriftUnrecorded means the config asks for a component the lockfile
	// has never seen applied.
	DriftUnrecorded DriftKind = "unrecorded"
	// DriftStale means the lockfile records a component the config no
	// longer asks for: it is still on the host, unmanaged.
	DriftStale DriftKind = "stale"
	// DriftInvalidationOwed means a component's change landed but the
	// invalidation it caused did not: the dependent service still runs the
	// old code, and the next apply has to retry the restart.
	DriftInvalidationOwed DriftKind = "invalidation owed"
)

// Drift is one finding about one machine.
type Drift struct {
	Machine   string
	Component string
	Kind      DriftKind
	Detail    string
}

// DriftReport is everything drift found for a set of machines.
type DriftReport struct {
	Findings []Drift
}

// Has reports whether any drift was found.
func (r *DriftReport) Has() bool { return len(r.Findings) > 0 }

// Lines renders the drift report as human-readable lines.
func (r *DriftReport) Lines() []string {
	if !r.Has() {
		return nil
	}
	var out []string
	for _, f := range r.Findings {
		out = append(out, fmt.Sprintf("  %-22s %-10s %s", f.Component, f.Kind, f.Detail))
	}
	return out
}

// CheckDrift compares the lockfile of each machine against the current
// config and reports what does not line up.
//
// A machine with no lockfile has never been applied, so every component it
// asks for is unrecorded. That is reported once, not once per component,
// because "this machine has no lockfile" is the actionable fact.
func CheckDrift(d *config.Doc, host string) (*DriftReport, error) {
	rep := &DriftReport{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		lock, err := lockfile.Load(d.Dir, name)
		if err != nil {
			return nil, err
		}
		m := d.Config.Machines[name]

		if lock == nil {
			ordered, err := plan.OrderComponents(d, m.Components)
			if err != nil {
				return nil, err
			}
			if len(ordered) > 0 {
				rep.Findings = append(rep.Findings, Drift{
					Machine:   name,
					Component: "(all)",
					Kind:      DriftUnrecorded,
					Detail:    fmt.Sprintf("no lockfile: %d component(s) never applied", len(ordered)),
				})
			}
			continue
		}

		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			return nil, err
		}
		want := map[string]bool{}
		for _, compName := range ordered {
			want[compName] = true
			c := d.Components[compName]
			if c == nil {
				continue
			}
			rec, ok := lock.Components[compName]
			if !ok {
				rep.Findings = append(rep.Findings, Drift{
					Machine:   name,
					Component: compName,
					Kind:      DriftUnrecorded,
					Detail:    "in config but never applied",
				})
				continue
			}
			if rec.InvalidationOwed {
				// The component's own change landed, but the restart
				// it caused did not. The record's config hash still
				// matches, so without this marker the machine reads
				// as clean while the dependent service still runs the
				// old code.
				//
				// The finding is appended and the check falls through:
				// a config change on top of the owed invalidation is
				// still a config change, and dropping it would make
				// the report claim the re-apply changes nothing.
				rep.Findings = append(rep.Findings, Drift{
					Machine:   name,
					Component: compName,
					Kind:      DriftInvalidationOwed,
					Detail:    "invalidation failed; run `stratum apply` to retry it",
				})
			}
			merged, err := d.ComponentConfig(m, c)
			if err != nil {
				// The merged config cannot be built, so it cannot be
				// compared. Say so rather than claiming a match.
				rep.Findings = append(rep.Findings, Drift{
					Machine:   name,
					Component: compName,
					Kind:      DriftConfig,
					Detail:    "config cannot be merged: " + err.Error(),
				})
				continue
			}
			hash := lockfile.ConfigHash(merged)
			if hash != rec.ConfigHash {
				rep.Findings = append(rep.Findings, Drift{
					Machine:   name,
					Component: compName,
					Kind:      DriftConfig,
					Detail: fmt.Sprintf("config changed (lockfile %s, config %s)",
						shortHash(rec.ConfigHash), shortHash(hash)),
				})
			}
		}
		// Components the lockfile knows but the config no longer asks for
		// are still on the host, unmanaged.
		for _, rec := range lock.Sorted() {
			if want[rec.Component] {
				continue
			}
			rep.Findings = append(rep.Findings, Drift{
				Machine:   name,
				Component: rec.Component,
				Kind:      DriftStale,
				Detail:    "applied but no longer in config",
			})
		}
	}
	sort.SliceStable(rep.Findings, func(i, j int) bool {
		if rep.Findings[i].Machine != rep.Findings[j].Machine {
			return rep.Findings[i].Machine < rep.Findings[j].Machine
		}
		return rep.Findings[i].Component < rep.Findings[j].Component
	})
	return rep, nil
}

// shortHash shortens a hash for display. An empty hash means "not
// recorded", which is different from "matches".
func shortHash(h string) string {
	if h == "" {
		return "none"
	}
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// DriftSummary renders a one-line summary of the drift findings.
func (r *DriftReport) DriftSummary() string {
	if !r.Has() {
		return "no drift"
	}
	counts := map[DriftKind]int{}
	for _, f := range r.Findings {
		counts[f.Kind]++
	}
	var parts []string
	for _, kind := range []DriftKind{DriftConfig, DriftUnrecorded, DriftStale, DriftInvalidationOwed} {
		if counts[kind] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[kind], kind))
		}
	}
	return strings.Join(parts, ", ")
}
