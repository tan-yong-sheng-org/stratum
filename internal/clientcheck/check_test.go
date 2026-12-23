package clientcheck

import (
	"context"
	"os"
	"os/exec"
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

// A CLI that prints its version and then hangs must still be read: the
// deadline kills the child, so Wait reports an error even though the
// version was fully read. The read is authoritative over that kill.
//
// The deadline is a second, not a few milliseconds: it has to leave the
// child time to be forked, to load /bin/sh and to print, or a loaded
// machine fails the test for a reason that has nothing to do with the
// behaviour under test.
func TestCheckMinVersionReadsAVersionThatLandsAsTheDeadlineKills(t *testing.T) {
	dir := t.TempDir()
	// Print the version, close stdout so the read completes, then hang.
	script := "#!/bin/sh\necho \"edge 1.2.3\"\nexec 1>&-\nsleep 30\n"
	p := filepath.Join(dir, "fakebin-edge")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	prev := versionTimeout
	versionTimeout = time.Second
	t.Cleanup(func() { versionTimeout = prev })

	v, err := readVersion(p)
	if err != nil {
		t.Fatalf("readVersion errored despite a complete read: %v", err)
	}
	if v != "1.2.3" {
		t.Fatalf("readVersion = %q, want 1.2.3", v)
	}
}

// A CLI that fails on its own must fail the check, even when its
// version was printed first. The deadline kill is told apart from a
// natural failure by the exit code: a killed process never got to
// exit, so it has no code of its own, while a CLI that failed exits
// with one.
func TestCheckMinVersionRefusesAExitCodeTheDeadlineDidNotCause(t *testing.T) {
	dir := t.TempDir()
	// Print the version, close stdout so the read completes, then fail.
	script := "#!/bin/sh\necho \"fail 1.2.3\"\nexec 1>&-\nexit 3\n"
	p := filepath.Join(dir, "fakebin-fail")
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	prev := versionTimeout
	versionTimeout = time.Second
	t.Cleanup(func() { versionTimeout = prev })

	if _, err := readVersion(p); err == nil {
		t.Fatal("a CLI that exited 3 must fail, not pass as a version read")
	}
}

// The deadline kill and a natural failure are told apart by two facts
// together: the deadline passed, and the process was killed rather than
// having exited on its own. A killed process never got to exit, so it
// has no exit code of its own.
//
// This is the check that keeps a natural failure from being forgiven
// when the context happens to have expired by the time the exit code
// is read, and that keeps a CLI killed by some other signal from being
// forgiven when the deadline had not passed.
func TestKilledByDeadlineTellsAKillFromANaturalExit(t *testing.T) {
	dir := t.TempDir()

	// A process killed by a signal has no exit code of its own.
	killed := filepath.Join(dir, "killed")
	if err := os.WriteFile(killed, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(killed)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()

	// The deadline passed and the process was killed: a deadline kill.
	expired, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-expired.Done()
	if !killedByDeadline(cmd, expired) {
		t.Error("a killed process with an expired deadline must be read as a deadline kill")
	}

	// The deadline had not passed: not a deadline kill, whatever the
	// signal was.
	live, cancelLive := context.WithCancel(context.Background())
	defer cancelLive()
	if killedByDeadline(cmd, live) {
		t.Error("a killed process with a live deadline must not be read as a deadline kill")
	}

	// A process that exited on its own reports the code it exited with,
	// so it is not a kill even when the deadline has passed.
	natural := filepath.Join(dir, "natural")
	if err := os.WriteFile(natural, []byte("#!/bin/sh\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command(natural)
	_ = cmd.Run()
	if killedByDeadline(cmd, expired) {
		t.Error("a process that exited 3 must not be read as a deadline kill")
	}
}

// A bin is a command NAME. A value that carries a path separator would
// let a plugin point the kit at any file it names, and doctor would run
// that file, so such a value is refused rather than looked up.
//
// The fixtures are made resolvable from the package directory so that a
// regression which rejected only absolute paths would let ./sneaky and
// sub/sneaky fall through to the lookup, run the script (which prints a
// version that passes the check), and fail the test. The assertion names
// the specific refusal, so the "not on PATH" fallback cannot satisfy it.
func TestCheckRefusesABinThatIsAPath(t *testing.T) {
	dir := t.TempDir()
	// A file that would print a version if it were ever run.
	script := "#!/bin/sh\necho 9.9.9\n"
	for _, rel := range []string{"sneaky", "sub/sneaky"} {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Run from the temp dir so ./sneaky and sub/sneaky resolve to the
	// fixtures; ../sneaky resolves outside it and stays a pure
	// path-separator case.
	t.Chdir(dir)

	old := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })

	for _, bin := range []string{
		filepath.Join(dir, "sneaky"),
		"./sneaky",
		"../sneaky",
		"sub/sneaky",
	} {
		c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
			{ID: "ver", Kind: "min_version", Bin: bin, MinVersion: "1.0.0"},
		}}
		got := Check(c)
		if len(got) != 1 {
			t.Fatalf("Check(%q) = %+v, want one finding", bin, got)
		}
		if got[0].OK {
			t.Errorf("Check(%q) passed, want it refused", bin)
		}
		if !strings.Contains(got[0].Detail, "is not a command name") {
			t.Errorf("Check(%q) detail = %q, want the specific path-separator refusal", bin, got[0].Detail)
		}
	}
}

// A CLI that prints far more than its version must not make the kit
// hold the output in memory without a bound, and must fail the check.
func TestCheckMinVersionFailsWhenTheBinaryPrintsMoreThanTheCap(t *testing.T) {
	dir := t.TempDir()
	// The fake prints more than the cap of bytes.
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then head -c 200000 /dev/zero | tr '\\0' 'x'; echo; exit 0; fi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "fakebin-loud"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })

	// Shorten the cap so the test does not need a huge output.
	prev := versionOutputCap
	versionOutputCap = 1024
	t.Cleanup(func() { versionOutputCap = prev })

	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-loud", MinVersion: "1.0.0"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a binary that prints more than the cap must fail the check")
	}
	if !strings.Contains(got[0].Detail, "more than") {
		t.Errorf("detail = %q, want it to say the output was over the cap", got[0].Detail)
	}
}

// A CLI that leaves a helper holding stdout open must still fail the
// check within the bound. The direct child is killed at the deadline,
// but the helper keeps the pipe open, so the wait must not depend on
// the pipe reaching EOF.
func TestCheckMinVersionFailsWhenAHelperHoldsStdoutOpen(t *testing.T) {
	dir := t.TempDir()
	// The fake starts a helper that holds stdout open for a long time
	// and then exits, leaving the pipe held by the helper.
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then\n" +
		"  (sleep 120) &\n" +
		"  exit 0\n" +
		"fi\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "fakebin-helper"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	old := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+old)
	t.Cleanup(func() { os.Setenv("PATH", old) })

	prev := versionTimeout
	versionTimeout = 2 * time.Second
	t.Cleanup(func() { versionTimeout = prev })

	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ver", Kind: "min_version", Bin: "fakebin-helper", MinVersion: "1.0.0"},
	}}
	done := make(chan []Finding, 1)
	go func() { done <- Check(c) }()
	select {
	case got := <-done:
		if len(got) != 1 {
			t.Fatalf("Check = %+v, want one finding", got)
		}
		if got[0].OK {
			t.Error("a binary whose helper holds stdout open must fail the check")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("Check did not return: the deadline was not enforced")
	}
}

// A binary the kit's scripts would find in ~/.local/bin must pass the local
// check even when the stratum process's own PATH does not carry that
// directory. The remote side exports the same list (RemotePathExport).
func TestCheckBinaryFoundInKitPathDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "fakebin-home-only"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "bin", Kind: "binary", Bin: name},
	}}
	got := Check(c)
	if len(got) != 1 || !got[0].OK {
		t.Fatalf("Check = %+v, want one passing finding", got)
	}
}

// A file in a kit path directory that is not executable is not a binary the
// scripts would run, so the check must still fail.
func TestCheckBinaryInKitPathDirsMustBeExecutable(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "fakebin-home-not-exec"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("not a script\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "bin", Kind: "binary", Bin: name},
	}}
	got := Check(c)
	if len(got) != 1 || got[0].OK {
		t.Fatalf("Check = %+v, want one failing finding", got)
	}
}

// A probe must see the same PATH the binary check searches, so a binary
// installed in ~/.local/bin passes a probe that runs it.
func TestCheckProbeSeesKitPathDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "fakebin-probe-only"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "probe", Kind: "probe", Command: name + " --help >/dev/null"},
	}}
	got := Check(c)
	if len(got) != 1 || !got[0].OK {
		t.Fatalf("Check = %+v, want one passing finding", got)
	}
}
