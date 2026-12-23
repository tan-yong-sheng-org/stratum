package status

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The Kody findings on the launch probe, each a host state that used to
// report healthy without the check having verified anything. Every case
// states the host as data; browserCheckExit runs the real one-line script
// against the stubs.
func TestT3BrowserSandboxCheckVerifiesBeforeItReports(t *testing.T) {
	refuses := "#!/bin/sh\necho 'No usable sandbox' >&2\nexit 1\n"
	launches := "#!/bin/sh\nexit 0\n"
	cases := []struct {
		name string
		host browserHost
		want int
	}{
		// The AppArmor flag gated the launch, so a host denying user
		// namespaces another way (kernel.unprivileged_userns_clone=0,
		// user.max_user_namespaces=0, seccomp) exited 0 without ever
		// launching the browser. The flag now only picks the remedy
		// after a failed launch; the launch itself always runs.
		{name: "userns denied without the apparmor flag still launches", host: browserHost{
			OS: "Linux", Restriction: "0",
			Profile: "profile t3-chrome-headless-shell {}\n", Browser: refuses,
		}, want: 2},
		{name: "restriction flag absent still launches", host: browserHost{
			OS:      "Linux",
			Profile: "profile t3-chrome-headless-shell {}\n", Browser: refuses,
		}, want: 2},
		// A probe without T3CODE_HOME looked under ~/.t3, found no
		// browser, and reported healthy while the real home - named only
		// by the systemd drop-in install.sh writes - held one. The base
		// dir now resolves from the drop-in the way upstream resolves it.
		{name: "browser home read from the systemd drop-in", host: browserHost{
			OS: "Linux", Restriction: "1",
			Profile:    "profile t3-chrome-headless-shell {}\n",
			DropinHome: t.TempDir(), Browser: refuses,
		}, want: 2},
		// Chrome refuses to sandbox as root ("Running as root without
		// --no-sandbox is not supported"), which does not match "No usable
		// sandbox", so a root probe used to fall through to exit 0. A root
		// probe with no user to drop to cannot verify anything: exit 3.
		{name: "root probe without a sudo user cannot verify", host: browserHost{
			OS: "Linux", Restriction: "1",
			Profile: "profile t3-chrome-headless-shell {}\n",
			UID:     "0", Browser: launches,
		}, want: 3},
		// The same refusal arriving from the browser's own output is the
		// backstop for a drop that did not happen.
		{name: "browser root refusal is unverified", host: browserHost{
			OS: "Linux", Restriction: "1",
			Profile: "profile t3-chrome-headless-shell {}\n",
			Browser: "#!/bin/sh\necho 'Running as root without --no-sandbox is not supported' >&2\nexit 1\n",
		}, want: 3},
		// A launch that fails for a reason nobody recognised - a missing
		// shared library, an exec format error, the 15s timeout killing it
		// - said nothing about the sandbox, but the script fell through to
		// exit 0 and reported the sandbox as configured. An unrecognised
		// launch result is unverified, not healthy.
		{name: "unrecognised launch failure is unverified", host: browserHost{
			OS: "Linux", Restriction: "1",
			Profile: "profile t3-chrome-headless-shell {}\n",
			Browser: "#!/bin/sh\necho 'error while loading shared libraries: libnss3.so' >&2\nexit 127\n",
		}, want: 3},
		// A launch that printed nothing and failed is the same case.
		{name: "silent launch failure is unverified", host: browserHost{
			OS: "Linux", Restriction: "1",
			Profile: "profile t3-chrome-headless-shell {}\n",
			Browser: "#!/bin/sh\nexit 1\n",
		}, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := browserCheckExit(t, tc.host); got != tc.want {
				t.Errorf("exit = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestT3BrowserSandboxUnverifiedMessageNamesTheLaunchFailure pins the
// remedy for exit 3. The most common trigger is a broken browser install
// (a missing shared library) or the 15s timeout firing, and an operator
// told only to "run the check as the machine's user" cannot fix either
// one - the message has to name the launch failure and the way to clear
// it.
func TestT3BrowserSandboxUnverifiedMessageNamesTheLaunchFailure(t *testing.T) {
	dir := browserFixture(t, "3")
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	p, found := browserProbe(t, r)
	if !found {
		t.Fatalf("no t3 browser sandbox probe in %+v", r.Machines[0].Probes)
	}
	for _, want := range []string{"launch failed or timed out", "t3 browser setup"} {
		if !strings.Contains(p.Command, want) {
			t.Errorf("command = %q, want it to mention %q", p.Command, want)
		}
	}
}

// only a confirmed block (exit 1 or 2) is advisory. A check that could not
// complete - exit 3, or any unexpected code - is an ordinary failure and
// lands in Problems, not in the degraded-capability note.
func TestLiveReportsT3BrowserSandboxCheckFailureAsAProblem(t *testing.T) {
	for _, code := range []string{"3", "99"} {
		dir := browserFixture(t, code)
		d, err := config.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		r, err := Live(d, "box")
		if err != nil {
			t.Fatal(err)
		}
		p, found := browserProbe(t, r)
		if !found {
			t.Fatalf("no t3 browser sandbox probe in %+v", r.Machines[0].Probes)
		}
		if p.OK {
			t.Errorf("code %s: probe OK = true, want false", code)
		}
		if p.Advisory {
			t.Errorf("code %s: probe Advisory = true, want false: only a confirmed block is advisory", code)
		}
		joined := strings.Join(r.Problems, "\n")
		if !strings.Contains(joined, "browser sandbox") {
			t.Errorf("code %s: problems = %q, want the failed check named", code, joined)
		}
	}
}
