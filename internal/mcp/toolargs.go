package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// argRequiredString reads a string argument that must be there and must
// say something.
func argRequiredString(args map[string]json.RawMessage, name, tool string) (string, *rpcError) {
	raw, ok := args[name]
	if !ok {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("%s needs a %s argument", tool, name)}
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("%s: the %s argument must be a string", tool, name)}
	}
	if strings.TrimSpace(s) == "" {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("%s: the %s argument is empty", tool, name)}
	}
	return s, nil
}

// argRequiredText reads a string argument that must be there and may be
// empty.
func argRequiredText(args map[string]json.RawMessage, name, tool string) (string, *rpcError) {
	raw, ok := args[name]
	if !ok {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("%s needs a %s argument", tool, name)}
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("%s: the %s argument must be a string", tool, name)}
	}
	return s, nil
}

// argOptionalString reads a string argument that may be left out.
func argOptionalString(args map[string]json.RawMessage, name string) (string, *rpcError) {
	raw, ok := args[name]
	if !ok {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", &rpcError{Code: codeInvalidParams, Message: fmt.Sprintf("the %s argument must be a string", name)}
	}
	return s, nil
}

// argCommand reads the command argument.
//
// A string is a command line the remote shell runs; an array is an argv
// the remote runs without a shell.
func argCommand(args map[string]json.RawMessage) ([]string, *rpcError) {
	raw, ok := args["command"]
	if !ok {
		return nil, &rpcError{Code: codeInvalidParams, Message: "exec_command needs a command argument"}
	}
	var line string
	if err := json.Unmarshal(raw, &line); err == nil {
		if strings.TrimSpace(line) == "" {
			return nil, &rpcError{Code: codeInvalidParams, Message: "the command argument is empty"}
		}
		// The remote runs one shell string, so a command line has to go
		// through a shell to mean what the caller wrote.
		return []string{"bash", "-c", line}, nil
	}
	var argv []string
	if err := json.Unmarshal(raw, &argv); err != nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: "the command argument must be a string or an array of strings"}
	}
	if len(argv) == 0 || strings.TrimSpace(argv[0]) == "" {
		return nil, &rpcError{Code: codeInvalidParams, Message: "the command argument is empty"}
	}
	return argv, nil
}

// argTimeout reads the timeout argument.
//
// The default keeps a hung command from wedging the server; the ceiling
// keeps one client from holding the connection for hours. A request over
// the ceiling is clamped, and the clamp is stated in the answer.
func argTimeout(args map[string]json.RawMessage) (time.Duration, string, *rpcError) {
	raw, ok := args["timeout_seconds"]
	if !ok {
		return defaultTimeoutSeconds * time.Second, "", nil
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, "", &rpcError{Code: codeInvalidParams, Message: "the timeout_seconds argument must be a number"}
	}
	if n <= 0 {
		return 0, "", &rpcError{Code: codeInvalidParams, Message: "the timeout_seconds argument must be greater than zero"}
	}
	if n > maxTimeoutSeconds {
		return maxTimeoutSeconds * time.Second, fmt.Sprintf("timeout clamped to %d seconds", maxTimeoutSeconds), nil
	}
	d := time.Duration(n * float64(time.Second))
	if d < time.Second {
		// A timeout under a second would round down to nothing, and a
		// zero timeout means no timeout: the command could hang the
		// server for good.
		d = time.Second
	}
	return d, "", nil
}
