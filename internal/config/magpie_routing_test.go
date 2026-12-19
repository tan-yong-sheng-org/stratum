package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The magpie-routing component (issue #93) converges magpie's providers,
// groups and their order through converge.py, and records what a
// successful converge owns in owned.json under the state dir. These
// tests run the real script against a temp HOME, a temp state dir and a
// fake magpie on PATH, so the purge contract - remove only what the
// ownership record names - is enforced by the script itself.

const magpieRoutingComponentDir = "../../config/components/magpie-routing"

// magpieRoutingRun is one converge.py invocation plus the temp dirs it
// ran against. callsLog is where the fake magpie records its argv; it
// stays absent when magpie was never called.
type magpieRoutingRun struct {
	dir       string
	home      string
	xdgConfig string
	xdgState  string
	callsLog  string
}

func newMagpieRoutingRun(t *testing.T) *magpieRoutingRun {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}
	r := &magpieRoutingRun{dir: t.TempDir()}
	r.home = filepath.Join(r.dir, "home")
	r.xdgConfig = filepath.Join(r.dir, "xdg-config")
	r.xdgState = filepath.Join(r.dir, "xdg-state")
	r.callsLog = filepath.Join(r.dir, "calls.log")

	bin := filepath.Join(r.dir, "bin")
	for _, d := range []string{bin,
		filepath.Join(r.xdgConfig, "magpie"),
		filepath.Join(r.xdgState, "stratum", "magpie-routing")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// The fake magpie only records that it was called; converge.py
	// treats exit 0 as success. The script lives outside the XDG dirs so
	// config_dir() does not mistake it for a portable magpie.
	fake := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> '" + r.callsLog + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "magpie"),
		[]byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *magpieRoutingRun) env(extra ...string) []string {
	env := []string{
		"PATH=" + filepath.Join(r.dir, "bin") + ":/usr/bin:/bin",
		"HOME=" + r.home,
		"XDG_CONFIG_HOME=" + r.xdgConfig,
		"XDG_STATE_HOME=" + r.xdgState,
	}
	return append(env, extra...)
}

func (r *magpieRoutingRun) run(t *testing.T, extraEnv ...string) (string, error) {
	t.Helper()
	comp, err := filepath.Abs(magpieRoutingComponentDir)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("python3",
		filepath.Join(comp, "converge.py"), "uninstall")
	cmd.Env = r.env(extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// magpieCalls returns the argv lines the fake magpie recorded, or nil
// when it was never invoked.
func (r *magpieRoutingRun) magpieCalls(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(r.callsLog)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var calls []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line != "" {
			calls = append(calls, line)
		}
	}
	return calls
}

func (r *magpieRoutingRun) seedProviders(t *testing.T) {
	t.Helper()
	data := `{"providers":[{"id":"relay","name":"Relay"}],` +
		`"groups":[{"id":"coding","name":"Coding","members":["relay/m1"]}]}` + "\n"
	path := filepath.Join(r.xdgConfig, "magpie", "providers.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (r *magpieRoutingRun) writeOwned(t *testing.T, body string) {
	t.Helper()
	path := filepath.Join(r.xdgState, "stratum", "magpie-routing", "owned.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A purge with no readable ownership record must own nothing: without
// the record there is no proof this component ever converged those ids,
// so falling back to the current declarations could delete providers or
// groups a successful converge never recorded.
func TestMagpieRoutingPurgeWithoutOwnershipRecordOwnsNothing(t *testing.T) {
	cases := map[string]func(t *testing.T, r *magpieRoutingRun){
		"missing record": func(t *testing.T, r *magpieRoutingRun) {},
		"malformed record": func(t *testing.T, r *magpieRoutingRun) {
			r.writeOwned(t, "{not json")
		},
	}
	for name, arrange := range cases {
		t.Run(name, func(t *testing.T) {
			r := newMagpieRoutingRun(t)
			r.seedProviders(t)
			arrange(t, r)

			out, err := r.run(t,
				"STRATUM_PURGE=1",
				`STRATUM_COMPONENT_PROVIDERS={"relay":{"name":"Relay"}}`,
				`STRATUM_COMPONENT_GROUPS={"coding":{"name":"Coding"}}`)
			if err != nil {
				t.Fatalf("uninstall failed: %v\n%s", err, out)
			}
			if calls := r.magpieCalls(t); len(calls) != 0 {
				t.Fatalf("purge called magpie without an ownership record: %v", calls)
			}
			if !strings.Contains(out, "nothing this component owns") {
				t.Fatalf("unexpected output: %s", out)
			}
		})
	}
}

// The positive control: with a readable ownership record the same purge
// does remove exactly the recorded ids, so the test above is measuring
// the record, not a magpie that never gets called.
func TestMagpieRoutingPurgeWithOwnershipRecordRemovesOwned(t *testing.T) {
	r := newMagpieRoutingRun(t)
	r.seedProviders(t)
	r.writeOwned(t, `{"providers":["relay"],"groups":["coding"]}`+"\n")

	out, err := r.run(t, "STRATUM_PURGE=1")
	if err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}
	calls := r.magpieCalls(t)
	want := []string{"provider rm relay", "group rm coding"}
	if len(calls) != len(want) || calls[0] != want[0] || calls[1] != want[1] {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

// parse_tokens feeds the convergence comparisons. A non-finite token
// string ("nan", "inf", "1e999") parses as a float but has no integer
// form; it must come back as text so magpie validates it, not crash
// convergence with ValueError/OverflowError.
func TestMagpieRoutingTokenHelpersPassThroughNonFinite(t *testing.T) {
	comp, err := filepath.Abs(magpieRoutingComponentDir)
	if err != nil {
		t.Fatal(err)
	}
	program := `
import values
for v in ("nan", "inf", "1e999"):
    got = values.parse_tokens(v)
    if got != v:
        raise AssertionError((v, got))
if values.parse_tokens("200k") != 200000:
    raise AssertionError("200k")
if values.canon_tokens("nan") != "nan":
    raise AssertionError("canon_tokens nan")
`
	cmd := exec.Command("python3", "-c", program)
	cmd.Env = append(os.Environ(), "PYTHONPATH="+comp)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("values.py helpers failed: %v\n%s", err, out)
	}
}
