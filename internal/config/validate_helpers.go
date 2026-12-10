package config

import (
	"sort"
	"strings"
)

// Helpers shared by the validation checks.
//
// These read values out of the parsed config and compare names. They
// live apart from the checks that use them so each check file can be
// read on its own.

func stringList(v any) []string {
	items, ok := v.([]any)
	if !ok {
		if ss, ok := v.([]string); ok {
			return ss
		}
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// pluginNameOK accepts the built-in rule (manifest name == directory) and
// the sourced-plugin form source/name, where the manifest keeps the short
// plugin name and the key carries the source prefix.
func pluginNameOK(manifestName, key string) bool {
	return manifestName == key || strings.HasSuffix(key, "/"+manifestName)
}

// plainKeyName reports whether a config key can be used as a file name
// under the state dir: a plain name with no path separators and no "."
// or ".." component. Client link records are files named after the
// machine and the client, so a key with a separator would escape
// client-links/<client>/.
func plainKeyName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	return !strings.ContainsAny(name, `/\`)
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// validEnvName reports whether s is a POSIX-style environment variable name.
func validEnvName(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		ok := r == '_' || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			(i > 0 && r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return true
}

// ValidSystemdUnitName reports whether s is a plain systemd unit name.
//
// The name becomes a path the kit builds and a word it passes to
// systemctl, so it may hold only the characters a unit name may hold:
// letters, digits, and the separators systemd allows. A name with a
// slash could name a directory outside the unit directory.
func ValidSystemdUnitName(s string) bool {
	if s == "" || len(s) > 200 {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_' || r == '.':
		default:
			return false
		}
	}
	return true
}
