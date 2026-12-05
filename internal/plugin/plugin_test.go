package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFile writes a file under dir.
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

// makeKit builds a kit directory with one plugin per axis.
func makeKit(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, dir, "components/pi/component.toml", "name = \"pi\"\nkind = \"install\"\n")
	writeFile(t, dir, "components/pi/install.sh", "#!/bin/sh\necho pi\n")
	writeFile(t, dir, "components/pi/runtimes/podman/recipe.toml", "image = \"x\"\n")
	writeFile(t, dir, "origins/ssh/origin.toml", "name = \"ssh\"\n")
	writeFile(t, dir, "origins/ssh/origin.sh", "#!/bin/sh\n")
	writeFile(t, dir, "clients/t3/client.toml", "name = \"t3\"\n")
	writeFile(t, dir, "clients/t3/link.sh", "#!/bin/sh\n")
	return dir
}

func TestParseRef(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		axis, name, err := ParseRef("components/pi")
		if err != nil {
			t.Fatal(err)
		}
		if axis != "components" || name != "pi" {
			t.Fatalf("got %s/%s", axis, name)
		}
	})
	t.Run("no slash", func(t *testing.T) {
		if _, _, err := ParseRef("pi"); err == nil {
			t.Fatal("expected an error")
		}
	})
	t.Run("unknown axis", func(t *testing.T) {
		if _, _, err := ParseRef("widgets/pi"); err == nil {
			t.Fatal("expected an error")
		}
	})
	t.Run("nested name", func(t *testing.T) {
		if _, _, err := ParseRef("components/a/b"); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestEjectCopiesTheWholeBundle(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	res, err := Eject(kit, user, "components", "pi", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Key != "user/pi" {
		t.Errorf("Key = %q, want user/pi", res.Key)
	}
	// Every file must be there, including the nested recipe.
	for _, rel := range []string{"component.toml", "install.sh", "runtimes/podman/recipe.toml"} {
		if _, err := os.Stat(filepath.Join(user, "components", "pi", rel)); err != nil {
			t.Errorf("%s not copied: %v", rel, err)
		}
	}
}

func TestEjectRewritesTheManifestName(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", "mypi"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(user, "components", "mypi", "component.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "name = \"mypi\"\nkind = \"install\"\n" {
		t.Errorf("manifest = %q, want the name rewritten and nothing else changed", got)
	}
}

func TestEjectKeepsTheBuiltinIntact(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", "mypi"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(kit, "components", "pi", "component.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); got != "name = \"pi\"\nkind = \"install\"\n" {
		t.Errorf("the built-in was modified: %q", got)
	}
}

func TestEjectRefusesToOverwrite(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", ""); err != nil {
		t.Fatal(err)
	}
	// A second eject must fail rather than destroy the user's edits.
	writeFile(t, user, "components/pi/component.toml", "name = \"pi\"\nkind = \"install\"\n# MY EDIT\n")
	_, err := Eject(kit, user, "components", "pi", "")
	if err == nil {
		t.Fatal("ejecting twice must fail")
	}
	data, _ := os.ReadFile(filepath.Join(user, "components", "pi", "component.toml"))
	if string(data) == "" {
		t.Fatal("the user's file was destroyed")
	}
}

func TestEjectUnknownPluginFails(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()
	if _, err := Eject(kit, user, "components", "ghost", ""); err == nil {
		t.Fatal("expected an error")
	}
}

func TestEjectRejectsPathSeparators(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()
	if _, err := Eject(kit, user, "components", "pi", "../escape"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestResetDeletesOnlyTheUserCopy(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", ""); err != nil {
		t.Fatal(err)
	}
	path, err := Reset(user, "components", "pi")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("the user copy must be gone")
	}
	// The built-in must still be there.
	if _, err := os.Stat(filepath.Join(kit, "components", "pi", "component.toml")); err != nil {
		t.Error("the built-in must survive a reset")
	}
}

func TestResetOfANonEjectedPluginFails(t *testing.T) {
	user := t.TempDir()
	if _, err := Reset(user, "components", "pi"); err == nil {
		t.Fatal("expected an error")
	}
}

// TestResetRemovesEmptyAxisDir covers the case where a reset empties the
// axis directory: it must not leave a stray components/ behind.
func TestResetRemovesEmptyAxisDir(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Reset(user, "components", "pi"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(user, "components")); !os.IsNotExist(err) {
		t.Error("the emptied axis directory must be removed")
	}
}

// TestResetKeepsAxisDirWhenOtherPluginsRemain covers the inverse: a reset
// must not remove the axis directory while other plugins still live in it.
func TestResetKeepsAxisDirWhenOtherPluginsRemain(t *testing.T) {
	kit := makeKit(t)
	writeFile(t, kit, "components/codex/component.toml", "name = \"codex\"\nkind = \"install\"\n")
	writeFile(t, kit, "components/codex/install.sh", "#!/bin/sh\necho codex\n")
	user := t.TempDir()

	for _, name := range []string{"pi", "codex"} {
		if _, err := Eject(kit, user, "components", name, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Reset(user, "components", "pi"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(user, "components", "codex")); err != nil {
		t.Error("the other plugin must survive")
	}
	if _, err := os.Stat(filepath.Join(user, "components")); err != nil {
		t.Error("the axis directory must stay while a plugin remains")
	}
}

func TestDiffReportsChanges(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", ""); err != nil {
		t.Fatal(err)
	}
	writeFile(t, user, "components/pi/install.sh", "#!/bin/sh\necho changed\n")
	writeFile(t, user, "components/pi/extra.sh", "#!/bin/sh\n")
	if err := os.Remove(filepath.Join(user, "components", "pi", "runtimes", "podman", "recipe.toml")); err != nil {
		t.Fatal(err)
	}

	diffs, err := Diff(kit, user, "components", "pi")
	if err != nil {
		t.Fatal(err)
	}
	states := map[string]string{}
	for _, d := range diffs {
		states[d.Path] = d.State
	}
	if states["install.sh"] != StateChanged {
		t.Errorf("install.sh = %q, want changed", states["install.sh"])
	}
	if states["extra.sh"] != StateOnlyUser {
		t.Errorf("extra.sh = %q, want only-user", states["extra.sh"])
	}
	if states["runtimes/podman/recipe.toml"] != StateOnlyBuiltin {
		t.Errorf("recipe.toml = %q, want only-builtin", states["runtimes/podman/recipe.toml"])
	}
}

func TestDiffOfANonEjectedPluginIsEmpty(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()
	diffs, err := Diff(kit, user, "components", "pi")
	if err != nil {
		t.Fatal(err)
	}
	if len(diffs) != 0 {
		t.Fatalf("expected no diffs, got %d", len(diffs))
	}
}

func TestList(t *testing.T) {
	kit := makeKit(t)
	user := t.TempDir()

	if _, err := Eject(kit, user, "components", "pi", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := Eject(kit, user, "clients", "t3", ""); err != nil {
		t.Fatal(err)
	}
	got, err := List(user)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "clients/t3" || got[1] != "components/pi" {
		t.Errorf("List = %v", got)
	}
}

// TestManifestNameIsTopLevelOnly guards the rewrite: a name inside a table
// is a different key and must not be rewritten.
func TestManifestNameIsTopLevelOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "component.toml")
	// The top-level name comes first; a name after a table header belongs
	// to that table, not to the manifest.
	writeFile(t, dir, "component.toml", "name = \"outer\"\n[agent]\ncli = \"x\"\n")
	if err := rewriteManifestName(path, "new"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	want := "name = \"new\"\n[agent]\ncli = \"x\"\n"
	if string(data) != want {
		t.Errorf("manifest = %q, want %q", data, want)
	}
}

// TestManifestWithOnlyATableNameGetsATopLevelOne guards the case where the
// manifest's only name is inside a table: the table's name is left alone
// and a top-level name is added.
func TestManifestWithOnlyATableNameGetsATopLevelOne(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "component.toml")
	writeFile(t, dir, "component.toml", "[agent]\ncli = \"x\"\n")
	if err := rewriteManifestName(path, "new"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	want := "name = \"new\"\n[agent]\ncli = \"x\"\n"
	if string(data) != want {
		t.Errorf("manifest = %q, want %q", data, want)
	}
}

// TestManifestWithoutANameGetsOne guards the case where the manifest has no
// name field at all.
func TestManifestWithoutANameGetsOne(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "component.toml", "kind = \"install\"\n")
	if err := rewriteManifestName(filepath.Join(dir, "component.toml"), "new"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "component.toml"))
	want := "name = \"new\"\nkind = \"install\"\n"
	if string(data) != want {
		t.Errorf("manifest = %q, want %q", data, want)
	}
}
