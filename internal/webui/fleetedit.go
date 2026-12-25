package webui

// The guided edits to the fleet config.
//
// The surface writes the fleet config and nothing else. These two handlers
// compose that file's text - adding a machine to the fleet, and putting an
// app on a machine - and they write nothing at all. Each one returns the
// text it would write, the difference against the file on disk, and the
// checks that text passes.
//
// The operator saves that text from the same place every other fleet config
// edit is saved: POST /api/config/save, the only path in the surface that
// writes a file. It checks the text first, and it refuses a file that
// changed while the operator was reading it.
//
// So there is no apply, no create on a provider, no delete, no lifecycle and
// no secret anywhere in here. Those are the CLI's job. See ADR-021.

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// FleetProposal is a change to the fleet config that has not been written.
type FleetProposal struct {
	// OK is true when the proposed text passes every check.
	OK bool `json:"ok"`
	// Note says what the change does, in one sentence.
	Note string `json:"note"`
	// Text is the whole file's text with the change in it.
	Text string `json:"text"`
	// Hash is the hash of the file on disk the text was composed against.
	// The save carries it back, so a file that changed since is spotted.
	Hash string `json:"hash"`
	// Diff is the difference between the file on disk and the text.
	Diff []DiffLine `json:"diff"`
	// Problems is one plain sentence per problem found.
	Problems []string `json:"problems"`
	// Commands are the CLI commands that carry the change out.
	Commands []string `json:"commands"`
	// Warning says why the change needs the operator to confirm it first.
	// When it is set, there is no text, no diff and nothing to save yet.
	Warning string `json:"warning"`
}

// machineRequest is what the operator chose to add a machine.
type machineRequest struct {
	// Name is the machine's name in the fleet config.
	Name string `json:"name"`
	// Origin is the name of the origin instance the machine lives on.
	Origin string `json:"origin"`
	// Agent is the agent the machine runs, if any.
	Agent string `json:"agent"`
	// Confirm says the operator has read the warning about a machine that
	// does not live on their own laptop.
	Confirm bool `json:"confirm"`
}

// appRequest is what the operator chose to put on a machine.
type appRequest struct {
	// Machine is the machine's name in the fleet config.
	Machine string `json:"machine"`
	// Component is the name of the app to put on it.
	Component string `json:"component"`
	// Confirm says the operator has read the warning about a machine that
	// does not live on their own laptop.
	Confirm bool `json:"confirm"`
}

// fleetEdit is a change to the fleet config: the text, and what to say
// about it.
type fleetEdit struct {
	// Text is the whole file's text with the change in it.
	Text string
	// Note says what the change does.
	Note string
}

// apiFleetMachine proposes adding a machine to the fleet config.
//
// It writes nothing. The text it returns is what the file would hold, and
// the operator saves it through POST /api/config/save, the same place every
// other fleet config edit is saved from.
func (s *Server) apiFleetMachine(w http.ResponseWriter, r *http.Request) {
	var req machineRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Origin = strings.TrimSpace(req.Origin)
	req.Agent = strings.TrimSpace(req.Agent)

	doc, raw, err := s.fleetFile()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// A machine on an origin that is not the operator's own laptop gets a
	// warning and a confirm first. The operator may well mean it - a fleet
	// has more than one machine - but a gateway or a secret must never
	// land on a cloud VM, so the surface asks before it composes anything.
	if !req.Confirm {
		if warning := notLaptopWarning(doc, req.Origin); warning != "" {
			writeJSON(w, FleetProposal{
				OK:      false,
				Note:    "This machine needs a confirm before it is added.",
				Warning: warning,
			})
			return
		}
	}
	edit, err := composeMachine(string(raw), doc, req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.writeProposal(w, raw, edit, []string{"stratum plan", "stratum apply " + req.Name})
}

// notLaptopWarning says why a machine on this origin needs a confirm, and
// returns "" when it does not.
//
// The local origin is the operator's own machine - the laptop. Every other
// origin is somewhere else: a cloud box, a sandbox, a remote host. A
// gateway or a secret must never land on one of those, so the surface asks
// before it writes a machine there.
//
// An origin the fleet does not have is not this warning's business: the
// compose step says so in its own words, and a warning on top of it would
// hide the real problem.
func notLaptopWarning(doc *config.Doc, origin string) string {
	if doc == nil || doc.Config == nil {
		return ""
	}
	o, ok := doc.Config.Origins[origin]
	if !ok {
		return ""
	}
	if o.Type == "local" {
		return ""
	}
	return "A machine on " + origin + " does not live on your own laptop. " +
		"A gateway or a secret must never land on a cloud VM, so add it only if you are sure it is not one."
}

// apiFleetApp proposes putting an app on a machine.
//
// It writes nothing, for the same reason as apiFleetMachine.
func (s *Server) apiFleetApp(w http.ResponseWriter, r *http.Request) {
	var req appRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Machine = strings.TrimSpace(req.Machine)
	req.Component = strings.TrimSpace(req.Component)

	doc, raw, err := s.fleetFile()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// An app on a machine that does not live on the operator's own laptop
	// gets the same warning and the same confirm as the machine itself: an
	// app can carry a secret binding, and a secret must never land on a
	// cloud VM.
	if !req.Confirm {
		if warning := notLaptopWarning(doc, machineOrigin(doc, req.Machine)); warning != "" {
			writeJSON(w, FleetProposal{
				OK:      false,
				Note:    "This app needs a confirm before it is put on the machine.",
				Warning: warning,
			})
			return
		}
	}
	edit, err := composeApp(string(raw), doc, req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	s.writeProposal(w, raw, edit, []string{"stratum plan", "stratum apply " + req.Machine})
}

// fleetFile reads the fleet config and the bytes it was read from.
func (s *Server) fleetFile() (*config.Doc, []byte, error) {
	doc, err := config.Load(s.dir)
	if err != nil {
		return nil, nil, errors.New("the fleet config could not be read: " + err.Error())
	}
	raw, err := os.ReadFile(filepath.Join(s.dir, configFileName))
	if err != nil {
		return nil, nil, errors.New("the fleet config could not be read: " + err.Error())
	}
	return doc, raw, nil
}

// writeProposal checks a proposed text and answers with it. The text is
// checked against the very bytes it was composed from, so the difference
// and the hash belong to the same file.
func (s *Server) writeProposal(w http.ResponseWriter, raw []byte, edit fleetEdit, commands []string) {
	check, cerr := s.checkConfigAgainst(raw, edit.Text)
	if cerr != nil {
		writeError(w, cerr.code, cerr.msg)
		return
	}
	writeJSON(w, FleetProposal{
		OK:       check.OK,
		Note:     edit.Note,
		Text:     edit.Text,
		Hash:     check.Hash,
		Diff:     check.Diff,
		Problems: check.Problems,
		Commands: commands,
	})
}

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

// sectionInsertAt returns the line a new table goes on.
//
// The table goes at the end of its section: after the last table of that
// kind and its own sub-tables, and before the next table of another kind.
// A file with no such section yet has no such place, so the table goes at
// the end of the file.
func sectionInsertAt(lines []string, isHeader func(string) bool) int {
	last := -1
	for i, line := range lines {
		if isHeader(line) {
			last = i
		}
	}
	if last < 0 {
		return len(lines)
	}

	// The section ends at the next table of another kind.
	at := len(lines)
	for i := last + 1; i < len(lines); i++ {
		if tableName(lines[i]) != "" {
			at = i
			break
		}
	}
	// Blank lines and comments at the end of the section stay where they
	// are, so the new table goes before them.
	for at > last+1 {
		t := strings.TrimSpace(lines[at-1])
		if t == "" || strings.HasPrefix(t, "#") {
			at--
			continue
		}
		break
	}
	return at
}

// machineHeader says whether a line opens a machine's own table or one of
// its sub-tables.
func machineHeader(line string) bool {
	name := tableName(line)
	return name == "[machines]" || strings.HasPrefix(name, "[machines.")
}

// insertTable puts a table into the file's lines.
//
// The table is separated from what is around it by a blank line, and the
// file keeps the trailing newline it had.
func insertTable(lines []string, at int, block []string) []string {
	// A file that ends with a newline splits into a last empty line. It is
	// put back at the end, so the file does not change shape.
	trailing := len(lines) > 0 && lines[len(lines)-1] == ""
	if trailing {
		lines = lines[:len(lines)-1]
	}
	if at > len(lines) {
		at = len(lines)
	}

	out := make([]string, 0, len(lines)+len(block)+2)
	out = append(out, lines[:at]...)
	if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
		out = append(out, "")
	}
	out = append(out, block...)

	rest := lines[at:]
	for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
		rest = rest[1:]
	}
	if len(rest) > 0 {
		out = append(out, "")
		out = append(out, rest...)
	}
	if trailing {
		out = append(out, "")
	}
	return out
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

// tableName returns the table header a line holds, with any comment after
// it removed. It is empty for a line that is not a table header.
func tableName(line string) string {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "[") {
		return ""
	}
	if i := strings.Index(t, " #"); i >= 0 {
		t = strings.TrimSpace(t[:i])
	}
	if !strings.HasSuffix(t, "]") {
		return ""
	}
	return t
}

// findKey finds a key inside a table's lines. It returns the index of the
// line that holds it, or -1 when the table does not hold it.
func findKey(lines []string, from, to int, key string) int {
	for i := from; i < to && i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, key) {
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(t, key)), "=") {
			continue
		}
		return i
	}
	return -1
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

// insertLine puts a line into a list of lines at an index.
func insertLine(lines []string, at int, line string) []string {
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = line
	return lines
}

// splitItems splits the inside of an array into its items. A comma inside a
// quoted string does not end an item.
func splitItems(inner string) []string {
	var items []string
	var cur strings.Builder
	quoted := false
	for _, r := range inner {
		switch {
		case r == '"':
			quoted = !quoted
			cur.WriteRune(r)
		case r == ',' && !quoted:
			items = append(items, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		items = append(items, s)
	}
	return items
}

// multiLineItems reads the items of an array that runs over more than one
// line.
func multiLineItems(lines []string) []string {
	var items []string
	for _, line := range lines {
		t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ","))
		if t == "" || t == "]" {
			continue
		}
		items = append(items, t)
	}
	return items
}

// hasItem says whether an array already holds an item.
func hasItem(items []string, item string) bool {
	for _, it := range items {
		if strings.Trim(strings.TrimSpace(it), "\"") == item {
			return true
		}
	}
	return false
}

// indentOf returns the leading spaces of a line.
func indentOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}
