package webui

// The local surface: one process, one operator, one browser tab.
//
// It reads the same Go layer the CLI reads - the config on disk and the
// status reports - and adds the one thing the CLI does not have: a way for
// the operator to type into a live session.
//
// The access rules live here and nowhere else:
//   - the listener binds to loopback only;
//   - a token is minted per run, kept in memory, and never written into the
//     page, the assets, or a log line;
//   - a request whose Host or Origin is not local is refused;
//   - the page sees what the CLI prints, and nothing else.

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

//go:embed assets
var assetFS embed.FS

const (
	// DefaultAddr is where the surface listens. Loopback only.
	DefaultAddr = "127.0.0.1:8790"

	// tokenCookie carries the token after the first load. The page never
	// reads it: HttpOnly keeps it away from every script on the page.
	tokenCookie = "stratum_token"

	// inventoryTTL is how long a list result is reused before the hosting
	// providers are asked again. Paging through the screens should not
	// ask every provider on every click.
	inventoryTTL = 10 * time.Second

	// maxBody is the largest request body the surface reads.
	maxBody = 1 << 20
)

// Server is the local surface.
type Server struct {
	dir   string
	token string
	mgr   *Manager

	mu    sync.Mutex
	inv   *status.Report
	invAt time.Time
	// invKey is the fingerprint of the config the cached report was built
	// from. A fleet the operator edited gets a new fingerprint, so the
	// next read sees the new fleet and not the old one.
	invKey string
	// invMu keeps one inventory fetch at a time, so two requests that
	// miss the cache do not both ask the hosting providers.
	invMu sync.Mutex
	// cfgMu keeps one config save at a time, so a save cannot write over
	// a save that passed the same check.
	cfgMu sync.Mutex
	addr  string
}

// New reads the fleet and mints the token for this run.
//
// The ttl is how long an ephemeral session lives before it ends on its own.
// A ttl of zero means the default.
func New(dir string, ttl time.Duration) (*Server, error) {
	doc, err := config.Load(dir)
	if err != nil {
		return nil, err
	}
	token, err := mintToken()
	if err != nil {
		return nil, err
	}
	return &Server{
		dir:   dir,
		token: token,
		mgr:   NewManager(doc, ttl),
	}, nil
}

// Listen binds the surface. The address must be a loopback address: the
// surface holds a fleet's secrets and a fleet's shells, and it is not
// something another machine on the network should be able to reach.
func (s *Server) Listen(addr string) (net.Listener, error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, fmt.Errorf("address %q is not host:port", addr)
	}
	if !localHost(host) {
		return nil, fmt.Errorf("the surface only listens on loopback, got %q", host)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s.addr = ln.Addr().String()
	return ln, nil
}

// URL is the one link the operator needs. The token is in it because the
// browser has no other way to prove it is allowed in.
func (s *Server) URL() string {
	return "http://" + s.addr + "/?token=" + s.token
}

// Serve runs the surface until the context is done.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		// The sessions stop with the server, so nothing keeps running on
		// a machine after the page is gone.
		s.mgr.StopAll()
		srv.Close()
	}()
	err := srv.Serve(ln)
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

// Handler is the whole surface: four screens of JSON, one websocket for the
// live sessions, and the assets that draw them.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("GET /app.css", s.asset("app.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /app.js", s.asset("app.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /xterm.js", s.asset("xterm.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /xterm.css", s.asset("xterm.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /api/home", s.apiHome)
	mux.HandleFunc("GET /api/apps", s.apiApps)
	mux.HandleFunc("GET /api/machines", s.apiMachines)
	mux.HandleFunc("GET /api/machines/{name}", s.apiMachine)
	mux.HandleFunc("GET /api/config", s.apiConfig)
	mux.HandleFunc("POST /api/config/validate", s.apiConfigValidate)
	mux.HandleFunc("POST /api/config/save", s.apiConfigSave)
	mux.HandleFunc("GET /api/components/{key}/config", s.apiComponentConfig)
	mux.HandleFunc("POST /api/components/{key}/config/validate", s.apiComponentConfigValidate)
	mux.HandleFunc("POST /api/components/{key}/config/save", s.apiComponentConfigSave)
	mux.HandleFunc("POST /api/components/{key}/gateway", s.apiGatewaySet)
	mux.HandleFunc("POST /api/fleet/machine", s.apiFleetMachine)
	mux.HandleFunc("POST /api/fleet/app", s.apiFleetApp)
	mux.HandleFunc("GET /api/sessions", s.apiSessions)
	mux.HandleFunc("POST /api/sessions", s.apiStartSession)
	mux.HandleFunc("POST /api/sessions/{id}/input", s.apiSessionInput)
	mux.HandleFunc("POST /api/sessions/{id}/control", s.apiSessionControl)
	mux.HandleFunc("DELETE /api/sessions/{id}", s.apiStopSession)
	mux.HandleFunc("GET /api/sessions/{id}/picture", s.apiSessionPicture)
	mux.HandleFunc("GET /ws/sessions/{id}", s.wsSession)
	return s.guard(mux)
}

// page serves the shell.
//
// The first load carries the token in the query string. The server puts it
// in an HttpOnly cookie and sends the browser back to a clean URL, so the
// token never sits in the address bar, in the page, or in a script.
func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("token") != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     tokenCookie,
			Value:    s.token,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	s.serveAsset(w, "index.html", "text/html; charset=utf-8")
}

func (s *Server) asset(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.serveAsset(w, name, contentType)
	}
}

// serveAsset writes one embedded file. The names come from the routes
// above, so there is no path to walk out of.
func (s *Server) serveAsset(w http.ResponseWriter, name, contentType string) {
	b, err := assetFS.ReadFile("assets/" + name)
	if err != nil {
		http.Error(w, "that file is not part of the surface", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Write(b)
}

// guard is the door. Everything that can refuse a request happens here,
// before any handler runs.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		securityHeaders(w)
		if !localHost(r.Host) {
			http.Error(w, "This surface only answers on 127.0.0.1.", http.StatusForbidden)
			return
		}
		if !s.localOrigin(r.Header.Get("Origin")) {
			http.Error(w, "This request did not come from the local page.", http.StatusForbidden)
			return
		}
		if !s.authorized(r) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="stratum"`)
			http.Error(w, "This surface needs the token from the link it was started with.", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// localHost accepts only a loopback host. Anything else is a rebinding
// attempt or a typo, and both are refused.
func localHost(host string) bool {
	h := host
	if hp, _, err := net.SplitHostPort(host); err == nil {
		h = hp
	}
	switch strings.Trim(h, "[]") {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

// localOrigin refuses a request that a page on another site made. An empty
// Origin means the client is not a browser; the token is what protects
// those.
func (s *Server) localOrigin(origin string) bool {
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if !localHost(u.Host) {
		return false
	}
	_, want, err := net.SplitHostPort(s.addr)
	if err != nil {
		return true
	}
	got := u.Port()
	if got == "" {
		got = "80"
	}
	return got == want
}

// authorized checks the token. It may arrive three ways: in the query of
// the first load, in an Authorization header, or in the cookie the browser
// keeps afterwards.
func (s *Server) authorized(r *http.Request) bool {
	if t := r.URL.Query().Get("token"); t != "" && s.tokenMatches(t) {
		return true
	}
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		if s.tokenMatches(strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))) {
			return true
		}
	}
	if c, err := r.Cookie(tokenCookie); err == nil && s.tokenMatches(c.Value) {
		return true
	}
	return false
}

func (s *Server) tokenMatches(got string) bool {
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

// securityHeaders keeps the page to itself: no third party, no framing, no
// referrer, nothing cached.
func securityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy",
		"default-src 'none'; "+
			"script-src 'self'; "+
			"style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data:; "+
			"font-src 'self'; "+
			"connect-src 'self' ws://127.0.0.1:* ws://localhost:*; "+
			// The page frames the picture document, which is served
			// from this same origin. Nothing else may be framed.
			"frame-src 'self'; "+
			"object-src 'none'; "+
			"base-uri 'none'; "+
			"form-action 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
}

// mintToken makes the token for this run. It lives in memory and dies with
// the process.
func mintToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// snapshot reloads the config and returns it with the current list of
// machines. The config is reloaded on every read, so a fleet the operator
// just edited on disk is the fleet the next click sees.
func (s *Server) snapshot() (*config.Doc, *status.Report, error) {
	doc, err := config.Load(s.dir)
	if err != nil {
		return nil, nil, err
	}
	s.mgr.UseDoc(doc)
	inv, err := s.inventory(doc)
	if err != nil {
		return nil, nil, err
	}
	return doc, inv, nil
}

// inventory asks the hosting providers once and reuses the answer for a
// short while.
//
// The cached answer belongs to one config. When the config changes, the
// fingerprint changes with it, and the fleet is asked again.
func (s *Server) inventory(doc *config.Doc) (*status.Report, error) {
	key := inventoryKey(doc)
	if inv := s.cachedInventory(key); inv != nil {
		return inv, nil
	}
	// One fetch at a time. Two requests that miss the cache must not both
	// ask the providers, and the second one can use what the first one
	// fetched.
	s.invMu.Lock()
	defer s.invMu.Unlock()
	if inv := s.cachedInventory(key); inv != nil {
		return inv, nil
	}
	inv, err := status.Inventory(doc, "")
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.inv = inv
	s.invKey = key
	s.invAt = time.Now()
	s.mu.Unlock()
	return inv, nil
}

// cachedInventory returns the report when it is still fresh and still
// belongs to this config.
func (s *Server) cachedInventory(key string) *status.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inv == nil || s.invKey != key || time.Since(s.invAt) >= inventoryTTL {
		return nil
	}
	return s.inv
}

// inventoryKey is a fingerprint of the fleet the inventory is built from.
//
// It covers the machines and the components they carry, because both decide
// what the report says. A fingerprint that cannot be built is empty, and an
// empty fingerprint never matches a cached report, so the fleet is simply
// asked again.
func inventoryKey(doc *config.Doc) string {
	raw, err := json.Marshal(struct {
		Config     *config.Config
		Components map[string]*config.Component
		Origins    map[string]*config.OriginPlugin
	}{doc.Config, doc.Components, doc.Origins})
	if err != nil {
		return ""
	}
	return hashBytes(raw)
}

// sessionCounts says how many live sessions each machine has.
func (s *Server) sessionCounts() map[string]int {
	counts := map[string]int{}
	for _, sess := range s.mgr.List() {
		counts[sess.Machine]++
	}
	return counts
}

func (s *Server) apiHome(w http.ResponseWriter, r *http.Request) {
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, homePayload(doc, inv, s.mgr.List()))
}

func (s *Server) apiApps(w http.ResponseWriter, r *http.Request) {
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, appsPayload(doc))
}

func (s *Server) apiMachines(w http.ResponseWriter, r *http.Request) {
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, machinesPayload(doc, inv, s.sessionCounts()))
}

func (s *Server) apiMachine(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	live, err := status.Live(doc, name)
	if err != nil {
		// The probe could not run at all. The list fact still stands and
		// the machine page shows it with the probe marked as not run.
		detail, ok := machineDetail(inv, nil, name)
		if !ok {
			writeError(w, http.StatusNotFound, "no machine named "+name+" in this fleet")
			return
		}
		fillMachine(&detail, doc, s.dir, name)
		writeJSON(w, detail)
		return
	}
	detail, ok := machineDetail(inv, live, name)
	if !ok {
		writeError(w, http.StatusNotFound, "no machine named "+name+" in this fleet")
		return
	}
	fillMachine(&detail, doc, s.dir, name)
	writeJSON(w, detail)
}

// fillMachine adds the plan, the checks and the next step to one machine.
func fillMachine(d *MachineDetail, doc *config.Doc, dir, name string) {
	d.Plan = planItems(doc, name)
	d.Doctor = doctorItems(dir, name)
	d.Next = machineNext(*d)
}

func (s *Server) apiSessions(w http.ResponseWriter, r *http.Request) {
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The picker marks machines that do not answer, so the operator finds
	// out before starting a session rather than after.
	inv, err := s.inventory(doc)
	if err != nil {
		inv = nil
	}
	writeJSON(w, sessionsPayload(doc, inv, s.mgr.List()))
}

type startRequest struct {
	Kind    string `json:"kind"`
	Machine string `json:"machine"`
}

func (s *Server) apiStartSession(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.mgr.UseDoc(doc)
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
	sess, err := s.mgr.Start(req.Kind, req.Machine)
	if err != nil {
		var unsupported *UnsupportedKindError
		if errors.As(err, &unsupported) {
			writeError(w, http.StatusNotImplemented, unsupported.Detail)
			return
		}
		writeError(w, http.StatusBadRequest, startFailure(err, doc, req.Machine))
		return
	}
	writeJSON(w, sess)
}

type inputRequest struct {
	Text string `json:"text"`
}

func (s *Server) apiSessionInput(w http.ResponseWriter, r *http.Request) {
	var req inputRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, ok := s.mgr.session(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "that session has ended")
		return
	}
	if err := sess.write(req.Text); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, map[string]string{"ok": "sent"})
}

type controlRequest struct {
	Control string `json:"control"`
}

func (s *Server) apiSessionControl(w http.ResponseWriter, r *http.Request) {
	var req controlRequest
	if err := readJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sess, ok := s.mgr.session(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "that session has ended")
		return
	}
	if err := sess.setControl(req.Control); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, sess.snapshot())
}

func (s *Server) apiStopSession(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Stop(r.PathValue("id")); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, map[string]string{"ok": "stopped"})
}

// apiSessionPicture serves the document that frames a machine's screen.
//
// The document is served from this origin, so the operator's page can frame
// it and the token cookie comes with it. It carries a policy that names only
// the provider's origin, and the signed link stays inside the document: the
// page's own JavaScript never sees it.
func (s *Server) apiSessionPicture(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.mgr.session(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "that session has ended")
		return
	}
	pic := sess.pictureNow()
	frame := "'none'"
	if pic != nil {
		frame = pic.origin
	}
	h := w.Header()
	h.Set("Content-Security-Policy",
		"default-src 'none'; "+
			"style-src 'unsafe-inline'; "+
			"frame-src "+frame+"; "+
			"frame-ancestors 'self'")
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, pictureBody(pic))
}

// wsSession streams one session to one page and takes the operator's
// typing back.
func (s *Server) wsSession(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.mgr.session(r.PathValue("id"))
	if !ok {
		http.Error(w, "that session has ended", http.StatusNotFound)
		return
	}
	conn, err := upgrade(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer conn.Close()

	events, cancel := sess.subscribe()
	defer cancel()

	// What happened before the page opened, so nothing is missed.
	for _, ev := range sess.history() {
		if err := writeEvent(conn, ev); err != nil {
			return
		}
	}

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		for {
			op, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			switch op {
			case opClose:
				return
			case opText, opBinary:
				if err := applyIncoming(sess, payload); err != nil {
					sess.emit("error", err.Error())
				}
			}
		}
	}()

	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-closed:
			return
		case ev := <-events:
			if err := writeEvent(conn, ev); err != nil {
				return
			}
		case <-tick.C:
			if err := conn.WriteMessage(opPing, nil); err != nil {
				return
			}
		}
	}
}

type incomingMessage struct {
	Type    string `json:"type"`
	Text    string `json:"text"`
	Control string `json:"control"`
}

// applyIncoming takes one message from the page and puts it into the
// session.
func applyIncoming(sess *session, payload []byte) error {
	var msg incomingMessage
	if err := json.Unmarshal(payload, &msg); err != nil {
		return fmt.Errorf("that message was not understood")
	}
	switch msg.Type {
	case "input":
		return sess.write(msg.Text)
	case "control":
		return sess.setControl(msg.Control)
	}
	return fmt.Errorf("that message was not understood")
}

func writeEvent(conn *wsConn, ev Event) error {
	b, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return conn.WriteMessage(opText, b)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("that request body could not be read")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, v any) {
	writeJSONStatus(w, http.StatusOK, v)
}

// writeJSONStatus is writeJSON with a status code of its own.
func writeJSONStatus(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(map[string]string{"error": msg})
}
