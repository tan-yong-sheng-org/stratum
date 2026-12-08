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

	"github.com/pelletier/go-toml/v2"

	"github.com/tan-yong-sheng/stratum/internal/config"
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

// cooldown is one provider-imposed pause on creating machines for an origin
// instance (an account).
type cooldown struct {
	RetryAt string `toml:"retry_at"`
	Reason  string `toml:"reason"`
}

func cooldownDir(d *config.Doc) string {
	return filepath.Join(d.Dir, "locks", "cooldowns")
}

func cooldownPath(d *config.Doc, instance string) string {
	return filepath.Join(cooldownDir(d), instance+".toml")
}

// activeCooldown returns the cooldown still in force for an instance, if any.
func activeCooldown(d *config.Doc, instance string, now time.Time) (cooldown, time.Time, bool) {
	b, err := os.ReadFile(cooldownPath(d, instance))
	if err != nil {
		return cooldown{}, time.Time{}, false
	}
	var c cooldown
	if err := toml.Unmarshal(b, &c); err != nil {
		return cooldown{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, c.RetryAt)
	if err != nil {
		return cooldown{}, time.Time{}, false
	}
	if !at.After(now) {
		return cooldown{}, time.Time{}, false
	}
	return c, at, true
}

func recordCooldown(d *config.Doc, instance, reason string, until time.Time) error {
	if err := os.MkdirAll(cooldownDir(d), 0o755); err != nil {
		return fmt.Errorf("cooldown dir: %w", err)
	}
	b, err := toml.Marshal(cooldown{RetryAt: until.UTC().Format(time.RFC3339), Reason: reason})
	if err != nil {
		return err
	}
	if err := os.WriteFile(cooldownPath(d, instance), b, 0o644); err != nil {
		return fmt.Errorf("cooldown record: %w", err)
	}
	return nil
}

func clearCooldown(d *config.Doc, instance string) {
	_ = os.Remove(cooldownPath(d, instance))
}

// cooldownMarkers are the provider error codes that mean "locked, retry after
// T" rather than "your config is wrong".
var cooldownMarkers = []string{"machine_cooldown", "abuse_lockstep", "lockstep_guard"}

var (
	retrySecondsRe = regexp.MustCompile(`(?i)retry_?after_?seconds["'\s:=]+(\d+)`)
	untilRe        = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z)`)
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

// cooldownMessage is what an operator sees when a create is skipped.
func cooldownMessage(d *config.Doc, instance string, at time.Time, reason string) string {
	msg := fmt.Sprintf("origin %s is cooling down creation until %s", instance, at.UTC().Format(time.RFC3339))
	if reason != "" {
		msg += ": " + reason
	}
	return msg + fmt.Sprintf("\n  the record is %s; delete it to try sooner", cooldownPath(d, instance))
}
