package buildinfo

import "testing"

// A build nobody stamped must not claim to be a release: the default
// is a dev marker, and only a stamped version replaces it.
func TestStringIsDevWithoutAStampedVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	version = ""
	if got := String(); got != "dev" {
		t.Fatalf("an unstamped build must report dev, got %q", got)
	}
}

// A stamped version is reported exactly as it was given, so a release
// build says which release it is.
func TestStringReportsAStampedVersion(t *testing.T) {
	old := version
	t.Cleanup(func() { version = old })

	for _, want := range []string{"0.1.0", "0.2.0-dev.1", "v0.1.0-89-g0c3de9a"} {
		version = want
		if got := String(); got != want {
			t.Errorf("a stamped build must report %q, got %q", want, got)
		}
	}
}
