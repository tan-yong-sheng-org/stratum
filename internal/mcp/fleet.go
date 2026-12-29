package mcp

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fleet is the set of machines the server exposes.
type fleet struct {
	doc  *config.Doc
	opts Options
}

// machine is one machine in scope.
type machine struct {
	name string
	cfg  config.Machine
}

// scope returns the machine names the server was given, in name order and
// without repeats.
//
// A name given twice is one machine, not two: the server must not list a
// machine twice, nor reach its origin twice for one call.
func (f *fleet) scope() []string {
	if len(f.opts.Hosts) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(f.opts.Hosts))
	out := make([]string, 0, len(f.opts.Hosts))
	for _, name := range f.opts.Hosts {
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// allowed returns the machines the server serves.
//
// A server given a scope serves those machines; a server given none serves
// every machine the config holds.
func (f *fleet) allowed() []string {
	if scope := f.scope(); len(scope) > 0 {
		return scope
	}
	out := make([]string, 0, len(f.doc.Config.Machines))
	for name := range f.doc.Config.Machines {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// machines returns the machines in scope, by name.
//
// The order is the name order, so what the client sees does not change
// from one call to the next.
func (f *fleet) machines() []machine {
	if scope := f.scope(); len(scope) > 0 {
		out := make([]machine, 0, len(scope))
		for _, name := range scope {
			cfg, ok := f.doc.Config.Machines[name]
			if !ok {
				continue
			}
			out = append(out, machine{name: name, cfg: cfg})
		}
		return out
	}
	out := make([]machine, 0, len(f.doc.Config.Machines))
	for name, cfg := range f.doc.Config.Machines {
		out = append(out, machine{name: name, cfg: cfg})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// participating returns the machines in scope whose origin plugin is
// loaded.
//
// A machine with no origin, or one whose origin plugin is not loaded, does
// not take part: stratum cannot reach it, so it does not decide what the
// server may offer.
func (f *fleet) participating() []machine {
	var out []machine
	for _, m := range f.machines() {
		if f.doc.MachineOriginPlugin(m.cfg) != nil {
			out = append(out, m)
		}
	}
	return out
}

// listed reports whether a tool belongs in the tool list.
//
// A tool that needs an origin verb is offered only when every machine in
// scope that takes part can run it. With no machine taking part there is
// nothing to run it on, so only the tools that need no origin are listed.
func (f *fleet) listed(t tool) bool {
	if t.verb == "" {
		return true
	}
	participants := f.participating()
	if len(participants) == 0 {
		return false
	}
	for _, m := range participants {
		if !f.doc.MachineOriginPlugin(m.cfg).HasVerb(t.verb) {
			return false
		}
	}
	return true
}

// unavailable explains why a tool this fleet cannot run was refused.
func (f *fleet) unavailable(t tool) string {
	var lacking []string
	for _, m := range f.participating() {
		plugin := f.doc.MachineOriginPlugin(m.cfg)
		if !plugin.HasVerb(t.verb) {
			lacking = append(lacking, fmt.Sprintf("%s (origin %s)", m.name, m.originLabel(f.doc)))
		}
	}
	if len(lacking) == 0 {
		return fmt.Sprintf("no machine in scope has an origin that supports the %q verb, so %s cannot run", t.verb, t.name)
	}
	return fmt.Sprintf("the %q verb is missing on %s, so %s cannot run on this fleet", t.verb, strings.Join(lacking, ", "), t.name)
}

// inScope reports whether a machine is inside the server's scope.
func (f *fleet) inScope(host string) bool {
	if scope := f.scope(); len(scope) > 0 {
		for _, name := range scope {
			if name == host {
				return true
			}
		}
		return false
	}
	_, ok := f.doc.Config.Machines[host]
	return ok
}

// outOfScope is the answer for a machine the server does not serve.
//
// The allowed machines are named, so a client that asked for the wrong one
// knows what it can use.
func (f *fleet) outOfScope(host string) string {
	allowed := f.allowed()
	if len(allowed) == 0 {
		return fmt.Sprintf("machine %q is outside this server's scope", host)
	}
	return fmt.Sprintf("machine %q is outside this server's scope (allowed: %s)", host, strings.Join(allowed, ", "))
}

// originLabel names the origin a machine comes from.
//
// The label is the instance the config gives the machine, and the type that
// instance points at. The two are often different strings ("here" is a
// local origin), and a message that names only one of them leaves the
// reader guessing which origin the machine actually comes from.
func (m machine) originLabel(doc *config.Doc) string {
	if m.cfg.Origin == nil {
		return "none"
	}
	instance := *m.cfg.Origin
	typ := instance
	if inst, ok := doc.Config.Origins[instance]; ok {
		typ = inst.Type
	}
	if typ == instance {
		return instance
	}
	return instance + ", type " + typ
}

// originVerbs returns the verbs the machine's origin supports.
func (m machine) originVerbs(doc *config.Doc) []string {
	plugin := doc.MachineOriginPlugin(m.cfg)
	if plugin == nil {
		return nil
	}
	verbs := append([]string(nil), plugin.Verbs...)
	sort.Strings(verbs)
	return verbs
}

// lifecycle starts or stops one machine.
//
// The progress lines the CLI prints on stdout are collected here and
// returned as the answer, so the JSON-RPC stream on stdout stays clean.
// The stop confirmation is answered with yes: an agent cannot answer a
// prompt, and the caller asked for the stop.
//
// The machine is named, never implied. A call that reached every machine in
// the config would change machines the client never picked, and the
// confirmation that guards a stop cannot be answered by an agent.
func (f *fleet) lifecycle(verb, host string) (toolAnswer, *rpcError) {
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	var buf bytes.Buffer
	opts := apply.LifecycleOptions{Host: host, Yes: true, Writer: &buf}
	var err error
	if verb == "start" {
		err = apply.Start(f.doc, opts)
	} else {
		err = apply.Stop(f.doc, opts)
	}
	text := strings.TrimRight(buf.String(), "\n")
	if err != nil {
		if text == "" {
			return failed(err.Error()), nil
		}
		return failed(text + "\n" + err.Error()), nil
	}
	if text == "" {
		text = "nothing to do"
	}
	return ok(text, map[string]any{"host": host, "status": text}), nil
}
