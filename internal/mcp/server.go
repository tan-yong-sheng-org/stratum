// Package mcp serves stratum's machine tools to an MCP client over stdio.
//
// The server speaks newline-delimited JSON-RPC 2.0 on the reader and the
// writer it is given. It is hand-rolled rather than built on the official
// MCP SDK: the SDK would pull in a dependency this repository does not
// carry, and the protocol the client needs here is small enough to read in
// one file.
//
// Only machine-use tools are exposed. The tool list is filtered by what the
// origins in scope actually support, so a client never sees a tool the
// fleet cannot run.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/buildinfo"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

const (
	// maxLineBytes bounds one JSON-RPC message. A client that writes a
	// file needs a long line; past this bound the rest of the line is
	// dropped, so the next message is still a message.
	maxLineBytes = 8 << 20

	// protocolVersion is the MCP revision the server speaks when the
	// client asks for one the server does not know.
	protocolVersion = "2025-06-18"

	// defaultTimeoutSeconds is how long a command may run when the client
	// does not say. The server answers one request at a time, so a command
	// with no limit would wedge every later call.
	defaultTimeoutSeconds = 120

	// maxTimeoutSeconds is the ceiling on a command's runtime. A longer
	// request is clamped to it, and the clamp is stated in the answer.
	maxTimeoutSeconds = 600
)

// knownProtocolVersions are the MCP revisions the server answers with the
// client's own choice.
var knownProtocolVersions = []string{"2024-11-05", "2025-03-26", "2025-06-18"}

// The JSON-RPC error codes the server uses. Everything a tool does wrong
// is a tool result with isError set, not one of these: a missing machine
// is a fact about the fleet, not a fault in the protocol.
const (
	codeParseError     = -32700
	codeInvalidRequest = -32600
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
)

// Options narrows what the server exposes.
type Options struct {
	// Hosts limits the server to the named machines. Empty means every
	// machine in the config document. A name given twice is one machine.
	Hosts []string
}

// rpcError is a JSON-RPC error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// response is one JSON-RPC answer.
type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// content is one piece of a tool result.
type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// toolResult is the answer to a tools/call.
type toolResult struct {
	Content []content `json:"content"`
	// StructuredContent is the typed form of the answer. A failed call
	// carries none: there is no typed answer to give.
	StructuredContent map[string]any `json:"structuredContent,omitempty"`
	IsError           bool           `json:"isError,omitempty"`
}

// server holds the state one Serve call needs.
type server struct {
	fleet *fleet
	enc   *json.Encoder
}

// Serve answers MCP requests read from r, writing the answers to w.
//
// Serve returns when the reader ends, which is how an MCP client says it
// is done, or when the writer fails.
func Serve(r io.Reader, w io.Writer, doc *config.Doc, opts Options) error {
	if doc == nil {
		return errors.New("the mcp server needs a config document")
	}
	enc := json.NewEncoder(w)
	// The encoder escapes <, > and & by default. File content often has
	// them, and the escaped form is noise the client has to read.
	enc.SetEscapeHTML(false)
	s := &server{
		fleet: &fleet{doc: doc, opts: opts},
		enc:   enc,
	}
	return s.loop(r)
}

// loop reads one message at a time until the reader ends.
func (s *server) loop(r io.Reader) error {
	br := bufio.NewReaderSize(r, 64*1024)
	for {
		line, err := readLine(br)
		if err != nil {
			if errors.Is(err, errLineTooLong) {
				// The message was too big to hold. The rest of it was
				// dropped, so the next line is still a line; answer the
				// oversized message as a parse error and keep serving.
				if werr := s.writeError(nil, codeParseError, "the message is too large"); werr != nil {
					return werr
				}
				continue
			}
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		if err := s.handle(line); err != nil {
			return err
		}
	}
}

// errLineTooLong says the message was over maxLineBytes.
var errLineTooLong = errors.New("the message is too large")

// readLine reads one newline-delimited message.
//
// A message over maxLineBytes is dropped whole: the rest of it is read and
// thrown away so the next line is still a line, and the caller is told the
// message was too long.
func readLine(br *bufio.Reader) ([]byte, error) {
	var buf []byte
	tooLong := false
	for {
		chunk, err := br.ReadSlice('\n')
		if len(buf)+len(chunk) > maxLineBytes {
			tooLong = true
			buf = nil
		} else {
			buf = append(buf, chunk...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if errors.Is(err, io.EOF) && len(buf) == 0 && !tooLong {
			return nil, io.EOF
		}
		break
	}
	if tooLong {
		return nil, errLineTooLong
	}
	return bytes.TrimRight(buf, "\r\n"), nil
}

// handle answers one message.
func (s *server) handle(line []byte) error {
	var probe any
	if err := json.Unmarshal(line, &probe); err != nil {
		return s.writeError(nil, codeParseError, "could not parse the message: "+err.Error())
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(line, &fields); err != nil || fields == nil {
		return s.writeError(nil, codeInvalidRequest, "the message must be a JSON object")
	}
	// JSON-RPC 2.0 requires the "jsonrpc" member with the value "2.0".
	// A message without it is not a request this server can answer.
	jsonrpcRaw, ok := fields["jsonrpc"]
	if !ok {
		return s.writeError(nil, codeInvalidRequest, `the message must carry "jsonrpc": "2.0"`)
	}
	var jsonrpc string
	if err := json.Unmarshal(jsonrpcRaw, &jsonrpc); err != nil || jsonrpc != "2.0" {
		return s.writeError(nil, codeInvalidRequest, `the message must carry "jsonrpc": "2.0"`)
	}
	id, hasID := fields["id"]
	if hasID && !validID(id) {
		return s.writeError(nil, codeInvalidRequest, "the id must be a string, a number or null")
	}
	methodRaw, ok := fields["method"]
	if !ok {
		if !hasID {
			return nil
		}
		return s.writeError(id, codeInvalidRequest, "the message has no method")
	}
	if isJSONNull(methodRaw) {
		if !hasID {
			return nil
		}
		return s.writeError(id, codeInvalidRequest, "the method must be a string")
	}
	var method string
	if err := json.Unmarshal(methodRaw, &method); err != nil {
		if !hasID {
			return nil
		}
		return s.writeError(id, codeInvalidRequest, "the method must be a string")
	}
	if !hasID {
		// A notification is never answered, not even with an error.
		s.dispatch(method, fields["params"])
		return nil
	}
	result, rerr := s.dispatch(method, fields["params"])
	if rerr != nil {
		return s.writeError(id, rerr.Code, rerr.Message)
	}
	return s.writeResult(id, result)
}

// validID reports whether a JSON-RPC id is one the spec allows: a string,
// a number or null.
func validID(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return false
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return true
	}
	switch trimmed[0] {
	case '"', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return true
	}
	return false
}

// isJSONNull reports whether a raw JSON value is null.
func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// dispatch runs one method and returns its result or a protocol error.
func (s *server) dispatch(method string, params json.RawMessage) (any, *rpcError) {
	switch method {
	case "initialize":
		return s.initialize(params), nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return s.listTools(), nil
	case "tools/call":
		return s.callTool(params)
	}
	if strings.HasPrefix(method, "notifications/") {
		// Any notification is accepted and ignored.
		return nil, nil
	}
	return nil, &rpcError{Code: codeMethodNotFound, Message: fmt.Sprintf("unknown method %q", method)}
}

// initialize answers the handshake.
func (s *server) initialize(params json.RawMessage) any {
	version := protocolVersion
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err == nil && p.ProtocolVersion != "" {
			for _, known := range knownProtocolVersions {
				if p.ProtocolVersion == known {
					version = p.ProtocolVersion
					break
				}
			}
		}
	}
	return map[string]any{
		"protocolVersion": version,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "stratum", "version": buildinfo.String()},
	}
}

// listTools describes the tools this fleet can run.
func (s *server) listTools() any {
	defs := make([]toolDef, 0, len(allTools))
	for _, t := range allTools {
		if !s.fleet.listed(t) {
			continue
		}
		defs = append(defs, toolDef{
			Name:         t.name,
			Description:  t.description,
			InputSchema:  t.schema,
			OutputSchema: t.output,
			Annotations:  t.annotations,
		})
	}
	return map[string]any{"tools": defs}
}

// callTool runs one tool.
func (s *server) callTool(params json.RawMessage) (any, *rpcError) {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "the params must be an object with a tool name"}
		}
	}
	if p.Name == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "the call needs a tool name"}
	}
	t, ok := findTool(p.Name)
	if !ok {
		// An unknown tool is a fact about the call, not a fault in the
		// protocol: it comes back as a failed tool result, so a client
		// that asked for a tool the fleet does not have can read why.
		return toolResult{
			Content: []content{{Type: "text", Text: fmt.Sprintf("unknown tool %q", p.Name)}},
			IsError: true,
		}, nil
	}
	args := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(p.Arguments)) > 0 {
		if err := json.Unmarshal(p.Arguments, &args); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "the arguments must be a JSON object"}
		}
	}
	if !s.fleet.listed(t) {
		// The tool exists but this fleet cannot run it. That is a fact
		// about the fleet, not a fault in the protocol, so it comes back
		// as a failed tool result.
		return toolResult{Content: []content{{Type: "text", Text: s.fleet.unavailable(t)}}, IsError: true}, nil
	}
	answer, rerr := t.run(s.fleet, args)
	if rerr != nil {
		return nil, rerr
	}
	result := toolResult{Content: []content{{Type: "text", Text: answer.text}}, IsError: answer.isError}
	// The structured answer rides along whenever the tool has one. A
	// tool-level failure (a refusal, a missing verb, an unknown tool) has
	// no typed answer to give, so it carries none.
	if answer.structured != nil {
		result.StructuredContent = answer.structured
	}
	return result, nil
}

// findTool looks a tool up by name.
func findTool(name string) (tool, bool) {
	for _, t := range allTools {
		if t.name == name {
			return t, true
		}
	}
	return tool{}, false
}

// writeResult writes a successful answer.
func (s *server) writeResult(id json.RawMessage, result any) error {
	if result == nil {
		result = map[string]any{}
	}
	if id == nil {
		id = json.RawMessage("null")
	}
	return s.write(response{JSONRPC: "2.0", ID: id, Result: result})
}

// writeError writes a protocol error.
func (s *server) writeError(id json.RawMessage, code int, message string) error {
	if id == nil {
		id = json.RawMessage("null")
	}
	return s.write(response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}})
}

// write writes one answer as a single line.
func (s *server) write(r response) error {
	if err := s.enc.Encode(r); err != nil {
		return fmt.Errorf("could not write the answer: %w", err)
	}
	return nil
}
