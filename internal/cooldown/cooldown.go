// Package cooldown records a provider's "not until T" answer.
//
// A cooldown is not a failure: it is the provider saying that a machine
// cannot be reached or created for a while, usually because it has been
// idle on a free plan. The kit records it as state, so that a later run
// knows not to hammer the provider and can tell the operator when to come
// back.
//
// The record lives under the config directory, beside the lockfiles:
// cooldowns are state about the fleet, not plugin code, and they carry no
// credential.
//
// There are two scopes, because the providers do not agree on what a
// cooldown is about:
//
//   - An INSTANCE cooldown is the account being locked: too many creates,
//     one after another. It stops every machine on that account.
//
//   - A MACHINE cooldown is one sandbox being idle. The account is fine;
//     this machine sleeps until it wakes up.
//
// Mixing the two would say the wrong thing: an idle sandbox on a healthy
// account must not make the operator think the whole account is locked.
package cooldown

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// Record is one provider cooldown.
type Record struct {
	// RetryAt is when the provider says the machine may be retried.
	RetryAt string `toml:"retry_at"`
	// Reason is the provider's own wording, when it gave one.
	Reason string `toml:"reason"`
}

// Dir is the directory the cooldown records live in.
func Dir(configDir string) string {
	return filepath.Join(configDir, "locks", "cooldowns")
}

// machineDir is the directory the MACHINE cooldown records live in.
//
// It is a hidden subdirectory, so an origin instance that happens to be
// named "machines" cannot collide with a machine record.
func machineDir(configDir string) string {
	return filepath.Join(Dir(configDir), ".machines")
}

// Path is the INSTANCE record path for one origin instance.
func Path(configDir, instance string) string {
	return filepath.Join(Dir(configDir), instance+".toml")
}

// MachinePath is the MACHINE record path for one machine.
func MachinePath(configDir, machine string) string {
	return filepath.Join(machineDir(configDir), machine+".toml")
}

// Save writes an INSTANCE cooldown record: the account is locked until
// until.
//
// The write is atomic, so a crashed apply cannot leave a half-written
// record that reads as a cooldown with no wake time.
func Save(configDir, instance, reason string, until time.Time) error {
	return save(Path(configDir, instance), reason, until)
}

// SaveMachine writes a MACHINE cooldown record: this one machine is
// asleep until until.
func SaveMachine(configDir, machine, reason string, until time.Time) error {
	return save(MachinePath(configDir, machine), reason, until)
}

func save(path, reason string, until time.Time) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("cooldown dir: %w", err)
	}
	b, err := toml.Marshal(Record{
		RetryAt: until.UTC().Format(time.RFC3339),
		Reason:  reason,
	})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cooldown-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, path); err != nil {
		return err
	}
	return nil
}

// Clear removes the INSTANCE cooldown record for an origin instance.
func Clear(configDir, instance string) {
	_ = os.Remove(Path(configDir, instance))
}

// ClearMachine removes the MACHINE cooldown record for a machine.
func ClearMachine(configDir, machine string) {
	_ = os.Remove(MachinePath(configDir, machine))
}

// Active returns the INSTANCE cooldown still in force, if any.
//
// A record that cannot be read or parsed is not a cooldown: it is unknown,
// and unknown must never read as "the provider is asleep". The caller gets
// no cooldown and the record stays on disk for a human to look at.
func Active(configDir, instance string, now time.Time) (Record, time.Time, bool) {
	return active(Path(configDir, instance), now)
}

// ActiveMachine returns the MACHINE cooldown still in force, if any.
func ActiveMachine(configDir, machine string, now time.Time) (Record, time.Time, bool) {
	return active(MachinePath(configDir, machine), now)
}

func active(path string, now time.Time) (Record, time.Time, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Record{}, time.Time{}, false
	}
	var c Record
	if err := toml.Unmarshal(b, &c); err != nil {
		return Record{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, c.RetryAt)
	if err != nil {
		return Record{}, time.Time{}, false
	}
	if !at.After(now) {
		return Record{}, time.Time{}, false
	}
	return c, at, true
}

// Instance is one origin instance that is cooling down.
type Instance struct {
	// Instance is the origin instance.
	Instance string
	// Record is the recorded cooldown.
	Record Record
	// RetryAt is when the provider says it may be retried.
	RetryAt time.Time
}

// Machine is one machine that is cooling down.
type Machine struct {
	// Machine is the machine that is asleep.
	Machine string
	// Record is the recorded cooldown.
	Record Record
	// RetryAt is when the provider says it may be retried.
	RetryAt time.Time
}

// Instances returns every INSTANCE cooldown still in force.
//
// The instances are sorted, so a report is stable between runs.
func Instances(configDir string, now time.Time) []Instance {
	entries, err := os.ReadDir(Dir(configDir))
	if err != nil {
		return nil
	}
	var out []Instance
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".toml" {
			continue
		}
		instance := e.Name()[:len(e.Name())-len(".toml")]
		c, at, ok := Active(configDir, instance, now)
		if !ok {
			continue
		}
		out = append(out, Instance{Instance: instance, Record: c, RetryAt: at})
	}
	return out
}

// Machines returns every MACHINE cooldown still in force.
//
// The machines are sorted, so a report is stable between runs.
func Machines(configDir string, now time.Time) []Machine {
	entries, err := os.ReadDir(machineDir(configDir))
	if err != nil {
		return nil
	}
	var out []Machine
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".toml" {
			continue
		}
		name := e.Name()[:len(e.Name())-len(".toml")]
		c, at, ok := ActiveMachine(configDir, name, now)
		if !ok {
			continue
		}
		out = append(out, Machine{Machine: name, Record: c, RetryAt: at})
	}
	return out
}
