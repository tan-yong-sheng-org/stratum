package apply

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The create guard (ADR-011).
//
// `exists <name>` answering "no" means two different things: the machine
// does not exist, or the machine exists under a different name. The kit
// used to treat both as "create it". On 2026-12-07 that would have
// created two paid machines while the real ones kept running.
//
// The guard closes that gap. Before creating on an owned origin, the kit
// lists the origin. If the origin holds a machine the config does not
// name, apply refuses and reports both names.
//
// The guard is a refusal, not a repair. Picking which of two names the
// operator meant is the inference that caused the incident.

// guardError says the guard refused to create.
type guardError struct {
	Instance string   // the origin instance, e.g. "work1"
	Machine  string   // the machine apply wanted to create
	Unlisted []string // machines the origin holds that config does not name
	Known    []string // machines config names for this origin
}

func (e *guardError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "origin %q already holds a machine that config.toml does not name: ", e.Instance)
	if len(e.Unlisted) == 1 {
		fmt.Fprintf(&b, "%q", e.Unlisted[0])
	} else {
		fmt.Fprintf(&b, "%s", strings.Join(quoteAll(e.Unlisted), ", "))
	}
	fmt.Fprintf(&b, "\nrefusing to create %q: that would make a second machine and orphan %s.",
		e.Machine, strings.Join(quoteAll(e.Unlisted), ", "))
	if len(e.Known) > 0 {
		fmt.Fprintf(&b, "\nconfig.toml names %s for origin %q.",
			strings.Join(quoteAll(e.Known), ", "), e.Instance)
	}
	fmt.Fprintf(&b, "\nrename the machine through the vendor's own tooling so the names match, or pass --allow-unlisted %s to assert it is disposable.",
		strings.Join(quoteAll(e.scopedUnlisted()), " --allow-unlisted "))
	return b.String()
}

// scopedUnlisted renders the unlisted machines as instance:name, the
// form --allow-unlisted takes: the same machine name on two origin
// instances is two different machines, and the override must name the
// one the operator meant.
func (e *guardError) scopedUnlisted() []string {
	out := make([]string, len(e.Unlisted))
	for i, u := range e.Unlisted {
		out[i] = e.Instance + ":" + u
	}
	return out
}

func quoteAll(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = fmt.Sprintf("%q", n)
	}
	return out
}

// guardCreate refuses to create a machine on an owned origin when that
// origin already holds a machine the config does not name.
//
// It returns nil when creating is safe, or a *guardError when it is not.
//
// The rules, in order:
//
//   - Adopted origins are untouched. The kit does not own what is there
//     (ADR-008), so an unlisted machine on an adopted origin is normal.
//   - An origin with no `list` verb cannot be guarded. The kit refuses
//     rather than creating blind: an unguarded create is the incident.
//   - A list that fails, or that cannot be parsed, is unknown - not
//     empty. Unknown means refuse. A plugin that returns an error and the
//     kit reads it as "no machines" would fail open, which is exactly
//     the bug being fixed.
//   - The comparison is per origin instance, not fleet-wide. The config
//     names one machine per instance here, but an origin may hold
//     several, and the question is only whether THIS origin holds a
//     machine this config does not account for.
func guardCreate(d *config.Doc, instance string, m config.Machine, machine string, allowUnlisted []string) error {
	inst, ok := d.Config.Origins[instance]
	if !ok {
		// The caller already checked the origin exists.
		return nil
	}
	if inst.IsAdopted() {
		return nil
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	if !hasVerb(plugin.Verbs, "list") {
		return fmt.Errorf("origin %q (%s) cannot be guarded: it has no list verb, so apply cannot tell whether it already holds a machine this config does not name", instance, inst.Type)
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return err
	}
	env, err := originEnv(d, instance, inst, m)
	if err != nil {
		return err
	}

	// Two minutes: the list verb walks every page of the fleet, and the
	// budget must cover that walk or a large-but-legitimate fleet reads
	// as a timeout (unknown) and every create is refused. The plugin
	// caps pagination at 500 pages and fails on a repeated cursor, so
	// this bound is a wall-clock backstop, not the pagination guard.
	out, errOut, code, err := runCaptureSplit(script, []string{"list"}, env, 2*time.Minute)
	if err != nil {
		return fmt.Errorf("origin %q list: %w", instance, err)
	}
	if code != 0 {
		return fmt.Errorf("origin %q list exited %d, so apply cannot tell whether it already holds a machine this config does not name; refusing to create %q: %s%s",
			instance, code, machine, sanitizeOutput(out), sanitizeStderr(errOut))
	}
	if strings.TrimSpace(out) == "" && strings.TrimSpace(errOut) != "" {
		// A plugin that prints its answer on the wrong stream hands the
		// guard an empty fleet, which reads as "nothing to protect".
		// Empty stdout with diagnostics on stderr is unknown, not empty.
		return fmt.Errorf("origin %q list printed nothing on stdout but diagnostics on stderr, so apply cannot read the fleet; refusing to create %q: %s",
			instance, machine, sanitizeOutput(errOut))
	}
	held, err := parseListedMachines(out)
	if err != nil {
		return fmt.Errorf("origin %q list: %w; refusing to create %q", instance, err, machine)
	}

	// What the config names for THIS origin instance.
	configured := configuredMachinesFor(d, instance)

	var unlisted []string
	for _, h := range held {
		if !configured[h] {
			unlisted = append(unlisted, h)
		}
	}
	if len(unlisted) == 0 {
		return nil
	}
	sort.Strings(unlisted)

	// The override names the machines the operator is asserting are
	// disposable. It is not a global boolean: an operator who says
	// "build-runner is disposable" has said nothing about the next
	// machine that shows up. Every unlisted machine must be named -
	// naming one of two still orphans the other.
	allowed := true
	for _, u := range unlisted {
		// The override is scoped to the origin instance: the same
		// machine name on two origins is two different machines, and
		// naming one asserts nothing about the other.
		if !contains(allowUnlisted, instance+":"+u) {
			allowed = false
			break
		}
	}
	if allowed {
		scoped := make([]string, len(unlisted))
		for i, u := range unlisted {
			scoped[i] = instance + ":" + u
		}
		fmt.Printf("[ok] origin %s holds unlisted machine(s) %s; allowed by --allow-unlisted\n",
			instance, strings.Join(quoteAll(scoped), ", "))
		return nil
	}

	known := make([]string, 0, len(configured))
	for name := range configured {
		known = append(known, name)
	}
	sort.Strings(known)
	return &guardError{
		Instance: instance,
		Machine:  machine,
		Unlisted: unlisted,
		Known:    known,
	}
}

// configuredMachinesFor returns the set of machine names the config names
// for one origin instance.
func configuredMachinesFor(d *config.Doc, instance string) map[string]bool {
	out := map[string]bool{}
	for name, m := range d.Config.Machines {
		if m.Origin != nil && *m.Origin == instance {
			out[name] = true
		}
	}
	return out
}

// parseListedMachines reads the output of an origin's `list` verb.
//
// The verb's output shape is the plugin's own, so the kit accepts the two
// shapes that carry a machine name: a JSON array of objects with a "name"
// field, and a plain list of names, one per line. Anything else is an
// error, not an empty list.
func parseListedMachines(out string) ([]string, error) {
	trimmed := strings.TrimSpace(out)
	if trimmed == "" {
		// Empty output is not an empty fleet: no bundled plugin prints
		// nothing for an empty fleet (instabox prints [], the others
		// print their shape), so silence means the listing silently
		// produced nothing - a swallowed pipeline error, a wrapper that
		// filtered everything - and the guard would read it as
		// "nothing to protect" and create the duplicate.
		return nil, fmt.Errorf("the list verb printed nothing; cannot tell what machines the origin holds")
	}
	if strings.HasPrefix(trimmed, "[") {
		var items []json.RawMessage
		if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
			return nil, fmt.Errorf("cannot read the list output as JSON: %w", err)
		}
		names := make([]string, 0, len(items))
		for _, item := range items {
			name, err := listEntryName(item)
			if err != nil {
				return nil, err
			}
			// An entry with no usable name is a contract violation, not
			// a machine to skip: dropping it would let the guard pass
			// on an origin that does hold machines.
			if strings.TrimSpace(name) == "" {
				return nil, fmt.Errorf("the list output has an entry with no name; cannot tell what machines the origin holds")
			}
			names = append(names, name)
		}
		return names, nil
	}
	// Plain lines, one name each. A JSON object (not an array) also
	// arrives here; that is a shape this contract does not cover, and
	// treating it as names would invent machines.
	if strings.HasPrefix(trimmed, "{") {
		return nil, fmt.Errorf("the list output is a JSON object; expected an array of machines with a name field")
	}
	var names []string
	// Split the original output, not trimmed: TrimSpace already ate the
	// boundary whitespace, so a trailing space on the last machine name
	// (or a leading one on the first) would silently match the
	// configured name and let the guard pass on an origin that holds
	// an unlisted machine.
	for _, line := range strings.Split(out, "\n") {
		// Keep the name verbatim apart from a CR: whitespace inside a
		// name is the vendor's business, and trimming here could turn a
		// machine the config does not name into one it does.
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		names = append(names, line)
	}
	return names, nil
}

// listEntryName extracts the "name" field of one list entry. Duplicate
// keys are rejected: encoding/json keeps the last value, so
// {"name":"unlisted","name":"configured"} would read as a configured
// machine and let the guard pass on an origin that holds an unlisted
// one - the paid duplicate ADR-011 exists to prevent.
func listEntryName(entry json.RawMessage) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(entry))
	tok, err := dec.Token()
	if err != nil {
		return "", fmt.Errorf("cannot read a list entry: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return "", fmt.Errorf("a list entry is not an object; cannot read its name")
	}
	var name string
	seen := false
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("cannot read a list entry: %w", err)
		}
		key, ok := keyTok.(string)
		if !ok {
			return "", fmt.Errorf("a list entry has a non-string key; cannot read its name")
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return "", fmt.Errorf("cannot read a list entry: %w", err)
		}
		if key != "name" {
			continue
		}
		if seen {
			return "", fmt.Errorf("a list entry has a duplicate name key; cannot tell which machine it names")
		}
		seen = true
		if err := json.Unmarshal(raw, &name); err != nil {
			return "", fmt.Errorf("cannot read the name field of a list entry: %w", err)
		}
	}
	if _, err := dec.Token(); err != nil {
		return "", fmt.Errorf("cannot read a list entry: %w", err)
	}
	return name, nil
}

// sanitizeStderr renders a plugin's stderr for an error message. It is
// empty when the plugin said nothing, so callers can append it without
// leaving a dangling separator.
func sanitizeStderr(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	return " (stderr: " + sanitizeOutput(s) + ")"
}

// sanitizeOutput makes vendor bytes safe to print in an error: control
// characters become '?', except newline and tab, which are kept so a
// multi-line message still reads as lines. The ESC that starts an ANSI
// sequence is a control character like any other, so it goes. The result
// is capped so a runaway plugin cannot flood the terminal.
func sanitizeOutput(s string) string {
	const max = 400
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max {
			b.WriteString("...")
			break
		}
		n++
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			b.WriteByte('?')
		default:
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}
