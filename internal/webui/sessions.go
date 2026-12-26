package webui

// The web surface's handle on the session store.
//
// The store on disk is the one model: the CLI opens sessions there and this
// surface reads the same records, so a session opened in the terminal is
// live in the page. The holder token stays in this process, so the page can
// be told who holds a session without the page ever seeing the token.

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/sessionrun"
)

// The words the page sees in place of a holder token.
const (
	holderYou   = "you"
	holderOther = "another client"
	holderFree  = "free"
)

// pictureTimeout is how long a screen capture may take on the machine.
const pictureTimeout = 30 * time.Second

// sessionView is what the page sees about one session.
//
// The holder token never reaches this struct: the page is told who holds the
// session in words, so a screenshot of the page leaks no token.
type sessionView struct {
	ID        string        `json:"id"`
	Kind      string        `json:"kind"`
	Name      string        `json:"name"`
	Machine   string        `json:"machine"`
	State     session.State `json:"state"`
	Holder    string        `json:"holder"`
	EndReason string        `json:"end_reason,omitempty"`
	TimeLeft  int           `json:"time_left_seconds"`
	CreatedAt string        `json:"created_at"`
	ExpiresAt string        `json:"expires_at,omitempty"`
	Command   []string      `json:"command"`
}

// sessions is the web surface's handle on the session store.
type sessions struct {
	store *session.Store

	mu sync.Mutex
	// holders holds the token this surface holds for a session. It never
	// leaves this process.
	holders map[string]string
}

func newSessions(store *session.Store) *sessions {
	return &sessions{store: store, holders: map[string]string{}}
}

// holder is the token this surface holds for a session, or "" when it holds
// none.
func (s *sessions) holder(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.holders[id]
}

// setHolder remembers the token this surface holds for a session.
func (s *sessions) setHolder(id, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.holders[id] = token
}

// dropHolder forgets the token this surface held for a session.
func (s *sessions) dropHolder(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.holders, id)
}

// view turns a record into what the page sees.
func (s *sessions) view(rec session.Record) sessionView {
	v := sessionView{
		ID:        rec.ID,
		Kind:      string(rec.Kind),
		Name:      rec.Name,
		Machine:   rec.Host,
		State:     rec.State,
		EndReason: string(rec.EndReason),
		TimeLeft:  secondsLeft(rec, time.Now()),
		CreatedAt: rec.CreatedAt,
		ExpiresAt: rec.ExpiresAt,
		Command:   rec.Command,
	}
	switch {
	case rec.Holder == "":
		v.Holder = holderFree
	case s.holder(rec.ID) == rec.Holder:
		v.Holder = holderYou
	default:
		v.Holder = holderOther
	}
	return v
}

// list returns every session the store knows about.
func (s *sessions) list() ([]sessionView, error) {
	recs, err := s.store.List()
	if err != nil {
		return nil, err
	}
	out := make([]sessionView, 0, len(recs))
	for _, rec := range recs {
		out = append(out, s.view(rec))
	}
	return out, nil
}

// get returns what the page sees about one session.
func (s *sessions) get(id string) (sessionView, error) {
	rec, err := s.store.Get(id)
	if err != nil {
		return sessionView{}, err
	}
	return s.view(rec), nil
}

// create opens a session on a machine.
//
// The command is the base the words are appended to. An empty command means
// the kind's own base, and a kind with no base has nothing to run.
func (s *sessions) create(kind session.Kind, name, host string, command []string, ttl time.Duration) (sessionView, error) {
	if len(command) == 0 {
		base, ok := sessionrun.DefaultCommand(kind)
		if !ok {
			return sessionView{}, fmt.Errorf("a %s session has no command to run yet", kind)
		}
		command = base
	}
	rec, err := s.store.Create(kind, name, host, command, ttl)
	if err != nil {
		return sessionView{}, err
	}
	// The client that creates a session holds it.
	s.setHolder(rec.ID, rec.Holder)
	return s.view(rec), nil
}

// take hands the session to this surface.
//
// The token is rotated, so whoever held the session cannot drive it any
// more. That is the point of a handover: one client drives a session at a
// time.
func (s *sessions) take(id string) (sessionView, error) {
	rec, err := s.store.Take(id)
	if err != nil {
		return sessionView{}, err
	}
	s.setHolder(rec.ID, rec.Holder)
	return s.view(rec), nil
}

// release gives the session back, so any client may drive it.
func (s *sessions) release(id string) (sessionView, error) {
	rec, err := s.store.Release(id, s.holder(id))
	if err != nil {
		return sessionView{}, err
	}
	s.dropHolder(id)
	return s.view(rec), nil
}

// close ends the session.
func (s *sessions) close(id string) (sessionView, error) {
	rec, err := s.store.Close(id, s.holder(id))
	if err != nil {
		return sessionView{}, err
	}
	s.dropHolder(id)
	return s.view(rec), nil
}

// releaseHeld lets go of every session this surface holds.
//
// It runs when the server stops. The sessions stay open, but any client can
// pick them up again.
func (s *sessions) releaseHeld() {
	s.mu.Lock()
	ids := make([]string, 0, len(s.holders))
	for id := range s.holders {
		ids = append(ids, id)
	}
	s.mu.Unlock()
	for _, id := range ids {
		if _, err := s.store.Release(id, s.holder(id)); err != nil {
			continue
		}
		s.dropHolder(id)
	}
}

// input runs the session's command with the words appended.
//
// It goes through the same call the CLI uses, so both surfaces drive a
// session the same way and the event stream means the same thing to both.
func (s *sessions) input(doc *config.Doc, id string, words []string) (session.Event, error) {
	out, err := sessionrun.Run(s.store, doc, id, s.holder(id), words)
	if err != nil {
		return out.Event, err
	}
	return out.Event, nil
}

// events returns the session's history.
func (s *sessions) events(id string) ([]session.Event, error) {
	return s.store.Events(id)
}

// watch follows the session's stream from a cursor.
func (s *sessions) watch(id string, from int64) (*session.Watcher, error) {
	return s.store.Watch(id, from)
}

// secondsLeft says how long an open session has. A closed session has none.
func secondsLeft(rec session.Record, now time.Time) int {
	if rec.State == session.StateClosed || rec.ExpiresAt == "" {
		return 0
	}
	ends, err := time.Parse(time.RFC3339, rec.ExpiresAt)
	if err != nil {
		return 0
	}
	left := int(ends.Sub(now).Seconds())
	if left < 0 {
		return 0
	}
	return left
}

// picture takes the screen of a browser session and returns the PNG.
//
// The screen comes from the machine: agent-device drives the browser there
// and writes the picture to a file, which is then read back. The page gets
// the bytes and never the path.
func (s *sessions) picture(doc *config.Doc, id string) ([]byte, error) {
	rec, err := s.store.Get(id)
	if err != nil {
		return nil, err
	}
	if rec.Kind != session.KindBrowser {
		return nil, fmt.Errorf("a %s session has no screen to watch", rec.Kind)
	}
	path := fmt.Sprintf("/tmp/stratum-webui-%s.png", rec.ID)
	res, err := apply.Exec(doc, apply.ExecOptions{
		Host:    rec.Host,
		Timeout: pictureTimeout,
		Command: []string{"agent-device", "--platform", "web", "screenshot", path},
	})
	if err != nil {
		return nil, fmt.Errorf("take the screen of %s: %w", rec.Host, err)
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("take the screen of %s: %s", rec.Host, lastLine(res.Stderr, res.Stdout))
	}
	data, _, err := apply.ReadFile(doc, rec.Host, path)
	if err != nil {
		return nil, fmt.Errorf("read the screen of %s: %w", rec.Host, err)
	}
	return data, nil
}

// lastLine is the last line of the first stream that has one, for a short
// error message.
func lastLine(streams ...string) string {
	for _, out := range streams {
		lines := strings.Split(out, "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			if lines[i] != "" {
				return lines[i]
			}
		}
	}
	return "the command failed"
}
