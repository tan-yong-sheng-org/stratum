package mcp

import (
	"path/filepath"
	"strings"
	"testing"
)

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
