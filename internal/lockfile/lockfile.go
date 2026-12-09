// Package lockfile records what Stratum actually applied to a machine.
//
// A lockfile is the difference between "I said to install pi" and "pi is
// installed". It is written after a successful apply, one file per machine,
// so that drift can be told apart from change:
//
//   - config drift: the manifest says one thing, the lockfile says another.
//     The operator changed the config; a re-apply would change the host.
//
//   - reality drift: the lockfile and the config agree, but the host does
//     not match what was applied. Something outside Stratum changed it.
//
// The lockfile lives in the config directory, not next to the plugin code:
// it is state about the fleet, and it is credential-free, but it is still
// fleet-scoped. See docs/adr/ADR-003-lockfile-per-machine.md.
package lockfile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// LockVersion is the lockfile format version. A reader that does not
// recognise it treats the lockfile as unknown rather than as a match.
const LockVersion = 1

// UnknownVersionError says a lockfile declares a format version this kit
// does not recognise.
//
// The lockfile records what the kit applied. A kit that cannot read the
// format cannot know what the records mean, so treating such a file as
// ordinary records would let the kit claim a fleet is up to date when it
// has no idea what the fleet runs. The file is left alone: a kit that
// understands the version can still read it.
type UnknownVersionError struct {
	// Path is the lockfile that could not be read.
	Path string
	// Version is the version the file declares.
	Version int
	// Known is the version this kit understands.
	Known int
}

func (e *UnknownVersionError) Error() string {
	return fmt.Sprintf("%s: lockfile version %d is not one this kit understands (%d)",
		e.Path, e.Version, e.Known)
}

// UnknownFormatError says a lockfile could not be decoded as this kit's
// lockfile format.
//
// The version check runs only after the TOML decodes, so a file whose
// shape changed under a compatible-looking version still has to be
// treated as unknown rather than as ordinary records.
type UnknownFormatError struct {
	// Path is the lockfile that could not be read.
	Path string
	// Err is the decode failure.
	Err error
}

func (e *UnknownFormatError) Error() string {
	return fmt.Sprintf("%s: lockfile could not be decoded: %v", e.Path, e.Err)
}

func (e *UnknownFormatError) Unwrap() error { return e.Err }

// Record is one applied component.
type Record struct {
	// Component is the component's name, the key under components/.
	Component string `toml:"component"`
	// Kind is the component's kind: install, agent, sync, configure,
	// package. It is recorded so a reader can tell what kind of thing was
	// applied without loading the manifest.
	Kind string `toml:"kind"`
	// Axis is the plugin axis the component came from: components.
	Axis string `toml:"axis"`
	// Version is the component's declared version, or the version the
	// install script was given.
	Version string `toml:"version"`
	// ConfigHash is the hash of the merged configuration that was applied.
	// It is what makes config drift detectable.
	ConfigHash string `toml:"config_hash"`
	// InstallCodeHash is the digest of the code `stratum apply` runs for
	// this component.
	//
	// The config hash says what the component was told to do. It says
	// nothing about what the kit's own code does, so a kit change that
	// fixes a component - a new install.sh, a bumped version - left every
	// host reporting "unchanged" and the fix never reached anyone. This
	// digest is what makes a code change visible without applying it.
	//
	// It is empty when the component's code could not be read. Empty means
	// "unknown", and unknown is never "unchanged".
	InstallCodeHash string `toml:"install_code_hash"`
	// InvalidationOwed says this component's invalidation failed and has
	// to be retried by the next apply.
	//
	// The component's own change landed, but the restart it caused did
	// not, so the dependent service is still running the old code. The
	// record is kept - the update digest the host last ran is worth
	// keeping - and this marker says the next apply has to re-run the
	// component and retry the restart.
	//
	// It is cleared by the apply that succeeds.
	InvalidationOwed bool `toml:"invalidation_owed,omitempty"`
	// UpdateCodeHash is the digest of the code `stratum update` runs for
	// this component.
	//
	// It is tracked separately from the install digest because the two
	// are carried by different commands. A kit change to update.sh does
	// not change install.sh, and re-running the install carries that fix
	// nowhere: the operator has to run `stratum update`.
	//
	// It is empty for a component with no update script, and empty means
	// "unknown" here too.
	UpdateCodeHash string `toml:"update_code_hash"`
	// AppliedAt is when this record was last written.
	AppliedAt string `toml:"applied_at"`
}

// Lock is the whole lockfile for one machine.
type Lock struct {
	// Version is the lockfile format version.
	Version int `toml:"version"`
	// Machine is the machine this lockfile describes.
	Machine string `toml:"machine"`
	// Origin is the origin instance the machine came from.
	Origin string `toml:"origin"`
	// KitVersion is the configuration format version in force when this
	// lockfile was written.
	KitVersion int `toml:"kit_version"`
	// UpdatedAt is when the lockfile was last written.
	UpdatedAt string `toml:"updated_at"`
	// Components maps a component name to its record.
	Components map[string]Record `toml:"components"`
}

// Dir is the directory the lockfiles live in, under the config directory.
// Lockfiles are state, not plugin code, so they stay with the fleet config.
func Dir(configDir string) string {
	return filepath.Join(configDir, "locks")
}

// Path is the lockfile path for one machine.
func Path(configDir, machine string) string {
	return filepath.Join(Dir(configDir), machine+".toml")
}

// Load reads the lockfile for a machine. A missing lockfile is not an
// error: it means the machine has never been applied, which is a fact the
// caller may want to report, not a failure.
//
// A lockfile written in a format this kit does not understand is an
// error, not a record. The version says what the records MEAN, so a kit
// that cannot read the version cannot know what it is looking at, and
// treating the file as ordinary records would let the kit report a fleet
// as up to date when it has no idea what the fleet runs.
func Load(configDir, machine string) (*Lock, error) {
	data, err := os.ReadFile(Path(configDir, machine))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var l Lock
	if err := toml.Unmarshal(data, &l); err != nil {
		return nil, &UnknownFormatError{
			Path: Path(configDir, machine),
			Err:  err,
		}
	}
	if l.Version != LockVersion {
		return nil, &UnknownVersionError{
			Path:    Path(configDir, machine),
			Version: l.Version,
			Known:   LockVersion,
		}
	}
	if l.Components == nil {
		l.Components = map[string]Record{}
	}
	return &l, nil
}

// Save writes the lockfile for a machine, creating the locks directory if
// needed. The write is atomic (write to a temp file, then rename) so a
// crashed apply cannot leave a half-written lockfile that reads as
// "something was applied".
func (l *Lock) Save(configDir string) error {
	dir := Dir(configDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	l.Version = LockVersion
	l.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	for name, r := range l.Components {
		if r.AppliedAt == "" {
			r.AppliedAt = l.UpdatedAt
			l.Components[name] = r
		}
	}
	data, err := toml.Marshal(l)
	if err != nil {
		return err
	}
	path := Path(configDir, l.Machine)
	tmp, err := os.CreateTemp(dir, ".lock-*.toml")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Set records one component's applied state.
func (l *Lock) Set(r Record) {
	if l.Components == nil {
		l.Components = map[string]Record{}
	}
	r.AppliedAt = time.Now().UTC().Format(time.RFC3339)
	l.Components[r.Component] = r
}

// Remove drops a component's record, for a component that was uninstalled.
func (l *Lock) Remove(component string) {
	delete(l.Components, component)
}

// Has reports whether the lockfile holds a record for the component. It is
// how a caller asks "is this installed on the machine?" without walking
// the records itself.
func (l *Lock) Has(component string) bool {
	_, ok := l.Components[component]
	return ok
}

// Sorted returns the component records ordered by name, so output and
// hashing are stable.
func (l *Lock) Sorted() []Record {
	out := make([]Record, 0, len(l.Components))
	for _, r := range l.Components {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Component < out[j].Component })
	return out
}

// ConfigHash hashes a component's merged configuration. The hash is what
// makes config drift detectable: if the merged config changes, the hash
// changes, and the lockfile no longer matches the config.
//
// The hash covers the configuration only, not the secret values: a secret
// that changes must not look like config drift, and a secret value must
// never end up in a file that might be committed or shared.
func ConfigHash(merged map[string]any) string {
	if merged == nil {
		merged = map[string]any{}
	}
	keys := make([]string, 0, len(merged))
	for k := range merged {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	for _, k := range keys {
		sb.WriteString(k)
		sb.WriteString("=")
		sb.WriteString(valueString(merged[k]))
		sb.WriteString("\n")
	}
	sum := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(sum[:])
}

// valueString renders a configuration value as a stable string, so the same
// configuration always hashes the same way.
func valueString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case int:
		return fmt.Sprintf("%d", t)
	case int64:
		return fmt.Sprintf("%d", t)
	case float64:
		return fmt.Sprintf("%g", t)
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			parts = append(parts, valueString(item))
		}
		return strings.Join(parts, ",")
	case []string:
		return strings.Join(t, ",")
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"="+valueString(t[k]))
		}
		return strings.Join(parts, ";")
	default:
		return fmt.Sprintf("%v", t)
	}
}
