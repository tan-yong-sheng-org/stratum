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
	for _, m := range machines {
		instance := m.name + "-origin"
		instances[instance] = config.Origin{Type: m.typ}
		byName[m.name] = config.Machine{Origin: &instance}
		if _, ok := plugins[m.typ]; ok {
			continue
		}
		plugins[m.typ] = &config.OriginPlugin{Name: m.typ, Verbs: m.verbs}
		writeFakeOrigin(t, dir, m.typ)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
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
	if code := rpcErrorCode(t, replies[0]); code != codeInvalidParams {
		t.Errorf("code = %d, want %d", code, codeInvalidParams)
	}
}

// toolCall builds a tools/call request with the given arguments.
//
// It marshals the request, so a test can pass a payload that is too big
// to write out by hand.
func toolCall(name string, args map[string]any) string {
	raw, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func TestServeScopesToSeveralMachines(t *testing.T) {
	doc := fakeDoc(t,
		fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "exec"}},
		fakeMachine{name: "other", typ: "alpha", verbs: []string{"exists", "exec"}},
		fakeMachine{name: "third", typ: "alpha", verbs: []string{"exists", "exec"}})

	replies := serve(t, doc, Options{Hosts: []string{"box", "other"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_machines","arguments":{}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the list failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, "box") || !strings.Contains(text, "other") {
		t.Errorf("the list does not hold the scoped machines: %q", text)
	}
	if strings.Contains(text, "third") {
		t.Errorf("the list holds a machine outside the scope: %q", text)
	}

	replies = serve(t, doc, Options{Hosts: []string{"box", "other"}},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"exec_command","arguments":{"host":"third","command":"echo hi"}}}`)
	if !isError(t, replies[0]) {
		t.Error("a machine outside the scope was served")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "outside") {
		t.Errorf("the answer does not say the machine is out of scope: %q", text)
	}
}

// TestServeTrimsAReadOverThePullLimit proves a file over the pull limit
// comes back trimmed, not refused: the answer names the size of the file
// it did not bring back.
func TestServeTrimsAReadOverThePullLimit(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	size := int64(apply.MaxReadFileBytes + 4096)
	if err := os.WriteFile(path, []byte(strings.Repeat("a", int(size))), 0o600); err != nil {
		t.Fatal(err)
	}

	replies := serve(t, doc, Options{},
		toolCall("read_file", map[string]any{"host": "box", "path": path}))
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, fmt.Sprintf("file truncated at %d bytes", size)) {
		t.Errorf("the answer does not name the size of the file it trimmed")
	}
}

// TestServeReadsATextFileThatTurnsBinaryPastTheCap proves the binary check
// runs on the answer, not on the whole file: a file that is text where the
// answer stops and binary after it is still a text file to the caller, and
// refusing it would throw away the text it did get.
func TestServeReadsATextFileThatTurnsBinaryPastTheCap(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})
	path := filepath.Join(t.TempDir(), "mixed.bin")
	content := strings.Repeat("a", maxReadFileBytes+4096) + "\x00binary"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	replies := serve(t, doc, Options{},
		toolCall("read_file", map[string]any{"host": "box", "path": path}))
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if !strings.Contains(text, "truncated") {
		t.Errorf("the answer does not say it was trimmed: %q", text)
	}
	if !strings.Contains(text, strings.Repeat("a", 16)) {
		t.Errorf("the answer does not carry the text it read: %q", text[:32])
	}
}

func TestServeTrimsALargeRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})
	path := filepath.Join(t.TempDir(), "big.txt")
	content := strings.Repeat("a", maxReadFileBytes+4096)

	replies := serve(t, doc, Options{},
		toolCall("write_file", map[string]any{"host": "box", "path": path, "content": content}))
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}

	replies = serve(t, doc, Options{},
		toolCall("read_file", map[string]any{"host": "box", "path": path}))
	if isError(t, replies[0]) {
		t.Fatalf("the read failed: %s", toolText(t, replies[0]))
	}
	text := toolText(t, replies[0])
	if len(text) > maxReadFileBytes {
		t.Errorf("the answer is %d bytes, over the %d byte cap", len(text), maxReadFileBytes)
	}
	if !strings.Contains(text, "truncated") {
		t.Errorf("the answer does not say it was trimmed: %q", text[len(text)-120:])
	}
}

func TestServeRefusesABinaryRead(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})
	path := filepath.Join(t.TempDir(), "blob.bin")

	replies := serve(t, doc, Options{},
		toolCall("write_file", map[string]any{"host": "box", "path": path, "content": "head\x00tail"}))
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}

	replies = serve(t, doc, Options{},
		toolCall("read_file", map[string]any{"host": "box", "path": path}))
	if !isError(t, replies[0]) {
		t.Error("a binary file was read as text")
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "binary") {
		t.Errorf("the answer does not say the file is binary: %q", text)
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

func TestServeStartsTheMachinesInScope(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "start"}})

	replies := serve(t, doc, Options{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{}}}`)
	if isError(t, replies[0]) {
		t.Fatalf("the start failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "[ok] box: start") {
		t.Errorf("the answer has no progress line: %q", text)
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
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"start_machine","arguments":{}}}`)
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

// TestServeSaysTheWriteKeepsNoMode proves the write tool tells the agent
// that the executable bit is not preserved, so it knows to chmod through a
// command when it needs one.
func TestServeSaysTheWriteKeepsNoMode(t *testing.T) {
	doc := fakeDoc(t, fakeMachine{name: "box", typ: "alpha", verbs: []string{"exists", "push", "pull"}})

	replies := serve(t, doc, Options{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	res := result(t, replies[0])
	tools, _ := res["tools"].([]any)
	described := false
	for _, tool := range tools {
		def, _ := tool.(map[string]any)
		if def["name"] != "write_file" {
			continue
		}
		described = true
		desc, _ := def["description"].(string)
		if !strings.Contains(desc, "mode is not preserved") {
			t.Errorf("the write tool does not say the mode is not preserved: %q", desc)
		}
	}
	if !described {
		t.Fatal("the write tool is not in the list")
	}

	path := filepath.Join(t.TempDir(), "run.sh")
	replies = serve(t, doc, Options{},
		toolCall("write_file", map[string]any{"host": "box", "path": path, "content": "#!/bin/sh\n"}))
	if isError(t, replies[0]) {
		t.Fatalf("the write failed: %s", toolText(t, replies[0]))
	}
	if text := toolText(t, replies[0]); !strings.Contains(text, "mode is not preserved") {
		t.Errorf("the answer does not say the mode is not preserved: %q", text)
	}
}
