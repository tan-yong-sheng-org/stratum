package webui

// The sessions an operator can watch and type into.
//
// A session is a real process on a real machine: the surface opens it
// through the origin plugin's exec verb, exactly like the kit does, and
// keeps the pipes. There is no second source of truth here.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The session kinds the surface knows about.
//
// terminal and agent are backed by a real process on a real machine.
// browser is backed by the origin plugin's screen: the plugin brings the
// screen up, says who holds it, and mints a link to watch it. device is
// declared by the schema (ADR-021) but no origin in the tree offers a
// device frame, so the surface says so instead of pretending.
const (
	KindTerminal = "terminal"
	KindAgent    = "agent"
	KindBrowser  = "browser"
	KindDevice   = "device"
)

// Who is driving the session. Exactly one holder at a time, and the
// surface always says which one.
const (
	ControlAgent    = "agent"
	ControlOperator = "operator"
)

// The states a session moves through.
const (
	StateStarting = "starting"
	StateRunning  = "running"
	StateEnded    = "ended"
	StateFailed   = "failed"
)

const (
	maxEvents  = 4000
	subBuffer  = 1024
	defaultTTL = 15 * time.Minute
	// maxEventBytes bounds the event log by size as well as by count.
	maxEventBytes = 8 * 1024 * 1024
	// agentTurnTimeout bounds one agent turn. A turn that hangs must not
	// hold the session busy forever.
	agentTurnTimeout = 5 * time.Minute
	// maxAgentNoise bounds the stderr kept from an agent turn.
	maxAgentNoise = 64 * 1024
)

// Event is one thing that happened in a session.
type Event struct {
	Seq  int64     `json:"seq"`
	T    time.Time `json:"t"`
	Type string    `json:"type"`
	Text string    `json:"text"`
}

// Session is what the surface shows about a live session.
type Session struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Machine     string    `json:"machine"`
	Title       string    `json:"title"`
	Control     string    `json:"control"`
	State       string    `json:"state"`
	StartedAt   time.Time `json:"started_at"`
	EndsAt      time.Time `json:"ends_at"`
	EndedReason string    `json:"ended_reason,omitempty"`
	InputMode   string    `json:"input_mode"`
	TimeLeft    int       `json:"time_left_seconds"`
}

// UnsupportedKindError says a kind of session has no source yet.
type UnsupportedKindError struct {
	Kind   string
	Detail string
}

func (e *UnsupportedKindError) Error() string {
	return fmt.Sprintf("%s sessions are not available yet", e.Kind)
}

// Manager owns the live sessions.
type Manager struct {
	mu       sync.Mutex
	sessions map[string]*session
	doc      *config.Doc
	ttl      time.Duration
	now      func() time.Time
}

// NewManager returns a manager over the given fleet.
func NewManager(doc *config.Doc, ttl time.Duration) *Manager {
	if ttl <= 0 {
		ttl = defaultTTL
	}
	return &Manager{
		sessions: map[string]*session{},
		doc:      doc,
		ttl:      ttl,
		now:      time.Now,
	}
}

// session is one live session and its pipes.
type session struct {
	Session

	mu     sync.Mutex
	seq    int64
	events []Event
	// eventBytes counts the bytes kept in the event log, so the log is
	// trimmed by size as well as by count. A count alone does not bound
	// the memory: one reply can be megabytes.
	eventBytes int
	subs       map[chan Event]struct{}
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	// writeMu serializes the operator's typing, so two pages watching
	// the same session cannot interleave their input.
	writeMu  sync.Mutex
	done     chan struct{}
	closed   chan struct{}
	closeOne sync.Once
	now      func() time.Time

	// The agent this session talks to, when the kind is an agent. An
	// agent session has no long-lived process: the agent runs one turn
	// per message.
	mgr      *Manager
	runner   agentRunner
	turnBusy bool
	// turnCmd is the agent turn in flight. Ending the session ends the
	// turn, so a stopped session does not keep talking to the machine.
	turnCmd *exec.Cmd
	// pic is the current link to a machine's screen, for a screen
	// session. It is unexported on purpose: the signed link never
	// reaches the session JSON.
	pic *picture
	// endedAt is when the session finished. It is zero while the session
	// runs.
	endedAt time.Time
}

// UseDoc points the manager at a freshly loaded config.
//
// The surface reloads the config on every read, so the fleet an operator
// edits on disk is the fleet the next session opens on. The swap is under
// the lock, and Start copies the pointer out before it uses it.
func (m *Manager) UseDoc(doc *config.Doc) {
	m.mu.Lock()
	m.doc = doc
	m.mu.Unlock()
}

// currentDoc returns the config the manager is pointing at.
//
// A long-lived session reads it again rather than holding on to one copy:
// the operator may have changed the fleet on disk since the session
// started.
func (m *Manager) currentDoc() *config.Doc {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.doc
}

// Start opens a session on a machine.
func (m *Manager) Start(kind, machine string) (*Session, error) {
	kind = strings.TrimSpace(kind)
	machine = strings.TrimSpace(machine)
	switch kind {
	case KindTerminal, KindAgent, KindBrowser:
	case KindDevice:
		return nil, &UnsupportedKindError{
			Kind:   kind,
			Detail: "No origin in this fleet offers a device screen to watch and type into, so a device session has nothing to show. The browser kind works where the origin plugin offers a screen.",
		}
	default:
		return nil, fmt.Errorf("unknown session kind %q", kind)
	}
	m.mu.Lock()
	doc := m.doc
	m.mu.Unlock()
	if _, ok := doc.Config.Machines[machine]; !ok {
		return nil, fmt.Errorf("machine %q is not in the fleet", machine)
	}
	if kind == KindAgent {
		return m.startAgent(doc, machine)
	}
	if kind == KindBrowser {
		return m.startBrowser(doc, machine)
	}
	line, err := commandFor(doc, kind, machine)
	if err != nil {
		return nil, err
	}
	cmd, err := apply.Stream(doc, machine, "bash", "-c", line)
	if err != nil {
		return nil, err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	now := m.now()
	s := &session{
		Session: Session{
			ID:        newID(),
			Kind:      kind,
			Machine:   machine,
			Title:     titleFor(kind, machine, doc),
			Control:   controlFor(kind),
			State:     StateRunning,
			StartedAt: now,
			EndsAt:    now.Add(m.ttl),
			InputMode: "bytes",
		},
		subs:   map[chan Event]struct{}{},
		cmd:    cmd,
		stdin:  stdin,
		done:   make(chan struct{}),
		closed: make(chan struct{}),
		now:    m.now,
		mgr:    m,
	}
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()

	go s.pump(stdout)
	go s.pump(stderr)
	go s.wait()
	go s.expire()
	snap := s.snapshot()
	return &snap, nil
}

// startAgent opens a conversation with the agent on a machine.
//
// An agent session has no long-lived process: the agent runs one turn per
// message and the transcript is what the operator reads. The session id
// travels with every turn, so the agent remembers the conversation.
func (m *Manager) startAgent(doc *config.Doc, machine string) (*Session, error) {
	cli, err := agentCLI(doc, machine)
	if err != nil {
		return nil, err
	}
	runner, err := runnerFor(cli)
	if err != nil {
		return nil, err
	}
	now := m.now()
	s := &session{
		Session: Session{
			ID:        newID(),
			Kind:      KindAgent,
			Machine:   machine,
			Title:     cli + " on " + machine,
			Control:   ControlAgent,
			State:     StateRunning,
			StartedAt: now,
			EndsAt:    now.Add(m.ttl),
			InputMode: "lines",
		},
		subs:   map[chan Event]struct{}{},
		done:   make(chan struct{}),
		closed: make(chan struct{}),
		now:    m.now,
		mgr:    m,
		runner: runner,
	}
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()

	go s.expire()
	s.emit("note", "This is a conversation with the "+cli+" agent on "+machine+". Send a message to begin.")
	snap := s.snapshot()
	return &snap, nil
}

// List returns the sessions, newest first.
func (m *Manager) List() []Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pruneLocked()
	out := make([]Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		out = append(out, s.snapshot())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.After(out[j].StartedAt) })
	return out
}

// Get returns one session by id.
func (m *Manager) Get(id string) (*Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pruneLocked()
	s, ok := m.sessions[id]
	if !ok {
		return nil, false
	}
	snap := s.snapshot()
	return &snap, true
}

// pruneLocked drops the sessions that finished long ago.
//
// A finished session is kept for the session TTL, so the operator can still
// read its last frame and its end reason. After that it goes, because
// otherwise a server that is left running keeps every transcript it ever
// made in memory.
//
// The caller holds the manager lock.
func (m *Manager) pruneLocked() {
	cutoff := m.now().Add(-m.ttl)
	for id, s := range m.sessions {
		ended := s.endedAtTime()
		if ended.IsZero() || ended.After(cutoff) {
			continue
		}
		delete(m.sessions, id)
	}
}

// Stop closes a session.
func (m *Manager) Stop(id string) error {
	s, ok := m.session(id)
	if !ok {
		return fmt.Errorf("no session %q", id)
	}
	s.finish(StateEnded, "The operator closed the session.")
	s.kill()
	return nil
}

// session returns the live session for the websocket handler.
func (m *Manager) session(id string) (*session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	return s, ok
}

// StopAll ends every session and stops the processes on the machines. The
// server calls it when it shuts down.
func (m *Manager) StopAll() {
	m.mu.Lock()
	sessions := make([]*session, 0, len(m.sessions))
	for _, s := range m.sessions {
		sessions = append(sessions, s)
	}
	m.mu.Unlock()
	for _, s := range sessions {
		s.finish(StateEnded, "The server shut down.")
		s.kill()
	}
}

// endedAtTime says when the session finished, or the zero time while it
// runs.
//
// The field is written when the session ends and read when the old
// sessions are pruned, so it is read under the session lock.
func (s *session) endedAtTime() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.endedAt
}

// snapshot copies the session for the surface, with the time left.
func (s *session) snapshot() Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.Session
	if out.State == StateRunning || out.State == StateStarting {
		left := int(s.EndsAt.Sub(s.now()).Seconds())
		if left < 0 {
			left = 0
		}
		out.TimeLeft = left
	}
	return out
}

// history returns the events so far, so a page that opens late still sees
// what happened before it.
func (s *session) history() []Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out
}

// subscribe returns a channel of new events and the function that stops it.
func (s *session) subscribe() (<-chan Event, func()) {
	ch := make(chan Event, subBuffer)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	return ch, func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}
}

// emit records an event and hands it to everyone watching.
func (s *session) emit(kind, text string) {
	s.mu.Lock()
	s.seq++
	ev := Event{Seq: s.seq, T: s.now(), Type: kind, Text: text}
	s.events = append(s.events, ev)
	s.eventBytes += len(text)
	for len(s.events) > maxEvents || (s.eventBytes > maxEventBytes && len(s.events) > 1) {
		drop := s.events[0]
		s.eventBytes -= len(drop.Text)
		s.events = s.events[1:]
	}
	subs := make([]chan Event, 0, len(s.subs))
	for ch := range s.subs {
		subs = append(subs, ch)
	}
	s.mu.Unlock()
	for _, ch := range subs {
		select {
		case ch <- ev:
		default:
			// The reader fell behind. Dropping is better than holding up
			// the machine's output.
		}
	}
}

// pump moves one stream of the process into the event log.
func (s *session) pump(r io.Reader) {
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			s.emit("output", string(buf[:n]))
		}
		if err != nil {
			return
		}
	}
}

// wait ends the session when the program on the machine stops.
func (s *session) wait() {
	err := s.cmd.Wait()
	close(s.done)
	if err != nil {
		s.finish(StateFailed, "The program on the machine stopped with an error.")
		return
	}
	s.finish(StateEnded, "The program on the machine finished.")
}

// expire closes the session when its time is up.
func (s *session) expire() {
	d := s.EndsAt.Sub(s.now())
	if d < 0 {
		d = 0
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		s.finish(StateEnded, "The session reached its time limit and was closed.")
		s.kill()
	case <-s.done:
	case <-s.closed:
	}
}

// finish records how the session ended.
func (s *session) finish(state, reason string) {
	s.mu.Lock()
	if s.State == StateEnded || s.State == StateFailed {
		s.mu.Unlock()
		return
	}
	s.State = state
	s.EndedReason = reason
	s.endedAt = s.now()
	s.mu.Unlock()
	s.closeOne.Do(func() { close(s.closed) })
	s.emit("state", reason)
}

// kill stops the process on the machine.
func (s *session) kill() {
	s.mu.Lock()
	cmd := s.cmd
	turn := s.turnCmd
	s.mu.Unlock()
	killCmd(cmd)
	killCmd(turn)
}

// killCmd stops one command, if it is running.
func killCmd(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}

// setTurnCmd records the agent turn in flight, so ending the session ends
// the turn too.
func (s *session) setTurnCmd(cmd *exec.Cmd) {
	s.mu.Lock()
	s.turnCmd = cmd
	s.mu.Unlock()
}

// write sends operator input to the machine.
//
// A terminal takes bytes. An agent takes a message: it is one turn of the
// conversation, and the answer lands in the transcript when the agent
// finishes.
func (s *session) write(data string) error {
	if s.Kind == KindAgent {
		return s.sendMessage(data)
	}
	if s.Kind == KindBrowser {
		return fmt.Errorf("a screen session takes its typing in the picture, not in a text box")
	}
	// One writer at a time, so two pages watching the same session
	// cannot interleave their typing.
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.mu.Lock()
	control := s.Control
	state := s.State
	stdin := s.stdin
	s.mu.Unlock()
	if state != StateRunning {
		return fmt.Errorf("the session has ended")
	}
	if control != ControlOperator {
		return fmt.Errorf("the %s has control of this session", control)
	}
	if stdin == nil {
		return fmt.Errorf("the session has no input")
	}
	_, err := io.WriteString(stdin, data)
	return err
}

// sendMessage hands the operator's message to the agent.
//
// The message is one turn of the conversation: the newline the browser
// sends is not part of it. The agent answers in the background.
func (s *session) sendMessage(data string) error {
	message := strings.TrimRight(data, "\r\n")
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("there is nothing to send")
	}
	// beginTurn checks the state under the same lock it takes to claim
	// the turn, so a session that ended between the check and the turn
	// does not get one.
	if err := s.beginTurn(); err != nil {
		return err
	}
	s.emit("say", message)
	go s.mgr.runAgentTurn(s, s.runner, message)
	return nil
}

// beginTurn marks the operator as the one driving, for as long as the
// agent is answering.
//
// One turn at a time: two turns in flight would write to the same
// session file on the machine and answer out of order.
func (s *session) beginTurn() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.State != StateRunning {
		return fmt.Errorf("the session has ended")
	}
	if s.turnBusy {
		return fmt.Errorf("the agent is still answering")
	}
	s.turnBusy = true
	s.Control = ControlOperator
	return nil
}

// endTurn gives the conversation back to the agent.
func (s *session) endTurn() {
	s.mu.Lock()
	s.turnBusy = false
	if s.State == StateRunning {
		s.Control = ControlAgent
	}
	s.mu.Unlock()
}

// setControl hands the session to the agent or takes it back.
//
// Control follows the conversation: the agent holds an agent session until
// the operator sends a message, and a terminal always belongs to the
// operator. A screen session hands the screen over at the provider, which
// is the one that decides when the hold lapses.
func (s *session) setControl(control string) error {
	if control != ControlAgent && control != ControlOperator {
		return fmt.Errorf("control is %q or %q", ControlAgent, ControlOperator)
	}
	if s.Kind == KindAgent {
		return fmt.Errorf("control of an agent session follows the conversation: the agent holds it until you send a message")
	}
	if s.Kind == KindBrowser {
		return s.takeScreen(control)
	}
	return fmt.Errorf("a terminal session always belongs to the operator")
}

// commandFor returns the shell line a terminal session runs on the machine.
//
// An agent session has no command line: it runs one turn per message.
func commandFor(doc *config.Doc, kind, machine string) (string, error) {
	switch kind {
	case KindTerminal:
		return ptyWrap("bash --norc -i"), nil
	case KindAgent:
		return "", fmt.Errorf("an agent session runs one turn per message, not one long-lived program")
	}
	return "", fmt.Errorf("unknown session kind %q", kind)
}

// ptyWrap runs the command under script(1) when the machine has it, so the
// program gets a real terminal: a prompt, echo and line editing. Without
// it the session still runs, but the operator types blind.
func ptyWrap(line string) string {
	return "if command -v script >/dev/null 2>&1; then exec script -qfc " + shellQuote(line) + " /dev/null; else exec " + line + "; fi"
}

// shellQuote puts a command in single quotes so the shell reads it as one
// word.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// agentCLI finds the agent a machine runs and returns the executable to
// start: the machine's default agent if it names one, otherwise the only
// agent it installs.
func agentCLI(doc *config.Doc, machine string) (string, error) {
	m, ok := doc.Config.Machines[machine]
	if !ok {
		return "", fmt.Errorf("machine %q is not in the fleet", machine)
	}
	agents := doc.AgentsOnMachine(m)
	if len(agents) == 0 {
		return "", fmt.Errorf("machine %q has no agent installed, so there is nothing to talk to", machine)
	}
	want := m.DefaultAgent
	if want == "" && m.Profile != "" {
		want = doc.Config.Profiles[m.Profile].DefaultAgent
	}
	for _, name := range agents {
		c := doc.Components[name]
		if c == nil || c.Agent == nil {
			continue
		}
		// The default agent is named as a component, which is not
		// necessarily the name of the CLI it runs.
		if want == "" || want == name {
			return c.Agent.EffectiveCLI(c.Name), nil
		}
	}
	if want != "" {
		return "", fmt.Errorf("machine %q names the agent %q, but that agent is not installed there", machine, want)
	}
	return "", fmt.Errorf("machine %q installs more than one agent and names no default, so pick one", machine)
}

// titleFor names a session the way the surface shows it.
func titleFor(kind, machine string, doc *config.Doc) string {
	switch kind {
	case KindTerminal:
		return "Terminal on " + machine
	case KindBrowser:
		return "Screen on " + machine
	}
	cli, err := agentCLI(doc, machine)
	if err != nil {
		return "Agent on " + machine
	}
	return cli + " on " + machine
}

// controlFor says who holds a new session. A terminal belongs to the
// operator; an agent session belongs to the agent until the operator takes
// over; a screen session starts with the agent holding the screen.
func controlFor(kind string) string {
	switch kind {
	case KindAgent, KindBrowser:
		return ControlAgent
	}
	return ControlOperator
}

// newID returns a short random session id.
func newID() string {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("s%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}
