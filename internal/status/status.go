// Package status implements stratum's read-only reporting verbs: graph,
// status, doctor and inventory. It never runs installers, never prints
// secret values, and never mutates a machine.
package status

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// Graph returns the ordered component graph for the selected machines.
func Graph(d *config.Doc, host string) (*Report, error) {
	r := &Report{Verb: "graph"}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	for _, name := range machines {
		m := d.Config.Machines[name]
		row := GraphRow{Machine: name, Origin: originKey(d, m)}
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			return nil, fmt.Errorf("machine %s: %w", name, err)
		}
		for i, compName := range ordered {
			c := d.Components[compName]
			if c == nil {
				row.Steps = append(row.Steps, GraphStep{Index: i + 1, Name: compName, Detail: "missing manifest"})
				continue
			}
			edges := []string{}
			for _, dep := range c.After {
				edges = append(edges, "after="+dep)
			}
			for _, dep := range c.AfterOptional {
				edges = append(edges, "after_optional="+dep)
			}
			for _, dep := range c.Requires {
				edges = append(edges, "requires="+dep)
			}
			for _, dep := range c.Invalidates {
				edges = append(edges, "invalidates="+dep)
			}
			targets := ""
			if c.Targets != "" {
				targets = c.Targets
				if c.Targets == config.TargetAllAgents {
					if agents := d.AgentsOnMachine(m); len(agents) > 0 {
						targets = strings.Join(agents, ",")
					} else {
						targets = "no agents on this machine"
					}
				}
				edges = append(edges, "targets="+targets)
			}
			detail := c.Kind
			if c.Runtime != "" {
				detail += "/" + c.Runtime
			}
			if c.Daemon {
				detail += "/daemon"
			}
			step := GraphStep{
				Index:       i + 1,
				Name:        compName,
				Detail:      detail,
				Edges:       edges,
				Kind:        c.Kind,
				App:         c.Kind == config.KindAgent,
				Depends:     c.Dependencies(),
				Optional:    c.OptionalDependencies(),
				Invalidates: c.InvalidatedComponents(),
				Targets:     targets,
			}
			if step.App {
				// An app owns the packages it installs, so they are listed
				// under the app rather than as loose entries of their own.
				step.Packages = d.PackagesOfAgent(m, compName)
			}
			if owners := d.PackageOwners(m, c); len(owners) > 0 {
				step.Owner = strings.Join(owners, ",")
			}
			row.Steps = append(row.Steps, step)
		}
		for _, clientName := range m.Clients {
			row.Steps = append(row.Steps, GraphStep{Index: len(row.Steps) + 1, Name: clientName, Detail: "client", Kind: "client"})
		}
		r.Graph = append(r.Graph, row)
	}
	r.Summary = fmt.Sprintf("%d machine(s), %d node(s).", len(r.Graph), countGraphNodes(r.Graph))
	r.Next = "stratum plan"
	return r, nil
}

func countGraphNodes(rows []GraphRow) int {
	n := 0
	for _, row := range rows {
		n += len(row.Steps)
	}
	return n
}

// Status returns a config-level health report for the selected machines.
func Status(d *config.Doc, host string) (*Report, error) {
	return statusReport(d, host, false)
}

func statusReport(d *config.Doc, host string, includeLiveLinks bool) (*Report, error) {
	r := &Report{Verb: "status"}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}
	rows := make([]MachineRow, 0, len(machines))
	for _, name := range machines {
		row, err := statusRow(d, name)
		if err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}

	// Drift: what the config says against what the lockfile says was
	// applied. This is a config-side comparison only - it does not touch
	// the machine, so it is safe in a plain `status`.
	drift, err := CheckDrift(d, host)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		for _, f := range drift.Findings {
			if f.Machine == rows[i].Name {
				if f.Kind == DriftUnrecorded {
					rows[i].Unapplied = append(rows[i].Unapplied, driftLine(f))
				} else {
					rows[i].Drift = append(rows[i].Drift, driftLine(f))
				}
			}
		}
	}
	links, problems, _ := inspectClientLinks(d, machines, includeLiveLinks)
	for i := range rows {
		rows[i].ClientLinks = links[rows[i].Name]
		rows[i].settleLinks(includeLiveLinks)
		rows[i].settle()
	}
	r.Problems = append(r.Problems, problems...)
	r.Machines = rows
	attachOriginUsage(r, d)
	r.Summary, r.Next = statusSummary(rows)
	return r, nil
}

// statusRow collects the config-side facts about one machine.
func statusRow(d *config.Doc, name string) (MachineRow, error) {
	m := d.Config.Machines[name]
	row := MachineRow{Name: name, Origin: originKey(d, m), Runtime: runtimeOf(d, m), Observed: ObservedNotProbed}

	ordered, err := plan.OrderComponents(d, m.Components)
	if err != nil {
		row.Components = len(m.Components)
		row.Notes = append(row.Notes, "component order: "+err.Error())
		row.State = StateBlocked
		return row, nil
	}
	row.Components = len(ordered)

	// The origin's capabilities, so a fleet that mixes
	// snapshot-capable and plain origins is visible in one report.
	if plugin := d.MachineOriginPlugin(m); plugin != nil {
		row.OriginCapabilities = append(row.OriginCapabilities, plugin.Capabilities...)
		row.OriginVersion = plugin.Version
	}

	row.Clients = append(row.Clients, m.Clients...)
	for _, c := range d.AgentCapabilities(m) {
		row.Capabilities = append(row.Capabilities, c.Capability+":"+strings.Join(c.Providers, ","))
	}
	for _, c := range d.ComponentCapabilities(m) {
		row.ComponentCapabilities = append(row.ComponentCapabilities, c.Capability+":"+strings.Join(c.Providers, ","))
	}
	row.Env = sortedKeys(m.Env)
	for _, k := range sortedKeys(m.SecretEnv) {
		row.SecretEnv = append(row.SecretEnv, k+"->"+m.SecretEnv[k])
	}

	secrets := requiredSecrets(d, m, ordered)
	states := secretStates(d, secrets)
	for _, s := range secrets {
		if states[s] != "set" {
			row.Missing = append(row.Missing, s)
		}
	}
	return row, nil
}

// statusSummary is the one-line verdict and the one command to run next.
func statusSummary(rows []MachineRow) (summary, next string) {
	counts := countStates(rows)
	unapplied := 0
	for _, m := range rows {
		if len(m.Unapplied) > 0 {
			unapplied++
		}
	}
	parts := []string{fmt.Sprintf("%d machine(s)", len(rows))}
	for _, state := range []State{StateFailed, StateOK, StateDrift, StateBlocked, StateMissing} {
		if counts[state] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[state], state))
		}
	}
	if unapplied > 0 {
		parts = append(parts, fmt.Sprintf("%d unapplied", unapplied))
	}
	summary = strings.Join(parts, ", ") + "."

	switch {
	case counts[StateFailed] > 0:
		next = "fix connectivity, then rerun"
	case counts[StateMissing] > 0:
		next = "stratum apply (the config declares machines the provider does not have)"
	case counts[StateBlocked] > 0:
		next = "stratum doctor (fix what blocks the deploy)"
	case unapplied > 0:
		next = "stratum plan (review the drift, then apply)"
	default:
		next = ""
	}
	return summary, next
}

// Doctor checks config validity, plugin prerequisites, secrets and machine
// readiness. Each is one Check, so a failure is one fact, not one line per
// machine that inherits it.
func Doctor(dir string, host string) (*Report, error) {
	r := &Report{Verb: "doctor"}
	if problems := config.Validate(dir); len(problems) > 0 {
		details := make([]string, 0, len(problems))
		for _, p := range problems {
			details = append(details, p.String())
			r.Problems = append(r.Problems, p.String())
		}
		r.Checks = append(r.Checks, Check{
			Subject: "config",
			State:   StateFailed,
			Summary: fmt.Sprintf("%d problem(s)", len(problems)),
			Details: details,
		})
		r.Summary = "1 check, 1 failed. Fix the config before anything else can run."
		r.Next = "stratum config validate"
		return r, nil
	}

	d, err := config.Load(dir)
	if err != nil {
		return nil, err
	}
	machines, err := selectedMachines(d, host)
	if err != nil {
		return nil, err
	}

	r.Checks = append(r.Checks, Check{
		Subject: "config",
		State:   StateOK,
		Summary: fmt.Sprintf("%d origin(s), %d machine(s), %d secret(s)",
			len(d.Config.Origins), len(machines), len(d.Config.Secrets)),
	})
	r.Checks = append(r.Checks, doctorTools(d, machines))
	r.Checks = append(r.Checks, doctorSecrets(d, machines))
	r.Checks = append(r.Checks, doctorMachines(d, machines))
	if check, found := doctorCooldownCheck(d, machines); found {
		r.Checks = append(r.Checks, check)
	}
	if check, found := doctorKitVersion(d, machines); found {
		r.Checks = append(r.Checks, check)
	}
	if check, found := doctorClientLinkCheck(d, machines); found {
		r.Checks = append(r.Checks, check)
	}
	if check, found := doctorAgentHomesCheck(d, machines); found {
		r.Checks = append(r.Checks, check)
	}
	if check, found := doctorAuthCheck(d); found {
		r.Checks = append(r.Checks, check)
	}
	ok := 0
	drift := 0
	for _, c := range r.Checks {
		switch c.State {
		case StateOK:
			ok++
		case StateDrift:
			drift++
		}
	}
	if r.Failed() {
		r.Summary = fmt.Sprintf("%d checks, %d failed.", len(r.Checks), len(r.Checks)-ok)
		r.Next = "fix the failed checks above, then run stratum doctor again"
	} else if drift > 0 {
		// A drifting check is not a failure, so the run still exits zero,
		// but "all ok" would be a lie: the fleet is behind the kit.
		r.Summary = fmt.Sprintf("%d checks, %d ok, %d drifted.", len(r.Checks), ok, drift)
		r.Next = "stratum plan"
	} else {
		r.Summary = fmt.Sprintf("%d checks, all ok.", len(r.Checks))
		r.Next = "stratum plan"
	}
	return r, nil
}

// doctorKitVersion reports the machines that are running older component
// code than the kit ships.
//
// This is a drift check, not a failure: the host is not broken, it is just
// behind. A kit release that fixes a component's install script changes no
// config, so nothing else in doctor would notice that the fix never
// reached the host. The check names the verb that carries the change.
func doctorKitVersion(d *config.Doc, machines []string) (Check, bool) {
	c := Check{Subject: "kit version", State: StateOK}
	behind := 0
	for _, name := range machines {
		lock, err := lockfile.Load(d.Dir, name)
		if err != nil {
			// A lockfile that cannot be read is not the same as no
			// lockfile. Swallowing the error here would let a malformed
			// file suppress the check and report a fleet with no drift
			// that in fact has no idea what it runs.
			c.State = StateFailed
			c.Details = append(c.Details, fmt.Sprintf("%s  lockfile cannot be read: %v", name, err))
			continue
		}
		if lock == nil {
			// A machine with no lockfile has never been applied. That is
			// the unrecorded finding's business, not this one's.
			continue
		}
		// Only the components the machine's config asks for are checked. A
		// record for a component that is no longer managed is stale, and
		// reporting it as behind would ask for an update of something
		// nobody runs any more.
		m := d.Config.Machines[name]
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			c.State = StateFailed
			c.Details = append(c.Details, fmt.Sprintf("%s  %v", name, err))
			continue
		}
		for _, compName := range ordered {
			comp := d.Components[compName]
			if comp == nil {
				continue
			}
			rec, ok := lock.Components[compName]
			if !ok {
				continue
			}
			hashes := d.ComponentCodeHashes(comp)
			finding := behindFinding(name, comp, rec, hashes)
			if finding == nil {
				continue
			}
			behind++
			// A failure is not downgraded to drift. The lockfile of
			// another machine could not be read, so the fleet's state is
			// not fully known; reporting drift instead would let doctor
			// exit successfully over a fleet it could not read.
			if c.State != StateFailed {
				c.State = StateDrift
			}
			c.Details = append(c.Details, fmt.Sprintf("%s  %s", name, finding.Detail))
		}
	}
	if behind == 0 && c.State != StateFailed {
		return c, false
	}
	if behind > 0 && c.State != StateFailed {
		c.Summary = fmt.Sprintf("%d component(s) behind the kit", behind)
	} else if behind > 0 {
		c.Summary = fmt.Sprintf("%d component(s) behind the kit, and a lockfile could not be read", behind)
	} else {
		c.Summary = "lockfiles could not be read"
	}
	return c, true
}

func doctorTools(d *config.Doc, machines []string) Check {
	usedOrigins := map[string]bool{}
	usedClients := map[string]bool{}
	for _, name := range machines {
		m := d.Config.Machines[name]
		if m.Origin != nil {
			usedOrigins[d.Config.Origins[*m.Origin].Type] = true
		}
		for _, c := range m.Clients {
			usedClients[c] = true
		}
	}

	c := Check{Subject: "tools", State: StateOK}
	found := []string{}
	failed := 0
	fail := func(format string, args ...any) {
		c.State = StateFailed
		c.Details = append(c.Details, fmt.Sprintf(format, args...))
		failed++
	}

	for _, typ := range sortedKeysBool(usedOrigins) {
		p := d.Origins[typ]
		if p == nil {
			fail("origin %s: manifest missing", typ)
			continue
		}
		if p.CLI == "" || p.CLI == "none" {
			c.Details = append(c.Details, "origin "+typ+": self-contained")
			found = append(found, typ)
			continue
		}
		if path, err := exec.LookPath(p.CLI); err == nil {
			c.Details = append(c.Details, "origin "+typ+": "+path)
			found = append(found, p.CLI)
		} else {
			fail("origin %s: cli %s not on PATH", typ, p.CLI)
		}
	}
	for _, name := range sortedKeysBool(usedClients) {
		cl := d.Clients[name]
		if cl == nil {
			fail("client %s: manifest missing", name)
			continue
		}
		if cl.LocalBin == "" {
			c.Details = append(c.Details, "client "+name+": no local binary declared")
		} else if path, err := exec.LookPath(cl.LocalBin); err == nil {
			c.Details = append(c.Details, "client "+name+": "+path)
			found = append(found, cl.LocalBin)
		} else {
			fail("client %s: %s not on PATH", name, cl.LocalBin)
		}
		// The client's declared checks are the same ones apply runs, so
		// doctor reports what a link would refuse on. A warning is
		// reported but does not count as missing.
		//
		// These run for a client that declares no local binary too: a
		// client may declare only preflight checks, and skipping them
		// would make doctor pass what apply refuses.
		for _, f := range clientcheck.Check(cl) {
			if f.OK {
				c.Details = append(c.Details, "client "+name+" preflight "+f.ID+": "+f.Detail)
				continue
			}
			if f.Blocking() {
				fail("client %s preflight %s: %s", name, f.ID, f.Detail)
			} else {
				c.Details = append(c.Details, "client "+name+" preflight "+f.ID+" (warning): "+f.Detail)
			}
		}
		// Remote checks need the target, which doctor without --live
		// cannot reach. Say so, so a pass here is not read as a pass on
		// the target: apply and `status --live` run them there.
		remote := 0
		for _, p := range cl.Preflight {
			if p.Side == clientcheck.SideRemote {
				remote++
			}
		}
		if remote > 0 {
			c.Details = append(c.Details, fmt.Sprintf(
				"client %s: %d remote preflight check(s) run on the target (apply, status --live)", name, remote))
		}
	}

	if failed > 0 {
		c.Summary = fmt.Sprintf("%d of %d missing", failed, failed+len(found))
	} else {
		c.Summary = strings.Join(found, ", ")
	}
	return c
}

func doctorSecrets(d *config.Doc, machines []string) Check {
	required := map[string]bool{}
	for _, name := range machines {
		m := d.Config.Machines[name]
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			continue
		}
		for _, s := range requiredSecrets(d, m, ordered) {
			required[s] = true
		}
	}

	c := Check{Subject: "secrets", State: StateOK}
	names := sortedKeysBool(required)
	states := secretStates(d, names)
	missing := []string{}
	for _, s := range names {
		if states[s] != "set" {
			missing = append(missing, s)
		}
	}
	c.Summary = fmt.Sprintf("%d of %d resolvable", len(names)-len(missing), len(names))
	if len(missing) > 0 {
		c.State = StateFailed
		c.Details = append(c.Details, "missing: "+strings.Join(missing, ", "))
		c.Details = append(c.Details, "add the values to auth.json (secrets.<name>) or the secret's source")
	}
	return c
}

func doctorMachines(d *config.Doc, machines []string) Check {
	c := Check{Subject: "machines", State: StateOK}
	blocked := 0
	for _, name := range machines {
		m := d.Config.Machines[name]
		ordered, err := plan.OrderComponents(d, m.Components)
		if err != nil {
			c.State = StateFailed
			blocked++
			c.Details = append(c.Details, name+": "+err.Error())
			continue
		}
		states := secretStates(d, requiredSecrets(d, m, ordered))
		missing := []string{}
		for _, s := range sortedKeys(states) {
			if states[s] != "set" {
				missing = append(missing, s)
			}
		}
		if len(missing) > 0 {
			c.State = StateFailed
			blocked++
			c.Details = append(c.Details, fmt.Sprintf("%s  needs %s", name, strings.Join(missing, ", ")))
		}
	}
	if blocked > 0 {
		c.Summary = fmt.Sprintf("%d of %d blocked", blocked, len(machines))
	} else {
		c.Summary = fmt.Sprintf("%d ready", len(machines))
	}
	return c
}

func selectedMachines(d *config.Doc, host string) ([]string, error) {
	if host != "" {
		if _, ok := d.Config.Machines[host]; !ok {
			return nil, fmt.Errorf("no machine named %q", host)
		}
		return []string{host}, nil
	}
	return sortedKeys(d.Config.Machines), nil
}

// originKey is how a machine's origin reads in the table: type/instance,
// so two instabox accounts are distinguishable at a glance.
func originKey(d *config.Doc, m config.Machine) string {
	if m.Origin == nil {
		if m.Address != "" {
			return m.Address
		}
		return "none"
	}
	inst := d.Config.Origins[*m.Origin]
	key := inst.Type + "/" + *m.Origin
	if inst.IsAdopted() {
		key += " (adopted)"
	}
	return key
}

func runtimeOf(d *config.Doc, m config.Machine) string {
	if m.Runtime != "" {
		return m.Runtime
	}
	if d.Config.Kit.DefaultRuntime != "" {
		return d.Config.Kit.DefaultRuntime
	}
	return "bare"
}

func driftLine(f Drift) string {
	if f.Component == "(all)" {
		if f.Kind == DriftUnrecorded {
			return "never applied (no lockfile)"
		}
		return f.Detail
	}
	return f.Component + ": " + f.Detail
}

func requiredSecrets(d *config.Doc, m config.Machine, ordered []string) []string {
	set := map[string]bool{}
	for _, name := range m.Secrets {
		set[name] = true
	}
	for _, secretName := range m.SecretEnv {
		set[secretName] = true
	}
	for _, compName := range ordered {
		c := d.Components[compName]
		if c == nil {
			continue
		}
		for secretName := range c.SecretBindings {
			set[secretName] = true
		}
	}
	return sortedKeysBool(set)
}

// secretStates reports whether each registry secret resolves, without
// returning or printing the value.
func secretStates(d *config.Doc, names []string) map[string]string {
	out := map[string]string{}
	if len(names) == 0 {
		return out
	}
	auth, _ := loadAuth(d.Dir)
	for _, name := range names {
		reg, ok := d.Config.Secrets[name]
		if !ok {
			out[name] = "unregistered"
			continue
		}
		src := reg.Source
		if src == "" {
			src = "auth.json://secrets." + name
		}
		switch {
		case strings.HasPrefix(src, "auth.json://"):
			rest := strings.TrimPrefix(src, "auth.json://")
			parts := strings.SplitN(rest, ".", 2)
			if len(parts) != 2 || parts[0] != "secrets" {
				out[name] = "unsupported"
				continue
			}
			if auth != nil && strings.TrimSpace(auth.Secrets[parts[1]]) != "" {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		case strings.HasPrefix(src, "env://"):
			if strings.TrimSpace(os.Getenv(strings.TrimPrefix(src, "env://"))) != "" {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		case strings.HasPrefix(src, "file://"):
			path := strings.TrimPrefix(src, "file://")
			if st, err := os.Stat(path); err == nil && !st.IsDir() {
				out[name] = "set"
			} else {
				out[name] = "missing"
			}
		default:
			out[name] = "external"
		}
	}
	return out
}

type authFile struct {
	Secrets map[string]string         `json:"secrets"`
	Origins map[string]map[string]any `json:"origins"`
}

func loadAuth(dir string) (*authFile, error) {
	b, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		return nil, err
	}
	var a authFile
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}
	return &a, nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedKeysBool(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
