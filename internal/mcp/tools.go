package mcp

import "encoding/json"

// tool is one tool the server can offer.
type tool struct {
	name        string
	description string
	// verb is the origin verb the tool needs. An empty verb means the tool
	// needs no origin, and is offered whatever the fleet looks like.
	verb string
	// annotations tell a client what the tool does before it calls it. A
	// read is not a power-off, and a call that reaches a machine reaches a
	// world this server does not control, so every hint is stated: the
	// protocol reads an absent hint as the risky value.
	annotations map[string]any
	// schema is the input shape, output the shape of the typed answer.
	schema map[string]any
	output map[string]any
	run    func(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError)
}

// toolAnswer is what one tool call hands back.
//
// The text is the rendering a client shows, the structured map is the typed
// form a client reads. A failure carries isError and no structured content:
// there is no typed answer to give.
type toolAnswer struct {
	text       string
	structured map[string]any
	isError    bool
}

// ok is an answer that worked.
func ok(text string, structured map[string]any) toolAnswer {
	return toolAnswer{text: text, structured: structured}
}

// failed is an answer that did not.
func failed(text string) toolAnswer {
	return toolAnswer{text: text, isError: true}
}

// toolDef is a tool as tools/list describes it.
type toolDef struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	InputSchema  map[string]any `json:"inputSchema"`
	OutputSchema map[string]any `json:"outputSchema,omitempty"`
	Annotations  map[string]any `json:"annotations,omitempty"`
}

// annotations builds the hints a client reads before it calls.
//
// Every hint is stated, not left out. The protocol reads an absent hint as
// the risky value, and a stated false is a claim of its own: a false
// destructiveHint says the tool only adds, so a tool that overwrites what
// was there, or that runs an arbitrary command, says true.
func annotations(readOnly, destructive, openWorld bool) map[string]any {
	return map[string]any{
		"readOnlyHint":    readOnly,
		"destructiveHint": destructive,
		"openWorldHint":   openWorld,
	}
}

// objectSchema builds a schema for an object.
func objectSchema(properties map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

// stringProperty describes one string argument.
func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// stringField describes one string field of a typed answer.
func stringField(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

// integerField describes one integer field of a typed answer.
func integerField(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

// booleanField describes one boolean field of a typed answer.
func booleanField(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}
