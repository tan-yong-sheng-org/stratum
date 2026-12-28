package webui

// The property tests for the guided edits to the fleet config.
//
// The edits rewrite the fleet config's text. The one thing they must not
// do is lose a line the operator wrote: a fleet config carries its
// comments, and an edit that drops them loses the operator's notes.
//
// So the property is over the text. When an edit is composed, every
// comment line the file had before is still there, unaltered and the same
// number of times, and the edit adds no comment of its own.

import (
	"regexp"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// propToken is the shape a fuzzed name may take. A name with a quote, a
// bracket or a newline in it is not a config value, so those inputs are
// outside the domain of the property.
var propToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// propKeyComment is the comment on the machine's components key. It is not
// a comment line of its own, so the comment check does not see it. The edit
// rewrites that key, and the note beside it has to survive as well.
const propKeyComment = "# the apps on this machine"

// propFleetText is the fleet config the property is stated over. Its
// comments sit in the places a fleet config has them: a header comment, a
// comment inside a table, a comment after a table's keys, a comment after
// the last table and a comment before the next section.
func propFleetText(machine string) string {
	lines := []string{
		"# the fleet config for stratum",
		"# every machine below lives on the local origin",
		"",
		"[origins]",
		"# the origin every machine lives on",
		"[origins.local]",
		"type = \"local\"",
		"",
		"[machines]",
		"# the machine the fleet starts with",
		"[machines." + machine + "]",
		"# the origin this machine lives on",
		"origin = \"local\"",
		"components = [\"agent-x\"]  " + propKeyComment,
		"# a comment after the machine's keys",
		"",
		"# a trailing comment after the last table",
		"",
		"[clients]",
		"# the client the fleet drives",
		"[clients.pi]",
		"type = \"agent\"",
		"",
	}
	return strings.Join(lines, "\n")
}

// propComments returns the comment lines of a config text: the lines that
// hold nothing but a comment.
func propComments(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			out = append(out, line)
		}
	}
	return out
}

// propCheckCommentsKept checks that an edit kept every comment line the
// file had, unaltered and the same number of times, and added none of its
// own.
func propCheckCommentsKept(t *testing.T, base, composed string) {
	t.Helper()
	before := map[string]int{}
	for _, line := range propComments(base) {
		before[line]++
	}
	after := map[string]int{}
	for _, line := range propComments(composed) {
		after[line]++
	}
	for line, n := range before {
		if after[line] != n {
			t.Errorf("the comment %q was changed by the edit (was %d, now %d):\n%s",
				line, n, after[line], composed)
		}
	}
	for line, n := range after {
		if before[line] != n {
			t.Errorf("the edit added the comment %q:\n%s", line, composed)
		}
	}
}

// propKind is the kind an app has. Only an agent changes the machine's
// default agent, so the kind is fuzzed as "agent" and anything else.
func propKind(kind string) string {
	if kind == "agent" {
		return config.KindAgent
	}
	return config.KindInstall
}

// propMachineDoc is the fleet the machine edit reads: the machines the
// fleet already has, the origins a machine may live on, and the apps the
// kit ships.
func propMachineDoc(origin, agent string) *config.Doc {
	doc := &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{
				"local": {Type: "local"},
			},
			Machines: map[string]config.Machine{
				"dev-box": {},
			},
		},
		Components: map[string]*config.Component{
			"agent-x": {Name: "agent-x", Kind: config.KindAgent},
		},
	}
	if origin != "" {
		doc.Config.Origins[origin] = config.Origin{Type: "local"}
	}
	if agent != "" {
		doc.Components[agent] = &config.Component{Name: agent, Kind: config.KindAgent}
	}
	return doc
}

// propAppDoc is the fleet the app edit reads: the machine the app goes on,
// the origins and the apps the kit ships.
func propAppDoc(machine, component, kind string) *config.Doc {
	return &config.Doc{
		Config: &config.Config{
			Origins: map[string]config.Origin{
				"local": {Type: "local"},
			},
			Machines: map[string]config.Machine{
				machine: {},
			},
		},
		Components: map[string]*config.Component{
			"agent-x": {Name: "agent-x", Kind: config.KindAgent},
			component: {Name: component, Kind: propKind(kind)},
		},
	}
}

// TestComposeMachineKeepsTheComments checks that adding a machine leaves
// every comment line of the file alone.
func TestComposeMachineKeepsTheComments(t *testing.T) {
	base := propFleetText("dev-box")
	cases := []struct {
		name string
		req  machineRequest
	}{
		{"a machine without an agent", machineRequest{Name: "new-box", Origin: "local"}},
		{"a machine with an agent", machineRequest{Name: "new-box", Origin: "local", Agent: "agent-x"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := propMachineDoc(c.req.Origin, c.req.Agent)
			edit, err := composeMachine(base, doc, c.req)
			if err != nil {
				t.Fatalf("composeMachine: %v", err)
			}
			propCheckCommentsKept(t, base, edit.Text)
			if !strings.Contains(edit.Text, propKeyComment) {
				t.Errorf("the comment on the components key was lost:\n%s", edit.Text)
			}
			if !strings.Contains(edit.Text, "[machines.new-box]") {
				t.Errorf("the machine was not added:\n%s", edit.Text)
			}
		})
	}
}

// TestComposeAppKeepsTheComments checks that putting an app on a machine
// leaves every comment line of the file alone.
func TestComposeAppKeepsTheComments(t *testing.T) {
	base := propFleetText("dev-box")
	cases := []struct {
		name    string
		comp    string
		kind    string
		wantErr bool
	}{
		{"an app", "new-app", "install", false},
		{"an agent", "new-agent", "agent", false},
		{"an app the machine already has", "agent-x", "install", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			doc := propAppDoc("dev-box", c.comp, c.kind)
			edit, err := composeApp(base, doc, appRequest{Machine: "dev-box", Component: c.comp})
			if c.wantErr {
				if err == nil {
					t.Fatalf("the edit was made, but it should have been refused:\n%s", edit.Text)
				}
				if edit.Text != "" {
					t.Errorf("a refused edit wrote text: %q", edit.Text)
				}
				return
			}
			if err != nil {
				t.Fatalf("composeApp: %v", err)
			}
			propCheckCommentsKept(t, base, edit.Text)
			if !strings.Contains(edit.Text, propKeyComment) {
				t.Errorf("the comment on the components key was lost:\n%s", edit.Text)
			}
			if !strings.Contains(edit.Text, "\"new-") {
				t.Errorf("the app was not added:\n%s", edit.Text)
			}
		})
	}
}

// FuzzComposeMachineKeepsTheComments is the property for the machine edit:
// composing it never drops, changes or invents a comment line.
func FuzzComposeMachineKeepsTheComments(f *testing.F) {
	f.Add("new-box", "local", "agent-x")
	f.Add("box-2", "work", "")
	f.Add("a_b-c", "origin-1", "agent-1")

	f.Fuzz(func(t *testing.T, name, origin, agent string) {
		if !machineName.MatchString(name) {
			// A name the edit refuses is not a machine in the file, so
			// there is no edit to keep the comments of.
			return
		}
		if !propToken.MatchString(origin) {
			// The origin is written into the file as a value. A name
			// with a quote or a newline in it is not one.
			return
		}
		if agent != "" && !propToken.MatchString(agent) {
			// The agent is written into the file as a value too.
			return
		}
		base := propFleetText("dev-box")
		doc := propMachineDoc(origin, agent)
		edit, err := composeMachine(base, doc, machineRequest{Name: name, Origin: origin, Agent: agent})
		if err != nil {
			// A refused edit composes no text, so there is no file that
			// could have lost a comment.
			if edit.Text != "" {
				t.Fatalf("the edit failed but still wrote text: %q", edit.Text)
			}
			return
		}
		propCheckCommentsKept(t, base, edit.Text)
		if !strings.Contains(edit.Text, propKeyComment) {
			t.Errorf("the comment on the components key was lost:\n%s", edit.Text)
		}
	})
}

// FuzzComposeAppKeepsTheComments is the property for the app edit: putting
// an app on a machine never drops, changes or invents a comment line.
func FuzzComposeAppKeepsTheComments(f *testing.F) {
	f.Add("dev-box", "new-app", "install")
	f.Add("box-1", "new-agent", "agent")
	f.Add("m", "agent-x", "install")

	f.Fuzz(func(t *testing.T, machine, component, kind string) {
		if !machineName.MatchString(machine) {
			// The machine's name opens a table in the file. A name
			// with a bracket or a newline in it is not a table name.
			return
		}
		if !propToken.MatchString(component) {
			// The app's name is written into the file as a value.
			return
		}
		base := propFleetText(machine)
		doc := propAppDoc(machine, component, kind)
		edit, err := composeApp(base, doc, appRequest{Machine: machine, Component: component})
		if err != nil {
			// A refused edit composes no text, so there is no file that
			// could have lost a comment.
			if edit.Text != "" {
				t.Fatalf("the edit failed but still wrote text: %q", edit.Text)
			}
			return
		}
		propCheckCommentsKept(t, base, edit.Text)
		if !strings.Contains(edit.Text, propKeyComment) {
			t.Errorf("the comment on the components key was lost:\n%s", edit.Text)
		}
	})
}
