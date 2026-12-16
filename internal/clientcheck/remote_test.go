package clientcheck

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// runRemote runs the batch script the way the target would, and returns
// its output. The checks are one shell script, so the tests can drive
// the real thing instead of a mock of it.
func runRemote(t *testing.T, cmd string) (string, int, error) {
	t.Helper()
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}

// remotePlugin is a client with one remote check of the given kind.
func remotePlugin(kind, bin, command, minVersion string) *config.ClientPlugin {
	return &config.ClientPlugin{Preflight: []config.ClientPreflight{{
		ID: "check", Kind: kind, Bin: bin, Command: command,
		MinVersion: minVersion, Side: SideRemote,
	}}}
}

// A remote binary check asks the target where the binary is and records
// the answer. The bin is quoted, so a name with shell metacharacters
// cannot be re-parsed.
func TestRemoteBinaryRecordsWhereTheBinaryWasFound(t *testing.T) {
	binDir := t.TempDir()
	writeFakeBin(t, binDir, "t3")
	got, err := RemoteFindings(remotePlugin("binary", "t3", "", ""),
		func(cmd string) (string, int, error) {
			return runRemote(t, "export PATH="+binDir+":$PATH; "+cmd)
		})
	if err != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", err)
	}
	if len(got) != 1 || !got[0].OK {
		t.Fatalf("RemoteFindings = %+v, want one passing finding", got)
	}
	if !strings.HasSuffix(got[0].Detail, "/t3") {
		t.Errorf("Detail = %q, want the resolved path", got[0].Detail)
	}
}

// A remote binary that is not on PATH fails and says so, naming the
// target so the operator knows where to look.
func TestRemoteBinaryFailsWhenNotOnPath(t *testing.T) {
	got, err := RemoteFindings(remotePlugin("binary", "t3", "", ""),
		func(cmd string) (string, int, error) {
			return runRemote(t, "export PATH=/nonexistent:/usr/bin:/bin; "+cmd)
		})
	if err != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", err)
	}
	if len(got) != 1 || got[0].OK {
		t.Fatalf("RemoteFindings = %+v, want one failing finding", got)
	}
	if !strings.Contains(got[0].Detail, "not on PATH on the target") {
		t.Errorf("Detail = %q, want it to say the binary is not on PATH on the target", got[0].Detail)
	}
}

// A bin that is not a bare command name is refused before it reaches the
// shell: the runner is never called for it.
func TestRemoteBinaryRefusesANameThatIsNotACommandName(t *testing.T) {
	called := false
	got, err := RemoteFindings(remotePlugin("binary", "t3; rm -rf /", "", ""),
		func(cmd string) (string, int, error) {
			called = true
			return "", 0, nil
		})
	if err != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", err)
	}
	if called {
		t.Error("the runner was called for a bin that is not a command name")
	}
	if len(got) != 1 || got[0].OK {
		t.Fatalf("RemoteFindings = %+v, want one failing finding", got)
	}
	if !strings.Contains(got[0].Detail, "not a command name") {
		t.Errorf("Detail = %q, want it to refuse the name", got[0].Detail)
	}
}

// A remote min_version check reads the version on the target and
// compares it with the declared minimum.
func TestRemoteMinVersionComparesOnTheTarget(t *testing.T) {
	binDir := t.TempDir()
	writeFakeBin(t, binDir, "t3")
	for _, tc := range []struct {
		name    string
		bin     string
		version string
		wantOK  bool
		wantSub string
	}{
		{"new enough", "t3", "0.1.13", true, "requires >= 0.1.13"},
		{"too old", "t3", "0.1.12", false, "older than required 0.1.13"},
		{"missing", "no-such-binary", "", false, "not on PATH on the target"},
		{"no version", "t3-nover", "", false, "could not read a version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := binDir
			if tc.version != "" {
				writeFakeBinVersion(t, dir, tc.bin, tc.version)
			} else if tc.bin == "t3-nover" {
				writeFakeBinNoVersion(t, dir, "t3-nover")
			}
			got, err := RemoteFindings(remotePlugin("min_version", tc.bin, "", "0.1.13"),
				func(cmd string) (string, int, error) {
					return runRemote(t, "export PATH="+dir+":$PATH; "+cmd)
				})
			if err != nil {
				t.Fatalf("RemoteFindings error = %v, want nil", err)
			}
			if len(got) != 1 {
				t.Fatalf("RemoteFindings = %+v, want one finding", got)
			}
			if got[0].OK != tc.wantOK {
				t.Errorf("OK = %v, want %v (detail %q)", got[0].OK, tc.wantOK, got[0].Detail)
			}
			if !strings.Contains(got[0].Detail, tc.wantSub) {
				t.Errorf("Detail = %q, want it to contain %q", got[0].Detail, tc.wantSub)
			}
		})
	}
}

// A transport error is not a check result: RemoteFindings returns it and
// the caller reports the target as unreachable.
func TestRemoteFindingsReturnsATransportError(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ok", Kind: "binary", Bin: "t3", Side: SideRemote},
		{ID: "svc", Kind: "probe", Command: "true", Side: SideRemote},
	}}
	got, err := RemoteFindings(c, func(cmd string) (string, int, error) {
		return "", 0, errors.New("connection reset")
	})
	if err == nil {
		t.Fatal("RemoteFindings error = nil, want the transport error")
	}
	if !strings.Contains(err.Error(), "connection reset") {
		t.Errorf("error = %v, want it to carry the transport failure", err)
	}
	if len(got) != 0 {
		t.Errorf("findings = %+v, want none: the target was never asked", got)
	}
}

// Every remote check runs in ONE remote invocation, so a client with
// several checks costs one round trip, not one per check.
func TestRemoteFindingsRunTheChecksInOneInvocation(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "cli", Kind: "binary", Bin: "t3", Side: SideRemote},
		{ID: "svc", Kind: "probe", Command: "true", Side: SideRemote},
		{ID: "ver", Kind: "min_version", Bin: "t3", MinVersion: "0.1.13", Side: SideRemote},
	}}
	calls := 0
	got, err := RemoteFindings(c, func(cmd string) (string, int, error) {
		calls++
		return runRemote(t, cmd)
	})
	if err != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", err)
	}
	if calls != 1 {
		t.Errorf("runner called %d times, want one round trip for all checks", calls)
	}
	if len(got) != 3 {
		t.Fatalf("RemoteFindings = %+v, want one finding per check", got)
	}
}

// TailWriter keeps only the trailing bytes, so a command that prints
// without end cannot grow memory, and the tail still shows the answer.
func TestTailWriterKeepsTheTrailingBytes(t *testing.T) {
	var w TailWriter
	w.Limit = 16
	for i := 0; i < 100; i++ {
		if _, err := w.Write([]byte("0123456789abcdef")); err != nil {
			t.Fatal(err)
		}
	}
	got := w.String()
	if len(got) != 16 {
		t.Fatalf("len = %d, want 16", len(got))
	}
	if got != "0123456789abcdef" {
		t.Errorf("String = %q, want the last 16 bytes", got)
	}
}

// writeFakeBin puts an executable named name in dir.
func writeFakeBin(t *testing.T, dir, name string) {
	t.Helper()
	writeFakeBinVersion(t, dir, name, "0.1.13")
}

// writeFakeBinVersion puts an executable named name in dir that prints
// the given version for --version.
func writeFakeBinVersion(t *testing.T, dir, name, version string) {
	t.Helper()
	script := "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo '" + version + "'; exit 0; fi\nexit 0\n"
	write(t, dir, name, script)
}

// writeFakeBinNoVersion puts an executable named name in dir that prints
// no version at all.
func writeFakeBinNoVersion(t *testing.T, dir, name string) {
	t.Helper()
	write(t, dir, name, "#!/bin/sh\necho 'usage: something'\nexit 0\n")
}

// write puts an executable file in dir.
func write(t *testing.T, dir, name, body string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}
