package status

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDriftHashesComponentCodeOncePerComponent: the code digests depend
// only on the kit's component code, not on the machine being checked. A
// fleet status must compute them once per component, not once per
// machine - otherwise every component's scripts are re-read and re-hashed
// for each machine in the fleet.
func TestDriftHashesComponentCodeOncePerComponent(t *testing.T) {
	dir := driftFixture(t)
	// A second machine, so the fleet has more than one entry.
	path := filepath.Join(dir, "config.toml")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	extra := `
[machines.box2]
origin = "work"
runtime = "podman"
components = ["pi", "magpie", "routing"]
clients = ["t3"]
`
	write(t, path, string(body)+extra)
	d := load(t, dir)
	applyLock(t, dir, d, "box", "pi", "magpie", "routing")
	applyLock(t, dir, d, "box2", "pi", "magpie", "routing")

	cache := newCodeHashCache(d)
	if _, err := checkDrift(d, "", cache); err != nil {
		t.Fatal(err)
	}
	// The request count is what detects the per-machine cost: with two
	// machines asking for the same component, the digest must be
	// requested twice but computed once.
	if len(cache.requests) != len(cache.computed) {
		t.Errorf("requested %d component(s), hashed %d - the request count does not cover the hashed ones",
			len(cache.requests), len(cache.computed))
	}
	for comp, n := range cache.requests {
		if n != 2 {
			t.Errorf("component %q requested %d times, want 2 (once per machine)", comp, n)
		}
	}
	for comp, n := range cache.computed {
		if n != 1 {
			t.Errorf("component %q hashed %d times, want 1", comp, n)
		}
	}
	if len(cache.computed) == 0 {
		t.Fatal("expected at least one component to be hashed")
	}
}

// TestCodeHashCacheReusesTheDigest: the cache hands back the same
// digests it computed, so a component's code is read once even when it
// is asked about twice.
func TestCodeHashCacheReusesTheDigest(t *testing.T) {
	dir := driftFixture(t)
	d := load(t, dir)
	cache := newCodeHashCache(d)
	first := cache.get("magpie", d.Components["magpie"])
	second := cache.get("magpie", d.Components["magpie"])
	if first != second {
		t.Errorf("cached digests differ: %+v vs %+v", first, second)
	}
	if cache.computed["magpie"] != 1 {
		t.Errorf("magpie hashed %d times, want 1", cache.computed["magpie"])
	}
	if cache.requests["magpie"] != 2 {
		t.Errorf("magpie requested %d times, want 2", cache.requests["magpie"])
	}
}
