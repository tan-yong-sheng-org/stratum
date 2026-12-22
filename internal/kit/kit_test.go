package kit

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile writes a file under dir, creating parents.
func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// makeSource builds a small kit source.
func makeSource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "origins/ssh/origin.toml", "name = \"ssh\"\n")
	writeFile(t, dir, "origins/ssh/origin.sh", "#!/bin/sh\n")
	writeFile(t, dir, "components/pi/component.toml", "name = \"pi\"\n")
	writeFile(t, dir, "components/pi/install.sh", "#!/bin/sh\n")
	writeFile(t, dir, "clients/t3/client.toml", "name = \"t3\"\n")
	writeFile(t, dir, "schema/config.schema.json", "{}")
	return dir
}

func TestStatusEmptyInstalledIsAllAdded(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()

	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Changed() {
		t.Fatal("an empty installed kit must differ from a populated source")
	}
	got := map[string]string{}
	for _, p := range rep.Plugins {
		got[p.Axis+"/"+p.Name] = p.State
	}
	want := map[string]string{
		"origins/ssh":   StateAdded,
		"components/pi": StateAdded,
		"clients/t3":    StateAdded,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s state = %q, want %q", k, got[k], v)
		}
	}
	if !rep.SchemasChanged {
		t.Error("schemas must report changed when the installed kit has none")
	}
}

func TestStatusIdenticalIsSame(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}

	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Changed() {
		t.Fatalf("kit must be in sync after a sync, got %d change(s)", len(rep.ChangedPlugins()))
	}
	for _, p := range rep.Plugins {
		if p.State != StateSame {
			t.Errorf("%s/%s state = %q, want same", p.Axis, p.Name, p.State)
		}
	}
}

func TestStatusDetectsChangedContent(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	// Change the file's contents, not its name.
	writeFile(t, installed, "components/pi/install.sh", "#!/bin/sh\necho changed\n")

	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, p := range rep.Plugins {
		if p.Axis == "components" && p.Name == "pi" {
			found = true
			if p.State != StateChanged {
				t.Errorf("pi state = %q, want changed", p.State)
			}
		}
	}
	if !found {
		t.Fatal("pi not reported")
	}
	if !rep.Changed() {
		t.Error("a changed file must make the kit differ")
	}
}

func TestStatusDetectsAddedAndRemoved(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	// A plugin the source no longer has.
	writeFile(t, installed, "components/ghost/component.toml", "name = \"ghost\"\n")
	// A plugin the source has but the installed kit does not.
	if err := os.RemoveAll(filepath.Join(installed, "clients", "t3")); err != nil {
		t.Fatal(err)
	}

	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, p := range rep.Plugins {
		states[p.Axis+"/"+p.Name] = p.State
	}
	if states["components/ghost"] != StateRemoved {
		t.Errorf("components/ghost state = %q, want removed", states["components/ghost"])
	}
	if states["clients/t3"] != StateAdded {
		t.Errorf("clients/t3 state = %q, want added", states["clients/t3"])
	}
}

func TestSyncMirrorsTheSource(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	// A plugin only in the installed kit must go on the next sync.
	writeFile(t, installed, "components/ghost/component.toml", "name = \"ghost\"\n")

	res, err := Sync(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(res.Removed, "components/ghost") {
		t.Errorf("Removed = %v, want components/ghost", res.Removed)
	}
	if _, err := os.Stat(filepath.Join(installed, "components", "ghost")); !os.IsNotExist(err) {
		t.Error("the stale plugin must be gone after a sync")
	}
}

func TestSyncCopiesNestedFiles(t *testing.T) {
	src := t.TempDir()
	writeFile(t, src, "components/pi/install.sh", "#!/bin/sh\n")
	writeFile(t, src, "components/pi/runtimes/podman/recipe.toml", "image = \"x\"\n")

	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(installed, "components", "pi", "runtimes", "podman", "recipe.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "image = \"x\"\n" {
		t.Errorf("nested file = %q", got)
	}
}

func TestSyncReplacesChangedFiles(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	writeFile(t, installed, "components/pi/install.sh", "stale content\n")
	writeFile(t, src, "components/pi/install.sh", "fresh content\n")

	if _, err := Sync(src, installed); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(installed, "components", "pi", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "fresh content\n" {
		t.Errorf("install.sh = %q, want the source's content", got)
	}
}

func TestStatusMissingSource(t *testing.T) {
	rep, err := Status(filepath.Join(t.TempDir(), "nope"), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !rep.SourceMissing {
		t.Error("a missing source must be reported")
	}
	if rep.Changed() {
		t.Error("a missing source is not a drift")
	}
}

func TestSyncMissingSourceFails(t *testing.T) {
	if _, err := Sync(filepath.Join(t.TempDir(), "nope"), t.TempDir()); err == nil {
		t.Fatal("sync from a missing source must fail")
	}
}

// TestDirHashDistinguishesContent guards the check that everything else
// rests on: two different files must not hash the same.
func TestDirHashDistinguishesContent(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "a.txt", "one")
	h1, err := dirHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "a.txt", "two")
	h2, err := dirHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h2 {
		t.Fatal("different content must hash differently")
	}
	writeFile(t, dir, "a.txt", "one")
	writeFile(t, dir, "b.txt", "one")
	h3, err := dirHash(dir)
	if err != nil {
		t.Fatal(err)
	}
	if h1 == h3 {
		t.Fatal("a different file set must hash differently")
	}
}

// makeVersionedSource builds a kit source whose manifests declare a version.
func makeVersionedSource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "origins/ssh/origin.toml", "name = \"ssh\"\nversion = \"1.2.0\"\n")
	writeFile(t, dir, "components/pi/component.toml", "name = \"pi\"\nversion = \"0.9.0\"\n")
	writeFile(t, dir, "clients/t3/client.toml", "name = \"t3\"\nversion = \"3.0.0\"\n")
	writeFile(t, dir, "schema/config.schema.json", "{}")
	return dir
}

// TestStatusReadsPluginVersions covers the manifest version of every plugin
// the source ships.
func TestStatusReadsPluginVersions(t *testing.T) {
	src := makeVersionedSource(t)
	installed := t.TempDir()
	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Plugins) != 3 {
		t.Fatalf("got %d plugins, want 3", len(rep.Plugins))
	}
	want := map[string]string{
		"origins/ssh":   "1.2.0",
		"components/pi": "0.9.0",
		"clients/t3":    "3.0.0",
	}
	for _, p := range rep.Plugins {
		key := p.Axis + "/" + p.Name
		if p.Version != want[key] {
			t.Errorf("%s version = %q, want %q", key, p.Version, want[key])
		}
	}
}

// TestStatusReportsTheInstalledVersionOfARemovedPlugin covers a plugin the
// source has dropped: the version shown is the installed one.
func TestStatusReportsTheInstalledVersionOfARemovedPlugin(t *testing.T) {
	src := makeVersionedSource(t)
	if err := os.RemoveAll(filepath.Join(src, "clients", "t3")); err != nil {
		t.Fatal(err)
	}
	installed := t.TempDir()
	writeFile(t, installed, "clients/t3/client.toml", "name = \"t3\"\nversion = \"3.0.0\"\n")
	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range rep.Plugins {
		if p.Axis != "clients" || p.Name != "t3" {
			continue
		}
		if p.State != StateRemoved {
			t.Errorf("state = %q, want %q", p.State, StateRemoved)
		}
		if p.Version != "3.0.0" {
			t.Errorf("version = %q, want %q", p.Version, "3.0.0")
		}
		return
	}
	t.Error("no report for the removed clients/t3 plugin")
}

// TestFormatReportShowsThePluginVersion covers the version column of the
// report.
func TestFormatReportShowsThePluginVersion(t *testing.T) {
	src := makeVersionedSource(t)
	installed := t.TempDir()
	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	out := FormatReport(rep)
	if !containsSubstring(out, "1.2.0") {
		t.Errorf("report does not show the version:\n%s", out)
	}
}

func TestFormatReport(t *testing.T) {
	src := makeSource(t)
	installed := t.TempDir()
	rep, err := Status(src, installed)
	if err != nil {
		t.Fatal(err)
	}
	out := FormatReport(rep)
	for _, want := range []string{"kit source", "kit installed", "components", "pi"} {
		if !contains([]string{want}, want) || !containsSubstring(out, want) {
			t.Errorf("report missing %q:\n%s", want, out)
		}
	}
}

// containsSubstring reports whether s contains sub.
func containsSubstring(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

// indexOf returns the index of sub in s, or -1.
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
