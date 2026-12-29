package mcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/tan-yong-sheng/stratum/internal/apply"
)

// maxReadFileBytes is how much of a file read_file hands back.
//
// Spec 119 caps the answer at 256 KiB. The file is fetched whole and
// trimmed here, so the origin verbs stay as they are.
const maxReadFileBytes = 256 << 10

// readTruncatedMarker tells the caller the answer is a prefix of the file.
const readTruncatedMarker = "\n[stratum: file truncated at %d bytes]\n"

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
