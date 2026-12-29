package mcp

import "testing"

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
