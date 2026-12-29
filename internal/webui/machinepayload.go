package webui

// The Machines screen: the machines, and for one of them the plan, the
// checks and the next step.

import (
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

// MachineItem is one machine in the list.
type MachineItem struct {
	Name string `json:"name"`
	// Origin is the internal key, "type/instance". OriginName is the same
	// place said the way the operator says it.
	Origin     string   `json:"origin"`
	OriginName string   `json:"origin_name"`
	Runtime    string   `json:"runtime"`
	State      string   `json:"state"`
	Observed   string   `json:"observed"`
	Remote     string   `json:"remote,omitempty"`
	Reach      string   `json:"reach"`
	Components int      `json:"components"`
	Missing    []string `json:"missing,omitempty"`
	Notes      []string `json:"notes,omitempty"`
	Sessions   int      `json:"sessions"`
	Gone       bool     `json:"gone"`
}

// OriginChoice is one origin the operator can put a machine on.
type OriginChoice struct {
	// Name is the origin instance's name, as it is written in the config.
	Name string `json:"name"`
	// Type is the kind of origin, "instabox" or "local" for instance.
	Type string `json:"type"`
	// Label says the origin the way the operator says it.
	Label string `json:"label"`
}

// AgentChoice is one agent the operator can put on a machine.
type AgentChoice struct {
	// Name is the agent's name, as it is written in the config.
	Name string `json:"name"`
	// Description is one line about what the agent is.
	Description string `json:"description,omitempty"`
}

// MachinesPayload is the Machines screen.
type MachinesPayload struct {
	Machines   []MachineItem  `json:"machines"`
	Origins    []OriginChoice `json:"origins"`
	Agents     []AgentChoice  `json:"agents"`
	ObservedAt time.Time      `json:"observed_at"`
}

// MachineDetail is one machine, opened.
type MachineDetail struct {
	MachineItem
	Probes []ProbeItem `json:"probes,omitempty"`
	// Plan is what the fleet would do for this machine, in order.
	Plan []PlanItem `json:"plan"`
	// Doctor is what the checks said about this machine.
	Doctor []DoctorItem `json:"doctor"`
	// Next is the one thing to do about this machine.
	Next       string    `json:"next,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
}

// PlanItem is one step of the plan for a machine.
type PlanItem struct {
	Kind   string   `json:"kind"`
	Target string   `json:"target"`
	Action string   `json:"action"`
	Detail string   `json:"detail,omitempty"`
	Owners []string `json:"owners,omitempty"`
}

// DoctorItem is one check the doctor ran.
type DoctorItem struct {
	Subject string   `json:"subject"`
	State   string   `json:"state"`
	Summary string   `json:"summary"`
	Details []string `json:"details,omitempty"`
}

// ProbeItem is one component probe on a machine.
type ProbeItem struct {
	Component string `json:"component"`
	OK        bool   `json:"ok"`
}

// machinesPayload builds the Machines screen from the provider's own list.
//
// The origins and the agents come from the config, not from the provider:
// they are what the operator can choose from when they add a machine, and
// they are known even when the provider cannot be asked.
func machinesPayload(d *config.Doc, inv *status.Report, counts map[string]int) MachinesPayload {
	p := MachinesPayload{Machines: []MachineItem{}, Origins: []OriginChoice{}, Agents: []AgentChoice{}, ObservedAt: time.Now()}
	if d != nil && d.Config != nil {
		for name, o := range d.Config.Origins {
			p.Origins = append(p.Origins, OriginChoice{Name: name, Type: o.Type, Label: originLabel(o.Type + "/" + name)})
		}
		sort.Slice(p.Origins, func(i, j int) bool { return p.Origins[i].Name < p.Origins[j].Name })

		for name, c := range d.Components {
			if c == nil || c.Kind != config.KindAgent {
				continue
			}
			p.Agents = append(p.Agents, AgentChoice{Name: name, Description: c.Description})
		}
		sort.Slice(p.Agents, func(i, j int) bool { return p.Agents[i].Name < p.Agents[j].Name })
	}
	if inv == nil {
		return p
	}
	for _, row := range inv.Machines {
		p.Machines = append(p.Machines, machineItem(row, counts[row.Name]))
	}
	sort.Slice(p.Machines, func(i, j int) bool { return p.Machines[i].Name < p.Machines[j].Name })
	return p
}

// machineItem turns one status row into what the surface shows.
func machineItem(row status.MachineRow, sessions int) MachineItem {
	item := MachineItem{
		Name:       row.Name,
		Origin:     row.Origin,
		OriginName: originLabel(row.Origin),
		Runtime:    row.Runtime,
		State:      string(row.State),
		Observed:   row.Observed,
		Remote:     row.Remote,
		Components: row.Components,
		Missing:    row.Missing,
		Notes:      plainNotes(row.Notes),
		Sessions:   sessions,
		Gone:       row.State == status.StateMissing,
	}
	if item.Observed == "" {
		item.Observed = status.ObservedNotProbed
	}
	item.Reach = reachOf(row)
	return item
}

// reachOf says how the hosting provider answered, in words the surface can
// use without reading notes.
//
// "gone" and "no_answer" are different facts and never merge: a machine the
// provider does not list any more is not the same as a provider that did
// not answer. "unknown" is a third thing again - the provider cannot be
// asked at all, so nobody knows either way.
func reachOf(row status.MachineRow) string {
	switch {
	case row.State == status.StateMissing:
		return "gone"
	case row.Remote == "local":
		return "local"
	case row.Remote == "running":
		return "running"
	case row.Remote == "stopped":
		return "stopped"
	case row.Remote == "unknown":
		for _, n := range row.Notes {
			if strings.Contains(n, "could not be listed") {
				return "no_answer"
			}
		}
		return "unknown"
	}
	return row.Remote
}

// machineDetail builds one machine, opened: the list fact (is it still on
// the provider) plus the probe fact (did it answer).
func machineDetail(inv *status.Report, live *status.Report, name string) (MachineDetail, bool) {
	d := MachineDetail{Probes: []ProbeItem{}, Plan: []PlanItem{}, Doctor: []DoctorItem{}, ObservedAt: time.Now()}
	found := false
	if inv != nil {
		for _, row := range inv.Machines {
			if row.Name != name {
				continue
			}
			found = true
			d.MachineItem = machineItem(row, 0)
		}
	}
	if live != nil {
		for _, row := range live.Machines {
			if row.Name != name {
				continue
			}
			found = true
			if row.Observed != status.ObservedNotProbed {
				d.Observed = row.Observed
			}
			if row.State == status.StateMissing {
				d.State = string(status.StateMissing)
				d.Gone = true
			}
			for _, p := range row.Probes {
				d.Probes = append(d.Probes, ProbeItem{Component: p.Component, OK: p.OK})
			}
			if len(row.Notes) > 0 && len(d.Notes) == 0 {
				d.Notes = plainNotes(row.Notes)
			}
		}
	}
	if !found {
		return d, false
	}
	if d.Gone {
		// The provider says the machine is not there. That is a different
		// fact from the provider not answering, and it wins.
		d.Observed = status.ObservedNotProbed
	}
	return d, true
}

// planItems is the plan for one machine: what the fleet would do for it,
// in order. It comes from the same plan the CLI prints.
func planItems(d *config.Doc, name string) []PlanItem {
	out := []PlanItem{}
	if d == nil {
		return out
	}
	steps, err := plan.Build(d, plan.Options{Host: name})
	if err != nil {
		return out
	}
	for _, s := range steps {
		out = append(out, PlanItem{
			Kind:   string(s.Kind),
			Target: s.Target,
			Action: s.Action,
			Detail: s.Detail,
			Owners: s.Owners,
		})
	}
	return out
}

// doctorItems is what the checks said about one machine. The doctor reads
// the disk only, so this is fast and never blocks on an origin.
func doctorItems(dir, name string) []DoctorItem {
	out := []DoctorItem{}
	rep, err := status.Doctor(dir, name)
	if err != nil {
		return out
	}
	for _, c := range rep.Checks {
		out = append(out, DoctorItem{
			Subject: c.Subject,
			State:   string(c.State),
			Summary: c.Summary,
			Details: c.Details,
		})
	}
	return out
}

// machineNext says the one thing to do about a machine. The four ways a
// machine can be unwell each get their own sentence, and every action the
// surface cannot take itself names the CLI command instead.
func machineNext(d MachineDetail) string {
	switch {
	case d.Gone:
		return "The origin does not have this machine. Run: stratum apply"
	case d.Reach == "no_answer":
		// The origin did not answer, so nobody knows anything about this
		// machine. The doctor reads the files on this computer, so it would
		// not find the problem.
		return "The origin did not answer, so this machine's state is unknown. Check the origin, then open the machine again."
	case d.Observed == status.ObservedUnreachable:
		return "This machine did not answer. Check that it is running, then open the machine again."
	case d.Observed == status.ObservedProbeFailed:
		return "The machine answered but a check failed. Run: stratum doctor"
	case d.State == string(status.StateMissing):
		return "This machine is not installed. Run: stratum apply"
	case d.State == string(status.StateDrift):
		return "This machine is behind the config. Run: stratum plan"
	case d.State == string(status.StateBlocked):
		return "Something is in the way. Run: stratum doctor"
	case d.Observed == status.ObservedNotProbed:
		return "Nothing has asked this machine yet. Open a session on it, or run: stratum status"
	}
	return "This machine is ready. Open a session on it."
}
