package clientcheck

import (
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// A probe passes when its command exits 0. The command's own test
// decides what "ready" means, so the check only reads the exit code.
func TestCheckProbePassesWhenTheCommandExitsZero(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "svc", Kind: "probe", Command: "true"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if !got[0].OK {
		t.Errorf("a probe whose command exits 0 must pass: %+v", got[0])
	}
}

// A probe that exits non-zero fails, and the finding names the command
// and the exit code so the operator can act on it.
func TestCheckProbeFailsWhenTheCommandExitsNonZero(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "svc", Kind: "probe", Command: "echo nope >&2; exit 3"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a probe whose command exits non-zero must fail")
	}
	if got[0].ID != "svc" {
		t.Errorf("ID = %q, want svc", got[0].ID)
	}
	for _, want := range []string{"exited 3", "nope"} {
		if !strings.Contains(got[0].Detail, want) {
			t.Errorf("detail = %q, want it to contain %q", got[0].Detail, want)
		}
	}
}

// The failure class a probe declares is carried on the finding, so the
// exit-code mapping can tell a protocol mismatch from a wrong pairing
// mode without re-reading the config.
func TestCheckProbeCarriesItsFailureClass(t *testing.T) {
	for _, tc := range []struct {
		failure string
		want    string
	}{
		{"incompatible", FailureIncompatible},
		{"no_link", FailureNoLink},
		{"", FailureWrongMode},
	} {
		c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
			{ID: "svc", Kind: "probe", Command: "false", Failure: tc.failure},
		}}
		got := Check(c)
		if len(got) != 1 {
			t.Fatalf("failure %q: Check = %+v, want one finding", tc.failure, got)
		}
		if got[0].Failure != tc.want {
			t.Errorf("failure %q: Finding.Failure = %q, want %q", tc.failure, got[0].Failure, tc.want)
		}
	}
}

// A probe that hangs must not hang the link or the doctor. The deadline
// is a variable so the test can shorten it.
func TestCheckProbeTimesOut(t *testing.T) {
	old := probeTimeout
	probeTimeout = 200 * time.Millisecond
	t.Cleanup(func() { probeTimeout = old })

	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "hang", Kind: "probe", Command: "sleep 5"},
	}}
	got := Check(c)
	if len(got) != 1 {
		t.Fatalf("Check = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a probe that hangs must fail, not pass")
	}
	if !strings.Contains(got[0].Detail, "did not answer") {
		t.Errorf("detail = %q, want it to say the probe did not answer", got[0].Detail)
	}
}

// The remote side runs the same probe through the runner, on the
// target. It passes when the command exits 0 there.
func TestRemoteProbePassesWhenTheCommandExitsZero(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "svc", Kind: "probe", Command: "systemctl --user is-active t3code.service", Side: SideRemote},
	}}
	var ran string
	got, rerr := RemoteFindings(c, func(cmd string) (string, int, error) {
		ran = cmd
		return "", 0, nil
	})
	if rerr != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", rerr)
	}
	if len(got) != 1 {
		t.Fatalf("RemoteFindings = %+v, want one finding", got)
	}
	// The probe runs under `timeout` and through a quoted bash -c, so a
	// probe that hangs is bounded on the target and its command cannot
	// be re-parsed by the login shell.
	if !strings.Contains(ran, "timeout") || !strings.Contains(ran, "systemctl --user is-active t3code.service") {
		t.Errorf("runner got %q, want the declared command bounded by timeout", ran)
	}
	if !got[0].OK {
		t.Errorf("a remote probe whose command exits 0 must pass: %+v", got[0])
	}
}

// A remote probe that exits non-zero fails and names the target, so the
// operator knows where to look.
func TestRemoteProbeFailsWhenTheCommandExitsNonZero(t *testing.T) {
	c := &config.ClientPlugin{Preflight: []config.ClientPreflight{
		{ID: "svc", Kind: "probe", Command: "false", Failure: "wrong_mode", Side: SideRemote},
	}}
	got, rerr := RemoteFindings(c, func(cmd string) (string, int, error) { return "inactive", 3, nil })
	if rerr != nil {
		t.Fatalf("RemoteFindings error = %v, want nil", rerr)
	}
	if len(got) != 1 {
		t.Fatalf("RemoteFindings = %+v, want one finding", got)
	}
	if got[0].OK {
		t.Error("a remote probe whose command exits non-zero must fail")
	}
	if got[0].Failure != FailureWrongMode {
		t.Errorf("Failure = %q, want %q", got[0].Failure, FailureWrongMode)
	}
	for _, want := range []string{"on the target", "exited 3", "inactive"} {
		if !strings.Contains(got[0].Detail, want) {
			t.Errorf("detail = %q, want it to contain %q", got[0].Detail, want)
		}
	}
}
