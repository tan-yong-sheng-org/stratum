package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// fakeOriginScript is a stand-in for an origin plugin's script.
//
// It answers the verbs the MCP server uses: exists, exec, push, pull, url,
// start and stop. The exec branch takes the argv shape a shell-parsed
// origin receives, which is the @program@ marker followed by one program
// word.
const fakeOriginScript = `#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec)
    shift 2
    [ "$1" = "--" ] && shift
    if [ "$1" != "@program@" ] || [ "$#" -ne 2 ]; then
      echo "fake origin: argv is not the program shape: $*" >&2
      exit 97
    fi
    bash -c "$2"
    exit $?
    ;;
  push)
    # The kit calls: push <machine> <local> <remote>.
    cp "$3" "$4"
    ;;
  pull)
    # The kit calls: pull <machine> <remote> <local>.
    cp "$3" "$4"
    ;;
  url)
    # The kit calls: url <machine> <port>.
    echo "https://$3.test"
    ;;
  start|stop) : ;;
esac
exit 0
`

// fakeMachine is one machine in a test fleet.
type fakeMachine struct {
	name  string
	typ   string
	verbs []string

	// cred is the credential value the origin instance holds, written
	// into auth.json. Empty means the instance holds none.
	cred string
}

// fakeDoc builds a config document with the given machines.
//
// Every machine gets its own origin instance, so the instance name and the
// machine name are never the same string. The origin plugin is keyed by
// type, so two machines of the same type share one set of verbs.
func fakeDoc(t *testing.T, machines ...fakeMachine) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	instances := map[string]config.Origin{}
	plugins := map[string]*config.OriginPlugin{}
	byName := map[string]config.Machine{}
	authOrigins := map[string]any{}
	for _, m := range machines {
		instance := m.name + "-origin"
		instances[instance] = config.Origin{Type: m.typ}
		byName[m.name] = config.Machine{Origin: &instance}
		if m.cred != "" {
			authOrigins[instance] = map[string]any{"api_key": m.cred}
		}
		if _, ok := plugins[m.typ]; ok {
			continue
		}
		plugins[m.typ] = &config.OriginPlugin{Name: m.typ, Verbs: m.verbs}
		writeFakeOrigin(t, dir, m.typ)
	}
	auth, err := json.Marshal(map[string]any{"origins": authOrigins})
	if err != nil {
		t.Fatalf("encode auth.json: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), auth, 0o600); err != nil {
		t.Fatalf("write auth.json: %v", err)
	}
	return &config.Doc{
		Dir:     dir,
		Config:  &config.Config{Origins: instances, Machines: byName},
		Origins: plugins,
	}
}

// writeFakeOrigin installs the fake origin script under dir.
func writeFakeOrigin(t *testing.T, dir, typ string) {
	t.Helper()
	pluginDir := filepath.Join(dir, "origins", typ)
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("make the origin directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(fakeOriginScript), 0o755); err != nil {
		t.Fatalf("write origin.sh: %v", err)
	}
}

// serve feeds the requests to the server and returns the replies.
//
// Each reply is the decoded JSON-RPC object. A request the server does not
// answer produces no entry, so the length of the result is the number of
// answers.
func serve(t *testing.T, doc *config.Doc, opts Options, requests ...string) []map[string]any {
	t.Helper()
	var in strings.Builder
	for _, r := range requests {
		in.WriteString(r)
		in.WriteString("\n")
	}
	var out bytes.Buffer
	if err := Serve(strings.NewReader(in.String()), &out, doc, opts); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	var replies []map[string]any
	for _, line := range strings.Split(strings.TrimRight(out.String(), "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("the answer is not JSON: %v (%s)", err, line)
		}
		replies = append(replies, m)
	}
	return replies
}

// result returns the result object of a reply.
func result(t *testing.T, reply map[string]any) map[string]any {
	t.Helper()
	res, ok := reply["result"].(map[string]any)
	if !ok {
		t.Fatalf("the reply has no result: %v", reply)
	}
	return res
}

// toolText returns the text of a tool result.
func toolText(t *testing.T, reply map[string]any) string {
	t.Helper()
	res := result(t, reply)
	content, ok := res["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("the tool result has no content: %v", reply)
	}
	first, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("the tool content is not an object: %v", reply)
	}
	text, _ := first["text"].(string)
	return text
}

// isError reports whether a tool result failed.
func isError(t *testing.T, reply map[string]any) bool {
	t.Helper()
	res := result(t, reply)
	flag, _ := res["isError"].(bool)
	return flag
}

// rpcErrorCode returns the error code of a reply.
func rpcErrorCode(t *testing.T, reply map[string]any) int {
	t.Helper()
	e, ok := reply["error"].(map[string]any)
	if !ok {
		t.Fatalf("the reply has no error: %v", reply)
	}
	code, _ := e["code"].(float64)
	return int(code)
}

func TestServeAnswersTheHandshake(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	res := result(t, replies[0])
	if res["protocolVersion"] != "2025-03-26" {
		t.Errorf("protocolVersion = %v, want the client's own choice", res["protocolVersion"])
	}
	info, ok := res["serverInfo"].(map[string]any)
	if !ok || info["name"] != "stratum" {
		t.Errorf("serverInfo = %v, want the name stratum", res["serverInfo"])
	}
	if _, ok := res["capabilities"].(map[string]any)["tools"]; !ok {
		t.Errorf("capabilities = %v, want the tools capability", res["capabilities"])
	}
}

func TestServeFallsBackToItsOwnProtocolVersion(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`)
	res := result(t, replies[0])
	if res["protocolVersion"] != protocolVersion {
		t.Errorf("protocolVersion = %v, want %v", res["protocolVersion"], protocolVersion)
	}
}

func TestServeKeepsTheRequestId(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":7,"method":"ping"}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if id, ok := replies[0]["id"].(float64); !ok || id != 7 {
		t.Errorf("id = %v, want the number 7", replies[0]["id"])
	}
}

func TestServeDoesNotAnswerNotifications(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled"}`,
		`{"jsonrpc":"2.0","method":"no/such/method"}`)
	if len(replies) != 0 {
		t.Fatalf("replies = %d, want none: %v", len(replies), replies)
	}
}

func TestServeKeepsGoingAfterAMalformedLine(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`not json at all`,
		`{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	if len(replies) != 2 {
		t.Fatalf("replies = %d, want 2", len(replies))
	}
	if code := rpcErrorCode(t, replies[0]); code != codeParseError {
		t.Errorf("the malformed line got code %d, want %d", code, codeParseError)
	}
	if _, ok := replies[0]["result"]; ok {
		t.Errorf("the malformed line got a result: %v", replies[0])
	}
	if _, ok := replies[1]["result"]; !ok {
		t.Errorf("the server did not keep going: %v", replies[1])
	}
}

func TestServeAnswersAnUnknownMethod(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/nope"}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if code := rpcErrorCode(t, replies[0]); code != codeMethodNotFound {
		t.Errorf("code = %d, want %d", code, codeMethodNotFound)
	}
}

func TestServeListsTheToolsTheWholeFleetCanRun(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec", "pull", "push", "url"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	res := result(t, replies[0])
	tools, ok := res["tools"].([]any)
	if !ok {
		t.Fatalf("tools/list has no tools: %v", res)
	}
	names := map[string]bool{}
	for _, tool := range tools {
		def, ok := tool.(map[string]any)
		if !ok {
			t.Fatalf("a tool is not an object: %v", tool)
		}
		name, _ := def["name"].(string)
		names[name] = true
	}
	for _, want := range []string{"list_machines", "exec_command", "read_file", "write_file", "port_url"} {
		if !names[want] {
			t.Errorf("the tool %s is missing from the list", want)
		}
	}
	// start and stop are not on this origin, so they are not offered.
	for _, unwanted := range []string{"start_machine", "stop_machine"} {
		if names[unwanted] {
			t.Errorf("the tool %s is offered, but no origin has the verb", unwanted)
		}
	}
}

func TestServeCollapsesTheToolListOnAMixedFleet(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "alpha", typ: "alpha", verbs: []string{"exists", "exec"}},
		fakeMachine{name: "beta", typ: "beta", verbs: []string{"exists", "start"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	res := result(t, replies[0])
	tools, _ := res["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("tools = %d, want only list_machines on a mixed fleet: %v", len(tools), tools)
	}
	def, _ := tools[0].(map[string]any)
	if def["name"] != "list_machines" {
		t.Errorf("the one tool is %v, want list_machines", def["name"])
	}
}

func TestServeRunsACommand(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"echo hello"}}}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if isError(t, replies[0]) {
		t.Fatalf("the command failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, "exit code: 0") {
		t.Errorf("the answer has no exit code: %q", text)
	}
	if !strings.Contains(text, "hello") {
		t.Errorf("the answer has no command output: %q", text)
	}
}

func TestServeReportsANonZeroExit(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"exit 3"}}}`)
	if !isError(t, replies[0]) {
		t.Error("a non-zero exit was reported as a success")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "exit code: 3") {
		t.Errorf("the answer has no exit code: %q", text)
	}
}

// The answer to a command carries what the command printed. A value the
// origin was handed - the credential from auth.json - must not travel back
// in it: the transcript is the durable copy of the answer, so a credential
// that reaches it lives there forever.
func TestServeRedactsTheOriginCredential(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{
		name:  "box",
		typ:   "alpha",
		verbs: []string{"exists", "exec"},
		cred:  "sk-origin-value-1234",
	})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"printenv ALPHA_API_KEY"}}}`)
	text := toolText(t, replies[0])
	if !strings.Contains(text, "exit code: 0") {
		t.Fatalf("the command did not run: %q", text)
	}
	if strings.Contains(text, "sk-origin-value-1234") {
		t.Errorf("the answer carries the credential: %q", text)
	}
	if !strings.Contains(text, "[redacted]") {
		t.Errorf("the answer does not say the value was redacted: %q", text)
	}
}

// The same rule holds for a secret-shaped variable in the server's own
// environment: a command that prints it must not put it in the answer.
func TestServeRedactsASecretShapedEnvironmentValue(t *testing.T) {
	t.Setenv("FAKE_API_KEY", "sk-env-value-1234")
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"printenv FAKE_API_KEY"}}}`)
	text := toolText(t, replies[0])
	if !strings.Contains(text, "exit code: 0") {
		t.Fatalf("the command did not run: %q", text)
	}
	if strings.Contains(text, "sk-env-value-1234") {
		t.Errorf("the answer carries the value: %q", text)
	}
	if !strings.Contains(text, "[redacted]") {
		t.Errorf("the answer does not say the value was redacted: %q", text)
	}
}

func TestServeRefusesAMachineOutsideItsScope(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{Hosts: []string{"box"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"other","command":"echo hi"}}}`)
	if !isError(t, replies[0]) {
		t.Error("a machine outside the scope was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "outside") {
		t.Errorf("the answer does not say the machine is out of scope: %q", text)
	}
	// The answer names the machines the server does serve, so a client
	// that asked for the wrong one knows what it can use.
	if text := toolText(t, replies[0]); !strings.Contains(text, "(allowed: box)") {
		t.Errorf("the answer does not name the allowed machines: %q", text)
	}
}

func TestServeRefusesAKnownToolTheFleetCannotRun(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"echo hi"}}}`)
	if _, ok := replies[0]["error"]; ok {
		t.Fatalf("the answer is a protocol error, but a missing verb is a fact about the fleet: %v", replies[0])
	}
	if !isError(t, replies[0]) {
		t.Error("a tool the fleet cannot run was reported as a success")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "exec") {
		t.Errorf("the answer does not name the missing verb: %q", text)
	}
}

func TestServeRejectsABadArgument(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"command":"echo hi"}}}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if code := rpcErrorCode(t, replies[0]); code != codeInvalidParams {
		t.Errorf("code = %d, want %d", code, codeInvalidParams)
	}
}

func TestServeRejectsAnUnknownTool(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"no_such_tool","arguments":{}}}`)
	if _, ok := replies[0]["error"]; ok {
		t.Fatalf("the answer is a protocol error, but an unknown tool is a fact about the call: %v", replies[0])
	}
	if !isError(t, replies[0]) {
		t.Error("an unknown tool was reported as a success")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "no_such_tool") {
		t.Errorf("the answer does not name the unknown tool: %q", text)
	}
	if _, ok := result(t, replies[0])["structuredContent"]; ok {
		t.Error("a failed tool result carries structured content")
	}
}

func TestServeWritesAndReadsAFile(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})
	path := filepath.Join(t.TempDir(), "note.txt")

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"box","path":"`+path+`","content":"a line of text"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}

	replies = serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); text != "a line of text" {
		t.Errorf("the file content is %q, want the text that was written", text)
	}
}

func TestServeGivesThePortURL(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "url"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"port_url","arguments":{"host":"box","port":"8080"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the url call failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); text != "https://8080.test" {
		t.Errorf("the url is %q, want https://8080.test", text)
	}
}

func TestServeListsTheMachines(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "beta", typ: "alpha", verbs: []string{"exists"}},
		fakeMachine{name: "alpha", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_machines","arguments":{}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the listing failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, "alpha:") || !strings.Contains(text, "beta:") {
		t.Errorf("the listing is missing a machine: %q", text)
	}
	// The machines come out in name order, so the answer does not change
	// from one call to the next.
	if strings.Index(text, "alpha:") > strings.Index(text, "beta:") {
		t.Errorf("the machines are not in name order: %q", text)
	}
}

func TestServeStartsTheNamedMachine(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "start"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"box"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the start failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "[ok] box: start") {
		t.Errorf("the answer has no progress line: %q", text)
	}
}

func TestServeRefusesAStartWithoutAMachine(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "start"}},
		fakeMachine{name: "tower", typ: "alpha", verbs: []string{"exists", "start"}})

	// A start that names no machine would reach the whole fleet, and the
	// confirmation that guards a stop cannot be answered by an agent.
	// A missing argument is a protocol error: the call itself is wrong.
	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{}}}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if code := rpcErrorCode(t, replies[0]); code != codeInvalidParams {
		t.Fatalf("the error code = %d, want %d", code, codeInvalidParams)
	}
	e, _ := replies[0]["error"].(map[string]any)
	msg, _ := e["message"].(string)
	if !strings.Contains(msg, "host") {
		t.Errorf("the answer does not say a machine is needed: %q", msg)
	}
}

func TestServeRefusesAStopWithoutAMachine(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "stop"}},
		fakeMachine{name: "tower", typ: "alpha", verbs: []string{"exists", "stop"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"stop_machine","arguments":{}}}`)
	if code := rpcErrorCode(t, replies[0]); code != codeInvalidParams {
		t.Fatalf("the error code = %d, want %d", code, codeInvalidParams)
	}
	e, _ := replies[0]["error"].(map[string]any)
	msg, _ := e["message"].(string)
	if strings.Contains(msg, "tower") {
		t.Errorf("the stop reached a machine the client never picked: %q", msg)
	}
}

func TestServeRefusesAMessageWithoutTheJSONRPCMember(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"id":1,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if len(replies) != 2 {
		t.Fatalf("replies = %d, want 2", len(replies))
	}
	if got := rpcErrorCode(t, replies[0]); got != codeInvalidRequest {
		t.Fatalf("the error code = %d, want %d", got, codeInvalidRequest)
	}
	if _, ok := replies[1]["result"]; !ok {
		t.Fatalf("the server stopped serving after the bad message: %v", replies[1])
	}
}

func TestServeRefusesANullMethod(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":null}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if got := rpcErrorCode(t, replies[0]); got != codeInvalidRequest {
		t.Fatalf("the error code = %d, want %d", got, codeInvalidRequest)
	}
}

func TestServeStartsOnlyTheScopedMachine(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "start", "stop"}},
		fakeMachine{name: "tower", typ: "alpha", verbs: []string{"exists", "start", "stop"}})

	replies := serve(t, doc, Options{Hosts: []string{"box"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"box"}}}`)
	if len(replies) != 1 {
		t.Fatalf("replies = %d, want 1", len(replies))
	}
	if isError(t, replies[0]) {
		t.Fatalf("the start failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, "box") {
		t.Errorf("the answer does not name the scoped machine: %q", text)
	}
	if strings.Contains(text, "tower") {
		t.Errorf("the answer names a machine outside the scope: %q", text)
	}
}

func TestArgTimeoutFloorsBelowOneSecond(t *testing.T) {
	d, note, rerr := argTimeout(map[string]json.RawMessage{
		"timeout_seconds": json.RawMessage("0.5"),
	})
	if rerr != nil {
		t.Fatalf("argTimeout(0.5): %v", rerr)
	}
	if d != time.Second {
		t.Fatalf("the timeout = %s, want it floored at one second", d)
	}
	if note != "" {
		t.Errorf("the note = %q, want it empty", note)
	}
}

func TestArgTimeoutRefusesANonPositiveTimeout(t *testing.T) {
	for _, raw := range []string{"0", "-1"} {
		_, _, rerr := argTimeout(map[string]json.RawMessage{
			"timeout_seconds": json.RawMessage(raw),
		})
		if rerr == nil {
			t.Fatalf("argTimeout(%s) = no error, want a refusal", raw)
		}
		if rerr.Code != codeInvalidParams {
			t.Fatalf("argTimeout(%s) code = %d, want %d", raw, rerr.Code, codeInvalidParams)
		}
	}
}

// structured returns the structured content of a tool result.
func structured(t *testing.T, reply map[string]any) map[string]any {
	t.Helper()
	res := result(t, reply)
	sc, ok := res["structuredContent"].(map[string]any)
	if !ok {
		t.Fatalf("the tool result has no structured content: %v", reply)
	}
	return sc
}

func TestServeAnswersExecWithStructuredContent(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"echo hi"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the command failed: %s", toolText(t, replies[0]))
	}
	sc := structured(t, replies[0])
	if sc["stdout"] != "hi\n" {
		t.Errorf("stdout = %v, want the command's output", sc["stdout"])
	}
	if sc["exit_code"] != float64(0) {
		t.Errorf("exit_code = %v, want 0", sc["exit_code"])
	}
	if sc["timed_out"] != false || sc["truncated"] != false {
		t.Errorf("timed_out = %v, truncated = %v, want both false", sc["timed_out"], sc["truncated"])
	}
}

func TestServeReportsANonZeroExitInStructuredContent(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"box","command":"exit 3"}}}`)
	// The command ran; it is the command that failed. The answer is an
	// error, and it still carries the exit code in typed form.
	if !isError(t, replies[0]) {
		t.Error("a non-zero exit was reported as a success")
	}
	sc := structured(t, replies[0])
	if sc["exit_code"] != float64(3) {
		t.Errorf("exit_code = %v, want 3", sc["exit_code"])
	}
}

func TestServeListsTheToolsWithAnnotationsAndOutputSchemas(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha",
		verbs: []string{"exists", "exec", "pull", "push", "url", "start", "stop"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools, ok := result(t, replies[0])["tools"].([]any)
	if !ok || len(tools) == 0 {
		t.Fatalf("the tool list is empty: %v", replies[0])
	}
	seen := map[string]map[string]any{}
	for _, raw := range tools {
		tool, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("a tool is not an object: %v", raw)
		}
		name, _ := tool["name"].(string)
		seen[name] = tool
	}
	want := []string{"list_machines", "exec_command", "read_file", "write_file", "port_url", "start_machine", "stop_machine"}
	for _, name := range want {
		tool, ok := seen[name]
		if !ok {
			t.Errorf("the tool list has no %s", name)
			continue
		}
		if _, ok := tool["outputSchema"]; !ok {
			t.Errorf("the tool %s has no outputSchema", name)
		}
		ann, ok := tool["annotations"].(map[string]any)
		if !ok {
			t.Errorf("the tool %s has no annotations", name)
			continue
		}
		for _, hint := range []string{"readOnlyHint", "destructiveHint", "openWorldHint"} {
			if _, ok := ann[hint]; !ok {
				t.Errorf("the tool %s does not state %s", name, hint)
			}
		}
	}
	readOnly := seen["list_machines"]["annotations"].(map[string]any)["readOnlyHint"]
	if readOnly != true {
		t.Errorf("list_machines readOnlyHint = %v, want true", readOnly)
	}
	stop := seen["stop_machine"]["annotations"].(map[string]any)
	if stop["destructiveHint"] != true {
		t.Errorf("stop_machine destructiveHint = %v, want true", stop["destructiveHint"])
	}
	if stop["readOnlyHint"] != false {
		t.Errorf("stop_machine readOnlyHint = %v, want false", stop["readOnlyHint"])
	}
	// A tool that runs an arbitrary command, and a tool that overwrites
	// what was there, are destructive. The hint says so, so a client that
	// trusts it does not skip its confirmation.
	for _, name := range []string{"exec_command", "write_file"} {
		ann, ok := seen[name]["annotations"].(map[string]any)
		if !ok {
			t.Errorf("the tool %s has no annotations", name)
			continue
		}
		if ann["destructiveHint"] != true {
			t.Errorf("%s destructiveHint = %v, want true", name, ann["destructiveHint"])
		}
		if ann["readOnlyHint"] != false {
			t.Errorf("%s readOnlyHint = %v, want false", name, ann["readOnlyHint"])
		}
	}
}

func TestServeHidesTheToolsTheFleetCannotRun(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	tools, ok := result(t, replies[0])["tools"].([]any)
	if !ok {
		t.Fatalf("the tool list is not a list: %v", replies[0])
	}
	for _, raw := range tools {
		tool := raw.(map[string]any)
		switch tool["name"] {
		case "read_file", "write_file", "port_url", "start_machine", "stop_machine":
			t.Errorf("the tool %v is listed, but this fleet cannot run it", tool["name"])
		}
	}
}

func TestServeListsAMachineWithItsVerbs(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_machines","arguments":{}}}`)
	sc := structured(t, replies[0])
	machines, ok := sc["machines"].([]any)
	if !ok || len(machines) != 1 {
		t.Fatalf("the machines = %v, want one machine", sc["machines"])
	}
	machine, ok := machines[0].(map[string]any)
	if !ok {
		t.Fatalf("a machine is not an object: %v", machines[0])
	}
	if machine["name"] != "box" {
		t.Errorf("the machine name = %v, want box", machine["name"])
	}
	verbs, ok := machine["verbs"].([]any)
	if !ok || len(verbs) == 0 {
		t.Fatalf("the machine has no verbs: %v", machine)
	}
}

func TestServeTrimsALongRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	big := strings.Repeat("a", 300*1024)
	if err := os.WriteFile(path, []byte(big), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, want at most %d", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, "[stratum: file truncated at 307200 bytes]") {
		t.Errorf("the answer has no truncation marker: %q", text[len(text)-80:])
	}
	sc := structured(t, replies[0])
	if sc["truncated"] != true {
		t.Errorf("truncated = %v, want true", sc["truncated"])
	}
	if sc["bytes"] != float64(300*1024) {
		t.Errorf("bytes = %v, want %d", sc["bytes"], 300*1024)
	}
}

// TestServeTrimsAReadOverThePullLimit proves a file over the pull limit
// comes back trimmed, not refused: the answer names the size of the file it
// did not bring back.
func TestServeTrimsAReadOverThePullLimit(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	size := int64(apply.MaxReadFileBytes + 4096)
	if err := os.WriteFile(path, []byte(strings.Repeat("a", int(size))), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, fmt.Sprintf("file truncated at %d bytes", size)) {
		t.Errorf("the answer does not name the size of the file it trimmed: %q", text[len(text)-80:])
	}
	sc := structured(t, replies[0])
	if sc["bytes"] != float64(size) {
		t.Errorf("bytes = %v, want %d", sc["bytes"], size)
	}
}

// TestServeReadsATextFileThatTurnsBinaryPastTheCap proves the binary check
// runs on the answer, not on the whole file: a file that is text where the
// answer stops and binary after it is still a text file to the caller, and
// refusing it would throw away the text it did get.
func TestServeReadsATextFileThatTurnsBinaryPastTheCap(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "mixed.bin")
	content := strings.Repeat("a", maxReadFileBytes+4096) + "\x00binary"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the read was refused: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if strings.Contains(text, "binary content") {
		t.Errorf("the answer says the file is binary: %q", text)
	}
}

func TestServeRefusesABinaryRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "pull"}})
	path := filepath.Join(t.TempDir(), "blob.bin")
	if err := os.WriteFile(path, []byte("head\x00tail"), 0o600); err != nil {
		t.Fatalf("write the file: %v", err)
	}

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"read_file","arguments":{"host":"box","path":"`+path+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("a binary file was read as text")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "is binary content, not text") {
		t.Errorf("the answer does not say the file is binary: %q", text)
	}
}

func TestServeRefusesAnOversizedWriteBeforeItReachesTheOrigin(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "big.txt")

	// The scope is checked first, so a call for a machine the server does
	// not serve is refused for that reason even with a huge body.
	oversized := strings.Repeat("a", 2*1024*1024)
	replies := serve(t, doc, Options{Hosts: []string{"box"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"other","path":"`+path+`","content":"`+oversized+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("a write to a machine outside the scope was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "outside this server's scope") {
		t.Errorf("the answer is not about the scope: %q", text)
	}
	if text := toolText(t, replies[0]); strings.Contains(text, "over the") {
		t.Errorf("the answer is about the size, but the scope comes first: %q", text)
	}
}

func TestServeRefusesAnOversizedWrite(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "big.txt")

	oversized := strings.Repeat("a", 1024*1024+1)
	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"box","path":"`+path+`","content":"`+oversized+`"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("an oversized write was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "over the 1048576 byte limit") {
		t.Errorf("the answer does not name the limit: %q", text)
	}
}

func TestServeSaysTheWrittenFileIsNotExecutable(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push"}})
	path := filepath.Join(t.TempDir(), "note.txt")

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"write_file","arguments":{"host":"box","path":"`+path+`","content":"a line"}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "wrote 6 bytes to "+path+" on box") {
		t.Errorf("the answer does not report the write: %q", text)
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "not executable") {
		t.Errorf("the answer does not say the mode is not executable: %q", text)
	}
}

func TestServeServesEveryHostItWasGiven(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}},
		fakeMachine{name: "tower", typ: "alpha", verbs: []string{"exists", "exec"}},
		fakeMachine{name: "other", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{Hosts: []string{"box", "tower"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_machines","arguments":{}}}`)
	sc := structured(t, replies[0])
	machines, ok := sc["machines"].([]any)
	if !ok {
		t.Fatalf("the machines = %v, want a list", sc["machines"])
	}
	if len(machines) != 2 {
		t.Fatalf("the machines = %d, want the two the server was given", len(machines))
	}
	for _, raw := range machines {
		machine := raw.(map[string]any)
		if machine["name"] == "other" {
			t.Error("the server served a machine outside its scope")
		}
	}
}

func TestServeNamesTheOriginInstanceAndTypeWhenAVerbIsMissing(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{"host":"box"}}}`)
	if !isError(t, replies[0]) {
		t.Fatal("a tool the fleet cannot run was served")
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, `"start" verb is missing`) {
		t.Errorf("the answer does not name the missing verb: %q", text)
	}
	// The instance the config gives the machine and the type that
	// instance points at are both named: they are often different
	// strings, and a message that names only one leaves the reader
	// guessing.
	if !strings.Contains(text, "box-origin") {
		t.Errorf("the answer does not name the origin instance: %q", text)
	}
	if !strings.Contains(text, "alpha") {
		t.Errorf("the answer does not name the origin type: %q", text)
	}
}
