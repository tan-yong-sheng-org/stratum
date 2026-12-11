package apply

// Linking a fleet of machines into a local app in one call.
//
// applyClient links one machine at a time through the client's link.sh.
// When the client ships a link_batch script, a FRESH link (no record yet)
// is not run immediately: it is collected here and the whole group is
// linked at the end of the run by one `t3 environment link --from` call.
// A machine that already has a record re-links through link.sh, so the
// single path still refreshes access and expiry the way it always has.
// --force always takes the single path.

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// clientLinkRequest is one machine's half of a batch link: the pairing
// line remote-link.sh minted, plus what the local side needs to record it.
type clientLinkRequest struct {
	machine  string
	label    string
	url      string
	token    string
	linkHash string
}

// clientLinkGroup is every machine that links one client at one access
// level: the batch script takes the access once for the whole group.
type clientLinkGroup struct {
	client  string
	access  string
	ttl     string
	firstAt time.Time
	reqs    []clientLinkRequest
}

// clientLinker collects fresh client links across the fleet and runs them
// in one batch per client and access level at the end of the run.
type clientLinker struct {
	d      *config.Doc
	groups map[string]*clientLinkGroup
	order  []string
	// errs collects errors from groups flushed early for token expiry, so
	// one failed early flush does not abort the fleet or drop the machine
	// being added; flush reports them at the end of the run.
	errs []string
}

func newClientLinker(d *config.Doc) *clientLinker {
	return &clientLinker{d: d, groups: map[string]*clientLinkGroup{}}
}

// add records one machine's fresh link for the batch. remoteOut is the
// remote link script's output; its pairing line is `<url>\t<token>\t<expires>`.
// ttl is the pairing token's lifetime, used to flush a group before its
// tokens expire on a long fleet.
func (l *clientLinker) add(client, machine, access, label, linkHash, ttl, remoteOut string) error {
	url, token, ok := linkPairing(remoteOut)
	if !ok {
		return fmt.Errorf("client %s on %s: remote link produced no pairing line", client, machine)
	}
	key := client + "\x00" + access
	g := l.groups[key]
	if g != nil && time.Since(g.firstAt) > batchLinkMaxAge(g.ttl) {
		// The group's pairing tokens are about to expire: link what it has
		// collected now rather than adding a fresh token to a group whose
		// oldest token is already dead. A failed early flush is recorded,
		// not returned: the current machine's request must still be
		// collected and the fleet must keep running.
		if err := l.flushGroup(key); err != nil {
			l.errs = append(l.errs, err.Error())
		}
		g = nil
	}
	if g == nil {
		g = &clientLinkGroup{client: client, access: access, ttl: ttl, firstAt: time.Now()}
		l.groups[key] = g
		l.order = append(l.order, key)
	}
	g.reqs = append(g.reqs, clientLinkRequest{
		machine: machine, label: label, url: url, token: token, linkHash: linkHash,
	})
	return nil
}

// batchLinkMaxAge is how long a group may collect before it is flushed, so
// the pairing tokens it holds do not expire before the batch link runs. It
// keeps three quarters of the token TTL as headroom for the link itself.
func batchLinkMaxAge(ttl string) time.Duration {
	d, err := time.ParseDuration(ttl)
	if err != nil || d <= 0 {
		d = 15 * time.Minute
	}
	age := d * 3 / 4
	if age < time.Minute {
		age = time.Minute
	}
	return age
}

// linkPairing reads the pairing line of a remote link script's output as
// `<url>\t<token>\t<expires>` and returns the url and token. Blank lines
// before it are skipped; the expires field is not needed here.
func linkPairing(out string) (string, string, bool) {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			// A notice line (the remote script prints SERVE_STATE before
			// the pairing line) is not the pairing line; keep scanning.
			continue
		}
		url, token := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1])
		if url == "" || token == "" {
			continue
		}
		return url, token, true
	}
	return "", "", false
}

// flush links every collected group and records each machine's link. It
// reports every machine that did not link, so one bad pairing line does
// not hide the machines that linked.
func (l *clientLinker) flush() error {
	var errs []string
	errs = append(errs, l.errs...)
	for _, key := range append([]string(nil), l.order...) {
		if err := l.flushGroup(key); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
}

// flushGroup links one group and drops it from the pending set, so a group
// flushed early for token expiry is not linked again by flush.
func (l *clientLinker) flushGroup(key string) error {
	g := l.groups[key]
	if g == nil {
		return nil
	}
	delete(l.groups, key)
	for i, k := range l.order {
		if k == key {
			l.order = append(l.order[:i], l.order[i+1:]...)
			break
		}
	}
	return l.runGroup(g)
}

// runGroup links one client at one access level: it writes the batch file,
// runs the client's link_batch script once, then records each machine the
// script reported linked.
func (l *clientLinker) runGroup(g *clientLinkGroup) error {
	c := l.d.Clients[g.client]
	if c == nil {
		return fmt.Errorf("client %q is not loaded", g.client)
	}
	batchPath := filepath.Join(l.d.PluginDir("clients", g.client), c.Scripts.LinkBatch)

	// The pairing tokens are secrets: they go to the script on stdin, not
	// through a file on disk. The script reads `-` as stdin.
	var batch strings.Builder
	for _, r := range g.reqs {
		fmt.Fprintf(&batch, "%s\t%s\t%s\t%s\n", r.machine, r.url, r.token, r.label)
	}

	cmd := exec.Command("bash", batchPath, g.access, "-")
	cmd.Stdin = strings.NewReader(batch.String())
	cmd.Env = append(os.Environ(),
		"STRATUM_STATE_DIR="+l.d.Dir,
		"STRATUM_CLIENT_RECORD_DIR="+l.d.ClientRecordDir(g.client),
	)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	if stderr.Len() > 0 {
		fmt.Fprint(os.Stderr, stderr.String())
	}

	// The script prints one verdict per machine on stdout:
	//   STRATUM_LINK_OK    <machine>
	//   STRATUM_LINK_FAIL  <machine> <reason>
	linked := map[string]bool{}
	reasons := map[string]string{}
	sawVerdict := false
	for _, line := range strings.Split(stdout.String(), "\n") {
		if rest, found := strings.CutPrefix(line, "STRATUM_LINK_OK\t"); found {
			linked[strings.TrimSpace(rest)] = true
			sawVerdict = true
		} else if rest, found := strings.CutPrefix(line, "STRATUM_LINK_FAIL\t"); found {
			parts := strings.SplitN(rest, "\t", 2)
			reason := ""
			if len(parts) == 2 {
				reason = strings.TrimSpace(parts[1])
			}
			reasons[strings.TrimSpace(parts[0])] = reason
			sawVerdict = true
		}
	}

	// A script that died before printing any verdict (no local CLI, a bad
	// batch file) fails the whole group at once; the per-machine reasons
	// below cannot say more than the script's own stderr already did.
	if !sawVerdict {
		if runErr != nil {
			return fmt.Errorf("client %s: batch link: %v", g.client, runErr)
		}
		return fmt.Errorf("client %s: batch link produced no verdicts", g.client)
	}

	var errs []string
	for _, r := range g.reqs {
		if linked[r.machine] {
			_ = recordClientLink(l.d, g.client, r.machine, r.linkHash)
			fmt.Printf("[ok] client %s linked\n", g.client)
			continue
		}
		reason := reasons[r.machine]
		if reason == "" {
			reason = "no verdict from the batch link"
		}
		errs = append(errs, fmt.Sprintf("client %s on %s: %s", g.client, r.machine, reason))
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
}
