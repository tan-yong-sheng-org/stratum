package webui

// The payloads the four screens read.
//
// Every number here comes from the same Go layer the CLI reads: the config
// on disk and the status reports. Nothing is seeded, so an empty fleet
// renders as an empty fleet.

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

// HomePayload is the first screen: one clear next action and what the
// operator should know right now.
type HomePayload struct {
	Dir        string     `json:"dir"`
	Machines   int        `json:"machines"`
	Apps       int        `json:"apps"`
	Sessions   int        `json:"sessions"`
	Next       NextAction `json:"next"`
	Issues     []Issue    `json:"issues"`
	ObservedAt time.Time  `json:"observed_at"`
}

// NextAction is the one thing to do next.
type NextAction struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	Screen string `json:"screen"`
	// Machine names the machine the action is about, so the surface can
	// take the operator straight to it instead of to the list.
	Machine string `json:"machine,omitempty"`
}

// Issue is one thing that needs attention.
type Issue struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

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

// homePayload builds the first screen.
func homePayload(d *config.Doc, inv *status.Report, sessions []sessionView) HomePayload {
	p := HomePayload{
		Dir:        d.Dir,
		Machines:   len(d.Config.Machines),
		Apps:       appCount(d),
		Sessions:   liveSessions(sessions),
		Issues:     issuesOf(d, inv),
		ObservedAt: time.Now(),
	}
	p.Next = nextAction(d, inv, sessions)
	p.Issues = withoutTitle(p.Issues, p.Next.Title)
	return p
}

// appCount is how many Apps the operator can put on a machine. An App is
// something to install or an agent to run. A package extends an agent, so it
// hangs under that agent instead of standing on its own, and a setup step or
// a code source is not an App. Counting all of them would say one number
// here and another on the Apps screen.
func appCount(d *config.Doc) int {
	n := 0
	for _, c := range d.Components {
		if c == nil || c.Kind == config.KindPackage {
			continue
		}
		if appView(c.Kind) == "apps" {
			n++
		}
	}
	return n
}

// withoutTitle drops the issue the next action already says, so the first
// screen does not tell the operator the same thing twice.
func withoutTitle(issues []Issue, title string) []Issue {
	out := make([]Issue, 0, len(issues))
	for _, i := range issues {
		if title != "" && i.Title == title {
			continue
		}
		out = append(out, i)
	}
	return out
}

// liveSessions counts the sessions that are still open. A session that
// has ended is history, not a live session, and the first screen says
// "live" when it says it.
func liveSessions(sessions []sessionView) int {
	n := 0
	for _, s := range sessions {
		if s.State == session.StateOpen {
			n++
		}
	}
	return n
}

// nextAction picks the one thing to do next, in the order that unblocks the
// operator fastest.
func nextAction(d *config.Doc, inv *status.Report, sessions []sessionView) NextAction {
	if inv == nil {
		inv = &status.Report{}
	}
	if len(d.Config.Machines) == 0 {
		return NextAction{
			Title:  "Add your first machine",
			Body:   "This fleet has no machine yet. Fill in the form on this page to add one to the fleet config, then run stratum plan and stratum apply to bring it up.",
			Screen: "machines",
		}
	}
	for _, row := range inv.Machines {
		if row.State == status.StateMissing {
			return NextAction{
				Title:   row.Name + " is gone",
				Body:    "The origin does not list it any more. Remove it from the config or turn it on again.",
				Screen:  "machines",
				Machine: row.Name,
			}
		}
	}
	// Secrets come next, across the whole fleet. One machine waiting on a
	// secret is the same next action as three, and the body says where
	// the values go, because "set a secret" is a dead end without it.
	type need struct {
		machine string
		names   []string
	}
	var needs []need
	var allNames []string
	seenName := map[string]bool{}
	for _, row := range inv.Machines {
		if len(row.Missing) == 0 {
			continue
		}
		needs = append(needs, need{row.Name, row.Missing})
		for _, n := range row.Missing {
			// The same secret can be missing on more than one machine. The
			// operator wants the list of secrets, not the list of gaps.
			if seenName[n] {
				continue
			}
			seenName[n] = true
			allNames = append(allNames, n)
		}
	}
	if len(needs) > 0 {
		title := "Set " + plural(len(allNames), "secret value", "secret values")
		// The body says which machine waits on which value, so the operator
		// does not have to open every machine to find out.
		waiting := make([]string, 0, len(needs))
		for _, n := range needs {
			waiting = append(waiting, n.machine+" needs "+listNames(n.names))
		}
		return NextAction{
			Title: title,
			Body: "A secret value is something a machine needs before it can run, " +
				"such as an API key. " + strings.Join(waiting, ". ") + ". " +
				"The values go in " + secretPlaces(d, allNames) + ".",
			Screen:  "machines",
			Machine: needs[0].machine,
		}
	}
	// An origin that did not answer is in the way of everything else, so it
	// comes before the advice to apply or to open a terminal.
	for _, p := range inv.Problems {
		if !strings.HasPrefix(p, "origin ") {
			continue
		}
		issue := plainProblem(d, p)
		return NextAction{
			Title:  issue.Title,
			Body:   issue.Body,
			Screen: "machines",
		}
	}
	for _, row := range inv.Machines {
		if len(row.Unapplied) > 0 {
			return NextAction{
				Title:   "Apply " + row.Name,
				Body:    "Its config has never been applied. Run stratum apply in a terminal.",
				Screen:  "machines",
				Machine: row.Name,
			}
		}
	}
	// Only a session that is still open is worth pointing at. A session
	// that already ended is history, not a next action.
	for _, s := range sessions {
		if s.State != session.StateOpen {
			continue
		}
		return NextAction{
			Title:  "Look at " + s.Name,
			Body:   "A session is live. It has " + minutesLeft(s) + " left.",
			Screen: "sessions",
		}
	}
	// Nothing needs fixing. Point at a machine that can actually take a
	// session, so the operator is not told to open a terminal on a machine
	// that is off or that did not answer.
	if name := sessionMachine(inv); name != "" {
		return NextAction{
			Title:   "Open a terminal",
			Body:    "Nothing needs fixing. Start a terminal on " + name + ".",
			Screen:  "sessions",
			Machine: name,
		}
	}
	if name := stoppedMachine(inv); name != "" {
		return NextAction{
			Title:   "Turn on " + name,
			Body:    "Nothing needs fixing, but " + name + " is off. Run: stratum start --host " + name,
			Screen:  "machines",
			Machine: name,
		}
	}
	return NextAction{
		Title:  "No machine can take a session yet",
		Body:   "No machine in this fleet answers right now. Open the Machines screen to see what each one is waiting for.",
		Screen: "machines",
	}
}

// sessionMachine names a machine that is up and can take a session. A machine
// that is off, gone, or whose origin did not answer cannot.
func sessionMachine(inv *status.Report) string {
	for _, row := range inv.Machines {
		switch reachOf(row) {
		case "local", "running":
			return row.Name
		}
	}
	return ""
}

// stoppedMachine names a machine that is switched off.
func stoppedMachine(inv *status.Report) string {
	for _, row := range inv.Machines {
		if reachOf(row) == "stopped" {
			return row.Name
		}
	}
	return ""
}

// issuesOf collects the things the operator should know about.
func issuesOf(d *config.Doc, inv *status.Report) []Issue {
	out := []Issue{}
	if inv == nil {
		return out
	}
	for _, p := range inv.Problems {
		out = append(out, plainProblem(d, p))
	}
	return out
}

// plainProblem rewrites one internal status problem into a sentence the
// operator can act on. An origin that did not answer stays a different
// thing from a machine that is gone.
func plainProblem(d *config.Doc, p string) Issue {
	switch {
	case strings.HasPrefix(p, "machine ") && strings.Contains(p, " is missing on origin "):
		rest := strings.TrimPrefix(p, "machine ")
		name, origin, _ := strings.Cut(rest, " is missing on origin ")
		return Issue{
			Title: name + " is gone",
			Body:  "The origin " + originName(origin) + " does not list it any more.",
		}
	case strings.HasPrefix(p, "origin plugin ") && strings.HasSuffix(p, " manifest missing"):
		kind := strings.TrimSuffix(strings.TrimPrefix(p, "origin plugin "), " manifest missing")
		return Issue{
			Title: "The " + kind + " plugin files are missing",
			Body:  "The kit has no " + kind + " plugin in it, so it cannot reach that origin.",
		}
	case strings.HasPrefix(p, "origin ") && strings.HasSuffix(p, " is not declared"):
		inst := strings.TrimSuffix(strings.TrimPrefix(p, "origin "), " is not declared")
		return Issue{
			Title: inst + " is not declared",
			Body:  "The config names an origin it does not define. Check the origins block in the fleet's config.toml.",
		}
	case strings.HasPrefix(p, "origin ") && strings.Contains(p, ": list output: "):
		inst, detail, _ := strings.Cut(strings.TrimPrefix(p, "origin "), ": list output: ")
		return Issue{
			Title: "The origin " + originName(inst) + " did not answer",
			Body:  listFailure(detail) + credentialTail(d, inst),
		}
	case strings.HasPrefix(p, "origin ") && strings.Contains(p, ": "):
		inst, detail, _ := strings.Cut(strings.TrimPrefix(p, "origin "), ": ")
		return Issue{
			Title: "The origin " + originName(inst) + " did not answer",
			Body:  listFailure(detail) + credentialTail(d, inst),
		}
	case strings.HasPrefix(p, "agent config drift: "):
		return Issue{
			Title: "The agent config has drifted",
			Body:  strings.TrimPrefix(p, "agent config drift: ") + ".",
		}
	case strings.Contains(p, ": probe ") && strings.HasSuffix(p, " failed"):
		name, rest, _ := strings.Cut(p, ": probe ")
		return Issue{
			Title: "A check failed on " + name,
			Body:  "The check for " + strings.TrimSuffix(rest, " failed") + " did not pass.",
		}
	default:
		return Issue{Title: p}
	}
}

// plainNote rewrites one internal status note into a sentence the operator
// can act on. The raw note names the internal origin key, which is not a
// word an operator uses. A note that reports nothing wrong is dropped: the
// block says what needs attention, not what is fine.
//
// The second return value says whether the note belongs on the page at all.
func plainNote(n string) (string, bool) {
	switch {
	case strings.HasPrefix(n, "origin ") && strings.HasSuffix(n, " could not be listed"):
		inst := strings.TrimSuffix(strings.TrimPrefix(n, "origin "), " could not be listed")
		return "The origin " + originName(inst) + " did not answer, so this machine's state is unknown.", true
	case strings.HasPrefix(n, "origin ") && strings.HasSuffix(n, " is not declared; remote state unknown"):
		return "The config names an origin it does not define, so this machine's state is unknown.", true
	case strings.HasPrefix(n, "origin plugin ") && strings.HasSuffix(n, " manifest missing; remote state unknown"):
		kind := strings.TrimSuffix(strings.TrimPrefix(n, "origin plugin "), " manifest missing; remote state unknown")
		return "The kit has no " + kind + " plugin in it, so this machine's state is unknown.", true
	case n == "live skipped: no origin (ssh machines are not probed)":
		return "Stratum did not check whether it is live: it is reached directly, so there is no origin to ask.", true
	case strings.HasPrefix(n, "live: unreachable: origin exec exited "):
		code := strings.TrimPrefix(n, "live: unreachable: origin exec exited ")
		return "Stratum asked its origin to check the machine, and the answer was an error (code " + code + ").", true
	case strings.HasPrefix(n, "live: "):
		return "Stratum asked its origin to check the machine, and it did not answer.", true
	case strings.HasPrefix(n, "agent "):
		// The status layer writes "agent <name> <state>: <path>", where the
		// state is match, drift or missing.
		rest := strings.TrimPrefix(n, "agent ")
		if i := strings.Index(rest, ": "); i > 0 {
			who, path := rest[:i], rest[i+2:]
			name, state := who, ""
			if j := strings.LastIndex(who, " "); j > 0 {
				name, state = who[:j], who[j+1:]
			}
			switch state {
			case "match":
				// Nothing is wrong here. The row says what needs attention.
				return "", false
			case "missing":
				return "The agent " + name + " is not set up on this machine yet: " + path + " is missing.", true
			case "drift":
				return "The agent " + name + " does not match the rest of the fleet: " + path + " is different here.", true
			}
		}
	}
	return n, true
}

// plainNotes rewrites a list of notes, so the surface never shows the
// internal wording of the status layer.
func plainNotes(notes []string) []string {
	out := make([]string, 0, len(notes))
	for _, n := range notes {
		if s, keep := plainNote(n); keep {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// originName says an origin as a name, so a sentence about it reads as a
// sentence. The name is the instance: the account the operator set up.
// Instance names are often plain English words ("work", "here"), and
// without the quotes "The origin work did not answer" reads as a broken
// sentence.
func originName(origin string) string {
	inst := origin
	if i := strings.LastIndex(inst, "/"); i >= 0 {
		inst = inst[i+1:]
	}
	return "'" + inst + "'"
}

// startFailure turns a raw plugin error into a sentence the operator can
// act on. The plugin prints the file and the key path; the operator needs
// the name of the value and where to put it.
func startFailure(err error, d *config.Doc, machine string) string {
	msg := err.Error()
	if i := strings.Index(msg, " is not set"); i > 0 {
		name := strings.TrimSpace(msg[:i])
		name = strings.TrimPrefix(name, "[FAIL]")
		name = strings.TrimSpace(name)
		if j := strings.Index(name, "]"); j >= 0 {
			name = strings.TrimSpace(name[j+1:])
		}
		if name != "" {
			return "This machine cannot run yet: the value " + name +
				" is not set. The Home screen says where to set it."
		}
	}
	// A missing auth.json used to reach the operator as a raw file path.
	// Say which value is missing and where it goes instead.
	if strings.HasPrefix(msg, "auth.json:") {
		if hint := originCredentialHint(d, machineOrigin(d, machine)); hint != "" {
			return "This machine cannot run yet: " + hint
		}
		dir := ""
		if d != nil {
			dir = d.Dir
		}
		return "This machine cannot run yet: this fleet has no auth.json file. " +
			"Create " + filepath.Join(dir, "auth.json") + " first."
	}
	return msg
}

// originLabel names where a machine lives, the way the operator says it.
// It is the origin, named by the account they set up. A machine with no
// origin is reached directly at an address.
func originLabel(origin string) string {
	if origin == "" || origin == "none" {
		return "no origin"
	}
	inst := origin
	kind := ""
	if i := strings.LastIndex(inst, "/"); i >= 0 {
		kind = inst[:i]
		inst = inst[i+1:]
	}
	if kind == "" {
		return "reached directly at " + inst
	}
	// The status layer marks a machine stratum took over with " (adopted)".
	// That is internal bookkeeping, so it is trimmed off the instance name
	// rather than shown in a label where it would read as noise.
	inst = strings.TrimSuffix(inst, " (adopted)")
	label := "origin " + originName(inst)
	switch kind {
	case "local":
		label += " (this computer)"
	case "ssh":
		label += " (another computer)"
	}
	return label
}

// listFailure turns the raw listing error into a sentence. The status
// layer reports a shell exit code; an operator needs to know the listing
// stopped, not read a fragment like "list exited 2".
func listFailure(detail string) string {
	if code, ok := strings.CutPrefix(detail, "list exited "); ok {
		return "Stratum asked that origin which machines it has, and the answer was an error (code " + code + ")."
	}
	return detail + "."
}

// secretPlaces says where the values of the named secrets go, in the words
// a first-time operator can act on. The config says where a value comes
// from; the default is the auth.json file in the config directory. Secrets
// that share one place are named together under it, so the sentence does
// not repeat the same file once per secret.
func secretPlaces(d *config.Doc, names []string) string {
	var order []string
	group := map[string][]string{}
	for _, name := range names {
		where, key := secretPlace(d, name)
		if _, ok := group[where]; !ok {
			order = append(order, where)
		}
		if key != "" {
			group[where] = append(group[where], key)
		}
	}
	var parts []string
	for _, where := range order {
		keys := group[where]
		if len(keys) == 0 {
			parts = append(parts, where)
			continue
		}
		parts = append(parts, where+", in the secrets section under "+listNames(keys))
	}
	return strings.Join(parts, " and ")
}

// listNames joins names the way a person reads a list: a, b and c.
func listNames(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// secretPlace says where one secret's value goes, and the key it sits
// under when the place holds more than one secret.
func secretPlace(d *config.Doc, name string) (string, string) {
	src := secretSource(d, name)
	switch {
	case strings.HasPrefix(src, "auth.json://"):
		return "the auth.json file in " + d.Dir, name
	case strings.HasPrefix(src, "env://"):
		return "the " + strings.TrimPrefix(src, "env://") + " environment variable", ""
	case strings.HasPrefix(src, "file://"):
		return "the file " + strings.TrimPrefix(src, "file://"), ""
	default:
		return "wherever the config points for " + name, ""
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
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
