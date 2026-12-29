// The doctor verb: what the kit, the origins and the machines look
// like right now, and what is still owed.

package status

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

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
