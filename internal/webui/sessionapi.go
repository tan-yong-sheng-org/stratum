package webui

// The endpoints that drive a live session from the page: starting one,
// typing into it, controlling it, stopping it, and taking its picture.

import (
	"fmt"
	"net/http"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
)

type startRequest struct {
	Kind    string   `json:"kind"`
	Machine string   `json:"machine"`
	Name    string   `json:"name"`
	Command []string `json:"command"`
}

func (s *Server) apiStartSession(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	kind := session.Kind(req.Kind)
	if !session.ValidKind(kind) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("%q is not a kind of session", req.Kind))
		return
	}
	// The device kind is a separate goal. It is named here so the
	// operator is told what is missing instead of being handed a session
	// that could never show a screen.
	if kind == session.KindDevice {
		writeError(w, http.StatusNotImplemented,
			"A device screen is not built yet, so a device session cannot be opened.")
		return
	}
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// A machine whose origin did not answer, or that the origin does not
	// list any more, cannot run a session. Saying so here is cheaper than
	// letting the operator wait for a shell that never comes.
	if inv, err := s.inventory(doc); err == nil {
		switch machineReach(inv, req.Machine) {
		case "gone":
			writeError(w, http.StatusConflict,
				"That machine is gone: its origin does not list it any more.")
			return
		case "no_answer":
			writeError(w, http.StatusConflict,
				"That machine did not answer: its origin did not reply. Check the origin, then try again.")
			return
		}
	}
	view, err := s.sess.create(kind, req.Name, req.Machine, req.Command, s.ttl)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, view)
}

type inputRequest struct {
	Args []string `json:"args"`
}

// apiSessionInput puts the operator's words into the session.
//
// The words run on the machine, in the session's own command, and the result
// lands in the session's event stream. A session held by another client
// refuses the input and leaves no event behind.
func (s *Server) apiSessionInput(w http.ResponseWriter, r *http.Request) {
	var req inputRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ev, err := s.sess.input(doc, r.PathValue("id"), req.Args)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, ev)
}

type controlRequest struct {
	Action string `json:"action"`
}

// apiSessionControl hands the session over or gives it back.
//
// One client drives a session at a time: taking rotates the holder token, so
// the client that held it before cannot drive it any more.
func (s *Server) apiSessionControl(w http.ResponseWriter, r *http.Request) {
	var req controlRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var (
		view sessionView
		err  error
	)
	switch req.Action {
	case "take":
		view, err = s.sess.take(r.PathValue("id"))
	case "release":
		view, err = s.sess.release(r.PathValue("id"))
	default:
		writeError(w, http.StatusBadRequest,
			fmt.Sprintf("%q is not something you can do to a session", req.Action))
		return
	}
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, view)
}

// apiStopSession ends a session.
func (s *Server) apiStopSession(w http.ResponseWriter, r *http.Request) {
	view, err := s.sess.close(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, view)
}

// apiSessionPicture serves the screen of a browser session.
//
// The picture is taken on the machine, where the browser is, and the bytes
// come back to the page. The page never talks to the browser itself.
func (s *Server) apiSessionPicture(w http.ResponseWriter, r *http.Request) {
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	data, err := s.sess.picture(doc, r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	h := w.Header()
	h.Set("Content-Type", "image/png")
	h.Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
