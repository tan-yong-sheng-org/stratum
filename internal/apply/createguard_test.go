package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The create guard (ADR-011). These tests reproduce the 2026-12-07
// incident exactly: an origin instance whose vendor-side machine is named
// something other than the machine key in config.toml.
//
// The failure the guard prevents: `exists work1` answered 404 because
// the account held `build-runner`, and apply read that as "does not
// exist" and created a second, paid machine.

// guardOrigin builds a Doc whose fake origin holds `held` (the names the
// vendor side has) and whose config names `configured`.
//
// The fake origin answers `exists <name>` with "no" for every name, so
// apply always reaches the create path where the guard lives.
func guardOrigin(t *testing.T, held []string, configured []string, lifecycle string, verbs []string) (*config.Doc, config.Machine, string) {
	t.Helper()
	d, m, marker := guardOriginMulti(t, map[string][]string{"work1": held}, configured, lifecycle, verbs)
	return d, m, marker
}

// guardOriginMulti is guardOrigin for a fleet where each origin instance
// holds a different set of machines. The fake plugin reads the set from
// the instance's own settings, so one script serves every instance.
func guardOriginMulti(t *testing.T, held map[string][]string, configured []string, lifecycle string, verbs []string) (*config.Doc, config.Machine, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "create-ran")

	// The list output is a JSON array of objects with a name field, the
	// shape the instabox plugin produces. The names come from the
	// instance's own setting, so two instances of one plugin type can
	// hold different machines - the way two vendor accounts do.
	script := `#!/usr/bin/env bash
case "$1" in
  exists) exit 1 ;;
  list)
    names="${STRATUM_ORIGIN_HELD:-}"
    printf '['
    first=1
    for n in ${names//,/ }; do
      [ "$first" = 1 ] || printf ','
      first=0
      printf '{"id":"id-%s","name":"%s"}' "$n" "$n"
    done
    printf ']'
    ;;
  create) touch "$STRATUM_TEST_MARKER" ; exit 0 ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	origins := map[string]config.Origin{}
	for inst, names := range held {
		origins[inst] = config.Origin{
			Type:      "fake",
			Lifecycle: lifecycle,
			Settings:  map[string]any{"held": strings.Join(names, ",")},
		}
	}
	machines := map[string]config.Machine{}
	for _, c := range configured {
		o := "work1"
		machines[c] = config.Machine{Origin: &o}
	}
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  origins,
			Machines: machines,
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: verbs},
		},
	}
	instance := "work1"
	m := config.Machine{Origin: &instance}
	return d, m, marker
}

// TestGuardRefusesTheIncidentMachine is the case that actually happened:
// the origin holds `build-runner`, the config names `work1`, and apply
// must refuse to create `work1`.
func TestGuardRefusesTheIncidentMachine(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner"},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine; the origin already holds build-runner")
	}
	msg := err.Error()
	if !strings.Contains(msg, "build-runner") {
		t.Errorf("the refusal does not name the unlisted machine: %s", msg)
	}
	if !strings.Contains(msg, "work1") {
		t.Errorf("the refusal does not name the machine it refused to create: %s", msg)
	}
	if !strings.Contains(msg, "allow-unlisted") {
		t.Errorf("the refusal does not say how to override it: %s", msg)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran; the guard did not stop it")
	}
}

// TestGuardRefusesWhenTheConfigNamesAnotherMachine covers the same
// incident from the other side: the origin holds the machine the config
// does not name, and the config names one that does not exist.
func TestGuardRefusesWhenTheConfigNamesAnotherMachine(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner", "dev-box"},
		[]string{"work1", "work2"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine; the origin already holds unlisted machines")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran; the guard did not stop it")
	}
}

// TestGuardAllowsCreateWhenNothingIsUnlisted is the normal path: the
// origin holds only machines the config names, so the create proceeds.
func TestGuardAllowsCreateWhenNothingIsUnlisted(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"work3"},
		[]string{"work3"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	created, err := ensureOrigin(d, "work3", m, Options{})
	if err != nil {
		t.Fatalf("ensureOrigin = %v, want the create to go ahead", err)
	}
	if !created {
		t.Error("ensureOrigin did not report the create")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("the create did not run")
	}
}

// TestGuardIgnoresAdoptedOrigins: on an adopted origin the kit does not
// own what is there, so an unlisted machine is normal and must not stop
// a create.
func TestGuardIgnoresAdoptedOrigins(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"somebody-elses-box"},
		[]string{"work1"},
		"adopted",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	created, err := ensureOrigin(d, "work1", m, Options{})
	if err != nil {
		t.Fatalf("ensureOrigin = %v, want the create to go ahead on an adopted origin", err)
	}
	if !created {
		t.Error("ensureOrigin did not report the create")
	}
}

// TestGuardRefusesWhenListFails: a list that errors is unknown, not
// empty. An unknown list must refuse, or the guard fails open and the
// incident happens anyway.
func TestGuardRefusesWhenListFails(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	// Replace the fake origin with one whose list exits non-zero.
	dir := d.PluginDirs["origins/fake"]
	if dir == "" {
		dir = filepath.Join(d.Dir, "origins", "fake")
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo boom >&2; exit 2 ;;\n  create) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine although the list failed")
	}
	if !strings.Contains(err.Error(), "refusing to create") {
		t.Errorf("the refusal does not say it refused: %s", err.Error())
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran; a failed list must not be read as an empty list")
	}
}

// TestGuardRefusesWhenListIsUnreadable: output that is neither a JSON
// array nor a list of names is unknown. The kit must not guess.
func TestGuardRefusesWhenListIsUnreadable(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	dir := filepath.Join(d.Dir, "origins", "fake")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo '{\"machines\":[]}' ;;\n  create) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine although the list was unreadable")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran; an unreadable list must not be read as an empty list")
	}
}

// TestGuardReadsOnlyStdout: a plugin that prints diagnostics on stderr
// must not corrupt the inventory the guard parses. Before the split
// capture, stderr was merged into stdout and a diagnostic line could
// invent a machine name (refusing every create) or break the parse.
func TestGuardReadsOnlyStdout(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	dir := filepath.Join(d.Dir, "origins", "fake")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo 'deprecated: list is slow' >&2; echo '[]' ;;\n  create) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	created, err := ensureOrigin(d, "work1", m, Options{})
	if err != nil {
		t.Fatalf("ensureOrigin = %v; a stderr diagnostic must not affect the guard", err)
	}
	if !created {
		t.Error("ensureOrigin did not create; the empty fleet should allow it")
	}
}

// TestGuardRefusesWhenStdoutIsEmptyButStderrIsNot: a plugin that prints
// its answer on the wrong stream hands the guard an empty fleet, which
// reads as "nothing to protect". Empty stdout with diagnostics on
// stderr is unknown, not empty.
func TestGuardRefusesWhenStdoutIsEmptyButStderrIsNot(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	dir := filepath.Join(d.Dir, "origins", "fake")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo 'the fleet is empty' >&2; exit 0 ;;\n  create) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine although the list printed nothing on stdout")
	}
	if !strings.Contains(err.Error(), "nothing on stdout") {
		t.Errorf("the refusal does not say what is wrong: %s", err.Error())
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran; an unreadable fleet must not be read as an empty one")
	}
}

// TestGuardSurfacesListStderr: when the list fails, the plugin's stderr
// is the diagnostic the operator needs. It must reach the error.
func TestGuardSurfacesListStderr(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	dir := filepath.Join(d.Dir, "origins", "fake")
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo 'quota exceeded: maxMachines 1' >&2; exit 3 ;;\n  create) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(dir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "maxMachines") {
		t.Errorf("the plugin's stderr did not reach the error: %s", err.Error())
	}
}

// TestGuardRefusesWhenOriginHasNoListVerb: an origin the kit cannot list
// cannot be guarded. The kit refuses rather than creating blind.
func TestGuardRefusesWhenOriginHasNoListVerb(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner"},
		[]string{"work1"},
		"owned",
		[]string{"exists", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	_, err := ensureOrigin(d, "work1", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin created the machine on an origin it cannot list")
	}
	if !strings.Contains(err.Error(), "list") {
		t.Errorf("the refusal does not explain that the origin has no list verb: %s", err.Error())
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran on an unguarded origin")
	}
}

// TestGuardAllowsWithAllowUnlisted: the override names the machine, and
// the create proceeds.
func TestGuardAllowsWithAllowUnlisted(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner"},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	created, err := ensureOrigin(d, "work1", m, Options{AllowUnlisted: []string{"work1:build-runner"}})
	if err != nil {
		t.Fatalf("ensureOrigin = %v, want --allow-unlisted to let the create through", err)
	}
	if !created {
		t.Error("ensureOrigin did not report the create")
	}
}

// TestGuardOverrideNamesOneMachine: the override names a machine, so an
// override for one unlisted machine does not silently permit another.
func TestGuardOverrideNamesOneMachine(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner", "dev-box"},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	_, err := ensureOrigin(d, "work1", m, Options{AllowUnlisted: []string{"work1:dev-box"}})
	if err == nil {
		t.Fatal("an override for work1:dev-box permitted an unlisted work1:build-runner as well")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran")
	}
}

// TestGuardOverrideIsScopedToTheOriginInstance: the same machine name
// on two origin instances is two different machines. An override that
// names work2:foo says nothing about work1:foo.
func TestGuardOverrideIsScopedToTheOriginInstance(t *testing.T) {
	d, m, marker := guardOrigin(t,
		[]string{"build-runner"},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	_, err := ensureOrigin(d, "work1", m, Options{AllowUnlisted: []string{"work2:build-runner"}})
	if err == nil {
		t.Fatal("an override for work2:build-runner permitted work1:build-runner")
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the create ran")
	}
}

// TestGuardComparesPerOriginInstance: the guard asks whether THIS origin
// holds a machine this config does not name. A machine on a different
// origin instance is none of this origin's business.
func TestGuardComparesPerOriginInstance(t *testing.T) {
	// work1 holds nothing; work2 holds work3. The guard asks whether
	// work1 holds a machine this config does not name. It does not, so
	// the create goes ahead - work3 is work2's business.
	d, m, marker := guardOriginMulti(t,
		map[string][]string{"work1": {}, "work2": {"work3"}},
		[]string{"work1"},
		"owned",
		[]string{"exists", "list", "exec", "push", "create"})
	t.Setenv("STRATUM_TEST_MARKER", marker)

	other := "work2"
	d.Config.Machines["work3"] = config.Machine{Origin: &other}

	created, err := ensureOrigin(d, "work1", m, Options{})
	if err != nil {
		t.Fatalf("ensureOrigin = %v, want the create to go ahead: work3 belongs to another origin", err)
	}
	if !created {
		t.Error("ensureOrigin did not report the create")
	}
}

func TestParseListedMachines(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
		err  bool
	}{
		{name: "json array", in: `[{"id":"a","name":"build-runner"}]`, want: []string{"build-runner"}},
		{name: "json array empty", in: `[]`, want: nil},
		// Empty output is not an empty fleet: silence means the listing
		// produced nothing, and the guard would read it as "nothing to
		// protect".
		{name: "empty output", in: "", err: true},
		{name: "plain lines", in: "build-runner\ndev-box\n", want: []string{"build-runner", "dev-box"}},
		{name: "json object", in: `{"machines":[]}`, err: true},
		{name: "not json at all", in: "<<error>>", want: []string{"<<error>>"}},
		// An entry with no usable name is a contract violation: dropping
		// it would let the guard pass on an origin that holds machines.
		{name: "json entry without a name", in: `[{"id":"abc"}]`, err: true},
		{name: "json entry with blank name", in: `[{"name":"  "}]`, err: true},
		{name: "json null entry", in: `[null]`, err: true},
		{name: "json two named entries", in: `[{"name":"a"},{"name":"b"}]`, want: []string{"a", "b"}},
		// encoding/json keeps the last value for a repeated key, so an
		// ambiguous entry must be an error, not a silent pick: it could
		// read an unlisted machine as a configured one.
		{name: "json duplicate name key", in: `[{"name":"unlisted","name":"configured"}]`, err: true},
		{name: "json duplicate key elsewhere", in: `[{"id":"a","id":"b","name":"ok"}]`, want: []string{"ok"}},
		// `[]` is the empty-fleet JSON shape, so a plain-line machine
		// named [] would be invisible to the guard. Config validation
		// rejects names starting with [ or { for exactly this reason;
		// the parser keeps the JSON reading.
		{name: "plain-line brackets read as json", in: "[]", want: nil},
		// Plain-line names are kept verbatim: trimming could turn a
		// machine the config does not name into one it does.
		{name: "line keeps leading space", in: "dev-box\n padded", want: []string{"dev-box", " padded"}},
		{name: "crlf lines", in: "dev-box\r\nother\r\n", want: []string{"dev-box", "other"}},
		// Boundary whitespace is part of the name: TrimSpace would eat
		// it before the line split and turn an unlisted machine into
		// one the config names.
		{name: "trailing space on last line", in: "dev-box\nother ", want: []string{"dev-box", "other "}},
		{name: "leading space on first line", in: " dev-box\nother", want: []string{" dev-box", "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseListedMachines(tc.in)
			if tc.err {
				if err == nil {
					t.Fatalf("parseListedMachines(%q) = %v, want an error", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseListedMachines(%q) = %v", tc.in, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("parseListedMachines(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("parseListedMachines(%q) = %v, want %v", tc.in, got, tc.want)
				}
			}
		})
	}
}

func TestRunCaptureTimeout(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "slow.sh")
	if err := os.WriteFile(script, []byte("#!/usr/bin/env bash\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, _, err := runCaptureTimeout(script, nil, nil, 200*time.Millisecond)
	if err == nil {
		t.Fatal("runCaptureTimeout returned no error for a hung plugin")
	}
	if time.Since(start) > 10*time.Second {
		t.Fatalf("runCaptureTimeout did not kill the plugin promptly: %v", time.Since(start))
	}
}

func TestSanitizeOutput(t *testing.T) {
	got := sanitizeOutput("line1\x1b[2Jline2\n\tindented")
	want := "line1?[2Jline2\n\tindented"
	if got != want {
		t.Fatalf("sanitizeOutput = %q, want %q", got, want)
	}
	long := sanitizeOutput(strings.Repeat("x", 500))
	if !strings.HasSuffix(long, "...") {
		t.Fatalf("sanitizeOutput did not mark truncation: %q", long)
	}
	if len(long) > 410 {
		t.Fatalf("sanitizeOutput did not cap long output: %d chars", len(long))
	}
}
