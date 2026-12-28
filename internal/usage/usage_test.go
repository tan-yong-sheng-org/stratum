package usage

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCountAccumulatesVerbsPerInstance(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		instance string
		verb     string
	}{
		{"acct", "exec"},
		{"acct", "exec"},
		{"acct", "push"},
		{"other", "exec"},
	} {
		if err := Count(dir, c.instance, c.verb); err != nil {
			t.Fatal(err)
		}
	}
	tallies, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 2 {
		t.Fatalf("got %d tallies, want 2", len(tallies))
	}
	if tallies[0].Instance != "acct" || tallies[1].Instance != "other" {
		t.Fatalf("tallies are not sorted by instance: %v", tallies)
	}
	if got := tallies[0].Verbs["exec"]; got != 2 {
		t.Errorf("acct exec = %d, want 2", got)
	}
	if got := tallies[0].Verbs["push"]; got != 1 {
		t.Errorf("acct push = %d, want 1", got)
	}
	if got := tallies[1].Verbs["exec"]; got != 1 {
		t.Errorf("other exec = %d, want 1", got)
	}
}

func TestCountIgnoresAnEmptyInstanceOrVerb(t *testing.T) {
	dir := t.TempDir()
	if err := Count(dir, "", "exec"); err != nil {
		t.Fatal(err)
	}
	if err := Count(dir, "acct", ""); err != nil {
		t.Fatal(err)
	}
	tallies, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 0 {
		t.Fatalf("got %d tallies, want 0", len(tallies))
	}
}

func TestCountHandlesAnInstanceNameWithUnsafeCharacters(t *testing.T) {
	dir := t.TempDir()
	if err := Count(dir, "a/b c", "exec"); err != nil {
		t.Fatal(err)
	}
	tallies, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 1 || tallies[0].Instance != "a/b c" {
		t.Fatalf("tallies = %v, want one for 'a/b c'", tallies)
	}
}

func TestReadTreatsACorruptFileAsZeroCounts(t *testing.T) {
	dir := t.TempDir()
	if err := Count(dir, "acct", "exec"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(dir, "acct"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	tallies, err := Read(dir)
	if err != nil {
		t.Fatalf("Read on a corrupt tally returned an error: %v", err)
	}
	if len(tallies) != 0 {
		t.Fatalf("got %d tallies, want 0", len(tallies))
	}
}

func TestReadOnAMissingDirReturnsNoTallies(t *testing.T) {
	tallies, err := Read(filepath.Join(t.TempDir(), "absent"))
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 0 {
		t.Fatalf("got %d tallies, want 0", len(tallies))
	}
}

func TestReadSkipsLockAndTempFiles(t *testing.T) {
	dir := t.TempDir()
	if err := Count(dir, "acct", "exec"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(Dir(dir), ".tally-leftover"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	tallies, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 1 {
		t.Fatalf("got %d tallies, want 1", len(tallies))
	}
}

func TestCountKeepsEveryCountUnderConcurrency(t *testing.T) {
	dir := t.TempDir()
	const n = 20
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Count(dir, "acct", "exec"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	tallies, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(tallies) != 1 {
		t.Fatalf("got %d tallies, want 1", len(tallies))
	}
	if got := tallies[0].Verbs["exec"]; got != n {
		t.Errorf("acct exec = %d, want %d", got, n)
	}
}
