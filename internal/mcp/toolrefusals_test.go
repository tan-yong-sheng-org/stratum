package mcp

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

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
