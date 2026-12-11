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
	client string
	access string
	reqs   []clientLinkRequest
}

// clientLinker collects fresh client links across the fleet and runs them
// in one batch per client and access level at the end of the run.
type clientLinker struct {
	d      *config.Doc
	groups map[string]*clientLinkGroup
	order  []string
}

func newClientLinker(d *config.Doc) *clientLinker {
	return &clientLinker{d: d, groups: map[string]*clientLinkGroup{}}
}

// add records one machine's fresh link for the batch. remoteOut is the
// remote link script's output; its pairing line is `<url>\t<token>\t<expires>`.
func (l *clientLinker) add(client, machine, access, label, linkHash, remoteOut string) error {
	url, token, ok := linkPairing(remoteOut)
	if !ok {
		return fmt.Errorf("client %s on %s: remote link produced no pairing line", client, machine)
	}
	key := client + "\x00" + access
	g := l.groups[key]
	if g == nil {
		g = &clientLinkGroup{client: client, access: access}
		l.groups[key] = g
		l.order = append(l.order, key)
	}
	g.reqs = append(g.reqs, clientLinkRequest{
		machine: machine, label: label, url: url, token: token, linkHash: linkHash,
	})
	return nil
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
			return "", "", false
		}
		url, token := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1])
		if url == "" || token == "" {
			return "", "", false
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
	for _, key := range l.order {
		if err := l.runGroup(l.groups[key]); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "\n"))
	}
	return nil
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
