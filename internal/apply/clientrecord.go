package apply

// The record of a link.
//
// A client that registers a link writes a record under the fleet's state
// directory; stratum writes a hash sidecar beside it. clientLinkCurrent
// decides whether the recorded link still matches the client config as
// merged now, which is what lets apply skip a link that is already
// current. clientLinked is the plain existence check.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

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
	return filepath.Join(d.ClientRecordDir(client), machine+".hash")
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

// clientRecordPath is the path of one client's link record for a machine.
func clientRecordPath(d *config.Doc, client, machine string) string {
	return filepath.Join(d.ClientRecordDir(client), machine+".json")
}

// clientLinkExpiry reads the deadline a link record carries, and whether
// one was there at all.
//
// The deadline is the one the client CLI reported when the link was made.
// The CLI renews a link's expiry when the link is used and reports the new
// date, so the recorded value is a snapshot: it can be stale, and it is
// stale in the safe direction - a link that was used after the record was
// written still shows an older, earlier deadline.
//
// A record with no deadline, or one whose deadline cannot be parsed, is
// NOT expired. The CLI did not say the link had a deadline, so stratum
// has no ground to call it dead; treating an unknown deadline as an
// expiry would re-link every client whose record predates this field.
func clientLinkExpiry(d *config.Doc, client, machine string) (time.Time, bool) {
	data, err := os.ReadFile(clientRecordPath(d, client, machine))
	if err != nil {
		return time.Time{}, false
	}
	var record struct {
		ExpiresAt    string `json:"expires_at"`
		ExpiresAtAlt string `json:"expiresAt"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return time.Time{}, false
	}
	raw := record.ExpiresAt
	if raw == "" {
		raw = record.ExpiresAtAlt
	}
	if raw == "" {
		return time.Time{}, false
	}
	deadline, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	return deadline, true
}

// clientLinkExpired says whether a recorded link is past the deadline its
// record carries.
//
// The comparison is against the recorded deadline, never against the age
// of the link: the CLI renews the expiry when the link is used, so a
// creation-time age check would declare a live, in-use link expired and
// re-mint a token for the whole fleet on every apply.
//
// A link with no recorded deadline is not expired. It is not known to be
// live either, but "not known to be dead" is not a reason to re-link.
func clientLinkExpired(d *config.Doc, client, machine string, now time.Time) bool {
	deadline, ok := clientLinkExpiry(d, client, machine)
	if !ok {
		return false
	}
	return now.After(deadline)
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
	// A link past the deadline its record carries is not current, even
	// when the config hash still matches. The hash says the link was
	// made from this config; it says nothing about whether the link
	// still works. Skipping here is what let an expired fleet keep
	// reporting "already linked" and never re-mint.
	if clientLinkExpired(d, client, machine, time.Now()) {
		return false
	}
	dir := d.ClientRecordDir(client)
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

// recordClientLink stores the config hash of the link that was just made.
// It reports whether the hash was persisted.
//
// A record without its hash cannot prove the link matches the config, and
// the skip would adopt it as a baseline it cannot verify. So a failed
// hash write removes the record too: the next apply re-links instead of
// skipping on an unverifiable record.
func recordClientLink(d *config.Doc, client, machine, configHash string) bool {
	// The record directory is named after the resolved record segment,
	// which is always a plain name; validate that segment, not the raw
	// key, so namespaced clients like user/t3 are not rejected.
	segment := d.ClientRecordSegment(client)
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
	// The record directory is named after the resolved record segment,
	// which is always a plain name; validate that segment, not the raw
	// key, so namespaced clients like user/t3 are not rejected.
	segment := d.ClientRecordSegment(client)
	if !recordSafeName(segment) || !recordSafeName(machine) {
		return false
	}
	// The record directory itself must be a real directory: a symlink
	// there would let anything outside the state dir decide whether
	// apply skips a link, and the sweep refuses to delete through it.
	if info, err := os.Lstat(d.ClientRecordDir(client)); err != nil {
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
