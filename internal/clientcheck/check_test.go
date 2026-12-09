package clientcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// binDir puts a fake binary on PATH for the test and returns the PATH to
// restore. The fake prints the given --version output.
func binDir(t *testing.T, name, versionOut string) string {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\n"
	if versionOut != "" {
		script += "if [ \"$1\" = \"--version\" ]; then echo '" + versionOut + "'; exit 0; fi\n"
	}
	script += "exit 0\n"
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })
	return dir
}

func TestCheckBinaryPresent(t *testing.T) {
	binDir(t, "fakebin-ok", "")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "bin", Kind: "binary", Bin: "fakebin-ok"},
	}}
	got := Check(c)
	if len(got) != 1 || !got[0].OK {
		t.Fatalf("Check = %+v, want one passing finding", got)
	}
}

func TestCheckBinaryMissingIsBlocking(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "bin", Kind: "binary", Bin: "definitely-not-a-real-binary-xyz", Reason: "needed for pairing"},
	}}
	got := Check(c)
	if len(got) != 1 || got[0].OK {
		t.Fatalf("Check = %+v, want one failing finding", got)
	}
	if !got[0].Blocking() {
		t.Error("a missing binary must block by default")
	}
	if !strings.Contains(got[0].Detail, "not on PATH") || !strings.Contains(got[0].Detail, "needed for pairing") {
		t.Errorf("detail = %q, want the missing binary and the reason", got[0].Detail)
	}
}

func TestCheckMinVersionPassesAndFails(t *testing.T) {
	binDir(t, "fakebin-ver", "fakebin-ver 1.4.277")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-ver", MinVersion: "1.4.0"},
		{ID: "too-new", Kind: "min_version", Bin: "fakebin-ver", MinVersion: "2.0.0"},
	}}
	got := Check(c)
	if len(got) != 2 {
		t.Fatalf("Check = %+v, want two findings", got)
	}
	if !got[0].OK {
		t.Errorf("1.4.277 >= 1.4.0 should pass: %q", got[0].Detail)
	}
	if got[1].OK {
		t.Error("1.4.277 < 2.0.0 should fail")
	}
	if !strings.Contains(got[1].Detail, "older than required 2.0.0") {
		t.Errorf("detail = %q", got[1].Detail)
	}
}

func TestCheckUnreadableVersionIsBlockingNotAPass(t *testing.T) {
	// A binary that prints no version must not be read as satisfying the
	// check: that is how a too-old CLI slips through.
	binDir(t, "fakebin-nover", "no version here")
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-nover", MinVersion: "0.1.0"},
	}}
	got := Check(c)
	if len(got) != 1 || got[0].OK {
		t.Fatalf("Check = %+v, want a failing finding", got)
	}
	if !strings.Contains(got[0].Detail, "no X.Y.Z version") {
		t.Errorf("detail = %q", got[0].Detail)
	}
}

func TestCheckWarningDoesNotBlock(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "bin", Kind: "binary", Bin: "definitely-not-a-real-binary-xyz", Severity: "warning"},
	}}
	got := Check(c)
	if len(got) != 1 || got[0].OK {
		t.Fatalf("Check = %+v, want one failing finding", got)
	}
	if got[0].Blocking() {
		t.Error("severity = warning must not block")
	}
}

func TestCheckNoPreflightReturnsNil(t *testing.T) {
	if got := Check(&config.ClientPlugin{}); got != nil {
		t.Errorf("Check = %+v, want nil for a client that declares nothing", got)
	}
}

// A CLI that never answers must fail the check, not hold the link or
// the doctor open forever.
func TestCheckMinVersionFailsWhenTheBinaryNeverAnswers(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\nsleep 30\n"
	if err := os.WriteFile(filepath.Join(dir, "fakebin-hang"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })

	// Shorten the bound so the test does not wait for the real one.
	prev := versionTimeout
	versionTimeout = 2 * time.Second
	t.Cleanup(func() { versionTimeout = prev })

	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-hang", MinVersion: "1.0.0"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a binary that never answers must fail the check")
	}
	if !strings.Contains(got[0].Detail, "did not answer") {
		t.Errorf("detail = %q, want it to say the binary did not answer", got[0].Detail)
	}
}
