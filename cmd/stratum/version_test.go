package main

import (
	"strings"
	"testing"
)

// The version line is how a bug report is tied to a build, so it must
// name the build and the config format, and a build nobody stamped
// must not claim to be a release.
func TestVersionReportsTheBuildAndConfigFormat(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"version"}); err != nil {
			t.Fatalf("run(version) = %v", err)
		}
	})

	line := strings.TrimSpace(out)
	if !strings.HasPrefix(line, "stratum ") {
		t.Fatalf("version output must start with the program name, got %q", line)
	}
	if !strings.Contains(line, "(config format 1)") {
		t.Errorf("version output must report the config format, got %q", line)
	}
	if strings.Contains(line, "stratum stratum") {
		t.Errorf("version output must not repeat the program name, got %q", line)
	}

	// The line must carry a version token between the program name
	// and the config format. Without this the old output, "stratum
	// (config format 1)", would pass the checks above.
	rest, ok := strings.CutPrefix(line, "stratum ")
	if !ok {
		t.Fatalf("version output must start with the program name, got %q", line)
	}
	token, _, ok := strings.Cut(rest, " ")
	if !ok || strings.TrimSpace(token) == "" {
		t.Fatalf("version output must name the build between the program name and the config format, got %q", line)
	}
	if strings.HasPrefix(token, "(") {
		t.Fatalf("version output must name the build, got %q", line)
	}
}
