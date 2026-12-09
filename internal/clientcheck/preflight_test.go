package clientcheck

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The version grammar and its ordering live in the version package and
// are tested there. What matters here is that the check reads a
// version off a binary and compares it the way the grammar says.

// A prerelease must not pass a check that requires the release. A
// nightly of 0.1.16 is not 0.1.16, and the binary's own output is the
// only source of the version.
func TestCheckMinVersionRefusesAPrerelease(t *testing.T) {
	binDir(t, "fakebin-nightly", "fakebin-nightly v0.1.16-nightly.20261209.5954")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-nightly", MinVersion: "0.1.16"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a prerelease must not pass a check that requires the release")
	}
}

// A version with more parts than X.Y.Z is not a version this kit can
// read. The check must fail rather than compare its first three parts,
// which would promote it to a release.
func TestCheckMinVersionRefusesAVersionWithExtraParts(t *testing.T) {
	binDir(t, "fakebin-fourpart", "fakebin-fourpart 1.2.3.4")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-fourpart", MinVersion: "1.0.0"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a version with extra parts must fail, not be read as 1.2.3")
	}
	if !strings.Contains(got[0].Detail, "could not read the version") {
		t.Errorf("detail = %q, want it to say the version could not be read", got[0].Detail)
	}
}

// A min_version the grammar cannot read must fail the check, not
// compare as if it were a version. The config validator refuses such a
// min_version, but a plugin built by hand can still name one.
func TestCheckMinVersionRefusesAnUnreadableRequiredVersion(t *testing.T) {
	binDir(t, "fakebin-shortreq", "fakebin-shortreq 1.4.277")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-shortreq", MinVersion: "1.4"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("an unreadable min_version must fail the check")
	}
}
