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
	"errors"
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
	// DriftBehind means the host is running older code than the kit
	// ships: the config is unchanged, but the component's scripts or
	// declared version are not what was applied.
	//
	// This is the finding that makes a kit release visible. Without it, a
	// merged fix to a component's install script leaves every host
	// reporting "unchanged" and "no drift" until somebody notices.
	DriftBehind DriftKind = "behind"
	// DriftUnknownLockfile means the machine's lockfile is in a format
	// this kit does not understand, so what the host runs is unknown.
	// It is a finding about that machine, not a reason to report
	// nothing about the rest of the fleet.
	DriftUnknownLockfile DriftKind = "unknown lockfile"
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

// unknownLockfile turns a lockfile this kit cannot read into a finding
// about that machine.
//
// The lockfile is left alone: a kit that understands the version can
// still read it. What matters for the report is that the machine's state
// is UNKNOWN - not that it is clean, and not that the whole fleet
// cannot be reported.
func unknownLockfile(machine string, err error) *Drift {
	var version *lockfile.UnknownVersionError
	if errors.As(err, &version) {
		return &Drift{
			Machine:   machine,
			Component: "(all)",
			Kind:      DriftUnknownLockfile,
			Detail:    "lockfile is in a format this kit does not understand: " + version.Error(),
		}
	}
	var format *lockfile.UnknownFormatError
	if errors.As(err, &format) {
		return &Drift{
			Machine:   machine,
			Component: "(all)",
			Kind:      DriftUnknownLockfile,
			Detail:    "lockfile is in a format this kit does not understand: " + format.Error(),
		}
	}
	return nil
}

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
// codeHashCache memoises the kit's component code digests.
//
// The digests depend only on the kit's component code, not on the machine
// that is being checked, so a fleet status must not re-read and re-hash
// every component's scripts once per machine. For a sync component with a
// local archive that means walking the whole tree, twice per component,
// once per machine.
//
// The request count is kept so a test can assert the digests are asked
// for once per component rather than once per machine. The compute count
// is kept because a counter that only moves on a miss would read 1 no
// matter how often the digest was requested.
type codeHashCache struct {
	doc      *config.Doc
	hashes   map[string]config.CodeHashes
	requests map[string]int
	computed map[string]int
}

func newCodeHashCache(d *config.Doc) *codeHashCache {
	return &codeHashCache{
		doc:      d,
		hashes:   map[string]config.CodeHashes{},
		requests: map[string]int{},
		computed: map[string]int{},
	}
}

// get returns the digests for a component, computing them the first time
// the component is asked for.
func (c *codeHashCache) get(compName string, comp *config.Component) config.CodeHashes {
	c.requests[compName]++
	if h, ok := c.hashes[compName]; ok {
		return h
	}
	h := c.doc.ComponentCodeHashes(comp)
	c.hashes[compName] = h
	c.computed[compName]++
	return h
}

func CheckDrift(d *config.Doc, host string) (*DriftReport, error) {
	return checkDrift(d, host, newCodeHashCache(d))
}

func checkDrift(d *config.Doc, host string, cache *codeHashCache) (*DriftReport, error) {
	rep := &DriftReport{}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		lock, err := lockfile.Load(d.Dir, name)
		if err != nil {
			// A lockfile this kit cannot read is a finding about THAT
			// machine, not a reason to abandon the whole fleet. A newer
			// kit's lockfile on one host must not make `stratum status`
			// and `doctor` say nothing about every other host.
			if unknown := unknownLockfile(name, err); unknown != nil {
				rep.Findings = append(rep.Findings, *unknown)
				continue
			}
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
				// The config changed, but the code may have changed
				// too. Recording only the config change would hide the
				// other one, and the operator would apply the config
				// and still be running old code. So the behind finding
				// is recorded as well, and only then does the check move
				// on to the next component.
				if behind := behindFinding(name, c, rec, cache.get(compName, c)); behind != nil {
					rep.Findings = append(rep.Findings, *behind)
				}
				continue
			}
			// The config is unchanged, so the only thing left that can
			// differ is the code: the host may be running an older
			// install script than the kit ships.
			if behind := behindFinding(name, c, rec, cache.get(compName, c)); behind != nil {
				rep.Findings = append(rep.Findings, *behind)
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

// behindFinding reports a host that is running older component code than
// the kit ships, or nil when there is nothing to report.
//
// The digests are split by the command that runs them, because the
// command decides what the operator has to do. A component whose INSTALL
// code changed is carried by `stratum apply`. A component whose UPDATE
// code changed is carried by `stratum update`, because re-running the
// install would install the component again rather than upgrade it - and
// a component with an update script is precisely the one whose fix
// belongs in update.sh.
//
// When BOTH changed, both commands are named. The install side is named
// first because apply is what installs the component; but the update is
// still owed afterwards, and naming only one of them would send the
// operator half the way.
//
// An empty digest on either side means "unknown". Unknown is not "the
// same", but it is also not proof of a difference, so it is not reported
// as drift. The apply path still re-runs the component in that case.
func behindFinding(machine string, c *config.Component, rec lockfile.Record, hashes config.CodeHashes) *Drift {
	installBehind := hashes.Install != "" && rec.InstallCodeHash != "" && hashes.Install != rec.InstallCodeHash
	updateBehind := hashes.Update != "" && rec.UpdateCodeHash != "" && hashes.Update != rec.UpdateCodeHash
	switch {
	case installBehind && updateBehind:
		return &Drift{
			Machine:   machine,
			Component: c.Name,
			Kind:      DriftBehind,
			Detail:    behindDetail(c, rec, "install") + "; then run `stratum update`",
		}
	case installBehind:
		return &Drift{
			Machine:   machine,
			Component: c.Name,
			Kind:      DriftBehind,
			Detail:    behindDetail(c, rec, "install"),
		}
	case updateBehind:
		return &Drift{
			Machine:   machine,
			Component: c.Name,
			Kind:      DriftBehind,
			Detail:    behindDetail(c, rec, "update"),
		}
	}
	return nil
}

// behindDetail describes a host that is running older component code than
// the kit ships, and names the verb that carries the change.
//
// The verb matters: a change to a component's install code is carried by
// re-running the install, and a change to its update code is carried by
// the update script. Telling an operator to run apply for a component
// whose fix lives in update.sh sends them to the wrong command, and
// telling them to run update for a component whose fix lives in
// install.sh sends them to a command that will not run the changed
// script.
//
// The two versions are on different axes and are labelled as such: the
// record holds the INSTALL version that was applied ("latest" for most
// components), the manifest holds the DECLARED version of the component
// in the kit. They are context, not the comparison - the comparison is
// the code digest, and the versions only say what the operator is
// looking at.
func behindDetail(c *config.Component, rec lockfile.Record, role string) string {
	applied := rec.Version
	if applied == "" {
		applied = "unknown"
	}
	current := c.Version
	if current == "" {
		current = "unknown"
	}
	verb := "stratum apply"
	if role == "update" {
		verb = "stratum update"
	}
	return fmt.Sprintf("host runs older kit code (applied %s, kit declares %s); run `%s`",
		applied, current, verb)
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
	for _, kind := range []DriftKind{DriftConfig, DriftUnrecorded, DriftBehind, DriftStale, DriftInvalidationOwed, DriftUnknownLockfile} {
		if counts[kind] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[kind], kind))
		}
	}
	return strings.Join(parts, ", ")
}
