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
//
// The text they compose is in fleetedit.go, and the TOML text primitives
// both use are in tomledit.go.

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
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
