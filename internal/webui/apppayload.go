package webui

// The Apps screen: the components the fleet can run, the views they fall
// into, and what each one needs.

import (
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// AppItem is one component in the catalog.
type AppItem struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Key is the component's registration key. The page names a
	// component by it when it asks for a component's own config.
	Key string `json:"key"`
	// Configurable says the component declares settings of its own, so
	// the page offers to edit them.
	Configurable bool     `json:"configurable"`
	Homepage     string   `json:"homepage,omitempty"`
	Group        string   `json:"group"`
	On           []string `json:"on"`
	// View says which of the three Apps views this belongs to: "apps",
	// "setup" or "code".
	View string `json:"view"`
	// Target names the agent a package extends. Only packages have one.
	Target string `json:"target,omitempty"`
	// Requires lists the components this one needs before it works.
	Requires []string `json:"requires,omitempty"`
	// Execution says how the component runs: "daemon" or "foreground".
	// It is a property of the component, not a kind of its own.
	Execution string `json:"execution,omitempty"`
	// Packages are the components that extend an agent. They sit under
	// the agent they belong to instead of standing on their own.
	Packages []AppItem `json:"packages,omitempty"`
	// Gateway is the form for this component's gateway. A component
	// that declares no gateway has none.
	Gateway *GatewayForm `json:"gateway,omitempty"`
}

// AppsPayload is the Apps screen: one screen, three views.
type AppsPayload struct {
	Apps       []AppItem `json:"apps"`
	Machines   []string  `json:"machines"`
	ObservedAt time.Time `json:"observed_at"`
}

// appsPayload builds the Apps screen: one screen with three views.
//
//   - "apps" holds the installs and the agents. An agent is an App.
//   - "setup" holds the configure components.
//   - "code" holds the sync components: the code sources and codebases.
//
// A package extends one agent, so it hangs under that agent instead of
// standing on its own in the Apps list.
func appsPayload(d *config.Doc) AppsPayload {
	p := AppsPayload{Apps: []AppItem{}, Machines: []string{}, ObservedAt: time.Now()}
	for name := range d.Config.Machines {
		p.Machines = append(p.Machines, name)
	}
	sort.Strings(p.Machines)
	on := map[string][]string{}
	for name, m := range d.Config.Machines {
		for _, c := range m.Components {
			on[c] = append(on[c], name)
		}
		if m.Profile == "" {
			continue
		}
		pr, ok := d.Config.Profiles[m.Profile]
		if !ok {
			continue
		}
		for _, c := range pr.Components {
			on[c] = append(on[c], name)
		}
	}
	names := make([]string, 0, len(d.Components))
	for name := range d.Components {
		names = append(names, name)
	}
	sort.Strings(names)

	// The gateway form needs to know whether a value is already saved. A
	// file that cannot be parsed is read as empty here: the write path
	// refuses it with a plain message instead of guessing.
	auth, _ := readAuthDoc(d.Dir)

	// Packages are collected first so they can be attached to the agent
	// they extend.
	packages := map[string][]AppItem{}
	for _, name := range names {
		c := d.Components[name]
		if c == nil || c.Kind != config.KindPackage {
			continue
		}
		item := appItem(c, on)
		item.View = "apps"
		item.Gateway = gatewayForm(d, c, auth)
		for _, target := range packageTargets(d, c) {
			// Each copy says which agent it hangs under, so the card
			// can name it.
			entry := item
			entry.Target = target
			packages[target] = append(packages[target], entry)
		}
	}

	for _, name := range names {
		c := d.Components[name]
		if c == nil || c.Kind == config.KindPackage {
			continue
		}
		item := appItem(c, on)
		item.View = appView(c.Kind)
		item.Packages = packages[c.Name]
		item.Gateway = gatewayForm(d, c, auth)
		p.Apps = append(p.Apps, item)
	}
	return p
}

// appItem is one component, with where it is installed.
func appItem(c *config.Component, on map[string][]string) AppItem {
	machines := on[c.Name]
	sort.Strings(machines)
	item := AppItem{
		Name:        c.Name,
		Description: c.Description,
		Key:         c.Key(),
		// A component that declares a [config] table has settings of its
		// own, so the page offers to edit them.
		Configurable: len(c.Config) > 0,
		Homepage:     c.Homepage,
		Group:        appGroup(c),
		On:           machines,
	}
	if len(c.Requires) > 0 {
		item.Requires = append([]string{}, c.Requires...)
		sort.Strings(item.Requires)
	}
	if c.Daemon {
		item.Execution = "daemon"
	} else {
		item.Execution = "foreground"
	}
	return item
}

// appView says which of the three Apps views a component belongs to.
func appView(kind string) string {
	switch kind {
	case config.KindConfigure:
		return "setup"
	case config.KindSync:
		return "code"
	default:
		return "apps"
	}
}

// packageTargets says which agents a package extends. The wildcard means
// every agent in the kit. A package that names no agent has no home in the
// Apps view, so it is left out of the list rather than shown as an App of
// its own.
func packageTargets(d *config.Doc, c *config.Component) []string {
	if c.Targets == "" {
		return nil
	}
	if c.Targets == config.TargetAllAgents {
		var out []string
		for name, comp := range d.Components {
			if comp != nil && comp.Kind == config.KindAgent {
				out = append(out, name)
			}
		}
		sort.Strings(out)
		return out
	}
	if t, ok := d.Components[c.Targets]; ok && t != nil && t.Kind == config.KindAgent {
		return []string{c.Targets}
	}
	var out []string
	for _, name := range strings.Split(c.Targets, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if t, ok := d.Components[name]; ok && t != nil && t.Kind == config.KindAgent {
			out = append(out, name)
		}
	}
	return out
}

// appGroup names a component the way the surface talks about it. The
// internal kinds stay internal.
func appGroup(c *config.Component) string {
	switch c.Kind {
	case config.KindAgent:
		return "agent"
	case config.KindSync:
		return "files"
	case config.KindConfigure:
		return "settings"
	case config.KindPackage:
		return "library"
	default:
		return "app"
	}
}
