package webui

// The session model is the one the CLI writes, so these tests drive the web
// surface against the same store the CLI uses. A session opened in the
// terminal must show up live in the page, an input from a client that does
// not hold the session must leave no trace, and an input from the holder
// must land in the event stream.

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/session"
)

// reply is one answered request.
type reply struct {
	Code int
	Head http.Header
	Body []byte
}

// do sends a request to the surface with the run's token.
func do(t *testing.T, ts *httptest.Server, token, method, path, body string) reply {
	t.Helper()
	var rdr io.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, ts.URL+path, rdr)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return reply{Code: resp.StatusCode, Head: resp.Header, Body: out}
}

// decode reads a response body as JSON.
func decode(t *testing.T, body []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(body, v); err != nil {
		t.Fatalf("the body is not the JSON expected: %v (%s)", err, body)
	}
}

// cliSession opens a session the way the CLI does: straight in the store.
func cliSession(t *testing.T, dir, name, host string, cmd []string) session.Record {
	t.Helper()
	rec, err := session.New(dir).Create(session.KindTerminal, name, host, cmd, 0)
	if err != nil {
		t.Fatalf("open a session: %v", err)
	}
	return rec
}

// eventsFile is the event stream of one session, as it is on disk.
func eventsFile(t *testing.T, dir, id string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(session.Dir(dir), id+".events.jsonl"))
	if err != nil {
		t.Fatalf("read the event stream: %v", err)
	}
	return b
}

// readFrame reads one websocket frame, with a deadline so a stream that
// says nothing fails the test instead of hanging it.
func readFrame(t *testing.T, conn *wsConn) []byte {
	t.Helper()
	if err := conn.conn.SetReadDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatal(err)
	}
	op, payload, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read a frame: %v", err)
	}
	if op != opText {
		t.Fatalf("the frame is operation %d, want text", op)
	}
	return payload
}

// TestSessionOpenedHereIsOpenAndYours pins that a session opened in the
// page is open at once, and that this client is its holder.
func TestSessionOpenedHereIsOpenAndYours(t *testing.T) {
	dir := fixture(t)
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions",
		`{"kind":"terminal","machine":"laptop","name":"shell"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("opening a session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)
	if view.State != session.StateOpen {
		t.Errorf("the session reads %q, want %q", view.State, session.StateOpen)
	}
	if view.Holder != holderYou {
		t.Errorf("the holder reads %q, want %q", view.Holder, holderYou)
	}
	if view.Kind != string(session.KindTerminal) {
		t.Errorf("the kind reads %q, want %q", view.Kind, session.KindTerminal)
	}
	if view.Machine != "laptop" {
		t.Errorf("the machine reads %q, want %q", view.Machine, "laptop")
	}
	if len(view.Command) != 2 || view.Command[0] != "bash" {
		t.Errorf("the command reads %v, want the terminal's own command", view.Command)
	}

	// The list is the one the page draws from, and it says the same thing.
	r = do(t, ts, token, http.MethodGet, "/api/sessions", "")
	if r.Code != http.StatusOK {
		t.Fatalf("the list was answered %d: %s", r.Code, r.Body)
	}
	var payload SessionsPayload
	decode(t, r.Body, &payload)
	if len(payload.Sessions) != 1 {
		t.Fatalf("the list holds %d sessions, want 1", len(payload.Sessions))
	}
	if payload.Sessions[0].ID != view.ID {
		t.Errorf("the list holds %q, want %q", payload.Sessions[0].ID, view.ID)
	}
	if payload.Sessions[0].Holder != holderYou {
		t.Errorf("the list says the holder is %q, want %q", payload.Sessions[0].Holder, holderYou)
	}
}

// TestCLIOpenedSessionIsAnotherClients pins that a session opened in the
// terminal shows up in the page as another client's, not as this one's.
func TestCLIOpenedSessionIsAnotherClients(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodGet, "/api/sessions", "")
	if r.Code != http.StatusOK {
		t.Fatalf("the list was answered %d: %s", r.Code, r.Body)
	}
	var payload SessionsPayload
	decode(t, r.Body, &payload)
	if len(payload.Sessions) != 1 {
		t.Fatalf("the list holds %d sessions, want 1", len(payload.Sessions))
	}
	got := payload.Sessions[0]
	if got.ID != rec.ID {
		t.Fatalf("the list holds %q, want %q", got.ID, rec.ID)
	}
	if got.State != session.StateOpen {
		t.Errorf("the session reads %q, want %q", got.State, session.StateOpen)
	}
	if got.Holder != holderOther {
		t.Errorf("the holder reads %q, want %q", got.Holder, holderOther)
	}
}

// TestInputFromAnotherClientIsDropped pins that an input from a client that
// does not hold the session runs nothing and writes nothing.
func TestInputFromAnotherClientIsDropped(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	before := eventsFile(t, dir, rec.ID)
	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/input",
		`{"args":["echo hello"]}`)
	if r.Code != http.StatusConflict {
		t.Fatalf("the input was answered %d, want 409: %s", r.Code, r.Body)
	}
	if !strings.Contains(string(r.Body), "held by another client") {
		t.Errorf("the refusal says %s, want it to name the holder", r.Body)
	}
	if after := eventsFile(t, dir, rec.ID); !bytes.Equal(before, after) {
		t.Errorf("the event stream changed:\nbefore %s\nafter  %s", before, after)
	}
}

// TestTakenSessionAcceptsInput pins that taking the session hands it over,
// and that the holder's input runs and is written down.
func TestTakenSessionAcceptsInput(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"take"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("taking the session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)
	if view.Holder != holderYou {
		t.Fatalf("the holder reads %q, want %q", view.Holder, holderYou)
	}

	r = do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/input",
		`{"args":["echo hello"]}`)
	if r.Code != http.StatusOK {
		t.Fatalf("the input was answered %d: %s", r.Code, r.Body)
	}
	var ev session.Event
	decode(t, r.Body, &ev)
	if ev.Type != session.EventInput {
		t.Errorf("the event is %q, want %q", ev.Type, session.EventInput)
	}
	if !strings.Contains(ev.Stdout, "hello") {
		t.Errorf("the output reads %q, want it to carry what the machine said", ev.Stdout)
	}

	// The machine's answer is in the stream on disk, not only in the reply.
	var found bool
	for _, line := range strings.Split(string(eventsFile(t, dir, rec.ID)), "\n") {
		if line == "" {
			continue
		}
		var got session.Event
		decode(t, []byte(line), &got)
		if got.Type == session.EventInput {
			found = true
			if !strings.Contains(got.Stdout, "hello") {
				t.Errorf("the stream carries %q, want the machine's output", got.Stdout)
			}
		}
	}
	if !found {
		t.Error("the stream carries no input event")
	}
}

// TestReleaseHandsTheSessionBack pins that releasing a session leaves it
// open to any client, and that such a session still takes input.
func TestReleaseHandsTheSessionBack(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"take"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("taking the session was answered %d: %s", r.Code, r.Body)
	}
	r = do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"release"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("releasing the session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)
	if view.Holder != holderFree {
		t.Fatalf("the holder reads %q, want %q", view.Holder, holderFree)
	}

	r = do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/input",
		`{"args":["echo free"]}`)
	if r.Code != http.StatusOK {
		t.Fatalf("the input was answered %d: %s", r.Code, r.Body)
	}
}

// TestClosedSessionRefusesInput pins that a closed session takes no input.
func TestClosedSessionRefusesInput(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"take"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("taking the session was answered %d: %s", r.Code, r.Body)
	}
	r = do(t, ts, token, http.MethodDelete, "/api/sessions/"+rec.ID, "")
	if r.Code != http.StatusOK {
		t.Fatalf("closing the session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)
	if view.State != session.StateClosed {
		t.Fatalf("the session reads %q, want %q", view.State, session.StateClosed)
	}

	r = do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/input",
		`{"args":["echo hello"]}`)
	if r.Code != http.StatusConflict {
		t.Fatalf("the input was answered %d, want 409: %s", r.Code, r.Body)
	}
	if !strings.Contains(string(r.Body), "is closed") {
		t.Errorf("the refusal says %s, want it to say the session is closed", r.Body)
	}
}

// TestHolderTokenStaysOutOfThePage pins that the token that holds a
// session never reaches the page: not in a payload, not in the stream.
func TestHolderTokenStaysOutOfThePage(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"take"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("taking the session was answered %d: %s", r.Code, r.Body)
	}
	held, err := session.New(dir).Get(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	if held.Holder == "" {
		t.Fatal("the session has no holder after a take")
	}

	for _, path := range []string{"/api/sessions", "/api/home"} {
		r := do(t, ts, token, http.MethodGet, path, "")
		if r.Code != http.StatusOK {
			t.Fatalf("%s was answered %d: %s", path, r.Code, r.Body)
		}
		if strings.Contains(string(r.Body), held.Holder) {
			t.Errorf("%s shows the holder token", path)
		}
	}

	conn, err := dialWS(t, ts, token, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if frame := string(readFrame(t, conn)); strings.Contains(frame, held.Holder) {
		t.Error("the stream shows the holder token")
	}
}

// TestWebSocketReplaysHistoryThenFollows pins that a page that opens on a
// running session sees what happened before, and then what happens next.
func TestWebSocketReplaysHistoryThenFollows(t *testing.T) {
	dir := fixture(t)
	rec := cliSession(t, dir, "shell", "laptop", []string{"bash", "-lc"})
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/control",
		`{"action":"take"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("taking the session was answered %d: %s", r.Code, r.Body)
	}

	conn, err := dialWS(t, ts, token, rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	var hist struct {
		Type   string          `json:"type"`
		Events []session.Event `json:"events"`
	}
	decode(t, readFrame(t, conn), &hist)
	if hist.Type != "history" {
		t.Fatalf("the first frame is %q, want the history", hist.Type)
	}
	if len(hist.Events) == 0 {
		t.Fatal("the history is empty")
	}
	if last := hist.Events[len(hist.Events)-1]; last.Type != session.EventTake {
		t.Errorf("the history ends with %q, want %q", last.Type, session.EventTake)
	}

	r = do(t, ts, token, http.MethodPost, "/api/sessions/"+rec.ID+"/input",
		`{"args":["echo streamed"]}`)
	if r.Code != http.StatusOK {
		t.Fatalf("the input was answered %d: %s", r.Code, r.Body)
	}

	var frame struct {
		Type  string        `json:"type"`
		Event session.Event `json:"event"`
	}
	decode(t, readFrame(t, conn), &frame)
	if frame.Type != "event" {
		t.Fatalf("the frame is %q, want an event", frame.Type)
	}
	if frame.Event.Type != session.EventInput {
		t.Errorf("the event is %q, want %q", frame.Event.Type, session.EventInput)
	}
	if !strings.Contains(frame.Event.Stdout, "streamed") {
		t.Errorf("the output reads %q, want the machine's answer", frame.Event.Stdout)
	}
}

// TestPictureComesFromTheMachine pins that the screen of a browser session
// is taken on the machine and comes back as the picture it is.
func TestPictureComesFromTheMachine(t *testing.T) {
	dir := fixture(t)
	_, ts, token := newServer(t, dir)

	// A stub agent-device writes the picture the machine is supposed to
	// show, so the test reads the bytes back without a browser.
	stub := t.TempDir()
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	want := buf.Bytes()
	if err := os.WriteFile(filepath.Join(stub, "screen.png"), want, 0o644); err != nil {
		t.Fatal(err)
	}
	shot := "#!/usr/bin/env bash\nset -euo pipefail\nout=\"${@: -1}\"\ncp \"$(dirname \"$0\")/screen.png\" \"$out\"\n"
	if err := os.WriteFile(filepath.Join(stub, "agent-device"), []byte(shot), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", stub+string(os.PathListSeparator)+os.Getenv("PATH"))

	r := do(t, ts, token, http.MethodPost, "/api/sessions",
		`{"kind":"browser","machine":"laptop","name":"screen"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("opening a session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)
	t.Cleanup(func() { os.Remove("/tmp/stratum-webui-" + view.ID + ".png") })

	r = do(t, ts, token, http.MethodGet, "/api/sessions/"+view.ID+"/picture", "")
	if r.Code != http.StatusOK {
		t.Fatalf("the picture was answered %d: %s", r.Code, r.Body)
	}
	if ct := r.Head.Get("Content-Type"); ct != "image/png" {
		t.Errorf("the picture is %q, want %q", ct, "image/png")
	}
	if !bytes.Equal(r.Body, want) {
		t.Errorf("the picture is %d bytes, want the %d the machine took", len(r.Body), len(want))
	}
}

// TestPictureOfATerminalSessionIsRefused pins that a session with no
// screen says so, instead of serving an empty picture.
func TestPictureOfATerminalSessionIsRefused(t *testing.T) {
	dir := fixture(t)
	_, ts, token := newServer(t, dir)

	r := do(t, ts, token, http.MethodPost, "/api/sessions",
		`{"kind":"terminal","machine":"laptop","name":"shell"}`)
	if r.Code != http.StatusOK {
		t.Fatalf("opening a session was answered %d: %s", r.Code, r.Body)
	}
	var view sessionView
	decode(t, r.Body, &view)

	r = do(t, ts, token, http.MethodGet, "/api/sessions/"+view.ID+"/picture", "")
	if r.Code != http.StatusConflict {
		t.Fatalf("the picture was answered %d, want 409: %s", r.Code, r.Body)
	}
	if !strings.Contains(string(r.Body), "has no screen to watch") {
		t.Errorf("the refusal says %s, want it to say there is no screen", r.Body)
	}
}
