package clientcheck

import (
	"errors"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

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
	var ran string
	got, err := RemoteFindings(remotePlugin("binary", "t3", "", ""),
		func(cmd string) (string, int, error) {
			ran = cmd
			return "/home/u/.local/bin/t3\n", 0, nil
		})
	if err != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", err)
	}
	if len(got) != 1 || !got[0].OK {
		t.Fatalf("RemoteFindings = %+v, want one passing finding", got)
	}
	if got[0].Detail != "/home/u/.local/bin/t3" {
		t.Errorf("Detail = %q, want the resolved path", got[0].Detail)
	}
	if !strings.Contains(ran, "command -v") || !strings.Contains(ran, "'t3'") {
		t.Errorf("runner got %q, want a quoted command -v", ran)
	}
}

// A remote binary that is not on PATH fails and says so, naming the
// target so the operator knows where to look.
func TestRemoteBinaryFailsWhenNotOnPath(t *testing.T) {
	got, err := RemoteFindings(remotePlugin("binary", "t3", "", ""),
		func(cmd string) (string, int, error) { return "", 1, nil })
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
// shell: no runner call, no finding that depends on one.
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
	for _, tc := range []struct {
		name    string
		out     string
		code    int
		wantOK  bool
		wantSub string
	}{
		{"new enough", "t3 0.1.13\n", 0, true, "requires >= 0.1.13"},
		{"too old", "t3 0.1.12\n", 0, false, "older than required 0.1.13"},
		{"missing", remoteMissingMarker + "\n", 127, false, "not on PATH on the target"},
		{"no version", "usage: t3 ...\n", 0, false, "could not read a version"},
		{"version command failed", "", 2, false, "could not read the version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RemoteFindings(remotePlugin("min_version", "t3", "", "0.1.13"),
				func(cmd string) (string, int, error) { return tc.out, tc.code, nil })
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
// the caller reports the target as unreachable. The findings gathered
// before the failure are returned with it.
func TestRemoteFindingsReturnsATransportError(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "ok", Kind: "binary", Bin: "t3", Side: SideRemote},
		{ID: "svc", Kind: "probe", Command: "true", Side: SideRemote},
	}}
	calls := 0
	got, err := RemoteFindings(c, func(cmd string) (string, int, error) {
		calls++
		if calls == 1 {
			return "/usr/bin/t3\n", 0, nil
		}
		return "", 0, errors.New("connection reset")
	})
	if err == nil {
		t.Fatal("RemoteFindings error = nil, want the transport error")
	}
	if !strings.Contains(err.Error(), "connection reset") {
		t.Errorf("error = %v, want it to carry the transport failure", err)
	}
	if len(got) != 1 || got[0].ID != "ok" {
		t.Errorf("findings = %+v, want only the check that ran before the failure", got)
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
