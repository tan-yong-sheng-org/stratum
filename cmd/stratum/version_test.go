package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/buildinfo"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The version line is how a bug report is tied to a build, so it must
// name the build and the config format, and a build nobody stamped
// must not claim to be a release.
//
// The expected line is built from buildinfo.String() and
// config.KitVersion rather than written out, so a legitimate bump of
// the config format does not turn a correct build red, and so a
// version hardcoded in main.go does not pass: the printed token has to
// come from the package that owns it.
func TestVersionReportsTheBuildAndConfigFormat(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"version"}); err != nil {
			t.Fatalf("run(version) = %v", err)
		}
	})

	line := strings.TrimSpace(out)
	want := fmt.Sprintf("stratum %s (config format %d)", buildinfo.String(), config.KitVersion)
	if line != want {
		t.Fatalf("version output = %q, want %q", line, want)
	}
	if strings.Contains(line, "stratum stratum") {
		t.Errorf("version output must not repeat the program name, got %q", line)
	}
}
