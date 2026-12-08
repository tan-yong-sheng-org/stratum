package apply

// Sweeping link records.
//
// A created machine is a new host and a deleted one is gone, so the records
// and sidecars of a host are removed with it. A sweep that cannot finish
// leaves a pending marker, so the next apply retries it instead of
// forgetting that it is owed.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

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
