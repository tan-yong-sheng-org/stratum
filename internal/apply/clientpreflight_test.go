package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// preflightBin puts a fake binary on PATH for the test.
func preflightBin(t *testing.T, name, versionOut string) {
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
}

func TestCheckClientPreflightBlocksOnAMissingBinary(t *testing.T) {
	err := checkClientPreflight(&config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "cli", Kind: "binary", Bin: "definitely-not-a-real-binary-xyz"},
	}})
	if err == nil {
		t.Fatal("a missing binary must stop the link")
	}
	if !strings.Contains(err.Error(), "cli") {
		t.Errorf("error = %q, want it to name the failing check", err)
	}
}

func TestCheckClientPreflightPassesWhenTheBinaryIsThere(t *testing.T) {
	preflightBin(t, "fakebin-link", "")
	if err := checkClientPreflight(&config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "cli", Kind: "binary", Bin: "fakebin-link"},
	}}); err != nil {
		t.Fatalf("checkClientPreflight = %v, want nil", err)
	}
}

func TestCheckClientPreflightWarningDoesNotStopTheLink(t *testing.T) {
	err := checkClientPreflight(&config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "cli", Kind: "binary", Bin: "definitely-not-a-real-binary-xyz", Severity: "warning"},
	}})
	if err != nil {
		t.Fatalf("a warning must not stop the link: %v", err)
	}
}

func TestCheckClientPreflightNamesEveryBlockingFailure(t *testing.T) {
	err := checkClientPreflight(&config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "one", Kind: "binary", Bin: "definitely-not-real-one"},
		{ID: "two", Kind: "binary", Bin: "definitely-not-real-two"},
	}})
	if err == nil {
		t.Fatal("blocking failures must stop the link")
	}
	for _, id := range []string{"one", "two"} {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("error = %q, want it to name %q too", err, id)
		}
	}
}

func TestCheckClientPreflightNoChecksIsNil(t *testing.T) {
	if err := checkClientPreflight(&config.ClientPlugin{}); err != nil {
		t.Fatalf("a client with no checks must pass: %v", err)
	}
}
