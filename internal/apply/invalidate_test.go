package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// invalidationOrigin wires a Doc to a fake origin that records every
// command it is asked to run, so a test can prove what the kit did on the
// machine.
//
// The fake answers `exists` with "yes", so apply reaches the component
// loop instead of the create path. Every `exec` is appended to the calls
// file, so a test can see which component's script ran.
func invalidationOrigin(t *testing.T) (*config.Doc, config.Machine, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(dir, "calls")
	script := `#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec) echo "$*" >> "$CALLS" ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CALLS", calls)

	instance := "work1"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec", "push"}},
		},
		Components: map[string]*config.Component{},
	}
	m := config.Machine{Origin: &instance}
	return d, m, calls
}

// writeComponent puts a component's scripts on disk under the kit
// directory, so pushComponent can find them.
func writeComponent(t *testing.T, d *config.Doc, name string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(d.Dir, "components", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for file, body := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// callsFile returns the recorded commands.
func callsFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return string(data)
}

// TestInvalidateRestartsTheInvalidatedComponent: a component that changed
// something invalidates the component it names, and the kit runs that
// component's restart script.
func TestInvalidateRestartsTheInvalidatedComponent(t *testing.T) {
	d, m, calls := invalidationOrigin(t)
	d.Components["router"] = &config.Component{
		Name: "router", Kind: config.KindConfigure, Program: "magpie",
		Invalidates: []string{"t3"},
	}
	d.Components["t3"] = &config.Component{
		Name: "t3", Kind: config.KindInstall, Restart: "restart.sh",
	}
	writeComponent(t, d, "router", map[string]string{
		"install.sh": "#!/usr/bin/env bash\nexit 0\n",
	})
	writeComponent(t, d, "t3", map[string]string{
		"restart.sh": "#!/usr/bin/env bash\necho restarted\n",
	})

	mc, err := newCtx(d, "box", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := invalidate(mc, d.Components["router"], true, "/tmp/stratum-test"); err != nil {
		t.Fatal(err)
	}
	got := callsFile(t, calls)
	if !strings.Contains(got, "restart.sh") {
		t.Fatalf("calls = %q, want the restart script to run", got)
	}
}

// TestInvalidateDoesNothingWhenNothingChanged: a no-op run must not bounce
// a healthy daemon. That is the whole point of the change marker.
func TestInvalidateDoesNothingWhenNothingChanged(t *testing.T) {
	d, m, calls := invalidationOrigin(t)
	d.Components["router"] = &config.Component{
		Name: "router", Kind: config.KindConfigure, Program: "magpie",
		Invalidates: []string{"t3"},
	}
	d.Components["t3"] = &config.Component{
		Name: "t3", Kind: config.KindInstall, Restart: "restart.sh",
	}

	mc, err := newCtx(d, "box", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := invalidate(mc, d.Components["router"], false, "/tmp/stratum-test"); err != nil {
		t.Fatal(err)
	}
	if got := callsFile(t, calls); got != "" {
		t.Fatalf("calls = %q, want nothing to run", got)
	}
}

// TestInvalidateSkipsAComponentWithNoRestartScript: a component that
// cannot be restarted cannot be invalidated. The kit says so rather than
// pretending it did something.
func TestInvalidateSkipsAComponentWithNoRestartScript(t *testing.T) {
	d, m, calls := invalidationOrigin(t)
	d.Components["router"] = &config.Component{
		Name: "router", Kind: config.KindConfigure, Program: "magpie",
		Invalidates: []string{"t3"},
	}
	d.Components["t3"] = &config.Component{Name: "t3", Kind: config.KindInstall}

	mc, err := newCtx(d, "box", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := invalidate(mc, d.Components["router"], true, "/tmp/stratum-test"); err != nil {
		t.Fatal(err)
	}
	if got := callsFile(t, calls); got != "" {
		t.Fatalf("calls = %q, want nothing to run", got)
	}
}

// TestInvalidateSkipsAnUnknownTarget: a component that was removed between
// the validate and the apply is not an error. The invalidation is about a
// running daemon, and there is none.
func TestInvalidateSkipsAnUnknownTarget(t *testing.T) {
	d, m, calls := invalidationOrigin(t)
	d.Components["router"] = &config.Component{
		Name: "router", Kind: config.KindConfigure, Program: "magpie",
		Invalidates: []string{"gone"},
	}

	mc, err := newCtx(d, "box", m)
	if err != nil {
		t.Fatal(err)
	}
	if err := invalidate(mc, d.Components["router"], true, "/tmp/stratum-test"); err != nil {
		t.Fatalf("an unknown invalidation target must not fail the apply: %v", err)
	}
	if got := callsFile(t, calls); got != "" {
		t.Fatalf("calls = %q, want nothing to run", got)
	}
}
