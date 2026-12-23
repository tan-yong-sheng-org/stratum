// The auth file and the small helpers around it.
//
// auth.json holds secret VALUES; config.toml says where each value comes
// from. This file reads that store and the utilities the rest of the
// package needs.

package apply

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type authFile struct {
	Secrets map[string]string         `json:"secrets"`
	Origins map[string]map[string]any `json:"origins"`
}

func loadAuth(dir string) (*authFile, error) {
	data, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		return nil, fmt.Errorf("auth.json: %w", err)
	}
	var a authFile
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("auth.json: %w", err)
	}
	return &a, nil
}

func envKey(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '-' || r == '.' || r == ' ':
			b.WriteByte('_')
		case r >= 'a' && r <= 'z':
			b.WriteByte(byte(r - 'a' + 'A'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func envValue(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		return strconv.FormatBool(t)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case []any:
		// A list of plain scalars stays comma-separated (the historical
		// form). A list that carries a table - enable_providers with a
		// per-provider environment, for example - has no comma form, so
		// it is passed as JSON for the script to parse.
		allScalar := true
		for _, item := range t {
			switch item.(type) {
			case string, bool, int, int64, float64, nil:
			default:
				allScalar = false
			}
		}
		if allScalar {
			parts := make([]string, 0, len(t))
			for _, item := range t {
				parts = append(parts, envValue(item))
			}
			return strings.Join(parts, ",")
		}
		data, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(data)
	case []string:
		return strings.Join(t, ",")
	case map[string]any:
		// A table (t3's settings, for example) has no flat form, so it
		// is passed as JSON for the script to parse.
		data, err := json.Marshal(t)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(data)
	default:
		return fmt.Sprint(v)
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func writeTemp(content string) (string, error) {
	f, err := os.CreateTemp("", "stratum-*")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func hasVerb(verbs []string, want string) bool { return contains(verbs, want) }

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
