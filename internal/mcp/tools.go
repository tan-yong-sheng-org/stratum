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

// tool is one tool the server can offer.
type tool struct {
	name        string
	description string
	// verb is the origin verb the tool needs. An empty verb means the tool
	// needs no origin, and is offered whatever the fleet looks like.
	verb   string
	schema map[string]any
	run    func(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError)
}

// toolDef is a tool as tools/list describes it.
type toolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// allTools is every tool the server knows, in the order it offers them.
var allTools = []tool{
	{
		name:        "list_machines",
		description: "List the machines stratum manages, with the origin each one comes from.",
		schema:      objectSchema(map[string]any{}, nil),
		run:         runListMachines,
	},
	{
		name:        "exec_command",
		description: "Run a command on one machine and return its stdout, its stderr and its exit code.",
		verb:        "exec",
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
		run: runExecCommand,
	},
	{
		name:        "read_file",
		description: "Read a text file from one machine. The answer holds at most 256 KiB of the file and says so when it trims it. A binary file is refused.",
		verb:        "pull",
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine to read the file from."),
			"path": stringProperty("The path of the file on the machine."),
		}, []string{"host", "path"}),
		run: runReadFile,
	},
	{
		name:        "write_file",
		description: "Write a text file on one machine. The file mode is not preserved: a file that has to be executable needs a chmod through exec_command.",
		verb:        "push",
		schema: objectSchema(map[string]any{
			"host":    stringProperty("The machine to write the file on."),
			"path":    stringProperty("The path of the file on the machine."),
			"content": stringProperty("The text to write. It must be UTF-8."),
		}, []string{"host", "path", "content"}),
		run: runWriteFile,
	},
	{
		name:        "port_url",
		description: "Give the public URL of one published port on a machine.",
		verb:        "url",
		schema: objectSchema(map[string]any{
			"host": stringProperty("The machine the port is published on."),
			"port": stringProperty("The port to publish."),
		}, []string{"host", "port"}),
		run: runPortURL,
	},
	{
		name:        "start_machine",
		description: "Start the machines in scope, or the one named by the host argument.",
		verb:        "start",
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to start. Leave it out to start every machine in scope."),
		}, nil),
		run: runStartMachine,
	},
	{
		name:        "stop_machine",
		description: "Stop the machines in scope, or the one named by the host argument.",
		verb:        "stop",
		schema: objectSchema(map[string]any{
			"host": stringProperty("The one machine to stop. Leave it out to stop every machine in scope."),
		}, nil),
		run: runStopMachine,
	},
}

// objectSchema builds a tool input schema.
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

// machines returns the machines in scope, by name.
//
// The order is the name order, so what the client sees does not change
// from one call to the next.
func (f *fleet) machines() []machine {
	if len(f.opts.Hosts) > 0 {
		out := make([]machine, 0, len(f.opts.Hosts))
		for _, name := range f.opts.Hosts {
			cfg, ok := f.doc.Config.Machines[name]
			if !ok {
				continue
			}
			out = append(out, machine{name: name, cfg: cfg})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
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
			lacking = append(lacking, fmt.Sprintf("%s (origin %s)", m.name, plugin.Name))
		}
	}
	if len(lacking) == 0 {
		return fmt.Sprintf("no machine in scope has an origin that supports the %q verb, so %s cannot run", t.verb, t.name)
	}
	return fmt.Sprintf("the %q verb is missing on %s, so %s cannot run on this fleet", t.verb, strings.Join(lacking, ", "), t.name)
}

// inScope reports whether a machine is inside the server's scope.
func (f *fleet) inScope(host string) bool {
	if len(f.opts.Hosts) > 0 {
		for _, name := range f.opts.Hosts {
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
func outOfScope(host string) string {
	return fmt.Sprintf("machine %q is outside this server's scope", host)
}

// runListMachines lists the machines in scope.
func runListMachines(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	machines := f.machines()
	if len(machines) == 0 {
		return "no machines", false, nil
	}
	var b strings.Builder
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
	}
	return b.String(), false, nil
}

// runExecCommand runs a command on one machine.
func runExecCommand(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argRequiredString(args, "host", "exec_command")
	if rerr != nil {
		return "", false, rerr
	}
	command, rerr := argCommand(args)
	if rerr != nil {
		return "", false, rerr
	}
	cwd, rerr := argOptionalString(args, "cwd")
	if rerr != nil {
		return "", false, rerr
	}
	timeout, clamp, rerr := argTimeout(args)
	if rerr != nil {
		return "", false, rerr
	}
	if !f.inScope(host) {
		return outOfScope(host), true, nil
	}
	result, err := apply.Exec(f.doc, apply.ExecOptions{
		Host:    host,
		Cwd:     cwd,
		Timeout: timeout,
		Command: command,
	})
	if err != nil {
		return err.Error(), true, nil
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
	return b.String(), result.ExitCode != 0 || result.TimedOut, nil
}

// maxReadFileBytes is how much of a file read_file hands back.
//
// Spec 119 caps the answer at 256 KiB. The file is fetched whole and
// trimmed here, so the origin verbs stay as they are.
const maxReadFileBytes = 256 << 10

// readTruncatedMarker tells the caller the answer is a prefix of the file.
const readTruncatedMarker = "\n[stratum: file truncated at %d bytes]\n"

// runReadFile reads a text file from one machine.
func runReadFile(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argRequiredString(args, "host", "read_file")
	if rerr != nil {
		return "", false, rerr
	}
	path, rerr := argRequiredString(args, "path", "read_file")
	if rerr != nil {
		return "", false, rerr
	}
	if !f.inScope(host) {
		return outOfScope(host), true, nil
	}
	content, size, err := apply.ReadFile(f.doc, host, path)
	if err != nil {
		return err.Error(), true, nil
	}
	text := string(content)
	marker := ""
	if size > maxReadFileBytes {
		// The marker names the size of the file, not the size of the
		// answer: the caller can say how much of the file it did not get.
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
		return fmt.Sprintf("the file %s is binary content, not text", path), true, nil
	}
	if !utf8.ValidString(text) {
		return fmt.Sprintf("the file %s is not UTF-8 text", path), true, nil
	}
	return text + marker, false, nil
}

// runWriteFile writes a text file on one machine.
func runWriteFile(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argRequiredString(args, "host", "write_file")
	if rerr != nil {
		return "", false, rerr
	}
	path, rerr := argRequiredString(args, "path", "write_file")
	if rerr != nil {
		return "", false, rerr
	}
	content, rerr := argRequiredText(args, "content", "write_file")
	if rerr != nil {
		return "", false, rerr
	}
	if len(content) > apply.MaxReadFileBytes {
		return fmt.Sprintf("the content is %d bytes, over the %d byte limit", len(content), apply.MaxReadFileBytes), true, nil
	}
	if !utf8.ValidString(content) {
		return "the content is not UTF-8 text", true, nil
	}
	if !f.inScope(host) {
		return outOfScope(host), true, nil
	}
	if err := apply.WriteFile(f.doc, host, path, []byte(content)); err != nil {
		return err.Error(), true, nil
	}
	return fmt.Sprintf("wrote %d bytes to %s on %s (the file mode is not preserved; chmod through exec_command if it has to be executable)",
		len(content), path, host), false, nil
}

// runPortURL gives the public URL of one published port.
func runPortURL(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argRequiredString(args, "host", "port_url")
	if rerr != nil {
		return "", false, rerr
	}
	port, rerr := argRequiredString(args, "port", "port_url")
	if rerr != nil {
		return "", false, rerr
	}
	if !f.inScope(host) {
		return outOfScope(host), true, nil
	}
	url, err := apply.PortURL(f.doc, host, port)
	if err != nil {
		return err.Error(), true, nil
	}
	return url, false, nil
}

// runStartMachine starts the machines in scope.
func runStartMachine(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argOptionalString(args, "host")
	if rerr != nil {
		return "", false, rerr
	}
	return f.lifecycle("start", host)
}

// runStopMachine stops the machines in scope.
func runStopMachine(f *fleet, args map[string]json.RawMessage) (string, bool, *rpcError) {
	host, rerr := argOptionalString(args, "host")
	if rerr != nil {
		return "", false, rerr
	}
	return f.lifecycle("stop", host)
}

// lifecycle starts or stops the machines in scope.
//
// The progress lines the CLI prints on stdout are collected here and
// returned as the answer, so the JSON-RPC stream on stdout stays clean.
// The stop confirmation is answered with yes: an agent cannot answer a
// prompt, and the caller asked for the stop.
func (f *fleet) lifecycle(verb, host string) (string, bool, *rpcError) {
	if host != "" && !f.inScope(host) {
		return outOfScope(host), true, nil
	}
	var buf bytes.Buffer
	opts := apply.LifecycleOptions{Yes: true, Writer: &buf}
	var targets []string
	switch {
	case host != "":
		targets = []string{host}
	case len(f.opts.Hosts) > 0:
		// The server was scoped, so a call that names no machine acts on
		// the scoped machines and on nothing else.
		targets = f.opts.Hosts
	default:
		opts.All = true
	}
	var errs []string
	run := func() {
		var err error
		if verb == "start" {
			err = apply.Start(f.doc, opts)
		} else {
			err = apply.Stop(f.doc, opts)
		}
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	if opts.All {
		run()
	} else {
		for _, name := range targets {
			opts.Host = name
			run()
		}
	}
	text := strings.TrimRight(buf.String(), "\n")
	if len(errs) > 0 {
		joined := strings.Join(errs, "\n")
		if text == "" {
			return joined, true, nil
		}
		return text + "\n" + joined, true, nil
	}
	if text == "" {
		text = "nothing to do"
	}
	return text, false, nil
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
