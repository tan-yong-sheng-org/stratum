package status

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// remoteProbeDoc is a doc with one client that declares remote
// preflight checks, linked to the machine under test.
func remoteProbeDoc() *config.Doc {
	return &config.Doc{
		Clients: map[string]*config.ClientPlugin{
			"t3": {
				Name: "t3",
				Preflight: []config.ClientPreflight{
					{ID: "cli", Kind: "binary", Bin: "t3", Side: "remote"},
					{ID: "svc", Kind: "probe", Command: "systemctl --user is-active t3.service",
						Failure: "wrong_mode", Side: "remote"},
				},
			},
		},
	}
}

// The remote preflight checks run on the target through the origin's
// exec verb, one probe per check, with the command the operator
// declared - not the wrapper the kit runs it through.
func TestClientRemoteProbesReportsEachCheck(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	write(t, script, `#!/bin/sh
case "$6" in
  *"; true") exit 0 ;;
  *"command -v"*) echo /usr/bin/t3; exit 0 ;;
  *"is-active"*) exit 3 ;;
  *) exit 1 ;;
esac
`)
	m := config.Machine{Clients: []string{"t3"}}
	probes := clientRemoteProbes(remoteProbeDoc(), script, "box", nil, m)
	if len(probes) != 2 {
		t.Fatalf("probes = %+v, want one per remote check", probes)
	}
	if probes[0].Component != "t3 preflight cli" || !probes[0].OK {
		t.Errorf("binary probe = %+v, want a passing t3 preflight cli", probes[0])
	}
	if probes[0].Command != "t3" || probes[0].Detail != "/usr/bin/t3" {
		t.Errorf("binary probe command/detail = %q/%q, want the declared bin and the resolved path",
			probes[0].Command, probes[0].Detail)
	}
	if probes[1].Component != "t3 preflight svc" || probes[1].OK {
		t.Errorf("probe = %+v, want a failing t3 preflight svc", probes[1])
	}
	if probes[1].Command != "systemctl --user is-active t3.service" {
		t.Errorf("probe command = %q, want the declared command", probes[1].Command)
	}
	if !strings.Contains(probes[1].Detail, "exited 3") {
		t.Errorf("probe detail = %q, want it to name the exit code", probes[1].Detail)
	}
	if probes[1].Advisory {
		t.Error("a blocking probe failure must not be advisory")
	}
}

// A transport failure is not a check result: the report says the checks
// did not run instead of showing a missing binary or a passed probe.
func TestClientRemoteProbesReportsATransportFailure(t *testing.T) {
	m := config.Machine{Clients: []string{"t3"}}
	probes := clientRemoteProbes(remoteProbeDoc(), filepath.Join(t.TempDir(), "missing.sh"), "box", nil, m)
	if len(probes) != 1 {
		t.Fatalf("probes = %+v, want one transport probe", probes)
	}
	if probes[0].OK {
		t.Errorf("transport probe OK = true, want false: %+v", probes[0])
	}
	if !strings.Contains(probes[0].Detail, "unreachable") {
		t.Errorf("transport probe detail = %q, want it to say the checks did not run", probes[0].Detail)
	}
}

// A failed check on a target that stops answering is unreachable, not a
// failed check: the report re-probes `true` before believing the failure.
func TestClientRemoteProbesTreatsAFailureAfterALostTargetAsUnreachable(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	script := filepath.Join(dir, "origin.sh")
	write(t, script, `#!/bin/sh
echo "$6" >> "`+calls+`"
case "$6" in
  *"command -v"*) exit 0 ;;
  *"; true") exit 1 ;;
  *"is-active"*) exit 3 ;;
esac
exit 1
`)
	m := config.Machine{Clients: []string{"t3"}}
	probes := clientRemoteProbes(remoteProbeDoc(), script, "box", nil, m)
	if len(probes) != 1 || probes[0].OK {
		t.Fatalf("probes = %+v, want a single failing transport probe", probes)
	}
	if !strings.Contains(probes[0].Detail, "unreachable") {
		t.Errorf("detail = %q, want it to say the checks did not run", probes[0].Detail)
	}
}
