package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestTheInstallDigestCoversTheRestartScript: apply runs a component's
// restart script, when another component invalidates this one. A kit
// release that fixed that script changed neither digest, so apply skipped
// the component and the fix never reached a host.
func TestTheInstallDigestCoversTheRestartScript(t *testing.T) {
	dir := codeFixture(t)
	before := digestOf(t, dir, "pi", true)

	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `install = "install.sh"`, "install = \"install.sh\"\nrestart = \"restart.sh\""))
	writeFile(t, filepath.Join(dir, "components", "pi", "restart.sh"), "#!/usr/bin/env bash\necho restarting\n")

	after := digestOf(t, dir, "pi", true)
	if before == after {
		t.Fatal("install digest did not change when the restart script changed")
	}
}

// TestTheInstallDigestCoversTheSyncRecipe: a sync component ships a tree
// that the merged config hash does not describe, so a changed source or
// destination would look unchanged.
func TestTheInstallDigestCoversTheSyncRecipe(t *testing.T) {
	dir := codeFixture(t)
	before := digestOf(t, dir, "pi", true)

	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"sync\"\nsource = \"archive:tree\"\ndestination = \"dest\"\nmode = \"mirror\""))
	writeFile(t, filepath.Join(dir, "archives", "tree", "a.txt"), "a\n")

	after := digestOf(t, dir, "pi", true)
	if after == "" {
		t.Fatal("install digest is empty for a sync component; apply would skip it forever")
	}
	if before == after {
		t.Fatal("install digest did not change when the sync recipe changed")
	}

	// The tree's CONTENT is what lands on the host, so a changed file
	// inside it has to change the digest.
	before = after
	writeFile(t, filepath.Join(dir, "archives", "tree", "a.txt"), "b\n")
	after = digestOf(t, dir, "pi", true)
	if before == after {
		t.Fatal("install digest did not change when the sync tree changed")
	}
}

// TestTheInstallDigestCoversThePackageSourceAndTargets: a package component
// hands an artifact to an agent, and the source is substituted into the
// agent's install template. Neither it nor the targets are in the merged
// config hash.
func TestTheInstallDigestCoversThePackageSourceAndTargets(t *testing.T) {
	dir := codeFixture(t)
	before := digestOf(t, dir, "pi", true)

	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"package\"\nsource = \"git@host/pkg\"\ntargets = \"all-agents\""))

	after := digestOf(t, dir, "pi", true)
	if after == "" {
		t.Fatal("install digest is empty for a package component; apply would skip it forever")
	}
	if before == after {
		t.Fatal("install digest did not change when the package source changed")
	}

	before = after
	body = readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `targets = "all-agents"`, "targets = \"pi\""))
	after = digestOf(t, dir, "pi", true)
	if before == after {
		t.Fatal("install digest did not change when the package targets changed")
	}
}

// TestAHelperWithTheSameBaseNameIsStillHashed: excluding another command's
// script by base name would hide a helper of the same name in another
// directory, and that helper is exactly the file a sourced helper could be.
func TestAHelperWithTheSameBaseNameIsStillHashed(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `install = "install.sh"`, "install = \"scripts/setup.sh\"\nupdate = \"update.sh\""))

	// A helper named update.sh in the script's own directory.
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "setup.sh"), "#!/usr/bin/env bash\nsource helper.sh\n")
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "helper.sh"), "#!/usr/bin/env bash\necho one\n")
	before := digestOf(t, dir, "pi", true)

	// The other command's script shares the base name. It lives at the
	// top of the component directory, so only the base name would match.
	writeFile(t, filepath.Join(dir, "components", "pi", "update.sh"), "#!/usr/bin/env bash\necho update\n")
	after := digestOf(t, dir, "pi", true)
	if before != after {
		t.Fatal("install digest changed when the other command's script was added")
	}

	// A helper with the same base name, in the script's directory, is a
	// different file and must be hashed.
	writeFile(t, filepath.Join(dir, "components", "pi", "scripts", "update.sh"), "#!/usr/bin/env bash\necho helper\n")
	after = digestOf(t, dir, "pi", true)
	if before == after {
		t.Fatal("install digest did not change when a same-named helper changed")
	}
}

// TestASyncComponentWithNoInstallScriptStillHasADigest: a sync component
// that ships a tree instead of running a script has no install script, so
// the digest must not come back empty. An empty digest reads as "unknown",
// and unknown never reads as "unchanged", so the component would re-apply
// forever - or, if the comparison treats it as unchanged, never re-apply
// at all.
func TestASyncComponentWithNoInstallScriptStillHasADigest(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"sync\"\nsource = \"archive:tree\"\ndestination = \"dest\"\nmode = \"mirror\""))
	writeFile(t, filepath.Join(dir, "archives", "tree", "a.txt"), "a\n")

	// The component has no install script: it ships a tree.
	writeFile(t, manifest, replaceOnce(readFile(t, manifest), `install = "install.sh"`, "# no install script"))

	digest := digestOf(t, dir, "pi", true)
	if digest == "" {
		t.Fatal("install digest is empty for a sync component with no install script")
	}

	// A changed recipe changes the digest.
	before := digest
	writeFile(t, filepath.Join(dir, "archives", "tree", "a.txt"), "b\n")
	if before == digestOf(t, dir, "pi", true) {
		t.Fatal("install digest did not change when the sync tree changed")
	}
}

// TestTheSyncArchiveHashCoversEntryMetadata: the sync tar writer preserves
// symlink targets and permissions, so the digest must distinguish trees
// that differ only in those properties.
func TestTheSyncArchiveHashCoversEntryMetadata(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"sync\"\nsource = \"archive:tree\"\ndestination = \"dest\"\nmode = \"mirror\""))
	archive := filepath.Join(dir, "archives", "tree")
	writeFile(t, filepath.Join(archive, "a.txt"), "same\n")
	if err := os.Chmod(filepath.Join(archive, "a.txt"), 0o644); err != nil {
		t.Fatal(err)
	}

	before := digestOf(t, dir, "pi", true)

	// Changing only the executable bit changes the shipped tree.
	if err := os.Chmod(filepath.Join(archive, "a.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if after := digestOf(t, dir, "pi", true); before == after {
		t.Fatal("install digest did not change when an archive entry's permissions changed")
	}

	// Directory headers are shipped too, so their mode must affect the digest.
	nested := filepath.Join(archive, "nested")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	beforeDir := digestOf(t, dir, "pi", true)
	if err := os.Chmod(nested, 0o700); err != nil {
		t.Fatal(err)
	}
	if after := digestOf(t, dir, "pi", true); beforeDir == after {
		t.Fatal("install digest did not change when an archive directory's permissions changed")
	}

	// A symlink's target is part of the shipped tree, even when its
	// contents match a regular file's contents.
	link := filepath.Join(archive, "link")
	if err := os.Symlink("a.txt", link); err != nil {
		t.Fatal(err)
	}
	linked := digestOf(t, dir, "pi", true)
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other.txt", link); err != nil {
		t.Fatal(err)
	}
	if after := digestOf(t, dir, "pi", true); linked == after {
		t.Fatal("install digest did not change when an archive symlink target changed")
	}
}

// TestAPackageComponentWithNoInstallScriptStillHasADigest: the same for a
// package component that hands an artifact to an agent.
func TestAPackageComponentWithNoInstallScriptStillHasADigest(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"package\"\nsource = \"git@host/pkg\"\ntargets = \"all-agents\""))
	writeFile(t, manifest, replaceOnce(readFile(t, manifest), `install = "install.sh"`, "# no install script"))

	digest := digestOf(t, dir, "pi", true)
	if digest == "" {
		t.Fatal("install digest is empty for a package component with no install script")
	}

	// A changed source changes the digest.
	before := digest
	writeFile(t, manifest, replaceOnce(readFile(t, manifest), `source = "git@host/pkg"`, `source = "git@host/other"`))
	if before == digestOf(t, dir, "pi", true) {
		t.Fatal("install digest did not change when the package source changed")
	}
}

// TestTheSyncRecipeIsHashedFieldByField: a sync component's recipe is
// described by fields that are NOT in the merged config hash, so each one
// has to move the digest on its own. A test that changes the whole recipe
// at once cannot see one field being dropped.
func TestTheSyncRecipeIsHashedFieldByField(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"sync\"\nsource = \"archive:tree\"\ndestination = \"dest\"\nmode = \"mirror\"\nreceipt = \"receipt.txt\"\nbackup = \"keep\""))
	// Two archives with IDENTICAL content. The tree's content is hashed,
	// so switching between them must move the digest through the source
	// NAME alone - otherwise a dropped source write is invisible.
	writeFile(t, filepath.Join(dir, "archives", "tree", "a.txt"), "same\n")
	writeFile(t, filepath.Join(dir, "archives", "other", "a.txt"), "same\n")

	// The fields other than the source: each is covered by exactly one
	// write in the digest, so dropping that write is visible here.
	fields := []struct{ from, to string }{
		{`destination = "dest"`, `destination = "other-dest"`},
		{`mode = "mirror"`, `mode = "copy"`},
		{`receipt = "receipt.txt"`, `receipt = "other.txt"`},
		{`backup = "keep"`, `backup = "drop"`},
	}
	for _, f := range fields {
		before := digestOf(t, dir, "pi", true)
		writeFile(t, manifest, replaceOnce(readFile(t, manifest), f.from, f.to))
		after := digestOf(t, dir, "pi", true)
		if before == after {
			t.Fatalf("install digest did not change when %q changed", f.from)
		}
		// Restore for the next field.
		writeFile(t, manifest, replaceOnce(readFile(t, manifest), f.to, f.from))
	}

	// The source, against two archives whose trees hash the same.
	before := digestOf(t, dir, "pi", true)
	writeFile(t, manifest, replaceOnce(readFile(t, manifest), `source = "archive:tree"`, `source = "archive:other"`))
	after := digestOf(t, dir, "pi", true)
	if before == after {
		t.Fatal("install digest did not change when the sync source changed")
	}
}

// TestThePackageRecipeIsHashedFieldByField: the same for a package
// component, whose source is substituted into the target agent's install
// template and whose targets say which agent gets it.
func TestThePackageRecipeIsHashedFieldByField(t *testing.T) {
	dir := codeFixture(t)
	manifest := filepath.Join(dir, "components", "pi", "component.toml")
	body := readFile(t, manifest)
	writeFile(t, manifest, replaceOnce(body, `kind = "agent"`, "kind = \"package\"\nsource = \"git@host/pkg\"\ntargets = \"pi\""))

	fields := []struct{ from, to string }{
		{`source = "git@host/pkg"`, `source = "git@host/other"`},
		{`targets = "pi"`, `targets = "all-agents"`},
	}
	for _, f := range fields {
		before := digestOf(t, dir, "pi", true)
		writeFile(t, manifest, replaceOnce(readFile(t, manifest), f.from, f.to))
		after := digestOf(t, dir, "pi", true)
		if before == after {
			t.Fatalf("install digest did not change when %q changed", f.from)
		}
		writeFile(t, manifest, replaceOnce(readFile(t, manifest), f.to, f.from))
	}
}

// digestOf returns the install or update digest of a component.
func digestOf(t *testing.T, dir, name string, install bool) string {
	t.Helper()
	d, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	c := d.Components[name]
	if c == nil {
		t.Fatalf("no component %q", name)
	}
	hashes := d.ComponentCodeHashes(c)
	if install {
		return hashes.Install
	}
	return hashes.Update
}
