package webui

// The surface is the only thing that stands between a browser and a fleet's
// shells, so the checks below are about the refusals first: no token, a
// foreign Origin, a foreign Host. The happy path comes after.

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fixture writes a fleet with one local origin and one machine on it. The
// origin is a shell script that lists the machine and runs commands, so the
// tests talk to the same code path the real fleet does.
func fixture(t *testing.T) string {
	t.Helper()
	return fleet(t, false)
}

// screenFixture writes the same fleet, with an origin that also answers the
// desktop verb. Its screen is a file on disk: the script writes who holds
// it and what it was asked for, so a test can check what the machine was
// actually told.
func screenFixture(t *testing.T) string {
	t.Helper()
	return fleet(t, true)
}

// fleet writes the test fleet. With a screen, the origin answers the
// desktop verb the way an origin with a machine screen does.
func fleet(t *testing.T, screen bool) string {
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

	verbs := `["exists", "list", "exec", "info"]`
	if screen {
		verbs = `["exists", "list", "exec", "info", "desktop"]`
	}
	write("origins/local/origin.toml", `
name = "local"
description = "The operator's own machine."
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = `+verbs+`
`)

	arm := ""
	if screen {
		arm = `
  desktop)
    action="${1:-}"; shift || true
    here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
    case "$action" in
      ensure|status)
        cat "$here/screen.state"
        ;;
      takeover)
        printf '%s\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"human"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      handback)
        printf '%s\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      stream)
        printf 'stream %s\n' "${3:-}" >> "$here/screen.log"
        printf '%s\n' '{"url":"https://viewer.example/desktop/laptop#token=signed","expires_at":"2030-01-01T00:00:00Z"}'
        ;;
      revoke)
        printf 'revoke\n' >> "$here/screen.log"
        ;;
      *) exit 2 ;;
    esac
    ;;`
	}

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
    ;;`+arm+`
  *) exit 2 ;;
esac
`)
	if screen {
		write("origins/local/screen.state",
			`{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}`)
	}
	return dir
}

// newTest starts the surface on a loopback port and returns the server, the
// test server and the token for this run.
func newTest(t *testing.T) (*Server, *httptest.Server, string) {
	t.Helper()
	s, err := New(fixture(t), 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// The address is set before the server starts serving, because the
	// Origin check reads it while a request is in flight.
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

// TestScreensAnswer pins that all four screens answer with their payload.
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
	resp, err := ts.Client().Post(ts.URL+"/api/sessions?token="+token, "application/json",
		strings.NewReader(`{"kind":"device","machine":"laptop"}`))
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Errorf("device session: got %d, want 501", resp.StatusCode)
	}
	msg, _ := body["error"].(string)
	if !strings.Contains(msg, "device screen") {
		t.Errorf("device session: the reason is %q, want the note about the missing device screen", msg)
	}
}

// TestBrowserSessionShowsTheMachineScreen pins the whole path of a browser
// session: the screen comes up, the picture frames the provider's signed
// link, the link stays out of the session JSON, and taking the screen is
// told to the machine.
func TestBrowserSessionShowsTheMachineScreen(t *testing.T) {
	_, ts, token, dir := newScreenTest(t)

	resp, err := ts.Client().Post(ts.URL+"/api/sessions?token="+token, "application/json",
		strings.NewReader(`{"kind":"browser","machine":"laptop"}`))
	if err != nil {
		t.Fatal(err)
	}
	var sess Session
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("browser session: got %d, want 200", resp.StatusCode)
	}
	if sess.ID == "" {
		t.Fatal("browser session: the answer carries no id")
	}

	waitRunning(t, ts, token, sess.ID)

	// The picture document frames the provider's signed link, and its policy
	// names the provider and nothing else.
	pic := get(t, ts, "/api/sessions/"+sess.ID+"/picture?token="+token, nil)
	if pic.StatusCode != http.StatusOK {
		t.Fatalf("the picture: got %d, want 200", pic.StatusCode)
	}
	page, err := io.ReadAll(pic.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "https://viewer.example/desktop/laptop") {
		t.Errorf("the picture document does not carry the provider's link")
	}
	csp := pic.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "frame-src https://viewer.example") {
		t.Errorf("the picture policy is %q, want the provider's origin in frame-src", csp)
	}
	if !strings.Contains(csp, "frame-ancestors 'self'") {
		t.Errorf("the picture policy is %q, want frame-ancestors 'self'", csp)
	}
	if got := pic.Header.Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("the picture's frame options are %q, want SAMEORIGIN", got)
	}

	// The signed link is a capability. It stays in the picture document and
	// out of every API answer the page reads.
	list := get(t, ts, "/api/sessions?token="+token, nil)
	listed, err := io.ReadAll(list.Body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(listed), "token=signed") {
		t.Errorf("the signed link leaked into the session list")
	}

	// The first link is a watch-only one: the agent holds the screen.
	if got := screenLog(t, dir); !strings.Contains(got, "stream 1") {
		t.Errorf("the origin was asked for %q, want a watch-only link (stream 1)", got)
	}

	// Taking the screen is told to the machine, and the new link is not a
	// watch-only one.
	held, err := ts.Client().Post(ts.URL+"/api/sessions/"+sess.ID+"/control?token="+token,
		"application/json", strings.NewReader(`{"control":"operator"}`))
	if err != nil {
		t.Fatal(err)
	}
	var after Session
	if err := json.NewDecoder(held.Body).Decode(&after); err != nil {
		t.Fatal(err)
	}
	held.Body.Close()
	if held.StatusCode != http.StatusOK {
		t.Fatalf("taking the screen: got %d, want 200", held.StatusCode)
	}
	if after.Control != ControlOperator {
		t.Errorf("after taking the screen the holder is %q, want %q", after.Control, ControlOperator)
	}
	state := readFile(t, filepath.Join(dir, "origins/local/screen.state"))
	if !strings.Contains(state, `"controller":"human"`) {
		t.Errorf("the machine was told %q, want the screen held by a human", strings.TrimSpace(state))
	}
	if got := screenLog(t, dir); !strings.Contains(got, "stream 0") {
		t.Errorf("the origin was asked for %q, want a link the operator can type into (stream 0)", got)
	}

	// Stopping the session gives the link back. The machine is told in
	// the background, so the check waits for it.
	req, err := http.NewRequest(http.MethodDelete, ts.URL+"/api/sessions/"+sess.ID+"?token="+token, nil)
	if err != nil {
		t.Fatal(err)
	}
	stopped, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	stopped.Body.Close()
	if stopped.StatusCode != http.StatusOK {
		t.Fatalf("stopping: got %d, want 200", stopped.StatusCode)
	}
	waitLogged(t, dir, "revoke")
}

// newScreenTest starts the surface over a fleet whose origin has a screen.
func newScreenTest(t *testing.T) (*Server, *httptest.Server, string, string) {
	t.Helper()
	dir := screenFixture(t)
	s, err := New(dir, 0)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// The address is set before the server starts serving, because the
	// Origin check reads it while a request is in flight.
	ts := httptest.NewUnstartedServer(s.Handler())
	t.Cleanup(ts.Close)
	s.addr = ts.Listener.Addr().String()
	ts.Start()
	return s, ts, s.token, dir
}

// waitRunning waits for a session to come up.
//
// The screen takes a moment to come up, and the test must not decide that
// it never will.
func waitRunning(t *testing.T, ts *httptest.Server, token, id string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		resp := get(t, ts, "/api/sessions?token="+token, nil)
		var payload SessionsPayload
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		for _, s := range payload.Sessions {
			if s.ID != id {
				continue
			}
			switch s.State {
			case StateRunning:
				return
			case StateFailed, StateEnded:
				t.Fatalf("the session %s is %s", id, s.State)
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("the session %s never came up", id)
}

// screenLog is what the fake origin was asked for.
func screenLog(t *testing.T, dir string) string {
	t.Helper()
	return readFile(t, filepath.Join(dir, "origins/local/screen.log"))
}

// waitLogged waits for the fake origin's log to name something.
func waitLogged(t *testing.T, dir, want string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(screenLog(t, dir), want) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("the origin was asked for %q, want it to name %q", screenLog(t, dir), want)
}

// readFile reads a file the fake origin wrote, or an empty string when it
// wrote none.
func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}

// TestTerminalSessionStartsAndTakesInput pins the whole path of a terminal
// session: it starts on a real machine, it accepts typed input, and the
// input reaches the machine.
func TestTerminalSessionStartsAndTakesInput(t *testing.T) {
	_, ts, token := newTest(t)

	resp, err := ts.Client().Post(ts.URL+"/api/sessions?token="+token, "application/json",
		strings.NewReader(`{"kind":"terminal","machine":"laptop"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("start terminal: got %d, want 200: %s", resp.StatusCode, body)
	}
	var sess struct {
		ID      string `json:"id"`
		Kind    string `json:"kind"`
		Machine string `json:"machine"`
		State   string `json:"state"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	if sess.Kind != "terminal" || sess.Machine != "laptop" {
		t.Fatalf("started session is %+v", sess)
	}
	if sess.State != StateRunning {
		t.Fatalf("session state is %q, want %q", sess.State, StateRunning)
	}

	out := sendInput(t, ts, token, sess.ID, "echo stratum-input-marker\n")
	if !strings.Contains(out, "stratum-input-marker") {
		t.Fatalf("the typed input did not reach the machine; output was %q", out)
	}
}

// sessionOutput reads the events of a session through the websocket.
func sessionOutput(t *testing.T, ts *httptest.Server, token, id string) string {
	t.Helper()
	conn, err := dialWS(t, ts, token, id)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	conn.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var out strings.Builder
	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		out.Write(payload)
	}
	return out.String()
}

// sendInput types into a session and returns what the session printed after.
func sendInput(t *testing.T, ts *httptest.Server, token, id, text string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL+"/api/sessions/"+id+"/input?token="+token,
		strings.NewReader(`{"text":`+mustJSON(text)+`}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("input: got %d, want 200", resp.StatusCode)
	}
	var last string
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		last = sessionOutput(t, ts, token, id)
		if strings.Contains(last, "stratum-input-marker") {
			return last
		}
		time.Sleep(100 * time.Millisecond)
	}
	return last
}

func mustJSON(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// dialWS opens a websocket to a session with the token in the query string.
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

// TestWebSocketAcceptKey pins the handshake answer against a value computed
// by an independent websocket library. The hex form is used so the expected
// value does not have to be spelled as base64 here.
func TestWebSocketAcceptKey(t *testing.T) {
	_, ts, token := newTest(t)
	id := startTerminal(t, ts, token)
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	accept, status := wsHandshakeAccept(t, ts, token, "", key, "/ws/sessions/"+id)
	if status != "101" {
		t.Fatalf("the handshake answered %q, want 101", status)
	}
	raw, err := base64.StdEncoding.DecodeString(accept)
	if err != nil {
		t.Fatalf("the accept key is not base64: %v", err)
	}
	const want = "04009270224f36acb3f94068a8c1fcf559944680"
	if got := hex.EncodeToString(raw); got != want {
		t.Fatalf("the accept key is %s, want %s", got, want)
	}
}

// startTerminal opens a terminal session on the fixture machine and returns
// its id.
func startTerminal(t *testing.T, ts *httptest.Server, token string) string {
	t.Helper()
	resp, err := ts.Client().Post(ts.URL+"/api/sessions?token="+token, "application/json",
		strings.NewReader(`{"kind":"terminal","machine":"laptop"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("start terminal: got %d, want 200: %s", resp.StatusCode, body)
	}
	var sess struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	return sess.ID
}

// TestWebSocketNeedsTheToken pins that the socket is guarded like the rest.
func TestWebSocketNeedsTheToken(t *testing.T) {
	_, ts, _ := newTest(t)
	if got := wsHandshakeStatus(t, ts, "", ""); got != "401" {
		t.Fatalf("the socket without a token answered %q, want 401", got)
	}
}

// TestWebSocketRefusesAForeignOrigin pins that the socket checks the Origin
// header before it switches protocols.
func TestWebSocketRefusesAForeignOrigin(t *testing.T) {
	_, ts, token := newTest(t)
	if got := wsHandshakeStatus(t, ts, token, "http://evil.example"); got != "403" {
		t.Fatalf("the socket with a foreign Origin answered %q, want 403", got)
	}
}

// wsHandshakeStatus performs a websocket handshake and returns the status
// line the surface answered with.
func wsHandshakeStatus(t *testing.T, ts *httptest.Server, token, origin string) string {
	t.Helper()
	_, status := wsHandshakeAccept(t, ts, token, origin,
		base64.StdEncoding.EncodeToString([]byte("0123456789abcdef")), "/ws/sessions/whatever")
	return status
}

// wsHandshakeAccept performs a websocket handshake with the given key and
// returns the accept key the surface answered with, plus the status.
func wsHandshakeAccept(t *testing.T, ts *httptest.Server, token, origin, key, path string) (string, string) {
	t.Helper()
	u, _ := url.Parse(ts.URL)
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	req := "GET " + path + "?token=" + token + " HTTP/1.1\r\n" +
		"Host: " + u.Host + "\r\n"
	if origin != "" {
		req += "Origin: " + origin + "\r\n"
	}
	req += "Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + key + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
	if _, err := conn.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buf := make([]byte, 400)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	head := string(buf[:n])
	fields := strings.Fields(head)
	status := ""
	if len(fields) >= 2 {
		status = fields[1]
	}
	accept := ""
	for _, line := range strings.Split(head, "\r\n") {
		name, value, ok := strings.Cut(line, ":")
		if ok && strings.EqualFold(strings.TrimSpace(name), "Sec-WebSocket-Accept") {
			accept = strings.TrimSpace(value)
		}
	}
	return accept, status
}

// TestASessionEndsWhenItsTimeIsUp proves an ephemeral session closes on its
// own and says why, so the surface can report that it ran out rather than
// leave a session that looks alive.
func TestASessionEndsWhenItsTimeIsUp(t *testing.T) {
	doc, err := config.Load(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(doc, 100*time.Millisecond)
	sess, err := mgr.Start(KindTerminal, "laptop")
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, ok := mgr.Get(sess.ID)
		if ok && got.State == StateEnded {
			if !strings.Contains(got.EndedReason, "time limit") {
				t.Errorf("ended reason = %q, want it to mention the time limit", got.EndedReason)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Errorf("the session was still running after its time was up")
}
