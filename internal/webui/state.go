package webui

// The payloads the four screens read.
//
// Every number here comes from the same Go layer the CLI reads: the config
// on disk and the status reports. Nothing is seeded, so an empty fleet
// renders as an empty fleet.

import (
	"fmt"
	"sort"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

// SessionsPayload is the Sessions screen.
type SessionsPayload struct {
	Sessions []sessionView `json:"sessions"`
	Kinds    []KindInfo    `json:"kinds"`
	Machines []MachineRef  `json:"machines"`
	// Preferred is the machine a session starts on when the operator has
	// not chosen one. It is a machine on this computer when the fleet has
	// one, because that machine always answers.
	Preferred  string    `json:"preferred,omitempty"`
	ObservedAt time.Time `json:"observed_at"`
}

// MachineRef is one machine a session can start on, with how well it
// answers. A machine whose origin did not answer is marked, so the picker
// says so before the operator picks one.
type MachineRef struct {
	Name  string `json:"name"`
	Reach string `json:"reach"`
	// Browser says whether this machine can open a browser session. It
	// carries the agent-device component, which is what drives the
	// browser, so the picker says so before the operator picks one.
	Browser bool `json:"browser"`
}

// KindInfo says what the surface can do for one kind of session.
type KindInfo struct {
	Kind      string `json:"kind"`
	Available bool   `json:"available"`
	Note      string `json:"note,omitempty"`
	// Describe is one line saying what the operator gets.
	Describe string `json:"describe,omitempty"`
}

// sessionsPayload builds the Sessions screen. Every kind is listed, even the
// ones this tree cannot open yet, so the operator is told why.
func sessionsPayload(d *config.Doc, inv *status.Report, sessions []sessionView) SessionsPayload {
	// A list the page reads must never come back as null. The screen that
	// reads it would break on the length of a field that is not there, so
	// an empty fleet has to answer with an empty list, not a missing one.
	p := SessionsPayload{Sessions: []sessionView{}, Kinds: []KindInfo{}, Machines: []MachineRef{}, ObservedAt: time.Now()}
	p.Sessions = append(p.Sessions, sessions...)
	names := make([]string, 0, len(d.Config.Machines))
	for name := range d.Config.Machines {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		p.Machines = append(p.Machines, MachineRef{
			Name:    name,
			Reach:   machineReach(inv, name),
			Browser: hasAgentDevice(d, name),
		})
	}
	p.Preferred = preferredMachine(d, names)
	for _, kind := range []string{
		string(session.KindTerminal),
		string(session.KindAgent),
		string(session.KindBrowser),
		string(session.KindDevice),
	} {
		info := KindInfo{Kind: kind, Available: true}
		switch kind {
		case string(session.KindTerminal):
			info.Describe = "A shell on one machine. You type into it and see what comes back."
		case string(session.KindAgent):
			info.Describe = "A coding agent on one machine. You send it a message and read the answer. Each message runs a model, so it costs money."
		case string(session.KindBrowser):
			info.Describe = "A live picture of a machine's browser. You watch it, click it, and type into it."
			if !anyBrowser(d, inv) {
				info.Available = false
				info.Note = "A browser session needs the agent-device component on the machine. No machine in this fleet declares it yet: add it to a machine's components in the fleet config."
			}
		case string(session.KindDevice):
			info.Available = false
			info.Describe = "A live picture of a phone or tablet that you can click and type into."
			info.Note = "No origin in this fleet offers a device screen to watch and type into yet."
		}
		p.Kinds = append(p.Kinds, info)
	}
	return p
}

// anyBrowser says whether some machine in the fleet can drive a browser.
//
// The kind is offered only when there is something to open: a browser
// session on a machine without agent-device on it would fail. A machine
// that is gone counts as nothing to open, even when it declares the
// component, because the session would fail for that reason too.
func anyBrowser(d *config.Doc, inv *status.Report) bool {
	for name := range d.Config.Machines {
		if !hasAgentDevice(d, name) {
			continue
		}
		if machineReach(inv, name) == "gone" {
			continue
		}
		return true
	}
	return false
}

// hasAgentDevice says whether one machine carries the agent-device
// component.
//
// agent-device is what drives the browser, and it is a component, so the
// question is about the machine's own component list.
func hasAgentDevice(d *config.Doc, name string) bool {
	m, ok := d.Config.Machines[name]
	if !ok {
		return false
	}
	for _, c := range m.Components {
		if c == "agent-device" {
			return true
		}
	}
	return false
}

// machineReach says how well one machine answers, so the session picker can
// warn before the operator picks a machine that will not answer.
func machineReach(inv *status.Report, name string) string {
	if inv == nil {
		return "unknown"
	}
	for _, row := range inv.Machines {
		if row.Name == name {
			return reachOf(row)
		}
	}
	return "unknown"
}

// preferredMachine names the machine a session starts on when the operator
// has not picked one. A machine on this computer always answers, so it
// comes first; a remote machine may or may not answer today, so the first
// remote one is the fallback.
func preferredMachine(d *config.Doc, machines []string) string {
	for _, name := range machines {
		m, ok := d.Config.Machines[name]
		if !ok || m.Origin == nil {
			continue
		}
		inst, ok := d.Config.Origins[*m.Origin]
		if !ok {
			continue
		}
		if inst.Type == "local" {
			return name
		}
	}
	if len(machines) > 0 {
		return machines[0]
	}
	return ""
}

// minutesLeft says how long a session has, in words a person can read.
func minutesLeft(s sessionView) string {
	if s.State != session.StateOpen {
		return "no time"
	}
	if s.TimeLeft <= 0 {
		return "no time"
	}
	m := s.TimeLeft / 60
	if m < 1 {
		return fmt.Sprintf("%d seconds", s.TimeLeft)
	}
	if m == 1 {
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", m)
}
