package webui

// The live view of one session: the page gets the history first, and then
// every event as it happens.
//
// The store is watched on the same interval the CLI uses to watch a
// session.

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// wsSession streams one session to one page.
//
// The page gets the history first, so nothing that happened before it opened
// is missed, and then every event as it happens.
func (s *Server) wsSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.sess.get(id); err != nil {
		http.Error(w, "there is no session with that id", http.StatusNotFound)
		return
	}
	conn, err := upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer conn.Close()

	// The watcher starts first, so an event that lands while the history is
	// being read is not lost.
	watcher, err := s.sess.watch(id, 0)
	if err != nil {
		return
	}
	history, err := s.sess.events(id)
	if err != nil {
		return
	}
	if err := writeHistory(conn, history); err != nil {
		return
	}
	var seen int64
	if len(history) > 0 {
		seen = history[len(history)-1].Seq
	}

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			op, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if op == opClose {
				return
			}
		}
	}()

	poll := time.NewTicker(sessionPollInterval)
	defer poll.Stop()
	ping := time.NewTicker(30 * time.Second)
	defer ping.Stop()
	for {
		select {
		case <-closed:
			return
		case <-poll.C:
			fresh, err := watcher.Next()
			if err != nil {
				return
			}
			for _, ev := range fresh {
				if ev.Seq <= seen {
					continue
				}
				seen = ev.Seq
				if err := writeEvent(conn, ev); err != nil {
					return
				}
			}
		case <-ping.C:
			if err := conn.WriteMessage(opPing, nil); err != nil {
				return
			}
		}
	}
}

// writeHistory sends what happened before the page opened.
func writeHistory(conn *wsConn, events []session.Event) error {
	b, err := json.Marshal(struct {
		Type   string          `json:"type"`
		Events []session.Event `json:"events"`
	}{Type: "history", Events: events})
	if err != nil {
		return err
	}
	return conn.WriteMessage(opText, b)
}

// writeEvent sends one event as it happens.
func writeEvent(conn *wsConn, ev session.Event) error {
	b, err := json.Marshal(struct {
		Type  string        `json:"type"`
		Event session.Event `json:"event"`
	}{Type: "event", Event: ev})
	if err != nil {
		return err
	}
	return conn.WriteMessage(opText, b)
}
