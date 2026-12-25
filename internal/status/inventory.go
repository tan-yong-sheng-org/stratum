// Inventory: what the config declares against what the provider account
// actually has. Status answers "what did I declare"; inventory adds
// "is it still there, is it running, and what is there that I forgot".
//
// It reads; it never creates, starts or deletes. The orphan list is the
// point: a machine nobody declares is a bill nobody is watching.

package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// MissingMachineProblem reports whether a Problems entry is a declared
// machine absent from its origin, as opposed to an origin that could not
// be listed at all. inventory --orphans drops these entries: they describe
// declared machines, not orphans, and an orphan scan that found none must
// not fail because a declared machine is missing.
func MissingMachineProblem(problem string) bool {
	return strings.HasPrefix(problem, "machine ") && strings.Contains(problem, " is missing on origin ")
}

// OrphanReport trims a full inventory report to what --orphans reports:
// the orphans themselves, plus the origin failures that made orphan
// detection unreliable. A declared machine that is missing from its origin
// is dropped: it is a problem about a machine the config knows, not an
// undeclared machine, and an orphan scan that found none must not fail
// because a declared machine is gone.
func OrphanReport(r *Report) {
	r.Machines = nil
	r.Graph = nil
	r.Checks = nil
	r.OriginUsage = nil
	kept := r.Problems[:0]
	for _, p := range r.Problems {
		if !MissingMachineProblem(p) {
			kept = append(kept, p)
		}
	}
	r.Problems = kept
	r.Summary = fmt.Sprintf("%d orphan(s).", len(r.Orphans))
	if len(r.Orphans) > 0 {
		r.Next = "add the orphan to config.toml, then stratum delete --host <name>"
	} else {
		r.Next = ""
	}
}

// remoteMachine is one machine as the provider reports it.
type remoteMachine struct {
	Name  string
	State string
}

// Inventory compares the declared fleet with each used origin's account.
func Inventory(d *config.Doc, host string) (*Report, error) {
	r := &Report{Verb: "inventory"}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	// Group declared machines by origin instance: list is an account
	// question, so it is asked once per instance, not once per machine.
	groups := map[string][]string{}
	order := []string{}
	for _, name := range machines {
		m := d.Config.Machines[name]
		if m.Origin == nil {
			continue
		}
		if _, ok := groups[*m.Origin]; !ok {
			order = append(order, *m.Origin)
		}
		groups[*m.Origin] = append(groups[*m.Origin], name)
	}

	// Orphan detection compares the account against EVERY declared
	// machine on that origin, not just the --host selection: filtering
	// the table must not turn the rest of the fleet into orphans.
	declaredAll := map[string]map[string]bool{}
	for name, m := range d.Config.Machines {
		if m.Origin == nil {
			continue
		}
		inst := *m.Origin
		if declaredAll[inst] == nil {
			declaredAll[inst] = map[string]bool{}
		}
		declaredAll[inst][name] = true
	}

	remoteByInstance := map[string]map[string]remoteMachine{}
	localInstances := map[string]bool{}
	for _, instance := range order {
		inst, ok := d.Config.Origins[instance]
		if !ok {
			r.Problems = append(r.Problems, "origin "+instance+" is not declared")
			continue
		}
		plugin := d.Origins[inst.Type]
		if plugin == nil {
			r.Problems = append(r.Problems, "origin plugin "+inst.Type+" manifest missing")
			continue
		}
		if inst.Type == "local" {
			// A local origin is this computer, so the machine it carries
			// is here and now. Its list verb answers with a placeholder
			// name, because the kit asks for the account, not for a
			// machine, and there is nothing to ask for. Asking it would
			// report a machine that is running right here as gone.
			localInstances[instance] = true
			continue
		}
		if !hasVerb(plugin.Verbs, "list") {
			continue // handled per machine below: remote state unknown
		}
		out, err := captureOrigin(d, instance, inst)
		if err != nil {
			r.Problems = append(r.Problems, "origin "+instance+": "+err.Error())
			continue
		}
		list, err := parseRemoteList(out)
		if err != nil {
			r.Problems = append(r.Problems, "origin "+instance+": list output: "+err.Error())
			continue
		}
		byName := map[string]remoteMachine{}
		for _, rm := range list {
			byName[rm.Name] = rm
		}
		remoteByInstance[instance] = byName
	}

	rows := make([]MachineRow, 0, len(machines))
	for _, name := range machines {
		m := d.Config.Machines[name]
		row, err := statusRow(d, name)
		if err != nil {
			return nil, err
		}
		// The config-side state (blocked on secrets, drift, ok) is settled
		// first; the remote check can only make it worse, never better.
		row.settle()
		if m.Origin == nil {
			row.Remote = "local"
			rows = append(rows, row)
			continue
		}
		inst, declared := d.Config.Origins[*m.Origin]
		var plugin *config.OriginPlugin
		if declared {
			plugin = d.Origins[inst.Type]
		}
		if declared && localInstances[*m.Origin] {
			// The machine is on this computer, so it is here.
			row.Remote = "local"
			rows = append(rows, row)
			continue
		}
		if !declared || plugin == nil || !hasVerb(plugin.Verbs, "list") {
			row.Remote = "unknown"
			switch {
			case !declared:
				row.Notes = append(row.Notes, "origin "+*m.Origin+" is not declared; remote state unknown")
			case plugin == nil:
				row.Notes = append(row.Notes, "origin plugin "+inst.Type+" manifest missing; remote state unknown")
			default:
				row.Notes = append(row.Notes, "origin "+inst.Type+" has no list verb; remote state unknown")
			}
			rows = append(rows, row)
			continue
		}
		byName, ok := remoteByInstance[*m.Origin]
		if !ok {
			row.Remote = "unknown"
			row.Notes = append(row.Notes, "origin "+*m.Origin+" could not be listed")
			rows = append(rows, row)
			continue
		}
		rm, found := byName[name]
		if !found {
			row.Remote = "missing"
			row.State = StateMissing
			r.Problems = append(r.Problems, fmt.Sprintf("machine %s is missing on origin %s", name, *m.Origin))
			rows = append(rows, row)
			continue
		}
		row.Remote = normalizeRemoteState(rm.State)
		rows = append(rows, row)
	}

	// Orphans: on the provider, not declared under that origin. Detection
	// is per instance, so a machine declared under another account still
	// shows up here as cost that account is carrying.
	for _, instance := range order {
		byName, ok := remoteByInstance[instance]
		if !ok {
			continue
		}
		declared := declaredAll[instance]
		if declared == nil {
			declared = map[string]bool{}
		}
		for _, rm := range byName {
			if declared[rm.Name] {
				continue
			}
			r.Orphans = append(r.Orphans, Orphan{Origin: instance, Name: rm.Name, State: normalizeRemoteState(rm.State)})
		}
	}
	sortOrphans(r.Orphans)

	r.Machines = rows
	attachOriginUsage(r, d)
	r.Summary, r.Next = inventorySummary(rows, r.Orphans)
	return r, nil
}

func inventorySummary(rows []MachineRow, orphans []Orphan) (summary, next string) {
	missing, present, unknown, running, stopped := 0, 0, 0, 0, 0
	for _, m := range rows {
		if m.State == StateMissing {
			missing++
			continue
		}
		switch m.Remote {
		case "unknown", "":
			unknown++
			continue
		}
		present++
		switch m.Remote {
		case "running":
			running++
		case "stopped":
			stopped++
		}
	}
	parts := []string{fmt.Sprintf("%d machine(s)", len(rows))}
	if present > 0 {
		parts = append(parts, fmt.Sprintf("%d present", present))
	}
	if running > 0 {
		parts = append(parts, fmt.Sprintf("%d running", running))
	}
	if stopped > 0 {
		parts = append(parts, fmt.Sprintf("%d stopped", stopped))
	}
	if unknown > 0 {
		parts = append(parts, fmt.Sprintf("%d unknown", unknown))
	}
	if missing > 0 {
		parts = append(parts, fmt.Sprintf("%d missing", missing))
	}
	if len(orphans) > 0 {
		parts = append(parts, fmt.Sprintf("%d orphan", len(orphans)))
	}
	summary = strings.Join(parts, ", ") + "."

	switch {
	case len(orphans) > 0:
		// Delete only resolves declared machines, so the orphan has to be
		// declared before the kit can remove it.
		next = "add the orphan to config.toml, then stratum delete --host <name>"
	case missing > 0:
		next = "stratum apply  (declared machines the provider does not have)"
	case unknown > 0:
		next = "stratum doctor  (fix origin auth or listing)"
	default:
		next = ""
	}
	return summary, next
}

func sortOrphans(orphans []Orphan) {
	for i := 1; i < len(orphans); i++ {
		for j := i; j > 0 && orphans[j].Origin+"/"+orphans[j].Name < orphans[j-1].Origin+"/"+orphans[j-1].Name; j-- {
			orphans[j], orphans[j-1] = orphans[j-1], orphans[j]
		}
	}
}

// captureOrigin runs `origin.sh list` for one instance and returns stdout.
func captureOrigin(d *config.Doc, instance string, inst config.Origin) ([]byte, error) {
	script, env, err := originForInstance(d, instance, inst, nil)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command("bash", script, "list")
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			// stderr can carry credentials (tokens, signed URLs); the exit
			// code is the diagnosable part, so it is all that is reported.
			return nil, fmt.Errorf("list exited %d", ee.ExitCode())
		}
		return nil, err
	}
	return out, nil
}

// parseRemoteList accepts the shapes providers actually print: a bare array,
// an object wrapping one under machines/servers/data/items, or one machine
// name per line (the local origin answers that way). Field names differ per
// vendor, so the name and state are read from the common ones rather than
// forcing every adapter to normalize.
func parseRemoteList(out []byte) ([]remoteMachine, error) {
	// Plain text (one name per line) is only a valid answer when the
	// output does not open like JSON. A fragment that starts with { or
	// [ and fails to parse is a broken provider response, not a fleet of
	// machines named after JSON tokens.
	trimmed := bytes.TrimSpace(out)
	if len(trimmed) == 0 || (trimmed[0] != '{' && trimmed[0] != '[') {
		return parsePlainList(out)
	}
	var v any
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return nil, fmt.Errorf("list output is not valid JSON: %w", err)
	}
	items, found := remoteItems(v)
	if !found {
		return nil, fmt.Errorf("unrecognized list payload")
	}
	list := make([]remoteMachine, 0, len(items))
	for _, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			continue
		}
		name := firstString(obj, "name", "label", "slug", "hostname", "id")
		if name == "" {
			continue
		}
		list = append(list, remoteMachine{Name: name, State: firstString(obj, "state", "status", "desiredState", "powerState")})
	}
	return list, nil
}

// parsePlainList reads one machine name per line. An adapter that answers
// with plain text has no state to report, so State stays empty.
func parsePlainList(out []byte) ([]remoteMachine, error) {
	var list []remoteMachine
	for _, line := range strings.Split(string(out), "\n") {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		list = append(list, remoteMachine{Name: name})
	}
	return list, nil
}

// remoteItems finds the machine array inside a decoded payload. found is
// false when the payload has no recognizable list, which parseRemoteList
// turns into an error: an unknown shape must not read as an empty account.
func remoteItems(v any) ([]any, bool) {
	switch typed := v.(type) {
	case []any:
		return typed, true
	case map[string]any:
		for _, key := range []string{"machines", "servers", "data", "items"} {
			if child, ok := typed[key]; ok {
				if items, found := remoteItems(child); found {
					return items, true
				}
			}
		}
	}
	return nil, false
}

func firstString(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := obj[k].(string); ok && s != "" {
			return s
		}
	}
	return ""
}

// normalizeRemoteState folds a provider's vocabulary into the two words the
// table shows, so "Running" and "active" read the same across accounts.
func normalizeRemoteState(state string) string {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "":
		return "present"
	case "running", "active", "started", "ready", "on":
		return "running"
	case "stopped", "halted", "off", "paused", "suspended":
		return "stopped"
	default:
		return strings.ToLower(strings.TrimSpace(state))
	}
}

func hasVerb(verbs []string, want string) bool {
	for _, v := range verbs {
		if v == want {
			return true
		}
	}
	return false
}
