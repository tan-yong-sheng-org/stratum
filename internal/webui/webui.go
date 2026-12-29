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
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

//go:embed assets
var assetFS embed.FS

// assetNames are the files under assets/ the surface serves, each under its
// own name. The names come from this list, so there is no path to walk out
// of. TestEveryAssetThePageAsksForIsServed keeps the list in step with the
// page: a script or a stylesheet that the page names and the surface does
// not serve is a 404 in the browser, and the page draws nothing.
var assetNames = []string{
	"actions.js",
	"app.css",
	"app.js",
	"apps-views.css",
	"apps.css",
	"apps.js",
	"boot.js",
	"chrome.js",
	"component-settings.js",
	"config-editor.css",
	"config-editor.js",
	"fleet-edits.js",
	"gateway.js",
	"home.js",
	"lists.css",
	"machine.css",
	"machines.js",
	"overlays.css",
	"session-events.js",
	"session-transport.js",
	"session-view.js",
	"sessions.js",
	"shipped.css",
	"wording.js",
	"work.css",
}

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

	// sessionPollInterval is how often the live view asks the store for
	// new events. The same interval the CLI uses to watch a session.
	sessionPollInterval = 200 * time.Millisecond
)

// Server is the local surface.
type Server struct {
	dir   string
	token string
	// sess is the handle on the session store. The store on disk is the
	// one model: the CLI opens sessions there and this surface reads the
	// same records.
	sess *sessions
	// ttl is how long a session opened from the page lives. Zero means it
	// does not expire on its own.
	ttl time.Duration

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
// The ttl is how long a session opened from the page lives before it ends on
// its own. A ttl of zero means it does not expire.
func New(dir string, ttl time.Duration) (*Server, error) {
	// The fleet has to read cleanly before the surface starts: a broken
	// config would show a broken page.
	if _, err := config.Load(dir); err != nil {
		return nil, err
	}
	token, err := mintToken()
	if err != nil {
		return nil, err
	}
	return &Server{
		dir:   dir,
		token: token,
		sess:  newSessions(session.New(dir)),
		ttl:   ttl,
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
		// The sessions this process holds are let go, so the CLI can pick
		// them up. They are not closed: the operator may still want them.
		s.sess.releaseHeld()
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
	for _, name := range assetNames {
		mux.HandleFunc("GET /"+name, s.asset(name, assetContentType(name)))
	}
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

// assetContentType is the type the browser expects for one asset. A
// stylesheet served as text/plain is refused by the browser, so the type has
// to follow the name.
func assetContentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	}
	return "application/octet-stream"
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
			// The page draws the screen of a browser session from a blob
			// it fetched itself, so the blob source is allowed and
			// nothing else is.
			"img-src 'self' data: blob:; "+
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
