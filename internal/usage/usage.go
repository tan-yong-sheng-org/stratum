// Package usage tallies the origin verbs a fleet invoked.
//
// The tally lives under the config dir beside the lockfiles and carries no
// credential: it records counts and the origin instance name, nothing else.
// It exists so an operator, or a partner pricing an upkeep arrangement, can
// see how much of an origin was actually used.
package usage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

// Tally holds the invocation counts of one origin instance.
type Tally struct {
	Instance string         `json:"instance"`
	Verbs    map[string]int `json:"verbs"`
}

// Dir returns the directory the tallies live in.
func Dir(configDir string) string {
	return filepath.Join(configDir, "locks", "usage")
}

// Path returns the tally file of one origin instance.
//
// The instance name is hashed because origin instance names are free-form in
// the config schema and may carry characters that are unsafe in a filename.
func Path(configDir, instance string) string {
	sum := sha256.Sum256([]byte(instance))
	return filepath.Join(Dir(configDir), hex.EncodeToString(sum[:8])+".json")
}

// Count records one invocation of one origin verb.
func Count(configDir, instance, verb string) error {
	if instance == "" || verb == "" {
		return nil
	}
	dir := Dir(configDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := Path(configDir, instance)
	unlock, err := lock(path)
	if err != nil {
		return err
	}
	defer unlock()
	tally := read(path)
	tally.Instance = instance
	if tally.Verbs == nil {
		tally.Verbs = map[string]int{}
	}
	tally.Verbs[verb]++
	return save(dir, path, tally)
}

// Read returns the tally of every instance that has one, sorted by instance.
func Read(configDir string) ([]Tally, error) {
	dir := Dir(configDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	merged := map[string]*Tally{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		tally := read(filepath.Join(dir, e.Name()))
		if tally.Instance == "" {
			continue
		}
		if tally.Verbs == nil {
			tally.Verbs = map[string]int{}
		}
		cur, ok := merged[tally.Instance]
		if !ok {
			merged[tally.Instance] = &tally
			continue
		}
		for verb, n := range tally.Verbs {
			cur.Verbs[verb] += n
		}
	}
	out := make([]Tally, 0, len(merged))
	for _, t := range merged {
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instance < out[j].Instance })
	return out, nil
}

// read loads one tally file. A missing or corrupt file reads as zero counts:
// the tally is bookkeeping and must never fail the caller.
func read(path string) Tally {
	var t Tally
	data, err := os.ReadFile(path)
	if err != nil {
		return Tally{}
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return Tally{}
	}
	return t
}

// save writes the tally through a temp file and a rename, so a reader never
// sees a half-written tally. The temp file does not end in .json, so a
// leftover one is skipped by Read.
func save(dir, path string, t Tally) error {
	data, err := json.Marshal(t)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tally-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// lock takes an exclusive lock on the tally's sidecar lock file, so two
// concurrent applies cannot lose a count. Unix only, like the rest of
// stratum's runtime assumptions.
func lock(path string) (func(), error) {
	lockPath := strings.TrimSuffix(path, ".json") + ".lock"
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}
