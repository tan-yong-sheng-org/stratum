package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// The origin's file API uploads content but not mode, so a pushed script
// lands non-executable. The kit invokes entry scripts through bash, but a
// script that execs a sibling directly needs that sibling executable.
func TestChmodExecutablesCommandMarksShellScripts(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := dir + "/" + name
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	files := []string{write("install.sh"), write("update.sh")}
	cmd := chmodExecutablesCommand("/tmp/run/components/codex", files, dir)
	if !strings.Contains(cmd, "chmod +x") {
		t.Errorf("command is not a chmod: %q", cmd)
	}
	for _, want := range []string{"/tmp/run/components/codex/install.sh", "/tmp/run/components/codex/update.sh"} {
		if !strings.Contains(cmd, want) {
			t.Errorf("command does not chmod %q: %q", want, cmd)
		}
	}
}

func TestChmodExecutablesCommandSkipsNonScripts(t *testing.T) {
	dir := t.TempDir()
	p := dir + "/config.toml"
	if err := os.WriteFile(p, []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cmd := chmodExecutablesCommand("/tmp/run/components/pi", []string{p}, dir); cmd != "" {
		t.Errorf("command = %q, want empty for a component with no scripts", cmd)
	}
}

// A script in a subdirectory is pushed too, and it lands in that
// subdirectory on the host. Its executable bit has to be restored there as
// well, or a script that execs it fails on the host.
func TestChmodExecutablesCommandMarksScriptsInSubdirectories(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "scripts", "setup.sh")
	if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := chmodExecutablesCommand("/tmp/run/components/kit", []string{p}, dir)
	want := "/tmp/run/components/kit/scripts/setup.sh"
	if !strings.Contains(cmd, want) {
		t.Errorf("command does not chmod %q: %q", want, cmd)
	}
}

// The push must carry every file, including the ones in subdirectories. A
// manifest may name a script in a subdirectory, and that script runs from
// the component directory on the host.
func TestCollectFilesIncludesSubdirectoryFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	top := filepath.Join(dir, "install.sh")
	sub := filepath.Join(dir, "scripts", "setup.sh")
	for _, p := range []string{top, sub} {
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := collectFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{top: true, sub: true}
	if len(files) != len(want) {
		t.Fatalf("collectFiles returned %d files, want %d: %v", len(files), len(want), files)
	}
	for _, f := range files {
		if !want[f] {
			t.Errorf("unexpected file %q", f)
		}
	}
}

// A symlink to a regular file must be pushed, not skipped. The digest of a
// component's code reads through symlinks, so a link that is dropped from
// the push would leave the host running different code than the digest
// describes.
func TestCollectFilesIncludesASymlinkToAFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(target, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "setup.sh")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	files, err := collectFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f == link {
			return
		}
	}
	t.Fatalf("collectFiles dropped the symlink %q: %v", link, files)
}

// A symlink to something that is not a regular file cannot be reproduced
// on the host, so it is an error rather than a silent skip.
func TestCollectFilesRejectsASymlinkToANonFile(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "scripts")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "setup.sh")
	if err := os.Symlink(sub, link); err != nil {
		t.Fatal(err)
	}
	files, err := collectFiles(dir)
	if err == nil {
		t.Fatalf("collectFiles accepted a symlink to a directory: %v", files)
	}
	if !strings.Contains(err.Error(), "setup.sh") {
		t.Errorf("error %q does not name the offending file", err)
	}
	// The error must NOT name the TARGET path. An absolute target would
	// put a private local filesystem location into the error text.
	if strings.Contains(err.Error(), sub) {
		t.Errorf("error %q leaks the symlink target %q", err, sub)
	}
}

// A regular file where the component directory is expected is a malformed
// component. It must be rejected locally, not pushed as the relative path
// "." to remoteDir/..
func TestCollectFilesRejectsARegularFileAsTheComponentRoot(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "install.sh")
	if err := os.WriteFile(file, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := collectFiles(file)
	if err == nil {
		t.Fatalf("collectFiles accepted a regular file as the component root: %v", files)
	}
	if !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("error %q does not say the component path is not a directory", err)
	}
}

// A component directory can hold a name with an apostrophe in it. The
// remote commands are built by string concatenation, so the path has to be
// quoted properly or the apostrophe ends the quote and the rest of the name
// runs as shell.
//
// The command is checked against the EXACT string, and the two halves are
// checked separately. A test that only looks for an escaped apostrophe
// anywhere in the command passes for an implementation that escapes the
// directory and leaves the file name bare - which is the half that is
// actually the file name the chmod runs on.
func TestChmodExecutablesCommandQuotesApostrophesInPaths(t *testing.T) {
	dir := t.TempDir()
	// The directory carries the apostrophe, the file name does not.
	dirNamed := filepath.Join(dir, "it's", "install.sh")
	if err := os.MkdirAll(filepath.Dir(dirNamed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirNamed, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := chmodExecutablesCommand("/tmp/run/it's/components/pi", []string{dirNamed}, dir)
	want := "chmod +x '/tmp/run/it'\\''s/components/pi/it'\\''s/install.sh'"
	if cmd != want {
		t.Errorf("command = %q, want %q", cmd, want)
	}

	// The file name carries the apostrophe, the directory does not.
	named := filepath.Join(dir, "it's-install.sh")
	if err := os.WriteFile(named, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd = chmodExecutablesCommand("/tmp/run/components/pi", []string{named}, dir)
	want = "chmod +x '/tmp/run/components/pi/it'\\''s-install.sh'"
	if cmd != want {
		t.Errorf("command = %q, want %q", cmd, want)
	}
}

// The same path reaches the remote script and the mkdir that creates the
// nested directory.
//
// Each generated line is checked separately. A test that only looks for an
// escaped apostrophe anywhere in the script passes for a buildRemoteScript
// that quotes the component path and leaves the install path and the
// secrets path bare.
func TestRemoteScriptQuotesApostrophesInPaths(t *testing.T) {
	c := &config.Component{Install: "scripts/it's/install.sh"}
	sb := buildRemoteScript("/tmp/stratum-1/components/it's", c, "/tmp/stratum-1/it's/secrets")
	for _, want := range []string{
		`/tmp/stratum-1/components/it'\''s`,
		`scripts/it'\''s/install.sh`,
		`/tmp/stratum-1/it'\''s/secrets`,
	} {
		if !strings.Contains(sb, want) {
			t.Errorf("remote script does not escape the apostrophe in %q: %q", want, sb)
		}
	}
}

func TestMkdirCommandQuotesApostrophesInPaths(t *testing.T) {
	cmd := mkdirCommand([]string{"/tmp/stratum-1/components/it's/scripts"})
	if !strings.Contains(cmd, `'\''`) {
		t.Errorf("mkdir command does not escape the apostrophe: %q", cmd)
	}
}

// A component directory can itself be a symlink - a kit checked out next
// to the real one, a component shared from another tree. WalkDir does not
// follow a symlinked root, so without resolving it the walk reports the
// link and nothing under it.
func TestCollectFilesAcceptsASymlinkedRoot(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(filepath.Join(real, "scripts"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(real, "install.sh"), filepath.Join(real, "scripts", "setup.sh")} {
		if err := os.WriteFile(p, []byte("#!/usr/bin/env bash\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(base, "linked")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	files, err := collectFiles(link)
	if err != nil {
		t.Fatalf("collectFiles rejected a symlinked root: %v", err)
	}
	// The paths come back under the resolved root, so the caller can take
	// the relative path against it.
	for _, f := range files {
		if !strings.HasPrefix(f, real) {
			t.Errorf("file %q is not under the resolved root %q", f, real)
		}
	}
	if len(files) != 2 {
		t.Fatalf("collectFiles returned %d files, want 2: %v", len(files), files)
	}
}
