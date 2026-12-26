package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// maxReadFileBytes is how much of a file read_file hands back.
//
// Spec 119 caps the answer at 256 KiB. The file is fetched whole and
// trimmed here, so the origin verbs stay as they are.
const maxReadFileBytes = 256 << 10

// readTruncatedMarker tells the caller the answer is a prefix of the file.
const readTruncatedMarker = "\n[stratum: file truncated at %d bytes]\n"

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

// allTools is every tool the server knows, in the order it offers them.
var allTools = []tool{
	{
		name:        "list_machines",
		description: "List the machines stratum manages, with the origin each one comes from and the verbs that origin supports.",
		annotations: annotations(true, false, false),
		schema:      objectSchema(map[string]any{}, nil),
		output: objectSchema(map[string]any{
			"machines": map[string]any{
				"type":        "array",
				"description": "The machines in scope, in name order.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name":    stringField("The machine name."),
						"origin":  stringField("The origin instance and type the machine comes from."),
						"address": stringField("The address the machine is reached at."),
						"verbs": map[string]any{
							"type":        "array",
							"description": "The verbs the machine's origin supports.",
							"items":       map[string]any{"type": "string"},
						},
					},
				},
			},
		}, []string{"machines"}),
		run: runListMachines,
	},
	{
		name:        "exec_command",
		description: "Run a command on one machine and return its stdout, its stderr and its exit code. The command runs through a login shell, so a tool a component installed is on PATH.",
		verb:        "exec",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine to run the command on."),
			"command": map[string]any{
				"description": "The command: a string to run through the remote shell, or an array of words to run without one.",
				"oneOf": []any{
					map[string]any{"type": "string"},
					map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
			},
			"cwd": stringProperty("The working directory to run the command in."),
			"timeout_seconds": map[string]any{
				"type":        "number",
				"description": "How long the command may run, in seconds. It defaults to 120 and is capped at 600.",
			},
		}, []string{"host", "command"}),
		output: objectSchema(map[string]any{
			"stdout":    stringField("The command's standard output."),
			"stderr":    stringField("The command's standard error."),
			"exit_code": integerField("The command's exit code."),
			"timed_out": booleanField("Whether the command ran out of time."),
			"truncated": booleanField("Whether either stream was cut short."),
		}, []string{"stdout", "stderr", "exit_code", "timed_out", "truncated"}),
		run: runExecCommand,
	},
	{
		name:        "read_file",
		description: "Read a text file from one machine. The answer holds at most 256 KiB of the file and says so when it trims it. A binary file is refused.",
		verb:        "pull",
		annotations: annotations(true, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine to read the file from."),
			"path": stringProperty("The path of the file on the machine."),
		}, []string{"host", "path"}),
		output: objectSchema(map[string]any{
			"path":      stringField("The path of the file that was read."),
			"content":   stringField("The text of the file, trimmed to the read limit."),
			"bytes":     integerField("How many bytes the file holds."),
			"truncated": booleanField("Whether the file was longer than the read limit."),
		}, []string{"path", "content", "bytes", "truncated"}),
		run: runReadFile,
	},
	{
		name:        "write_file",
		description: "Write a text file on one machine. The file is written without the executable bit: a file that has to run is written by a command, not by this tool.",
		verb:        "push",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host":    stringProperty("The machine to write the file on."),
			"path":    stringProperty("The path of the file on the machine."),
			"content": stringProperty("The text to write. It must be UTF-8."),
		}, []string{"host", "path", "content"}),
		output: objectSchema(map[string]any{
			"path":          stringField("The path of the file that was written."),
			"host":          stringField("The machine the file was written on."),
			"bytes_written": integerField("How many bytes were written."),
		}, []string{"path", "host", "bytes_written"}),
		run: runWriteFile,
	},
	{
		name:        "port_url",
		description: "Give the public URL of one published port on a machine.",
		verb:        "url",
		annotations: annotations(false, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine the port is published on."),
			"port": stringProperty("The port to publish."),
		}, []string{"host", "port"}),
		output: objectSchema(map[string]any{
			"host": stringField("The machine the port is published on."),
			"url":  stringField("The public URL of the port."),
		}, []string{"host", "url"}),
		run: runPortURL,
	},
	{
		name:        "start_machine",
		description: "Start one machine. The machine is named: a call that reached the whole fleet would change machines the client never picked.",
		verb:        "start",
		annotations: annotations(false, false, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to start."),
		}, []string{"host"}),
		output: objectSchema(map[string]any{
			"host":   stringField("The machine the start was asked for."),
			"status": stringField("What the start did."),
		}, []string{"host", "status"}),
		run: runStartMachine,
	},
	{
		name:        "stop_machine",
		description: "Stop one machine. The machine is named: a call that reached the whole fleet would change machines the client never picked.",
		verb:        "stop",
		annotations: annotations(false, true, true),
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to stop."),
		}, []string{"host"}),
		output: objectSchema(map[string]any{
			"host":   stringField("The machine the stop was asked for."),
			"status": stringField("What the stop did."),
		}, []string{"host", "status"}),
		run: runStopMachine,
	},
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

// fleet is the set of machines the server exposes.
type fleet struct {
	doc  *config.Doc
	opts Options
}

// machine is one machine in scope.
type machine struct {
	name string
	cfg  config.Machine
}

// scope returns the machine names the server was given, in name order and
// without repeats.
//
// A name given twice is one machine, not two: the server must not list a
// machine twice, nor reach its origin twice for one call.
func (f *fleet) scope() []string {
	if len(f.opts.Hosts) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(f.opts.Hosts))
	out := make([]string, 0, len(f.opts.Hosts))
	for _, name := range f.opts.Hosts {
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// allowed returns the machines the server serves.
//
// A server given a scope serves those machines; a server given none serves
// every machine the config holds.
func (f *fleet) allowed() []string {
	if scope := f.scope(); len(scope) > 0 {
		return scope
	}
	out := make([]string, 0, len(f.doc.Config.Machines))
	for name := range f.doc.Config.Machines {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// machines returns the machines in scope, by name.
//
// The order is the name order, so what the client sees does not change
// from one call to the next.
func (f *fleet) machines() []machine {
	if scope := f.scope(); len(scope) > 0 {
		out := make([]machine, 0, len(scope))
		for _, name := range scope {
			cfg, ok := f.doc.Config.Machines[name]
			if !ok {
				continue
			}
			out = append(out, machine{name: name, cfg: cfg})
		}
		return out
	}
	out := make([]machine, 0, len(f.doc.Config.Machines))
	for name, cfg := range f.doc.Config.Machines {
		out = append(out, machine{name: name, cfg: cfg})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// participating returns the machines in scope whose origin plugin is
// loaded.
//
// A machine with no origin, or one whose origin plugin is not loaded, does
// not take part: stratum cannot reach it, so it does not decide what the
// server may offer.
func (f *fleet) participating() []machine {
	var out []machine
	for _, m := range f.machines() {
		if f.doc.MachineOriginPlugin(m.cfg) != nil {
			out = append(out, m)
		}
	}
	return out
}

// listed reports whether a tool belongs in the tool list.
//
// A tool that needs an origin verb is offered only when every machine in
// scope that takes part can run it. With no machine taking part there is
// nothing to run it on, so only the tools that need no origin are listed.
func (f *fleet) listed(t tool) bool {
	if t.verb == "" {
		return true
	}
	participants := f.participating()
	if len(participants) == 0 {
		return false
	}
	for _, m := range participants {
		if !f.doc.MachineOriginPlugin(m.cfg).HasVerb(t.verb) {
			return false
		}
	}
	return true
}

// unavailable explains why a tool this fleet cannot run was refused.
func (f *fleet) unavailable(t tool) string {
	var lacking []string
	for _, m := range f.participating() {
		plugin := f.doc.MachineOriginPlugin(m.cfg)
		if !plugin.HasVerb(t.verb) {
			lacking = append(lacking, fmt.Sprintf("%s (origin %s)", m.name, m.originLabel(f.doc)))
		}
	}
	if len(lacking) == 0 {
		return fmt.Sprintf("no machine in scope has an origin that supports the %q verb, so %s cannot run", t.verb, t.name)
	}
	return fmt.Sprintf("the %q verb is missing on %s, so %s cannot run on this fleet", t.verb, strings.Join(lacking, ", "), t.name)
}

// inScope reports whether a machine is inside the server's scope.
func (f *fleet) inScope(host string) bool {
	if scope := f.scope(); len(scope) > 0 {
		for _, name := range scope {
			if name == host {
				return true
			}
		}
		return false
	}
	_, ok := f.doc.Config.Machines[host]
	return ok
}

// outOfScope is the answer for a machine the server does not serve.
//
// The allowed machines are named, so a client that asked for the wrong one
// knows what it can use.
func (f *fleet) outOfScope(host string) string {
	allowed := f.allowed()
	if len(allowed) == 0 {
		return fmt.Sprintf("machine %q is outside this server's scope", host)
	}
	return fmt.Sprintf("machine %q is outside this server's scope (allowed: %s)", host, strings.Join(allowed, ", "))
}

// originLabel names the origin a machine comes from.
//
// The label is the instance the config gives the machine, and the type that
// instance points at. The two are often different strings ("here" is a
// local origin), and a message that names only one of them leaves the
// reader guessing which origin the machine actually comes from.
func (m machine) originLabel(doc *config.Doc) string {
	if m.cfg.Origin == nil {
		return "none"
	}
	instance := *m.cfg.Origin
	typ := instance
	if inst, ok := doc.Config.Origins[instance]; ok {
		typ = inst.Type
	}
	if typ == instance {
		return instance
	}
	return instance + ", type " + typ
}

// originVerbs returns the verbs the machine's origin supports.
func (m machine) originVerbs(doc *config.Doc) []string {
	plugin := doc.MachineOriginPlugin(m.cfg)
	if plugin == nil {
		return nil
	}
	verbs := append([]string(nil), plugin.Verbs...)
	sort.Strings(verbs)
	return verbs
}

// runListMachines lists the machines in scope.
func runListMachines(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	machines := f.machines()
	if len(machines) == 0 {
		return ok("no machines", map[string]any{"machines": []any{}}), nil
	}
	var b strings.Builder
	listed := make([]any, 0, len(machines))
	for _, m := range machines {
		origin := "none"
		if m.cfg.Origin != nil {
			origin = *m.cfg.Origin
			if inst, ok := f.doc.Config.Origins[origin]; ok {
				origin = origin + " (" + inst.Type + ")"
			}
		}
		address := m.cfg.Address
		if address == "" {
			address = "-"
		}
		fmt.Fprintf(&b, "%s: origin %s, address %s\n", m.name, origin, address)
		listed = append(listed, map[string]any{
			"name":    m.name,
			"origin":  origin,
			"address": address,
			"verbs":   m.originVerbs(f.doc),
		})
	}
	return ok(b.String(), map[string]any{"machines": listed}), nil
}

// runExecCommand runs a command on one machine.
func runExecCommand(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "exec_command")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	command, rerr := argCommand(args)
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	cwd, rerr := argOptionalString(args, "cwd")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	timeout, clamp, rerr := argTimeout(args)
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	result, err := apply.Exec(f.doc, apply.ExecOptions{
		Host:    host,
		Cwd:     cwd,
		Timeout: timeout,
		Command: command,
		// A login shell, so a tool a component installed is on PATH.
		LoginShell: true,
	})
	if err != nil {
		return failed(err.Error()), nil
	}
	var b strings.Builder
	if clamp != "" {
		b.WriteString(clamp + "\n")
	}
	if result.TimedOut {
		fmt.Fprintf(&b, "timed out after %s\n", timeout)
	}
	fmt.Fprintf(&b, "exit code: %d\n", result.ExitCode)
	b.WriteString("stdout:\n")
	writeStream(&b, result.Stdout)
	b.WriteString("stderr:\n")
	writeStream(&b, result.Stderr)
	structured := map[string]any{
		"stdout":    result.Stdout,
		"stderr":    result.Stderr,
		"exit_code": result.ExitCode,
		"timed_out": result.TimedOut,
		"truncated": result.Truncated,
	}
	return toolAnswer{text: b.String(), structured: structured, isError: result.ExitCode != 0 || result.TimedOut}, nil
}

// runReadFile reads a text file from one machine.
//
// The answer holds at most maxReadFileBytes of the file. A longer file
// comes back trimmed with a marker that names the file's real size, so the
// caller knows it is holding part of a file.
func runReadFile(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "read_file")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	path, rerr := argRequiredString(args, "path", "read_file")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	content, size, err := apply.ReadFile(f.doc, host, path)
	if err != nil {
		return failed(err.Error()), nil
	}
	text := string(content)
	// The size is the file's own size, not the length of the bytes that came
	// back: the pull stops at its own cap, so a short answer can mean a
	// short file or a stopped pull.
	truncated := size > maxReadFileBytes
	marker := ""
	if truncated {
		marker = fmt.Sprintf(readTruncatedMarker, size)
		keep := maxReadFileBytes - len(marker)
		if keep < 0 {
			keep = 0
		}
		if keep > len(text) {
			keep = len(text)
		}
		trimmed := text[:keep]
		// Cut on a rune boundary, so the trimmed answer is still text.
		for len(trimmed) > 0 && !utf8.ValidString(trimmed) {
			trimmed = trimmed[:len(trimmed)-1]
		}
		text = trimmed
	}
	// The checks run on the answer, not on the whole file: a file that is
	// text where the answer stops and binary after it is still a text file
	// to the caller, and refusing it would throw away the text it did get.
	if strings.IndexByte(text, 0) >= 0 {
		return failed(fmt.Sprintf("the file %s is binary content, not text", path)), nil
	}
	if !utf8.ValidString(text) {
		return failed(fmt.Sprintf("the file %s is not UTF-8 text", path)), nil
	}
	answer := text + marker
	structured := map[string]any{
		"path":      path,
		"content":   answer,
		"bytes":     size,
		"truncated": truncated,
	}
	return ok(answer, structured), nil
}

// runWriteFile writes a text file on one machine.
func runWriteFile(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "write_file")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	path, rerr := argRequiredString(args, "path", "write_file")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	content, rerr := argRequiredText(args, "content", "write_file")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	// The scope is checked first: a call for a machine this server does not
	// serve is refused for that reason, whatever the body holds.
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	if len(content) > apply.MaxWriteFileBytes {
		return failed(fmt.Sprintf("the content is %d bytes, over the %d byte limit", len(content), apply.MaxWriteFileBytes)), nil
	}
	if !utf8.ValidString(content) {
		return failed("the content is not UTF-8 text"), nil
	}
	if err := apply.WriteFile(f.doc, host, path, []byte(content)); err != nil {
		return failed(err.Error()), nil
	}
	text := fmt.Sprintf("wrote %d bytes to %s on %s (mode 0600, not executable)", len(content), path, host)
	structured := map[string]any{
		"path":          path,
		"host":          host,
		"bytes_written": len(content),
	}
	return ok(text, structured), nil
}

// runPortURL gives the public URL of one published port.
func runPortURL(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "port_url")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	port, rerr := argRequiredString(args, "port", "port_url")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	url, err := apply.PortURL(f.doc, host, port)
	if err != nil {
		return failed(err.Error()), nil
	}
	return ok(url, map[string]any{"host": host, "url": url}), nil
}

// runStartMachine starts one machine.
func runStartMachine(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "start_machine")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	return f.lifecycle("start", host)
}

// runStopMachine stops one machine.
func runStopMachine(f *fleet, args map[string]json.RawMessage) (toolAnswer, *rpcError) {
	host, rerr := argRequiredString(args, "host", "stop_machine")
	if rerr != nil {
		return toolAnswer{}, rerr
	}
	return f.lifecycle("stop", host)
}

// lifecycle starts or stops one machine.
//
// The progress lines the CLI prints on stdout are collected here and
// returned as the answer, so the JSON-RPC stream on stdout stays clean.
// The stop confirmation is answered with yes: an agent cannot answer a
// prompt, and the caller asked for the stop.
//
// The machine is named, never implied. A call that reached every machine in
// the config would change machines the client never picked, and the
// confirmation that guards a stop cannot be answered by an agent.
func (f *fleet) lifecycle(verb, host string) (toolAnswer, *rpcError) {
	if !f.inScope(host) {
		return failed(f.outOfScope(host)), nil
	}
	var buf bytes.Buffer
	opts := apply.LifecycleOptions{Host: host, Yes: true, Writer: &buf}
	var err error
	if verb == "start" {
		err = apply.Start(f.doc, opts)
	} else {
		err = apply.Stop(f.doc, opts)
	}
	text := strings.TrimRight(buf.String(), "\n")
	if err != nil {
		if text == "" {
			return failed(err.Error()), nil
		}
		return failed(text + "\n" + err.Error()), nil
	}
	if text == "" {
		text = "nothing to do"
	}
	return ok(text, map[string]any{"host": host, "status": text}), nil
}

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

// writeStream writes one captured stream, ending it with a newline so the
// next section starts on its own line.
func writeStream(b *strings.Builder, s string) {
	if s == "" {
		return
	}
	b.WriteString(s)
	if !strings.HasSuffix(s, "\n") {
		b.WriteString("\n")
	}
}
