package main

// Rendering for the read-only verbs. The status package produces data; this
// file is the only place that turns it into text, so the table, the JSON and
// the quiet summary always describe the same facts.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
	"github.com/tan-yong-sheng/stratum/internal/status"
	// Aliased because this package already has a `usage` function in main.go.
	usagetally "github.com/tan-yong-sheng/stratum/internal/usage"
)

type renderOptions struct {
	JSON        bool
	Quiet       bool
	Wide        bool
	OrphansOnly bool
	Color       bool
}

func runGraph(args []string) error {
	dirArg, rest := splitDir(args)
	host, opts, err := readOnlyFlags(rest)
	if err != nil {
		return err
	}
	d, err := config.Load(config.Dir(dirArg))
	if err != nil {
		return err
	}
	r, err := status.Graph(d, host)
	if err != nil {
		return err
	}
	return printReport(os.Stdout, r, opts)
}

func runStatus(args []string) error {
	dirArg, rest := splitDir(args)
	host, live, opts, err := statusFlags(rest)
	if err != nil {
		return err
	}
	d, err := config.Load(config.Dir(dirArg))
	if err != nil {
		return err
	}
	report := status.Status
	if live {
		report = status.Live
	}
	r, err := report(d, host)
	if err != nil {
		return err
	}
	if err := printReport(os.Stdout, r, opts); err != nil {
		return err
	}
	if r.Failed() {
		return fmt.Errorf("status found %d problem(s)", len(r.Problems))
	}
	return nil
}

func runInventory(args []string) error {
	dirArg, rest := splitDir(args)
	kept := rest[:0]
	orphansOnly := false
	for _, a := range rest {
		if a == "--orphans" {
			orphansOnly = true
			continue
		}
		kept = append(kept, a)
	}
	host, opts, err := readOnlyFlags(kept)
	if err != nil {
		return err
	}
	opts.OrphansOnly = orphansOnly
	d, err := config.Load(config.Dir(dirArg))
	if err != nil {
		return err
	}
	r, err := status.Inventory(d, host)
	if err != nil {
		return err
	}
	if orphansOnly {
		// --orphans means "only what the provider has and config.toml does
		// not". Shaping the report itself keeps JSON, quiet and text in
		// agreement; otherwise --orphans --json would return the full fleet.
		status.OrphanReport(r)
	}
	if err := printReport(os.Stdout, r, opts); err != nil {
		return err
	}
	if r.Failed() {
		return fmt.Errorf("inventory found %d problem(s)", len(r.Problems))
	}
	return nil
}

func runDoctor(args []string) error {
	dirArg, rest := splitDir(args)
	host, opts, err := readOnlyFlags(rest)
	if err != nil {
		return err
	}
	r, err := status.Doctor(config.Dir(dirArg), host)
	if err != nil {
		return err
	}
	if err := printReport(os.Stdout, r, opts); err != nil {
		return err
	}
	if r.Failed() {
		return fmt.Errorf("doctor found %d failed check(s)", failedChecks(r))
	}
	return nil
}

func failedChecks(r *status.Report) int {
	if len(r.Checks) == 0 {
		return len(r.Problems)
	}
	n := 0
	for _, c := range r.Checks {
		if c.State == status.StateFailed {
			n++
		}
	}
	return n
}

// readOnlyFlags parses the flags every read-only verb shares.
func readOnlyFlags(args []string) (string, renderOptions, error) {
	host := ""
	opts := renderOptions{Color: colorEnabled()}
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--host" && i+1 < len(args):
			host = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--host="):
			host = strings.TrimPrefix(args[i], "--host=")
		case args[i] == "--json":
			opts.JSON = true
		case args[i] == "-q", args[i] == "--quiet":
			opts.Quiet = true
		case args[i] == "--wide", args[i] == "-v":
			opts.Wide = true
		default:
			return "", opts, fmt.Errorf("unexpected argument %q", args[i])
		}
	}
	return host, opts, nil
}

// statusFlags adds --live to the shared set. --live opts into remote probes;
// the default stays config-only so status never makes a network call by
// accident.
func statusFlags(args []string) (string, bool, renderOptions, error) {
	live := false
	rest := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--live" {
			live = true
			continue
		}
		rest = append(rest, a)
	}
	host, opts, err := readOnlyFlags(rest)
	return host, live, opts, err
}

func printReport(w io.Writer, r *status.Report, opts renderOptions) error {
	if opts.JSON {
		b, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(w, string(b))
		return nil
	}
	if opts.Quiet {
		fmt.Fprintln(w, r.Summary)
		return nil
	}
	if len(r.Machines) > 0 && !opts.OrphansOnly {
		printMachineTable(w, r.Machines, opts)
	}
	if !opts.OrphansOnly {
		printMachineDetails(w, r.Machines, opts)
	}
	if len(r.Orphans) > 0 {
		printOrphans(w, r.Orphans, opts)
	}
	for _, row := range r.Graph {
		printGraph(w, row)
	}
	if len(r.Checks) > 0 {
		printChecks(w, r.Checks, opts)
	}
	if len(r.OriginUsage) > 0 {
		printOriginUsage(w, r.OriginUsage)
	}
	if len(r.Problems) > 0 {
		fmt.Fprintln(w, "problems")
		for _, p := range r.Problems {
			fmt.Fprintln(w, "  "+p)
		}
		fmt.Fprintln(w)
	}
	if r.Summary != "" {
		fmt.Fprintln(w, r.Summary)
	}
	if r.Next != "" {
		fmt.Fprintln(w, "next: "+r.Next)
	}
	return nil
}

func printMachineTable(w io.Writer, rows []status.MachineRow, opts renderOptions) {
	withRemote := false
	for _, m := range rows {
		if m.Remote != "" {
			withRemote = true
			break
		}
	}
	withLinks := false
	for _, m := range rows {
		if len(m.ClientLinks) > 0 {
			withLinks = true
			break
		}
	}
	headers := []string{"MACHINE", "ORIGIN", "RUNTIME", "COMP", "STATE"}
	if withLinks {
		headers = append(headers, "LINKS")
	}
	if withRemote {
		headers = append(headers, "REMOTE")
	}
	cells := make([][]string, 0, len(rows))
	for _, m := range rows {
		cell := []string{m.Name, m.Origin, m.Runtime, fmt.Sprint(m.Components), string(m.State)}
		if withLinks {
			cell = append(cell, clientLinkCell(m.ClientLinks))
		}
		if withRemote {
			cell = append(cell, m.Remote)
		}
		cells = append(cells, cell)
	}
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range cells {
		for i, c := range row {
			if len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	for i, h := range headers {
		if i == len(headers)-1 {
			fmt.Fprint(w, h)
		} else {
			fmt.Fprint(w, pad(h, widths[i])+"  ")
		}
	}
	fmt.Fprintln(w)
	for _, row := range cells {
		for i, c := range row {
			text := c
			if i < len(row)-1 {
				text = pad(c, widths[i])
			}
			if headers[i] == "STATE" {
				text = paint(text, stateColor(status.State(c)), opts.Color)
			}
			if i < len(row)-1 {
				fmt.Fprint(w, text+"  ")
			} else {
				fmt.Fprint(w, text)
			}
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
}

type fact struct {
	label string
	text  string
}

// clientLinkCell is the table's one-word-per-client summary. The full
// description stays in the details below; it carries no recorded
// environment id, which the status report never exposes.
func clientLinkCell(links []status.ClientLinkHealth) string {
	parts := make([]string, 0, len(links))
	for _, link := range links {
		word := "unknown"
		switch {
		case link.State == status.ClientLinkNotLinked:
			word = "not linked"
		case link.State == status.ClientLinkMissing:
			word = "missing"
		case status.LinkUnreachable(link.EnvironmentStatus):
			// The peer cannot be reached, which is a failure now, not
			// merely an out-of-date deadline. It has to outrank expiry
			// here too, so the cell and the detail facts agree.
			word = "unreachable"
		case link.Expired:
			// An expired link is still present in the list, but it no
			// longer works, so "linked" would hide the one thing the
			// operator needs to see.
			word = "expired"
		case link.State == status.ClientLinkPresent:
			word = "linked"
		}
		parts = append(parts, link.Client+" "+word)
	}
	return strings.Join(parts, ", ")
}

func machineFacts(m status.MachineRow, wide bool) []fact {
	var out []fact
	if len(m.Missing) > 0 {
		out = append(out, fact{"blocked", fmt.Sprintf("missing %d secret(s): %s", len(m.Missing), strings.Join(m.Missing, ", "))})
	}
	for _, d := range m.Drift {
		out = append(out, fact{"drift", d})
	}
	for _, d := range m.Unapplied {
		out = append(out, fact{"unapplied", d})
	}
	for _, link := range m.ClientLinks {
		// The label carries the severity, so it has to agree with
		// settleLinks: a missing environment and an expired link are
		// drift, a live peer that cannot be reached is a failure, and an
		// unverifiable link is neither.
		label := "client-link"
		switch {
		case link.State == status.ClientLinkMissing:
			label = "link-missing"
		case status.LinkUnreachable(link.EnvironmentStatus):
			label = "link-unreachable"
		case link.Expired:
			label = "link-expired"
		case link.State == status.ClientLinkUnknown:
			label = "link-unknown"
		}
		out = append(out, fact{label, status.DescribeClientLink(link)})
	}
	for _, p := range m.Probes {
		if p.OK && !wide {
			continue
		}
		verdict := "ok"
		label := "probe-ok"
		if !p.OK {
			verdict = "FAILED"
			label = "probe"
			if p.Advisory {
				// An advisory check that failed reports a degraded
				// capability, not a broken component.
				verdict = "DEGRADED"
				label = "degraded"
			}
		}
		what := p.Command
		if p.Detail != "" {
			if what != "" {
				what += "; "
			}
			what += p.Detail
		}
		out = append(out, fact{label, p.Component + " " + verdict + " (" + what + ")"})
	}
	for _, n := range m.Notes {
		out = append(out, fact{"note", n})
	}
	if wide {
		if m.OriginVersion != "" {
			out = append(out, fact{"origin_version", m.OriginVersion})
		}
		if len(m.OriginCapabilities) > 0 {
			out = append(out, fact{"origin_caps", strings.Join(m.OriginCapabilities, ", ")})
		}
		if len(m.Clients) > 0 {
			out = append(out, fact{"clients", strings.Join(m.Clients, ", ")})
		}
		if len(m.Capabilities) > 0 {
			out = append(out, fact{"capabilities", strings.Join(m.Capabilities, " ")})
		}
		if len(m.ComponentCapabilities) > 0 {
			out = append(out, fact{"component_caps", strings.Join(m.ComponentCapabilities, " ")})
		}
		if len(m.Env) > 0 {
			out = append(out, fact{"env", strings.Join(m.Env, ", ")})
		}
		if len(m.SecretEnv) > 0 {
			out = append(out, fact{"secret_env", strings.Join(m.SecretEnv, ", ")})
		}
	}
	return out
}

func printMachineDetails(w io.Writer, rows []status.MachineRow, opts renderOptions) {
	for _, m := range rows {
		facts := machineFacts(m, opts.Wide)
		if len(facts) == 0 {
			continue
		}
		fmt.Fprintln(w, m.Name)
		labelWidth := 0
		for _, f := range facts {
			if len(f.label) > labelWidth {
				labelWidth = len(f.label)
			}
		}
		for _, f := range facts {
			label := paint(pad(f.label, labelWidth), factColor(f.label), opts.Color)
			fmt.Fprintf(w, "  %s  %s\n", label, f.text)
		}
		fmt.Fprintln(w)
	}
}

func printOrphans(w io.Writer, orphans []status.Orphan, opts renderOptions) {
	if !opts.OrphansOnly {
		fmt.Fprintln(w, "orphans (the provider has these, config.toml does not)")
	}
	width := 0
	for _, o := range orphans {
		if len(o.Origin) > width {
			width = len(o.Origin)
		}
	}
	for _, o := range orphans {
		fmt.Fprintf(w, "  %-*s  %-20s %s\n", width, o.Origin, o.Name, o.State)
	}
	fmt.Fprintln(w)
}

// printGraph prints one machine's component graph.
//
// Every row says what the component is (app, package, plain component or
// client), what it needs and what it acts on. A package is printed under the
// app that installs it, so the reader sees who owns what without reading
// the whole list. The index is the apply order, so a package printed under
// its app can carry a later index than the row above it.
func printGraph(w io.Writer, row status.GraphRow) {
	if row.Origin != "" {
		fmt.Fprintf(w, "%s  (origin: %s)\n", row.Machine, row.Origin)
	} else {
		fmt.Fprintln(w, row.Machine)
	}
	lines := graphLines(row)
	nameWidth, detailWidth := 0, 0
	for _, l := range lines {
		if len(l.step.Name) > nameWidth {
			nameWidth = len(l.step.Name)
		}
		if len(l.step.Detail) > detailWidth {
			detailWidth = len(l.step.Detail)
		}
	}
	for _, l := range lines {
		fmt.Fprintln(w, strings.TrimRight(fmt.Sprintf(
			"  %2d  %-4s%-*s  %-*s  %s",
			l.step.Index, l.role, nameWidth+2, l.indent+l.step.Name, detailWidth, l.step.Detail, l.relations), " "))
	}
	fmt.Fprintln(w)
}

// graphLine is one printed row of the graph: the step, the short role it
// plays and the text that says how it relates to the rest.
type graphLine struct {
	step      status.GraphStep
	role      string
	indent    string
	relations string
}

// graphLines turns the flat step list into the printed order: the apps keep
// their place, and each app is followed by the packages it installs.
//
// A package that no app row claims has no app to sit under, so it stays in
// the list on its own rather than disappearing. A package is dropped from
// its own place only when it is printed under the app that claims it.
func graphLines(row status.GraphRow) []graphLine {
	byName := map[string]status.GraphStep{}
	for _, s := range row.Steps {
		if s.Kind != config.KindPackage {
			continue
		}
		byName[s.Name] = s
	}
	// The packages an app row claims. The owner field and the app's own
	// list are two ways of naming the same thing, and they can disagree;
	// a package is only dropped from its own place when an app row claims
	// it, so a disagreement cannot lose it.
	claimed := map[string]bool{}
	for _, s := range row.Steps {
		if !s.App {
			continue
		}
		for _, name := range s.Packages {
			if _, ok := byName[name]; ok {
				claimed[name] = true
			}
		}
	}
	var lines []graphLine
	for _, s := range row.Steps {
		if s.Kind == config.KindPackage && claimed[s.Name] {
			continue
		}
		lines = append(lines, graphLine{step: s, role: graphRole(s), relations: graphRelations(s)})
		if !s.App {
			continue
		}
		for _, name := range s.Packages {
			pkg, ok := byName[name]
			if !ok {
				continue
			}
			lines = append(lines, graphLine{step: pkg, role: graphRole(pkg), indent: "  ", relations: graphRelations(pkg)})
		}
	}
	return lines
}

// graphRole is the short label that says what a row is.
func graphRole(s status.GraphStep) string {
	switch {
	case s.App:
		return "app"
	case s.Kind == config.KindPackage:
		return "pkg"
	case s.Kind == "client":
		return "cli"
	default:
		return "cmp"
	}
}

// graphRelations says how a component relates to the rest of the machine:
// what it needs, what it may follow, what it invalidates and what it acts
// on. The raw edges stay in the JSON; this is the same truth in words.
func graphRelations(s status.GraphStep) string {
	var parts []string
	if len(s.Depends) > 0 {
		parts = append(parts, "needs "+strings.Join(s.Depends, ", "))
	}
	if len(s.Optional) > 0 {
		parts = append(parts, "optional "+strings.Join(s.Optional, ", "))
	}
	if len(s.Invalidates) > 0 {
		parts = append(parts, "invalidates "+strings.Join(s.Invalidates, ", "))
	}
	if s.Targets != "" {
		parts = append(parts, "targets "+s.Targets)
	}
	return strings.Join(parts, "; ")
}

func printChecks(w io.Writer, checks []status.Check, opts renderOptions) {
	subjectWidth, stateWidth := len("CHECK"), len("STATE")
	for _, c := range checks {
		if len(c.Subject) > subjectWidth {
			subjectWidth = len(c.Subject)
		}
		if len(c.State) > stateWidth {
			stateWidth = len(c.State)
		}
	}
	fmt.Fprintf(w, "%s  %s  %s\n", pad("CHECK", subjectWidth), pad("STATE", stateWidth), "SUMMARY")
	for _, c := range checks {
		state := paint(pad(string(c.State), stateWidth), stateColor(c.State), opts.Color)
		fmt.Fprintf(w, "%s  %s  %s\n", pad(c.Subject, subjectWidth), state, c.Summary)
		for _, d := range c.Details {
			fmt.Fprintf(w, "%s  %s  %s\n", pad("", subjectWidth), pad("", stateWidth), d)
		}
	}
	fmt.Fprintln(w)
}

// printOriginUsage prints the origin verb counts, one line per instance.
func printOriginUsage(w io.Writer, tallies []usagetally.Tally) {
	fmt.Fprintln(w, "origin usage (verb invocations per origin instance)")
	for _, t := range tallies {
		verbs := make([]string, 0, len(t.Verbs))
		for v, n := range t.Verbs {
			verbs = append(verbs, fmt.Sprintf("%s %d", v, n))
		}
		sort.Strings(verbs)
		fmt.Fprintf(w, "  %-20s %s\n", t.Instance, strings.Join(verbs, ", "))
	}
	fmt.Fprintln(w)
}

// colorEnabled is the usual contract: only a terminal gets colour, and
// NO_COLOR always wins.
func colorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func stateColor(s status.State) string {
	switch s {
	case status.StateOK:
		return "green"
	case status.StateDrift:
		return "yellow"
	case status.StateBlocked, status.StateMissing, status.StateFailed:
		return "red"
	}
	return ""
}

func factColor(label string) string {
	switch label {
	case "blocked", "probe":
		return "red"
	case "drift", "note", "unapplied", "link-missing", "link-unknown", "link-expired":
		return "yellow"
	case "link-unreachable":
		return "red"
	}
	return ""
}

func paint(s, color string, on bool) string {
	if !on || color == "" {
		return s
	}
	code := map[string]string{"green": "32", "yellow": "33", "red": "31"}[color]
	return "\x1b[" + code + "m" + s + "\x1b[0m"
}

// pad is padding on the visible text. Callers colour after padding so the
// escape sequence never counts toward the column width.
func pad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// renderPlan prints the dry run. The step's machine, kind and target are the
// scannable columns; the detail is the reason.
func renderPlan(w io.Writer, steps []plan.Step, opts renderOptions) {
	if opts.JSON {
		// Same envelope as the other read-only verbs: verb, payload, summary.
		r := status.Report{
			Verb:    "plan",
			Steps:   steps,
			Summary: fmt.Sprintf("%d step(s)", len(steps)),
		}
		b, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return
		}
		fmt.Fprintln(w, string(b))
		return
	}
	origins, clients := 0, 0
	for _, s := range steps {
		switch s.Kind {
		case plan.KindOrigin:
			origins++
		case plan.KindClient:
			clients++
		}
	}

	last := ""
	n := 0
	kindWidth, targetWidth := 0, 0
	for _, s := range steps {
		if len(string(s.Kind)) > kindWidth {
			kindWidth = len(string(s.Kind))
		}
		if len(s.Target) > targetWidth {
			targetWidth = len(s.Target)
		}
	}
	for _, s := range steps {
		if s.Machine != last {
			if last != "" {
				fmt.Fprintln(w)
			}
			last = s.Machine
			n = 0
			fmt.Fprintln(w, s.Machine)
		}
		n++
		fmt.Fprintf(w, "  %2d  %-*s  %-*s  %s%s\n", n, kindWidth, s.Kind, targetWidth, s.Target, compactDetail(s.Detail), ownerSuffix(s.Owners))
	}
	if len(steps) == 0 {
		fmt.Fprintln(w, "nothing to do")
		return
	}
	fmt.Fprintf(w, "\n%d machine(s), %d step(s). %d origin(s), %d client(s).\n", countPlanMachines(steps), len(steps), origins, clients)
}

func countPlanMachines(steps []plan.Step) int {
	seen := map[string]bool{}
	for _, s := range steps {
		seen[s.Machine] = true
	}
	return len(seen)
}

// compactDetail drops the default runtime and version words so the repeated
// tail of every install step stops crowding out the component name.
func compactDetail(detail string) string {
	detail = strings.TrimPrefix(detail, "runtime bare, ")
	detail = strings.TrimPrefix(detail, "version ")
	return detail
}
