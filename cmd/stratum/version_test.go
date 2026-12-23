package main

import (
	"os/exec"
	"regexp"
	"strconv"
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
	want := "stratum " + buildinfo.String() + " (config format " +
		strconv.Itoa(config.KitVersion) + ")"
	if line != want {
		t.Fatalf("version output = %q, want %q", line, want)
	}
	if strings.Contains(line, "stratum stratum") {
		t.Errorf("version output must not repeat the program name, got %q", line)
	}
}

// The line above compares against buildinfo.String(), which is the same
// value main.go prints. A hardcoded "dev" in main.go would therefore
// still pass it, and so would a version wired to the wrong package. The
// integration test has to check the shape against values nobody
// controls at runtime:
//
//   - the config format is a literal, not a call into config
//   - the build token is either a non-empty word or the literal "dev"
//   - a binary stamped with a known version prints that exact version
//
// The last one is what catches a mis-wired version: the test builds the
// binary with -ldflags and runs the real thing.
func TestVersionLineHasTheDocumentedShape(t *testing.T) {
	out := captureStdout(t, func() {
		if err := run([]string{"version"}); err != nil {
			t.Fatalf("run(version) = %v", err)
		}
	})

	// The config format is a literal here, on purpose: if main.go ever
	// prints something else, this fails where the comparison above
	// would not.
	want := regexp.MustCompile(`^stratum \S+ \(config format 1\)$`)
	if !want.MatchString(strings.TrimSpace(out)) {
		t.Fatalf("version output %q does not match %s", strings.TrimSpace(out), want)
	}
}

// A binary stamped with a version must report that exact version. This
// is the check that cannot pass by accident: the expected string is
// fixed here and the binary is built with -ldflags, so main.go has to
// read the stamped value from the package that owns it.
func TestStampedBuildReportsItsStampedVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a binary; skipped in short mode")
	}
	bin := t.TempDir() + "/stratum"
	const stamped = "v9.9.9-stamped"
	build := exec.Command("go", "build",
		"-ldflags", "-X github.com/tan-yong-sheng/stratum/internal/buildinfo.version="+stamped,
		"-o", bin, ".")
	if o, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building a stamped binary failed: %v\n%s", err, o)
	}
	out, err := exec.Command(bin, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("running the stamped binary failed: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if !strings.Contains(line, stamped) {
		t.Fatalf("stamped binary reported %q, want it to contain %q", line, stamped)
	}
	if !regexp.MustCompile(`^stratum ` + regexp.QuoteMeta(stamped) + ` \(config format 1\)$`).MatchString(line) {
		t.Fatalf("stamped binary reported %q, want the full version line", line)
	}
}

// A binary nobody stamped must not claim to be a release: it says
// "dev" and nothing more.
func TestUnstampedBuildReportsDev(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a binary; skipped in short mode")
	}
	bin := t.TempDir() + "/stratum"
	build := exec.Command("go", "build", "-o", bin, ".")
	if o, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building an unstamped binary failed: %v\n%s", err, o)
	}
	out, err := exec.Command(bin, "version").CombinedOutput()
	if err != nil {
		t.Fatalf("running the unstamped binary failed: %v\n%s", err, out)
	}
	line := strings.TrimSpace(string(out))
	if !strings.HasPrefix(line, "stratum dev ") {
		t.Fatalf("unstamped binary reported %q, want it to start with \"stratum dev \"", line)
	}
}
