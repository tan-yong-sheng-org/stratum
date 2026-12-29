package mcp

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
