package webui

// The endpoint that sets a component's gateway: the request it reads, the
// texts it composes, and the files it writes.

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// gatewayRequest is what the form sends.
//
// The value never comes back. It is read, written and dropped.
type gatewayRequest struct {
	// URL is the address the provider should talk to.
	URL string `json:"url"`
	// Value is the secret's value. It is empty when the operator only
	// wants to change the address.
	Value string `json:"value"`
}

// apiGatewaySet writes a component's gateway.
//
// It writes the address into the component's own config, the secret's name
// into the fleet's secrets table, and the value into the fleet's
// auth.json. Every text is composed and checked before anything is
// written, so a change that does not pass leaves the fleet as it was.
func (s *Server) apiGatewaySet(w http.ResponseWriter, r *http.Request) {
	var req gatewayRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "the fleet config could not be loaded: "+err.Error())
		return
	}
	key := r.PathValue("key")
	c, ok := doc.Components[key]
	if !ok || c == nil {
		writeError(w, http.StatusNotFound, "this fleet has no component called "+key)
		return
	}
	urlKey, binding, ok := gatewayFor(c)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "this component does not declare a gateway to set")
		return
	}
	address := strings.TrimSpace(req.URL)
	if address == "" {
		writeError(w, http.StatusUnprocessableEntity, "give the address the provider should talk to")
		return
	}
	if !isHTTPAddress(address) {
		writeError(w, http.StatusUnprocessableEntity, "that has to be an http or https address")
		return
	}
	source := secretSource(doc, binding)
	target, fromAuth := authSecretName(source)

	// One write at a time. The files are read, composed and written under
	// this lock, so two forms cannot both read the same file and then
	// write over each other.
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()

	fleetPath := filepath.Join(s.dir, configFileName)
	fleetRaw, err := os.ReadFile(fleetPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "the fleet config could not be read: "+err.Error())
		return
	}
	auth, err := readAuthDoc(s.dir)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity,
			"the auth.json file in this fleet could not be read, so nothing was written")
		return
	}

	// The value, when there is one, goes into auth.json.
	var authText []byte
	if req.Value != "" {
		if !fromAuth {
			writeError(w, http.StatusUnprocessableEntity,
				"the value for "+binding+" comes from "+source+", which this page does not write")
			return
		}
		if auth.secretState(target) == credSet {
			writeError(w, http.StatusConflict,
				"there is already a value for "+binding+". This page does not replace one.")
			return
		}
		authText, err = auth.withSecret(target, req.Value)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity,
				"the auth.json file could not be updated, so nothing was written")
			return
		}
	}

	// The secret's name goes into the fleet's secrets table, but only when
	// it is not in the file yet.
	fleetText, fleetChanged := composeSecretTable(string(fleetRaw), binding, source)
	if fleetChanged {
		before, cerr := s.checkConfigAgainst(fleetRaw, string(fleetRaw))
		if cerr != nil {
			writeError(w, cerr.code, cerr.msg)
			return
		}
		after, cerr := s.checkConfigAgainst(fleetRaw, fleetText)
		if cerr != nil {
			writeError(w, cerr.code, cerr.msg)
			return
		}
		if added := addedProblems(before.Problems, after.Problems); len(added) > 0 {
			writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
				"error":    "that change would leave the fleet config with problems, so nothing was written",
				"problems": added,
			})
			return
		}
	}

	// The address goes into the component's own config.
	overlayPath := filepath.Join(doc.PluginDir("components", c.Key()), overlayFileName)
	overlayRaw, err := os.ReadFile(overlayPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		writeError(w, http.StatusInternalServerError, "the component config could not be read: "+err.Error())
		return
	}
	base := string(overlayRaw)
	if errors.Is(err, fs.ErrNotExist) {
		base = overlayTemplate(c)
	}
	overlayText := composeOverlayURL(base, urlKey, address)
	check := checkOverlay(overlayPath, overlayText)
	if !check.OK {
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{
			"error":    "that change would leave the component config with problems, so nothing was written",
			"problems": check.Problems,
		})
		return
	}

	// Everything passed. The value goes first, the component's own config
	// next, and the fleet config last.
	//
	// The order matters: a value in auth.json that no fleet config
	// declares is a credential nobody reads, while a fleet config that
	// declares a secret with no value behind it is a fleet that cannot
	// deploy. And when a write fails, the files already written are put
	// back, so a failure halfway leaves nothing half done.
	var writes trackedWriter
	fail := func(what string, err error) {
		msg := what + " could not be saved: " + err.Error()
		if left := writes.undo(); len(left) > 0 {
			msg += ". These files were left changed: " + strings.Join(left, ", ")
		} else {
			msg += ". Nothing was left half done."
		}
		writeError(w, http.StatusInternalServerError, msg)
	}
	if authText != nil {
		authPath := filepath.Join(s.dir, authFileName)
		if err := writes.write(authPath, func() error {
			return writeFileAtomic(authPath, authText, 0o600)
		}); err != nil {
			fail("the auth.json file", err)
			return
		}
	}
	if err := writes.write(overlayPath, func() error {
		return writeOverlayFile(overlayPath, []byte(overlayText))
	}); err != nil {
		fail("the component config", err)
		return
	}
	if fleetChanged {
		if err := writes.write(fleetPath, func() error {
			return writeFileAtomic(fleetPath, []byte(fleetText), fileMode(fleetPath))
		}); err != nil {
			fail("the fleet config", err)
			return
		}
	}
	writeJSON(w, map[string]any{
		"ok":     true,
		"secret": binding,
		"source": source,
		"file":   overlayFileName,
	})
}

// writeOverlayFile writes a component's own config.
//
// A file that is not there yet is created; a file that is there is
// replaced.
func writeOverlayFile(path string, data []byte) error {
	if _, err := os.Stat(path); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return createFileExclusive(path, data, fileMode(path))
	}
	return writeFileAtomic(path, data, fileMode(path))
}

// addedProblems returns the problems the new text has and the old text did
// not.
//
// A fleet config that already has a problem is not this change's fault,
// and it must not stop a change that breaks nothing from landing.
func addedProblems(before, after []string) []string {
	had := map[string]bool{}
	for _, p := range before {
		had[p] = true
	}
	var added []string
	for _, p := range after {
		if !had[p] {
			added = append(added, p)
		}
	}
	return added
}
