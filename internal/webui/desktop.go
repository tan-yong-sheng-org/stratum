// The picture of a machine's screen.
//
// The origin plugin owns the screen: it installs it, starts it, says who
// holds it, and mints a signed link to watch it. The kit holds none of
// that. It asks, and shows the answer.
//
// Two secrets matter here and neither reaches the page. The account key
// stays inside the plugin, in the environment the kit hands it. The signed
// link is a capability the provider made for one machine and one moment:
// it stays in the kit, and the page only ever sees the picture it points
// at.

package webui

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

const (
	// desktopVerb is the canonical verb an origin plugin uses to talk
	// about a machine's screen.
	desktopVerb = "desktop"
	// desktopLinkTTL is how long a signed viewing link is asked to live.
	desktopLinkTTL = 5 * time.Minute
	// desktopPoll is how often the kit asks who holds the screen. The
	// provider's hold lapses on its own, so the answer has to be read
	// again rather than remembered. It is a per-session cost, so it is
	// slow enough that a few open screens do not turn into a poll storm.
	desktopPoll = 15 * time.Second
	// desktopCall is the ceiling on one call to the origin. It is longer
	// than the origin script's own wait, so the script finishes and says
	// what happened instead of being cut off mid-wait.
	desktopCall = 90 * time.Second
)

// picture is the operator's view of a machine's screen.
type picture struct {
	// url is the provider's signed link. It names one machine, it
	// expires, and it carries no account key.
	url string
	// origin is the provider's scheme and host, the only part of the
	// link the page's own policy needs to name.
	origin string
	// expires is when the link stops working.
	expires time.Time
	// viewOnly is true when the agent holds the screen, so the operator
	// can watch but not type.
	viewOnly bool
}

// desktopStatus is what the origin says about a screen.
type desktopStatus struct {
	Installed  bool   `json:"installed"`
	Running    bool   `json:"running"`
	Failed     bool   `json:"failed"`
	Controller string `json:"controller"`
	Yours      bool   `json:"yours"`
}

// desktopLink is what the origin answers when asked for a link to watch.
type desktopLink struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
}

// holder returns the surface's word for who holds the screen, or "" when
// the origin did not say. An answer that names nobody is unknown, not the
// agent's: the kit does not guess who is driving.
func (st desktopStatus) holder() string {
	switch st.Controller {
	case "human":
		return ControlOperator
	case "agent":
		return ControlAgent
	}
	return ""
}

// parseDesktopStatus reads the origin's answer about a screen.
func parseDesktopStatus(out string) (desktopStatus, error) {
	var st desktopStatus
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		return st, fmt.Errorf("the origin did not answer with a readable screen state")
	}
	return st, nil
}

// viewerOrigin checks a provider link and returns it with the origin the
// picture's policy has to name.
//
// The link must be https and must name a host: the kit serves the picture
// over http on the loopback, and a link that pointed anywhere else would
// let the operator's page frame something it does not control. A link
// carrying a name is refused outright, because that is how a link smuggles
// a credential past a reader.
func viewerOrigin(raw string) (string, string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", "", fmt.Errorf("the origin returned a link this build cannot read")
	}
	if u.Scheme != "https" {
		return "", "", fmt.Errorf("the origin returned a link that is not https")
	}
	if u.Host == "" {
		return "", "", fmt.Errorf("the origin returned a link with no host")
	}
	if u.User != nil {
		return "", "", fmt.Errorf("the origin returned a link with a name in it")
	}
	return u.String(), u.Scheme + "://" + u.Host, nil
}

// anyDesktop says whether some machine in the fleet has an origin plugin
// that can show a screen.
//
// The kind is offered only when there is something to open: a screen
// session on a machine whose origin cannot show a screen would fail.
func anyDesktop(d *config.Doc) bool {
	for name := range d.Config.Machines {
		if hasScreen(d, name) {
			return true
		}
	}
	return false
}

// hasScreen says whether one machine's origin can show a screen.
//
// The screen is a property of the machine's origin, not of the fleet, so
// the picker asks about each machine on its own.
func hasScreen(d *config.Doc, name string) bool {
	return apply.OriginHasVerb(d, name, desktopVerb)
}

// startBrowser opens a screen session on a machine.
//
// The session starts before the screen does: bringing the screen up can
// take a while, and the operator should see that it is on its way rather
// than a blank page.
func (m *Manager) startBrowser(doc *config.Doc, machine string) (*Session, error) {
	if !apply.OriginHasVerb(doc, machine, desktopVerb) {
		return nil, fmt.Errorf("the origin of %q cannot show a screen", machine)
	}
	now := m.now()
	s := &session{
		Session: Session{
			ID:        newID(),
			Kind:      KindBrowser,
			Machine:   machine,
			Title:     titleFor(KindBrowser, machine, doc),
			Control:   ControlAgent,
			State:     StateStarting,
			StartedAt: now,
			EndsAt:    now.Add(m.ttl),
			InputMode: "picture",
		},
		subs:   map[chan Event]struct{}{},
		done:   make(chan struct{}),
		closed: make(chan struct{}),
		now:    m.now,
		mgr:    m,
	}
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()
	go s.runBrowser(doc)
	return &s.Session, nil
}

// runBrowser brings the machine's screen up and keeps the operator's view
// of it fresh.
func (s *session) runBrowser(doc *config.Doc) {
	out, err := apply.OriginVerb(doc, s.Machine, desktopVerb, desktopCall, "ensure", s.Machine)
	if err != nil {
		s.finish(StateFailed, "The screen on this machine did not come up: "+err.Error())
		return
	}
	st, err := parseDesktopStatus(out)
	if err != nil {
		s.finish(StateFailed, err.Error())
		return
	}
	s.setHolder(st.holder())
	pic, err := s.mint(doc, st.holder() != ControlOperator)
	if err != nil {
		s.finish(StateFailed, err.Error())
		return
	}
	s.setPicture(pic)
	s.mu.Lock()
	s.State = StateRunning
	s.mu.Unlock()
	s.emit("state", "The screen is up.")
	go s.expire()
	s.watch()
}

// watch keeps the picture and the holder of the screen fresh.
//
// The provider's hold lapses on its own, so the kit reads who holds the
// screen every few seconds and mints a new link when the answer changes
// or the link is close to expiring.
func (s *session) watch() {
	ticker := time.NewTicker(desktopPoll)
	defer ticker.Stop()
	for {
		select {
		case <-s.closed:
			s.revoke()
			return
		case <-ticker.C:
		}
		doc := s.mgr.currentDoc()
		out, err := apply.OriginVerb(doc, s.Machine, desktopVerb, desktopCall, "status", s.Machine)
		if err != nil {
			// The origin did not answer this time. The next tick asks
			// again; the session keeps the picture it has.
			continue
		}
		st, err := parseDesktopStatus(out)
		if err != nil {
			continue
		}
		holder := st.holder()
		s.setHolder(holder)
		s.mu.Lock()
		pic := s.pic
		s.mu.Unlock()
		if pic == nil || holder == "" {
			continue
		}
		human := holder == ControlOperator
		stale := pic.viewOnly == human || pic.expires.Sub(s.now()) < time.Minute
		if !stale {
			continue
		}
		fresh, err := s.mint(doc, !human)
		if err != nil {
			continue
		}
		s.setPicture(fresh)
		s.emit("picture", "The view was refreshed.")
	}
}

// mint asks the origin for a link to watch the screen.
//
// The link is a capability the provider signed: it names the machine, it
// expires, and it carries no account key. The kit keeps it out of the
// session JSON, so no API answer ever carries it.
func (s *session) mint(doc *config.Doc, viewOnly bool) (*picture, error) {
	view := "0"
	if viewOnly {
		view = "1"
	}
	out, err := apply.OriginVerb(doc, s.Machine, desktopVerb, desktopCall,
		"stream", s.Machine, strconv.Itoa(int(desktopLinkTTL.Seconds())), view)
	if err != nil {
		return nil, err
	}
	var link desktopLink
	if err := json.Unmarshal([]byte(out), &link); err != nil {
		return nil, fmt.Errorf("the origin did not answer with a readable link")
	}
	linkURL, origin, err := viewerOrigin(link.URL)
	if err != nil {
		return nil, err
	}
	expires := s.now().Add(desktopLinkTTL)
	if link.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, link.ExpiresAt); err == nil {
			expires = t
		}
	}
	return &picture{url: linkURL, origin: origin, expires: expires, viewOnly: viewOnly}, nil
}

// takeScreen hands the screen to the operator or gives it back.
//
// The hold is the provider's: it decides when the hold lapses. The kit
// asks, then shows the answer the provider gave.
func (s *session) takeScreen(control string) error {
	s.mu.Lock()
	state := s.State
	s.mu.Unlock()
	if state != StateRunning {
		return fmt.Errorf("the session has ended")
	}
	doc := s.mgr.currentDoc()
	sub := "takeover"
	if control == ControlAgent {
		sub = "handback"
	}
	out, err := apply.OriginVerb(doc, s.Machine, desktopVerb, desktopCall, sub, s.Machine)
	if err != nil {
		return err
	}
	st, err := parseDesktopStatus(out)
	if err != nil {
		return err
	}
	holder := st.holder()
	s.setHolder(holder)
	// The origin did not name anybody. The hold is the provider's to say,
	// so the last known holder stands rather than the one that was asked
	// for. The operator is told who holds the screen, not who asked.
	if holder == "" {
		s.mu.Lock()
		holder = s.Control
		s.mu.Unlock()
	}
	fresh, err := s.mint(doc, holder != ControlOperator)
	if err != nil {
		return err
	}
	s.setPicture(fresh)
	s.emit("control", holderWord(holder))
	return nil
}

// revoke drops the link when the session ends.
//
// The link expires on its own, so a revoke that fails is not worth ending
// the session over: the worst case is a link that stops working in a few
// minutes.
func (s *session) revoke() {
	doc := s.mgr.currentDoc()
	_, _ = apply.OriginVerb(doc, s.Machine, desktopVerb, desktopCall, "revoke", s.Machine)
}

// setPicture records the current link.
func (s *session) setPicture(pic *picture) {
	s.mu.Lock()
	s.pic = pic
	s.mu.Unlock()
}

// pictureNow returns the current link, if there is one.
func (s *session) pictureNow() *picture {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pic
}

// setHolder records who holds the screen.
//
// The provider is the one that knows: the hold is its, and it lapses on
// its own clock. An answer that names nobody leaves the last known holder
// in place rather than pretending the agent took over.
func (s *session) setHolder(holder string) {
	if holder == "" {
		return
	}
	s.mu.Lock()
	changed := s.Control != holder
	s.Control = holder
	s.mu.Unlock()
	if changed {
		s.emit("control", holderWord(holder))
	}
}

// holderWord says who holds the screen, in words.
func holderWord(holder string) string {
	if holder == ControlOperator {
		return "You have control of the screen."
	}
	return "The agent has control of the screen."
}

// pictureDoc is the document the operator's page frames. It frames the
// provider's viewer, and it is served with a policy that names only the
// provider's origin.
//
// The link goes in through a placeholder rather than a format verb: the
// document carries CSS, and a percent sign in CSS is not a format verb.
const pictureDoc = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Screen</title>
<style>
html,body{margin:0;height:100%;background:#0c0e11;overflow:hidden}
iframe{border:0;display:block;width:100%;height:100%}
</style>
</head>
<body>
<iframe src="__LINK__" title="The screen on the machine"></iframe>
</body>
</html>
`

// pictureWaiting is shown while the screen is still coming up.
const pictureWaiting = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Screen</title>
<style>
html,body{margin:0;height:100%;background:#0c0e11;color:#a8b0ba;
font:15px/1.5 system-ui,sans-serif;display:flex;align-items:center;justify-content:center;text-align:center}
</style>
</head>
<body><p>The screen is still coming up.</p></body>
</html>
`

// pictureBody returns the document that frames the provider's viewer.
func pictureBody(pic *picture) string {
	if pic == nil {
		return pictureWaiting
	}
	return strings.Replace(pictureDoc, "__LINK__", htmlEscape(pic.url), 1)
}

// htmlEscape escapes a value for an HTML attribute.
func htmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&#39;",
	)
	return r.Replace(s)
}
