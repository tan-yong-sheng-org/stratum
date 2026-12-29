package webui

// The Home screen: one clear next action, and what the operator should know
// right now.

import (
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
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
