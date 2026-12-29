package webui

// The composition of a fleet config edit.
//
// Two edits compose the fleet config's text: adding a machine to the fleet,
// and putting an app on a machine. Each one returns the whole file's text
// with the change in it, and a sentence saying what the change does.
//
// Neither writes anything. The handlers that answer the operator are in
// fleetproposal.go, and the TOML text primitives they use are in
// tomledit.go.

import (
	"errors"
	"regexp"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// machineName is the shape a machine's name must have to be used as a table
// name in the fleet config. A name with a dot in it would mean a different
// table in TOML, so it is refused rather than repaired.
var machineName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// composeMachine returns the fleet config text with a machine added to it.
//
// The new table goes at the end of the machines section, before whatever
// came after the machines, so the file keeps its shape.
func composeMachine(base string, doc *config.Doc, req machineRequest) (fleetEdit, error) {
	if req.Name == "" {
		return fleetEdit{}, errors.New("give the machine a name")
	}
	if !machineName.MatchString(req.Name) {
		return fleetEdit{}, errors.New("a machine name can use letters, digits, dashes and underscores only")
	}
	if doc == nil || doc.Config == nil {
		return fleetEdit{}, errors.New("the fleet config could not be read")
	}
	for name := range doc.Config.Machines {
		if strings.EqualFold(name, req.Name) {
			return fleetEdit{}, errors.New("this fleet already has a machine called " + name)
		}
	}
	if req.Origin == "" {
		return fleetEdit{}, errors.New("pick the origin the machine lives on")
	}
	if _, ok := doc.Config.Origins[req.Origin]; !ok {
		return fleetEdit{}, errors.New("this fleet has no origin called " + req.Origin)
	}

	block := []string{"[machines." + req.Name + "]", "origin = \"" + req.Origin + "\""}
	note := "This adds " + req.Name + " to the fleet config. The machine is not created until you run the commands below."
	if req.Agent != "" {
		c, ok := doc.Components[req.Agent]
		if !ok {
			return fleetEdit{}, errors.New("this kit has no app called " + req.Agent)
		}
		if c.Kind != config.KindAgent {
			return fleetEdit{}, errors.New(req.Agent + " is not an agent, so it cannot be a machine's default agent")
		}
		block = append(block,
			"components = [\""+req.Agent+"\"]",
			"default_agent = \""+req.Agent+"\"")
		note = "This adds " + req.Name + " to the fleet config with " + req.Agent +
			" as its agent. The machine is not created until you run the commands below."
	}

	lines := strings.Split(base, "\n")
	out := insertTable(lines, sectionInsertAt(lines, machineHeader), block)
	return fleetEdit{Text: strings.Join(out, "\n"), Note: note}, nil
}

// machineHeader says whether a line opens a machine's own table or one of
// its sub-tables.
func machineHeader(line string) bool {
	name := tableName(line)
	return name == "[machines]" || strings.HasPrefix(name, "[machines.")
}

// composeApp returns the fleet config text with an app added to a machine's
// list of components.
func composeApp(base string, doc *config.Doc, req appRequest) (fleetEdit, error) {
	if doc == nil || doc.Config == nil {
		return fleetEdit{}, errors.New("the fleet config could not be read")
	}
	if req.Machine == "" {
		return fleetEdit{}, errors.New("pick the machine to put the app on")
	}
	if req.Component == "" {
		return fleetEdit{}, errors.New("pick the app to put on the machine")
	}
	comp, ok := doc.Components[req.Component]
	if !ok {
		return fleetEdit{}, errors.New("this kit has no app called " + req.Component)
	}

	lines := strings.Split(base, "\n")
	head, end, ok := machineTable(lines, req.Machine)
	if !ok {
		return fleetEdit{}, errors.New("this fleet has no machine called " + req.Machine +
			". Add it first, or edit the config by hand.")
	}

	after, err := addComponent(lines, head, end, req.Component)
	if err != nil {
		return fleetEdit{}, err
	}
	lines = after.lines

	// A default agent is set only when the app is an agent and the machine
	// does not have one yet.
	note := "This puts " + req.Component + " on " + req.Machine + "."
	if comp.Kind == config.KindAgent {
		if findKey(lines, head+1, after.end, "default_agent") < 0 {
			lines = insertLine(lines, after.at, "default_agent = \""+req.Component+"\"")
			after.end++
			note = "This puts " + req.Component + " on " + req.Machine + " and makes it the machine's default agent."
		} else {
			note = "This puts " + req.Component + " on " + req.Machine +
				". The machine already has a default agent, so that does not change."
		}
	}
	return fleetEdit{Text: strings.Join(lines, "\n"), Note: note}, nil
}

// machineTable finds a machine's table in the config lines. It returns the
// index of the header line, the index of the first line after the table, and
// whether the table was found at all.
//
// The header must be the machine's own table. A sub-table such as
// [machines.dev-box.env] belongs to the machine but is not it.
func machineTable(lines []string, machine string) (int, int, bool) {
	want := "[machines." + machine + "]"
	head := -1
	for i, line := range lines {
		name := tableName(line)
		if name == "" {
			continue
		}
		if head == -1 {
			if name == want {
				head = i
			}
			continue
		}
		return head, i, true
	}
	if head == -1 {
		return 0, 0, false
	}
	return head, len(lines), true
}

// appEdit is where an app was put, and where the machine's table ends
// after the edit.
type appEdit struct {
	// lines is the file's lines with the app in it.
	lines []string
	// at is the index the first line after the components value sits on.
	at int
	// end is the index the first line after the machine's table sits on.
	end int
}

// addComponent adds an app to a machine's components list.
//
// The list can be written on one line or over many, and it can be missing
// altogether. Each shape is handled the way the file already writes it, so
// the difference the operator sees is the one line that changed.
func addComponent(lines []string, head, end int, item string) (appEdit, error) {
	idx := findKey(lines, head+1, end, "components")
	if idx < 0 {
		// The machine has no components list yet: one goes right after
		// the header.
		out := insertLine(lines, head+1, "components = [\""+item+"\"]")
		return appEdit{lines: out, at: head + 2, end: end + 1}, nil
	}

	line := lines[idx]
	open := strings.Index(line, "[")
	closing := strings.LastIndex(line, "]")
	if open >= 0 && closing > open {
		// The list is on one line.
		items := splitItems(line[open+1 : closing])
		if hasItem(items, item) {
			return appEdit{}, errors.New("that machine already has " + item)
		}
		items = append(items, "\""+item+"\"")
		out := append([]string{}, lines...)
		out[idx] = line[:open+1] + strings.Join(items, ", ") + line[closing:]
		return appEdit{lines: out, at: idx + 1, end: end}, nil
	}

	// The list runs over more than one line. The line that closes it is
	// the one that ends with the bracket.
	closingLine := -1
	for i := idx + 1; i < end; i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), "]") {
			closingLine = i
			break
		}
	}
	if closingLine < 0 {
		return appEdit{}, errors.New("the components list of that machine is not closed. Fix it in the config editor.")
	}
	items := multiLineItems(lines[idx+1 : closingLine])
	if hasItem(items, item) {
		return appEdit{}, errors.New("that machine already has " + item)
	}
	indent := "  "
	if closingLine > idx+1 {
		indent = indentOf(lines[closingLine-1])
	}
	entry := indent + "\"" + item + "\""
	out := append([]string{}, lines...)
	if strings.HasSuffix(strings.TrimSpace(out[closingLine-1]), ",") {
		entry += ","
	} else {
		out[closingLine-1] += ","
	}
	out = insertLine(out, closingLine, entry)
	return appEdit{lines: out, at: closingLine + 2, end: end + 1}, nil
}
