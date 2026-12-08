package apply

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/pelletier/go-toml/v2"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

// applyClient links one machine into a local app: it runs the client's
// remote_link script on the target through the origin, then pipes the
// pairing line into the local link.sh on the control plane.
//
// A client that recorded a successful link for this machine is skipped,
// the same way an unchanged component is: linking is idempotent in
// intent, and re-linking mints a fresh pairing token and drives the
// local CLI for nothing. The record lives at
// client-links/<client>/<machine>.json in the state dir; the client's
// link script writes it only after the link is confirmed registered,
// and its unlink script removes it. --force re-links regardless. A link
// made or removed outside stratum is the documented blind spot.
func applyClient(mc *ctx, name string, runDir string, force bool) error {
	c := mc.d.Clients[name]
	if c == nil {
		return fmt.Errorf("client %q is not loaded", name)
	}
	merged, err := clientConfig(mc.d, mc.m, c)
	if err != nil {
		return err
	}

	localDir := mc.d.PluginDir("clients", name)

	// The link depends on values resolved from the origin, not only on
	// the client config: the public URL (explicit or derived from the
	// origin's url verb) and the SSH config the origin hands out. A
	// rotated URL or key leaves the config hash unchanged, so they are
	// resolved here and folded into the compared hash. Otherwise a
	// changed origin URL would keep the old pairing.
	publicURL := configString(merged, "public_url", "")
	if publicURL == "" {
		publicURL = clientPortURL(mc, configString(merged, "port", ""))
	}
	sshConfig, err := clientSSHConfig(mc)
	if err != nil {
		return err
	}
	// The link also depends on the client's own scripts: a plugin that
	// ships a new link.sh changes what the link does without changing
	// its TOML config. Without the scripts in the key, the changed
	// behaviour would not be applied until --force.
	scriptHash := clientScriptHash(localDir, c)
	linkHash := clientLinkHash(lockfile.ConfigHash(merged), publicURL, sshConfig, scriptHash)

	if !force && clientLinkCurrent(mc.d, name, mc.name, linkHash) {
		fmt.Printf("[skip] client %s already linked\n", name)
		return nil
	}

	remoteDir := runDir + "/clients/" + name
	if err := pushClient(mc, localDir, remoteDir); err != nil {
		return err
	}

	remoteScript := c.Scripts.RemoteLink
	if remoteScript == "" {
		remoteScript = "remote-link.sh"
	}
	localScript := c.Scripts.Link
	if localScript == "" {
		localScript = "link.sh"
	}

	ttl := configString(merged, "ttl", "15m")
	// A client that names no label gets one per machine. The label is
	// often the name the host is known by in the client's app, and that
	// name must be unique per host: a shared label means every link
	// replaces the previous one.
	label := configString(merged, "label", mc.name)
	access := configString(merged, "access", "full-access")

	remoteOut, code, err := mc.captureOutput(fmt.Sprintf("bash %s %s %s %s",
		shellQuote(remoteDir+"/"+remoteScript), shellQuote(ttl), shellQuote(label), shellQuote(publicURL)))
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("remote link exited %d: %s", code, strings.TrimSpace(remoteOut))
	}

	// Some clients link over SSH rather than a minted token (herdr's
	// `hc machine add`). The origin's ssh-config verb prints a Host block;
	// the client script parses the target and key material out of it. The
	// block was resolved before the skip check, so it is in the hash.
	linkPath := filepath.Join(localDir, localScript)
	// The fourth argument is the machine name. Clients that record what they
	// linked (t3's environment id, for example) key it by machine so the
	// unlink half can find it later. Clients that do not use it ignore it.
	cmd := exec.Command("bash", linkPath, access, label, sshConfig, mc.name)
	// The script needs to know where the fleet's state lives, because it
	// may write a file there that must outlive the script (hc runs the
	// --via command later, not now).
	cmd.Env = append(os.Environ(), "STRATUM_STATE_DIR="+mc.d.Dir)
	cmd.Stdin = strings.NewReader(remoteOut)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("local link %s: %v: %s", name, err, strings.TrimSpace(string(out)))
	}
	fmt.Print(string(out))
	if !strings.HasSuffix(string(out), "\n") {
		fmt.Println()
	}
	fmt.Printf("[ok] client %s linked\n", name)
	// The hash goes down after the link succeeded: it records which client
	// config produced this link, so a later apply knows whether the
	// recorded link still matches the config. A failed hash write leaves
	// no proof of the link; the warning is printed and the next apply
	// re-links.
	_ = recordClientLink(mc.d, name, mc.name, linkHash)
	return nil
}

// clientRecordDir is the directory a client's link records live in.
//
// The directory is named after the client's plugin directory, not after
// the key it is registered under in the kit. Those differ for a user
// plugin or a client from another source: the key is namespaced
// ("user/t3", "<source>/<name>") while the client's own script writes
// its records under its own name ("client-links/t3"). Using the key
// would look in a directory the script never creates, so the skip would
// never engage; and clearing would remove a directory that was never
// written while the real record survived.
func clientRecordDir(d *config.Doc, client string) string {
	segment := filepath.Base(d.PluginDir("clients", client))
	if segment == "." || segment == string(filepath.Separator) || segment == "" {
		segment = client
	}
	return filepath.Join(d.Dir, "client-links", segment)
}

// clientHashPath is the path of the sidecar that records which client
// config produced the link record next to it.
//
// The link record itself is written by the client's own link script, so
// stratum cannot put a hash inside it. The sidecar is stratum's own
// file: after a successful link it stores the config hash of the merged
// client settings that produced the link. A later apply compares the
// hash and re-links when the settings changed - a different port,
// access level, label or public URL. Without it the skip would be
// existence-only and a changed pairing would never take effect.
func clientHashPath(d *config.Doc, client, machine string) string {
	return filepath.Join(clientRecordDir(d, client), machine+".hash")
}

// clientLinkCurrent reports whether the recorded link still matches the
// client config as merged now.
//
// A missing hash sidecar is not automatically a mismatch. It can mean the
// link was made before stratum kept hashes, and the config it was made
// with is not knowable - so the current config is adopted as the
// baseline and the sidecar written. Without that, the first apply after
// this change would re-link every client in the fleet, which fails
// against a client whose CLI is busy - exactly the failure this skip
// exists to remove.
//
// The two cases are told apart by a marker file. A record that predates
// hash tracking is adopted once and the marker is written. A record whose
// hash is missing for any other reason - the write after a successful
// link failed - does not adopt a baseline, because the recorded link may
// not match the config it never got to record. That record re-links.
//
// A sidecar that exists but differs is a real config change and
// re-links.
func clientLinkCurrent(d *config.Doc, client, machine string, configHash string) bool {
	if !clientLinked(d, client, machine) {
		return false
	}
	dir := clientRecordDir(d, client)
	path := filepath.Join(dir, machine+".hash")
	// The hash sidecar must be a regular file: a symlink there could
	// make a stale record look current, and the skip signal has to
	// fail closed the same way the record and marker checks do. Lstat
	// first, so a broken symlink is not mistaken for "no hash".
	haveHash := false
	var got []byte
	// Lstat first: a symlink - even a broken one - must fail closed
	// instead of being read as "no hash". A broken symlink read as
	// "no hash" would enter the adoption path, which writes the
	// marker and then removes the record it could not verify, so every
	// apply would delete the link record and re-link.
	if info, lerr := os.Lstat(path); lerr == nil {
		if !info.Mode().IsRegular() {
			return false
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return false
		}
		got = data
		haveHash = true
	} else if !os.IsNotExist(lerr) {
		return false
	}
	if !haveHash {
		marker := filepath.Join(dir, machine+".prehash")
		// Lstat, not Stat: a symlink - even a broken one - is a marker
		// someone left, and its presence must fail closed.
		if _, err := os.Lstat(marker); err == nil {
			// Already adopted once. The sidecar is missing for another
			// reason, so the link cannot be shown to match the config.
			return false
		} else if !os.IsNotExist(err) {
			// The marker's state is unknown; do not adopt a baseline.
			return false
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false
		}
		if err := writeMarkerFile(marker, "adopted\n"); err != nil {
			return false
		}
		if !recordClientLink(d, client, machine, configHash) {
			// The hash could not be persisted, so the link cannot be
			// shown to match the config. Link now rather than skip on
			// an unverifiable baseline.
			return false
		}
		return true
	}
	return strings.TrimSpace(string(got)) == configHash
}

// recordClientLink stores the config hash of the link that was just made.
// It reports whether the hash was persisted.
//
// A record without its hash cannot prove the link matches the config, and
// the skip would adopt it as a baseline it cannot verify. So a failed
// hash write removes the record too: the next apply re-links instead of
// skipping on an unverifiable record.
func recordClientLink(d *config.Doc, client, machine, configHash string) bool {
	// The record directory is named after the resolved plugin segment,
	// which is always a plain name; validate that segment, not the raw
	// key, so namespaced clients like user/t3 are not rejected.
	segment := filepath.Base(clientRecordDir(d, client))
	if !recordSafeName(segment) || !recordSafeName(machine) {
		fmt.Printf("[warn] client %q / machine %q does not resolve to a plain record name; link record not written\n", client, machine)
		return false
	}
	path := clientHashPath(d, client, machine)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Printf("[warn] could not create client link record dir: %v\n", err)
		return false
	}
	var oerr error
	if info, lerr := os.Lstat(path); lerr == nil && !info.Mode().IsRegular() {
		// A symlink (or a directory) at the hash path: refuse to write
		// through it, the same way the read side refuses to trust it.
		oerr = fmt.Errorf("not a regular file")
	} else if lerr != nil && !os.IsNotExist(lerr) {
		oerr = lerr
	} else {
		f, ferr := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o600)
		if ferr == nil {
			_, ferr = f.WriteString(configHash + "\n")
			if cerr := f.Close(); ferr == nil {
				ferr = cerr
			}
		}
		oerr = ferr
	}
	if oerr != nil {
		fmt.Printf("[warn] could not write client link hash %s: %v\n", path, oerr)
		// The record cannot prove its link matches the config. Remove
		// it; when it cannot be removed, leave the adoption marker so
		// the next apply re-links instead of adopting a baseline the
		// link never recorded. When even the marker cannot be written,
		// try the removal once more: a record that survives without a
		// marker is eligible for adoption.
		marker := filepath.Join(filepath.Dir(path), machine+".prehash")
		if rerr := os.Remove(clientRecordPath(d, client, machine)); rerr != nil && !os.IsNotExist(rerr) {
			if werr := writeMarkerFile(marker, "unverified\n"); werr != nil {
				fmt.Printf("[warn] could not mark unverified client link %s: %v\n", marker, werr)
				if rerr2 := os.Remove(clientRecordPath(d, client, machine)); rerr2 != nil && !os.IsNotExist(rerr2) {
					fmt.Printf("[warn] record %s survives without a hash or marker and may be adopted as a baseline\n", clientRecordPath(d, client, machine))
				}
			}
		}
		return false
	}
	return true
}

// writeMarkerFile writes a marker sidecar without following a symlink at
// the path. A marker planted as a symlink would redirect the write
// outside the state dir, so a non-regular path is a failed write.
func writeMarkerFile(path, content string) error {
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// clientLinked reports whether the client plugin recorded a link for this
// machine: client-links/<client>/<machine>.json under the state dir. The
// record is the idempotence signal apply uses to skip re-linking; its
// absence means either never linked or linked before the record existed,
// and both cases link again.
//
// The record is a regular file, not a directory or a symlink: a symlink
// there would let anything outside the state dir decide whether apply
// skips a link. It must also be parseable JSON: a partial write from a
// link that died mid-record is not proof of a link, and treating it as
// one would skip the re-link that would have finished the job.
func clientLinked(d *config.Doc, client, machine string) bool {
	// The record directory is named after the resolved plugin segment
	// (filepath.Base of the plugin dir), which is always a plain name;
	// validate that segment, not the raw key, so namespaced clients
	// like user/t3 are not rejected.
	segment := filepath.Base(clientRecordDir(d, client))
	if !recordSafeName(segment) || !recordSafeName(machine) {
		return false
	}
	// The record directory itself must be a real directory: a symlink
	// there would let anything outside the state dir decide whether
	// apply skips a link, and the sweep refuses to delete through it.
	if info, err := os.Lstat(clientRecordDir(d, client)); err != nil {
		return false
	} else if !info.IsDir() {
		return false
	}
	path := clientRecordPath(d, client, machine)
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	if !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	// Any JSON value passes json.Valid, including null and strings;
	// the clients write objects with identifying fields, so require a
	// non-empty object. An empty or stray value is not a link record.
	var record map[string]json.RawMessage
	if err := json.Unmarshal(data, &record); err != nil {
		return false
	}
	return len(record) > 0
}

// recordSafeName reports whether name can be used as a file name under
// client-links/<client>/: a plain name with no path separators and no
// "." or ".." component, the same rule the client unlink scripts apply.
func recordSafeName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	return !strings.ContainsAny(name, `/\`)
}

// clientRecordPath is the path of one client's link record for a machine.
func clientRecordPath(d *config.Doc, client, machine string) string {
	return filepath.Join(clientRecordDir(d, client), machine+".json")
}

// invalidateClientLinks drops the hash sidecars of a machine's link
// records without deleting the records themselves. A recreated machine
// is a new host: every recorded link describes the host that is gone,
// so no record may keep apply from linking again. The records are kept
// because they carry the recovery data for a link whose unlink failed
// on the old host, and that is still worth having. Only the skip signal
// goes; the marker stops clientLinkCurrent from adopting the removed
// sidecar as a fresh baseline.
//
// A sidecar that cannot be removed takes its record with it: with the
// stale hash still present, clientLinkCurrent would report the link as
// current and skip it on the new host. The marker is written first, so
// even that fallback cannot be adopted as a baseline.
func invalidateClientLinks(d *config.Doc, machine string) error {
	if !recordSafeName(machine) {
		return fmt.Errorf("machine %q is not a plain name; client link records not invalidated", machine)
	}
	root := filepath.Join(d.Dir, "client-links")
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("list client link records: %w", err)
	}
	var errs []error
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		// The marker goes first: if the hash removal fails and the
		// record has to go too, the marker must already be there.
		if err := writeMarkerFile(filepath.Join(dir, machine+".prehash"), "invalidated\n"); err != nil {
			errs = append(errs, fmt.Errorf("write link marker in %s: %w", dir, err))
			continue
		}
		path := filepath.Join(dir, machine+".hash")
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			if rerr := os.Remove(filepath.Join(dir, machine+".json")); rerr != nil && !os.IsNotExist(rerr) {
				errs = append(errs, fmt.Errorf("remove link hash %s: %w (record removal also failed: %v)", path, err, rerr))
			}
		}
	}
	return errors.Join(errs...)
}

// clearSweepPending drops a machine's sweep-pending marker. It is used
// when the sweep it asked for is no longer wanted: invalidating every
// record on a recreated host covers it, and leaving the marker would
// make the next apply delete the records the recreate preserved.
func clearSweepPending(d *config.Doc, machine string) error {
	if !recordSafeName(machine) {
		return fmt.Errorf("machine %q is not a plain name; sweep marker not cleared", machine)
	}
	if err := os.Remove(sweepPendingPath(d, machine)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clear sweep-pending marker: %w", err)
	}
	return nil
}

// sweepClientRecords clears a machine's link records and, when the
// clear fails, leaves a sentinel so the next apply retries it. A create
// that succeeds and then fails to clear leaves the machine existing with
// stale records; without the sentinel the retry sees created == false
// and never sweeps again, so a surviving record would skip the link to
// the new host.
//
// keep names clients whose records must survive: a client whose unlink
// failed still holds a live link, and its record carries the recovery
// data the unlink script deliberately preserved.
func sweepClientRecords(d *config.Doc, machine string, keep ...string) error {
	// The sentinel is a file named after the machine too; refuse unsafe
	// names before either half runs.
	if !recordSafeName(machine) {
		return fmt.Errorf("machine %q is not a plain name; client link records not cleared", machine)
	}
	if err := clearClientRecords(d, machine, keep...); err != nil {
		pending := sweepPendingPath(d, machine)
		if merr := os.MkdirAll(filepath.Dir(pending), 0o755); merr != nil {
			return fmt.Errorf("%w (and could not create the sweep-pending dir: %v)", err, merr)
		}
		// The sentinel remembers the clients to keep, so a later retry
		// does not delete what the failed unlink preserved.
		if werr := writeMarkerFile(pending, strings.Join(keep, "\n")+"\n"); werr != nil {
			// No durable retry signal: take the records down directly
			// so nothing stale stays eligible for the skip, and report
			// both failures.
			if rerr := clearClientRecords(d, machine, keep...); rerr != nil {
				return fmt.Errorf("%w (sweep-pending marker could not be written: %v; direct retry also failed: %v)", err, werr, rerr)
			}
			// The direct retry cleared everything, so the cleanup
			// succeeded. There is no retry signal to leave behind
			// either, so the sweep is done: reporting an error here
			// would fail an apply whose cleanup worked.
			return nil
		}
		return err
	}
	// The sentinel goes on success even when records were kept: its job
	// was to make the retry keep them, and the retry just did. The next
	// create sweeps with no keep list on purpose - a new host
	// invalidates every record, kept or not.
	if err := os.Remove(sweepPendingPath(d, machine)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("clear sweep-pending marker: %w", err)
	}
	return nil
}

// pendingSweepKeep reads the client names a pending sweep must preserve.
// An unreadable marker is an error: treating it as an empty list would
// delete the records the previous sweep deliberately kept.
func pendingSweepKeep(d *config.Doc, machine string) ([]string, error) {
	data, err := os.ReadFile(sweepPendingPath(d, machine))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read sweep-pending marker: %w", err)
	}
	var keep []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			keep = append(keep, line)
		}
	}
	return keep, nil
}

// sweepPendingPath is the sentinel file for a machine whose link-record
// sweep still owes a retry. It lives under locks/, not under
// client-links/: the locks dir is stratum's own and writable even when
// the record dir is not, so the retry signal survives the failure that
// caused it.
func sweepPendingPath(d *config.Doc, machine string) string {
	return filepath.Join(d.Dir, "locks", "client-sweeps", machine+".pending")
}

// clearClientRecords removes the link records of every client for a
// machine.
//
// A record that outlives the host it describes is worse than no record at
// all: apply would skip the link and report success while the client
// still points at a machine that no longer exists. The two moments a
// record goes stale are the two moments the host stops being the host the
// record was written for - a create (the machine is new, so the old link
// points at a different machine) and a delete (the machine is gone).
//
// The sweep covers every directory under client-links/, not only the
// clients the config currently names: a client removed from the config
// and later re-added would otherwise find its old record still there and
// skip the link against a host that no longer exists.
func clearClientRecords(d *config.Doc, machine string, keep ...string) error {
	if !recordSafeName(machine) {
		return fmt.Errorf("machine %q is not a plain name; client link records not cleared", machine)
	}
	kept := map[string]bool{}
	for _, k := range keep {
		kept[k] = true
	}
	root := filepath.Join(d.Dir, "client-links")
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("list client link records: %w", err)
	}
	var errs []error
	for _, e := range entries {
		// A symlinked record directory is skipped: the record lookup
		// refuses to follow it (clientLinked requires a real
		// directory), so no stale record can survive through it, and
		// deleting inside it would touch files outside the state dir.
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if kept[e.Name()] {
			// A client whose unlink failed: its record is the recovery
			// data for a link that may still be live.
			continue
		}
		for _, name := range []string{machine + ".json", machine + ".hash", machine + ".prehash"} {
			path := filepath.Join(dir, name)
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				errs = append(errs, fmt.Errorf("remove stale client link record %s: %w", path, err))
			}
		}
	}
	return errors.Join(errs...)
}

// clientScriptHash digests the client's link-side scripts. The link
// behaviour is in these files, so a plugin that ships a changed script
// has a different link even when its TOML config is unchanged.
//
// A script that cannot be read hashes as a fixed marker rather than
// as "nothing": the skip must not treat an unreadable script as a
// known state.
func clientScriptHash(dir string, c *config.ClientPlugin) string {
	// The same defaults applyClient falls back to: a client that omits
	// [scripts] still runs link.sh and remote-link.sh, so an edit to
	// either must change the hash. Hashing only declared names made an
	// edited default script invisible and apply skipped the re-link.
	link := c.Scripts.Link
	if link == "" {
		link = "link.sh"
	}
	remote := c.Scripts.RemoteLink
	if remote == "" {
		remote = "remote-link.sh"
	}
	names := []string{link, remote}
	h := sha256.New()
	for _, rel := range names {
		data, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			h.Write([]byte(rel + "\x00unreadable\x00"))
			continue
		}
		h.Write([]byte(rel + "\x00"))
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// clientSSHConfig asks the origin for an SSH config Host block for this
// machine. It returns the block text (HostName, User, Port, IdentityFile,
// CertificateFile, ...) or "" when the origin cannot provide one.
//
// The output is filtered to the SSH config itself. An origin wraps a
// vendor CLI, and that CLI may print notices of its own - an upgrade
// reminder, for example - on stdout. Those lines are not ssh_config
// directives, and ssh refuses a file that contains them ("bad
// configuration options"), so they are dropped here rather than at every
// consumer.
//
// The client script writes the block to a file under the fleet's state
// directory and points its CLI at it with `ssh -F`, so the key material
// never touches the user's ~/.ssh/config.
// originHasVerb reports whether the origin plugin declares verb. The
// kit refuses a verb that is absent rather than calling a script that
// will fail, and the client link path must honour the same contract:
// an origin without ssh-config has no SSH endpoint to hand out, so the
// link proceeds without one instead of aborting the apply.
func (mc *ctx) originHasVerb(verb string) bool {
	if mc.m.Origin == nil {
		return false
	}
	inst, ok := mc.d.Config.Origins[*mc.m.Origin]
	if !ok {
		return false
	}
	plugin := mc.d.Origins[inst.Type]
	if plugin == nil {
		return false
	}
	return hasVerb(plugin.Verbs, verb)
}

func clientSSHConfig(mc *ctx) (string, error) {
	if !mc.originHasVerb("ssh-config") {
		return "", nil
	}
	out, code, err := runCapture(mc.script, []string{"ssh-config", mc.name}, mc.env)
	if err != nil {
		return "", fmt.Errorf("resolve ssh config for %s: %w", mc.name, err)
	}
	if code != 0 {
		return "", fmt.Errorf("origin ssh-config for %s exited %d", mc.name, code)
	}
	block := sshConfigBlock(out)
	// The block must name a Host and a HostName to be usable.
	if !strings.Contains(block, "HostName") {
		return "", nil
	}
	return block, nil
}

// clientLinkHash folds the values a link depends on into the string the
// hash sidecar stores. The sidecar is a world-readable file next to the
// record, and the SSH config it would otherwise carry verbatim can
// contain key paths and user names, so only a digest is persisted.
func clientLinkHash(configHash, publicURL, sshConfig, scriptHash string) string {
	sum := sha256.Sum256([]byte(configHash + "\npublic_url=" + publicURL +
		"\nssh_config=" + sshConfig + "\nscripts=" + scriptHash))
	return hex.EncodeToString(sum[:])
}

// sshConfigBlock extracts the ssh_config directives from a blob of output.
//
// An ssh_config file is a sequence of directives and comments. A line that
// is neither a known directive nor a comment is not part of the config, so
// it is dropped. The Host line starts the block; everything after it that
// parses as a directive belongs to it.
func sshConfigBlock(out string) string {
	var kept []string
	inHost := false
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			// A comment is legal in ssh_config; keep it only inside the
			// block, so a banner from the CLI does not ride along.
			if inHost {
				kept = append(kept, trimmed)
			}
			continue
		}
		key, _, _ := strings.Cut(trimmed, " ")
		if !sshConfigDirectives[strings.ToLower(key)] {
			continue
		}
		if strings.EqualFold(key, "host") {
			// A second Host starts a new block; the kit only needs the
			// first one, so anything after it is dropped.
			if inHost {
				break
			}
			inHost = true
		}
		kept = append(kept, trimmed)
	}
	return strings.Join(kept, "\n")
}

// sshConfigDirectives are the ssh_config keywords the kit understands.
// A line whose first word is not one of these is not an ssh_config
// directive, whatever else it may be.
var sshConfigDirectives = map[string]bool{
	"host": true, "hostname": true, "user": true, "port": true,
	"identityfile": true, "certificatefile": true, "identitiesonly": true,
	"userknownhostsfile": true, "globalknownhostsfile": true,
	"stricthostkeychecking": true, "updatehostkeys": true,
	"proxycommand": true, "proxyjump": true, "identityagent": true,
	"forwardagent": true, "controlpath": true, "controlmaster": true,
	"batchmode": true, "connecttimeout": true, "serveraliveinterval": true,
	"compression": true, "cipher": true, "preferredauthentications": true,
	"pubkeyauthentication": true, "passwordauthentication": true,
	"kbdinteractiveauthentication": true, "hostkeyalgorithms": true,
	"canonicalizehostname": true, "canonicaldomains": true,
	"sendenv": true, "setenv": true, "localforward": true, "remoteforward": true,
	"dynamicforward": true, "requesttty": true, "sessiontype": true,
	"remotecommand": true, "loglevel": true, "logfacility": true,
	"hostbasedauthentication": true, "gssapiauthentication": true,
	"gssapikeyexchange": true, "gssapitrustdns": true, "gssapiclientidentity": true,
	"addkeystoagent": true, "ignoreunknown": true,
}

// clientPortURL asks the origin for the public URL of one published port
// (origins that implement the `url` verb, e.g. instabox). It returns ""
// when no port is configured or the origin cannot answer, leaving the
// remote script to fall back to its own discovery (tailscale).
func clientPortURL(mc *ctx, port string) string {
	if port == "" {
		return ""
	}
	out, code, err := runCapture(mc.script, []string{"url", mc.name, port}, mc.env)
	if err != nil || code != 0 {
		return ""
	}
	return strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
}

// captureOutput runs a remote command and returns stdout/stderr combined,
// the exit code, and any transport error.
func (c *ctx) captureOutput(cmd string) (string, int, error) {
	out, code, err := runCapture(c.script, []string{"exec", c.name, "--", "bash", "-c", cmd}, c.env)
	return out, code, err
}

func pushClient(mc *ctx, localDir, remoteDir string) error {
	entries, err := os.ReadDir(localDir)
	if err != nil {
		return err
	}
	if err := mc.mkdir([]string{remoteDir}); err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if err := mc.push(filepath.Join(localDir, e.Name()), remoteDir+"/"+e.Name()); err != nil {
			return fmt.Errorf("push client %s: %w", e.Name(), err)
		}
	}
	return nil
}

// clientConfig merges the manifest [config], clients/<name>/config.toml
// [config], and the machine's overrides for this client.
func clientConfig(d *config.Doc, m config.Machine, c *config.ClientPlugin) (map[string]any, error) {
	merged := map[string]any{}
	for k, v := range c.Config {
		merged[k] = v
	}

	path := filepath.Join(d.PluginDir("clients", c.Key()), "config.toml")
	if _, err := os.Stat(path); err == nil {
		var overlay struct {
			Config map[string]any `toml:"config"`
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if err := toml.Unmarshal(data, &overlay); err != nil {
			return nil, fmt.Errorf("clients/%s/config.toml: %w", c.Name, err)
		}
		for k, v := range overlay.Config {
			merged[k] = v
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	allowed := map[string]bool{}
	for _, k := range c.PerMachine {
		allowed[k] = true
	}
	for k, v := range m.Overrides[c.Name] {
		if !allowed[k] {
			return nil, fmt.Errorf("client %s override %q is not in per_machine", c.Name, k)
		}
		merged[k] = v
	}
	return merged, nil
}

func configString(m map[string]any, key, fallback string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
		return fmt.Sprint(v)
	}
	return fallback
}
