package webui

// The surface is the only thing that stands between a browser and a fleet's
// shells, so the checks below are about the refusals first: no token, a
// foreign Origin, a foreign Host. The happy path comes after.
//
// The sessions themselves are checked in sessions_test.go, against the same
// store the CLI writes.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// fixture writes a fleet with one local origin and one machine on it. The
// origin is a shell script that lists the machine, runs commands and hands
// files back, so the tests talk to the same code path the real fleet does.
func fixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("STRATUM_KIT_DIR", "")
	t.Setenv("STRATUM_USER_HOME", t.TempDir())

	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("config.toml", `
[kit]
version = 1

[origins.here]
type = "local"
lifecycle = "adopted"

[machines.laptop]
origin = "here"
`)

	write("auth.json", `{"origins":{}}`)

	write("origins/local/origin.toml", `
name = "local"
description = "The operator's own machine."
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "list", "exec", "info", "pull"]
`)

	write("origins/local/origin.sh", `#!/usr/bin/env bash
set -euo pipefail
verb="${1:-}"; shift || true
case "$verb" in
  list) echo "laptop" ;;
  exists) exit 0 ;;
  info) echo "name: laptop"; echo "type: local" ;;
  exec)
    shift || true
    [ "${1:-}" = "--" ] && shift || true
    exec "$@"
    ;;
  pull)
    shift || true
    src="${1:?usage: pull <name> <remote> <local>}"; shift
    dst="${1:?usage: pull <name> <remote> <local>}"
    mkdir -p "$(dirname "$dst")"
    cp -f "$src" "$dst"
    ;;
  *) exit 2 ;;
esac
`)
	return dir
}

// newTest starts the surface on a loopback port and returns the server, the
// test server and the token for this run.
func newTest(t *testing.T) (*Server, *httptest.Server, string) {
	t.Helper()
	return newServer(t, fixture(t))
}

// newServer starts the surface over a fleet directory.
//
// The address is set before the server starts serving, because the Origin
// check reads it while a request is in flight.
func newServer(t *testing.T, dir string) (*Server, *httptest.Server, string) {
	t.Helper()
	s, err := New(dir, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ts := httptest.NewUnstartedServer(s.Handler())
	t.Cleanup(ts.Close)
	s.addr = ts.Listener.Addr().String()
	ts.Start()
	return s, ts, s.token
}

// get makes a request with the given headers and returns the response.
func get(t *testing.T, ts *httptest.Server, path string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range headers {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// TestNoTokenIsRefused pins that the surface answers nothing without the
// token, on every screen.
func TestNoTokenIsRefused(t *testing.T) {
	_, ts, _ := newTest(t)
	for _, path := range []string{"/api/home", "/api/apps", "/api/machines", "/api/sessions", "/api/machines/laptop"} {
		resp := get(t, ts, path, nil)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without a token: got %d, want 401", path, resp.StatusCode)
		}
	}
}

// TestTokenInQueryIsAccepted pins the first load: the token in the query
// string authorizes the request.
func TestTokenInQueryIsAccepted(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/home?token="+token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("with a token: got %d, want 200", resp.StatusCode)
	}
}

// TestTokenInCookieIsAccepted pins that the cookie the first load sets
// carries the token afterwards.
func TestTokenInCookieIsAccepted(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/home", map[string]string{"Cookie": tokenCookie + "=" + token})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("with a cookie: got %d, want 200", resp.StatusCode)
	}
}

// TestBearerTokenIsAccepted pins the header form.
func TestBearerTokenIsAccepted(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/home", map[string]string{"Authorization": "Bearer " + token})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("with a bearer token: got %d, want 200", resp.StatusCode)
	}
}

// TestForeignOriginIsRefused pins that a page on another site cannot read
// the fleet, even with the token.
func TestForeignOriginIsRefused(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/home?token="+token, map[string]string{"Origin": "http://evil.example"})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign Origin: got %d, want 403", resp.StatusCode)
	}
}

// TestLocalOriginIsAccepted pins that the page itself can read the fleet.
func TestLocalOriginIsAccepted(t *testing.T) {
	s, ts, token := newTest(t)
	origin := "http://" + s.addr
	resp := get(t, ts, "/api/home?token="+token, map[string]string{"Origin": origin})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("local Origin %s: got %d, want 200", origin, resp.StatusCode)
	}
}

// TestForeignHostIsRefused pins that the surface does not answer to a name
// that points somewhere else.
func TestForeignHostIsRefused(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/home?token="+token, map[string]string{"Host": "evil.example"})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("foreign Host: got %d, want 403", resp.StatusCode)
	}
}

// TestScreensAnswer pins that each screen answers with the fields the page
// reads.
func TestScreensAnswer(t *testing.T) {
	_, ts, token := newTest(t)
	paths := map[string][]string{
		"/api/home":     {"dir", "machines", "apps", "sessions", "next", "observed_at"},
		"/api/apps":     {"apps", "machines", "observed_at"},
		"/api/machines": {"machines", "observed_at"},
		"/api/sessions": {"sessions", "kinds", "machines", "observed_at"},
	}
	for path, fields := range paths {
		resp := get(t, ts, path+"?token="+token, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: got %d, want 200", path, resp.StatusCode)
		}
		var body map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("%s: decode: %v", path, err)
		}
		for _, f := range fields {
			if _, ok := body[f]; !ok {
				t.Errorf("%s: no %q in the payload", path, f)
			}
		}
	}
}

// TestMachineDetailAnswers pins the machine screen's detail page.
func TestMachineDetailAnswers(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/machines/laptop?token="+token, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("machine detail: got %d, want 200", resp.StatusCode)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["name"] != "laptop" {
		t.Errorf("machine detail: name is %v, want laptop", body["name"])
	}
}

// TestMissingMachineIsNotFound pins that an unknown machine does not answer.
func TestMissingMachineIsNotFound(t *testing.T) {
	_, ts, token := newTest(t)
	resp := get(t, ts, "/api/machines/nope?token="+token, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown machine: got %d, want 404", resp.StatusCode)
	}
}

// TestDeviceSessionIsRefused pins that the kind with no frame source says
// so plainly instead of pretending.
func TestDeviceSessionIsRefused(t *testing.T) {
	_, ts, token := newTest(t)
	body := strings.NewReader(`{"kind":"device","name":"phone","machine":"laptop"}`)
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/sessions?token="+token, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("a device session: got %d, want 501", resp.StatusCode)
	}
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(payload.Error, "device screen") {
		t.Errorf("a device session: error is %q, want it to name the device screen", payload.Error)
	}
}

// readFile reads a file from disk for a check.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// dialWS opens a WebSocket to the surface and returns the connection.
func dialWS(t *testing.T, ts *httptest.Server, token, id string) (*wsConn, error) {
	t.Helper()
	u, err := url.Parse(ts.URL)
	if err != nil {
		return nil, err
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		return nil, err
	}
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	k := base64.StdEncoding.EncodeToString(key)
	req := "GET /ws/sessions/" + id + "?token=" + token + " HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + k + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		return nil, err
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.Contains(status, "101") {
		conn.Close()
		return nil, errors.New("the handshake was refused: " + strings.TrimSpace(status))
	}
	accept := ""
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(name), "Sec-WebSocket-Accept") {
			accept = strings.TrimSpace(value)
		}
	}
	if want := acceptKey(k); accept != want {
		conn.Close()
		return nil, errors.New("the handshake answered the wrong accept key")
	}
	return &wsConn{conn: conn, br: br}, nil
}

// acceptKey is the RFC 6455 handshake answer, spelled out here rather than
// taken from the server so that a wrong constant in the server shows up as a
// failed test instead of a silent mismatch in the browser.
func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// TestWebSocketAcceptKey pins the
//
//	handshake answer, so a browser and the surface agree.
func TestWebSocketAcceptKey(t *testing.T) {
	dir := fixture(t)
	_, ts, token := newServer(t, dir)
	// The socket is only opened for a session that exists, so one is made
	// here the way the CLI makes it.
	rec, err := session.New(dir).Create(session.KindTerminal, "shell", "laptop", []string{"bash", "-lc"}, 0)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	conn, err := dialWS(t, ts, token, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
}

// TestWebSocketNeedsTheToken pins that the socket is closed to a page that
// has no token, the same as every other screen.
func TestWebSocketNeedsTheToken(t *testing.T) {
	_, ts, _ := newTest(t)
	conn, err := dialWS(t, ts, "wrong-token", "anything")
	if err == nil {
		conn.Close()
		t.Fatal("the socket was accepted without the token")
	}
}

// TestWebSocketRefusesAForeignOrigin pins that a page on another site
// cannot open the socket.
func TestWebSocketRefusesAForeignOrigin(t *testing.T) {
	_, ts, token := newTest(t)
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	key := make([]byte, 16)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	k := base64.StdEncoding.EncodeToString(key)
	req := "GET /ws/sessions/anything?token=" + token + " HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n" +
		"Origin: http://evil.example\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + k + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(conn)
	status, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(status, "403") {
		t.Fatalf("a foreign Origin: got %q, want 403", strings.TrimSpace(status))
	}
}
