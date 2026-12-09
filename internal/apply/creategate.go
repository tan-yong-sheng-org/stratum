// Create pacing: the gate that serializes machine creation per origin
// provider type, and the record of a provider-imposed cooldown.
//
// Creating a machine is the only apply step an origin provider can see. It
// is also the only one providers police: seven accounts of one provider
// creating identical sandboxes at the same instant read as one fleet, and
// get locked as one. Component installs are invisible to the vendor, so they
// are never gated.
//
// The gate is a counting semaphore of flock'ed slot files, one set per
// provider type, so it holds across processes: two `stratum apply --host`
// runs at once still create at most [deploy].max_parallel_creates machines
// of the same provider at a time. Scoping by provider type rather than by
// account is deliberate: providers cap machines per account themselves
// (instabox: maxMachines), which already serializes one account, so the only
// parallelism a provider can observe is across accounts. That is exactly
// what the slot count limits.
//
// Unix only, like the rest of stratum's runtime assumptions (bash origin
// plugins, shell installers): syscall.Flock is the lock.
package apply

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
)

func createLockDir(d *config.Doc) string {
	return filepath.Join(d.Dir, "locks", "creates")
}

// identityGate holds the exclusive slot for one origin instance and
// machine name until release.
type identityGate struct {
	f *os.File
}

// acquireIdentity blocks until this run exclusively owns the
// check-and-create slot for (instance, machine). The provider gate is a
// semaphore and the exists check runs before it, so without this lock
// two applies for the same machine can both pass exists and both
// create. The lock key is a hash of the pair: machine names may carry
// characters that are unsafe in a filename, and the lock dir is shared.
func acquireIdentity(d *config.Doc, instance, machine string) (*identityGate, error) {
	sum := sha256.Sum256([]byte(instance + "\x00" + machine))
	dir := filepath.Join(createLockDir(d), "identities")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("identity lock dir: %w", err)
	}
	path := filepath.Join(dir, hex.EncodeToString(sum[:8])+".lock")
	for {
		f, ok, err := tryLockSlot(path)
		if err != nil {
			return nil, err
		}
		if ok {
			return &identityGate{f: f}, nil
		}
		time.Sleep(2 * time.Second)
	}
}

func (g *identityGate) release() {
	unlockSlot(g.f)
}

// createGate holds the slot this apply run owns until release.
type createGate struct {
	f *os.File
}

// acquireCreate blocks until this run owns a create slot for providerType.
func acquireCreate(d *config.Doc, providerType string) (*createGate, error) {
	slots := d.Config.Deploy.ParallelCreates()
	spacing, err := d.Config.Deploy.Spacing()
	if err != nil {
		return nil, err
	}
	dir := createLockDir(d)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create slot dir: %w", err)
	}

	waited := false
	for {
		for i := 0; i < slots; i++ {
			f, ok, err := tryLockSlot(filepath.Join(dir, fmt.Sprintf("%s.%d.lock", providerType, i)))
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			// Hold the slot while waiting out the spacing, so creates stay
			// spaced even when several slots are free at once.
			if err := waitSpacing(dir, providerType, spacing); err != nil {
				unlockSlot(f)
				return nil, err
			}
			return &createGate{f: f}, nil
		}
		if !waited {
			fmt.Printf("[wait] waiting for a create slot on %s (max %d at once)\n", providerType, slots)
			waited = true
		}
		time.Sleep(2 * time.Second)
	}
}

// release frees the slot. Safe to call more than once.
func (g *createGate) release() {
	if g == nil || g.f == nil {
		return
	}
	unlockSlot(g.f)
	g.f = nil
}

func unlockSlot(f *os.File) {
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = f.Close()
}

func tryLockSlot(path string) (*os.File, bool, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, false, fmt.Errorf("create slot %s: %w", path, err)
	}
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		return f, true, nil
	}
	_ = f.Close()
	if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("create slot %s: %w", path, err)
}

// waitSpacing sleeps until the provider's last create is at least spacing
// old, then stamps this one. The read-modify-write runs under its own lock
// so two slots cannot both see a stale timestamp.
func waitSpacing(dir, providerType string, spacing time.Duration) error {
	if spacing <= 0 {
		return nil
	}
	guard, ok, err := tryLockSlot(filepath.Join(dir, providerType+".spacing.lock"))
	if err != nil {
		return err
	}
	if !ok {
		// Another create is stamping right now; that create counts as the
		// spacing boundary, so waiting the full interval is correct enough.
		guard = nil
	}
	defer func() {
		if guard != nil {
			unlockSlot(guard)
		}
	}()

	stampPath := filepath.Join(dir, providerType+".last")
	last := readStamp(stampPath)
	if !last.IsZero() {
		if gap := spacing - time.Since(last); gap > 0 {
			fmt.Printf("[wait] create_interval %s on %s: sleeping %s\n", spacing, providerType, gap.Round(100*time.Millisecond))
			time.Sleep(gap)
		}
	}
	return writeStamp(stampPath, time.Now())
}

func readStamp(path string) time.Time {
	b, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}
	}
	ns, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.Unix(0, ns)
}

func writeStamp(path string, at time.Time) error {
	if err := os.WriteFile(path, []byte(strconv.FormatInt(at.UnixNano(), 10)+"\n"), 0o644); err != nil {
		return fmt.Errorf("create spacing stamp: %w", err)
	}
	return nil
}

// --- provider cooldowns ---------------------------------------------------
//
// A cooldown is the provider saying "not until T". Recording it locally turns
// a repeat that cannot succeed into a clear message, instead of another
// doomed create that looks like hammering.
//
// The record itself lives in the cooldown package, so that the read-only
// verbs can show the operator a machine that is cooling down without
// knowing anything about apply.

// cooldownDir is where the cooldown records live.
func cooldownDir(d *config.Doc) string {
	return cooldownstate.Dir(d.Dir)
}

// cooldownPath is the record path for one origin instance.
func cooldownPath(d *config.Doc, instance string) string {
	return cooldownstate.Path(d.Dir, instance)
}

// activeCooldown returns the cooldown still in force for an instance, if any.
func activeCooldown(d *config.Doc, instance string, now time.Time) (cooldownstate.Record, time.Time, bool) {
	return cooldownstate.Active(d.Dir, instance, now)
}

func recordCooldown(d *config.Doc, instance, reason string, until time.Time) error {
	return cooldownstate.Save(d.Dir, instance, reason, until)
}

func clearCooldown(d *config.Doc, instance string) {
	cooldownstate.Clear(d.Dir, instance)
}

// cooldownMarkers are the provider error codes that mean "locked, retry after
// T" rather than "your config is wrong".
var cooldownMarkers = []string{"machine_cooldown", "abuse_lockstep", "lockstep_guard"}

var (
	retrySecondsRe = regexp.MustCompile(`(?i)retry_?after_?seconds["'\s:=]+(\d+)`)
	untilRe        = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z)`)
	// cooldownLineRe is the marker line an origin plugin prints when it
	// knows the failure is a cooldown and not a plain error: the retry
	// count and the wake time. It is the plugin's structured answer, so
	// the kit does not have to read the provider's JSON to learn when to
	// come back.
	//
	// The separators are [ \t], never \s: \s matches a newline, and a
	// marker whose fields straddle two lines is not a marker. The wake
	// field is optional: a plugin that knows only the retry count still
	// says so. STRATUM_INSTANCE_COOLDOWN is the account-scoped form: an
	// idle sandbox cools one machine, an abuse lock cools the account.
	cooldownLineRe = regexp.MustCompile(`(?m)^[ \t]*STRATUM_(INSTANCE_)?COOLDOWN[ \t]+(\d+)(?:[ \t]+(\S+))?[ \t]*\r?$`)
)

// parseCooldown recognizes a provider cooldown in a failed create's output
// and returns when retrying is allowed.
func parseCooldown(out string, now time.Time) (time.Time, bool) {
	low := strings.ToLower(out)
	marked := false
	for _, m := range cooldownMarkers {
		if strings.Contains(low, m) {
			marked = true
			break
		}
	}
	if !marked {
		return time.Time{}, false
	}
	if m := retrySecondsRe.FindStringSubmatch(out); m != nil {
		if secs, err := strconv.Atoi(m[1]); err == nil && secs > 0 {
			return now.Add(time.Duration(secs) * time.Second), true
		}
	}
	if m := untilRe.FindStringSubmatch(out); m != nil {
		if at, err := time.Parse(time.RFC3339, m[1]); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}

// parseCooldownMarker reads the STRATUM_COOLDOWN line an origin plugin
// prints. It returns the wake time the plugin named, the scope the
// marker declares, and falls back to the retry count when the plugin
// named only that.
//
// A plugin that prints the marker has already decided this is a cooldown,
// so the marker alone is enough: the kit does not look for a provider
// error code in the same output.
//
// The scope is "instance" for STRATUM_INSTANCE_COOLDOWN (the account is
// locked) and "machine" for STRATUM_COOLDOWN (one sandbox is asleep).
func parseCooldownMarker(out string, now time.Time) (time.Time, string, bool) {
	// A shell that prints the marker with `echo "...\t..."` writes a
	// literal backslash-t instead of a tab. The kit reads what a plugin
	// actually prints, so the escape is folded to a real tab first.
	out = strings.ReplaceAll(out, `\t`, "\t")
	m := cooldownLineRe.FindStringSubmatch(out)
	if m == nil {
		return time.Time{}, "", false
	}
	scope := "machine"
	if m[1] != "" {
		scope = "instance"
	}
	if m[3] != "" {
		if at, err := time.Parse(time.RFC3339, m[3]); err == nil {
			return at, scope, true
		}
	}
	if secs, err := strconv.Atoi(m[2]); err == nil && secs > 0 {
		return now.Add(time.Duration(secs) * time.Second), scope, true
	}
	return time.Time{}, "", false
}

// cooldownWakeTime is the wake time a failed create names: the plugin's
// marker first, which is the structured answer, then the provider's own
// error text for origins that predate the marker.
//
// The scope comes with it, because the two are different facts: one
// sandbox asleep is a machine cooldown, a locked account is an instance
// cooldown, and writing the second where the first belongs locks every
// machine on the account.
func cooldownWakeTime(out string, now time.Time) (time.Time, string, bool) {
	if at, scope, ok := parseCooldownMarker(out, now); ok {
		return at, scope, true
	}
	if at, ok := parseCooldown(out, now); ok {
		return at, cooldownScopeOf(out), true
	}
	return time.Time{}, "", false
}

// cooldownMessage is what an operator sees when a create is skipped.
func cooldownMessage(d *config.Doc, instance string, at time.Time, reason string) string {
	msg := fmt.Sprintf("origin %s is cooling down creation until %s", instance, at.UTC().Format(time.RFC3339))
	if reason != "" {
		msg += ": " + reason
	}
	return msg + fmt.Sprintf("\n  the record is %s; delete it to try sooner", cooldownPath(d, instance))
}

// machineCooldownMessage is what an operator sees when a create is
// skipped because one machine on the origin is asleep. It names the
// machine, not the account: the account is fine.
func machineCooldownMessage(d *config.Doc, machine string, at time.Time, reason string) string {
	msg := fmt.Sprintf("machine %s is cooling down until %s", machine, at.UTC().Format(time.RFC3339))
	if reason != "" {
		msg += ": " + reason
	}
	return msg + fmt.Sprintf("\n  the record is %s; delete it to try sooner", cooldownstate.MachinePath(d.Dir, machine))
}
