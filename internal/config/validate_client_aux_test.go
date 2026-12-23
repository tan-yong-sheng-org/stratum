package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A client script may source a helper: a lock library, a JSON parser.
// The manifest names those helpers in scripts.aux, and the kit checks
// that each one exists - a missing helper would fail in the middle of a
// link, after the pairing code has been spent.
func TestValidateCatchesAMissingAuxHelper(t *testing.T) {
	dir := fixture(t)
	path := filepath.Join(dir, "clients", "t3", "client.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, strings.Replace(string(data),
		"[scripts]", "[scripts]\naux = [\"ghost.sh\"]", 1))

	problems := Validate(dir)
	for _, p := range problems {
		if strings.Contains(p.Msg, `scripts.aux names "ghost.sh", which does not exist`) {
			return
		}
	}
	t.Fatalf("the missing aux helper was not reported: %v", problems)
}
