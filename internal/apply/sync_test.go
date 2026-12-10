package apply

import (
	"archive/tar"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestSyncDestinationResolvesTargetFields(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ExtensionsDir: "~/.pi/agent/extensions", DotfilesDir: "~/.pi/agent/dotfiles", SkillsDir: "~/.pi/agent/skills"}},
	}}
	c := &config.Component{Name: "pi-extensions", Targets: "pi", Destination: "{target.extensions_dir}"}
	got, err := syncDestination(d, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if got != "~/.pi/agent/extensions" {
		t.Fatalf("got %q", got)
	}

	// A component with no target leaves the destination as written.
	c.Targets = ""
	c.Destination = "/var/lib/static"
	got, err = syncDestination(d, c, "")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/var/lib/static" {
		t.Fatalf("got %q", got)
	}

	c.Destination = "{target.missing}"
	if _, err := syncDestination(d, c, "pi"); err == nil || !strings.Contains(err.Error(), "unknown target field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestSyncDestinationResolvesSkillsDir(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{SkillsDir: "~/.pi/agent/skills"}},
	}}
	c := &config.Component{Name: "pi-skills", Targets: "pi", Destination: "{target.skills_dir}"}
	got, err := syncDestination(d, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if got != "~/.pi/agent/skills" {
		t.Fatalf("got %q, want ~/.pi/agent/skills", got)
	}
}

// A component that ships hooks content syncs into the agent's config
// file, which the contract names as config_path. The field has to
// resolve: the hooks capability tells the agent to declare a config
// path, so a component that writes to it must be able to name it.
func TestSyncDestinationResolvesConfigPath(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigPath: "~/.pi/agent/hooks.json"}},
	}}
	c := &config.Component{Name: "pi-hooks", Targets: "pi", Destination: "{target.config_path}"}
	got, err := syncDestination(d, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	if got != "~/.pi/agent/hooks.json" {
		t.Fatalf("got %q, want ~/.pi/agent/hooks.json", got)
	}
}

func TestSplitGitSource(t *testing.T) {
	cases := []struct{ in, url, ref string }{
		{"https://example.com/repo.git", "https://example.com/repo.git", ""},
		{"https://example.com/repo.git@v1.2.3", "https://example.com/repo.git", "v1.2.3"},
		{"git@github.com:owner/repo.git", "git@github.com:owner/repo.git", ""},
		{"git@github.com:owner/repo.git@main", "git@github.com:owner/repo.git", "main"},
	}
	for _, tc := range cases {
		url, ref := splitGitSource(tc.in)
		if url != tc.url || ref != tc.ref {
			t.Errorf("splitGitSource(%q) = (%q,%q), want (%q,%q)", tc.in, url, ref, tc.url, tc.ref)
		}
	}
}

func TestSyncSourceArchive(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "archives", "dotfiles")
	if err := os.MkdirAll(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	d := &config.Doc{Dir: dir}
	c := &config.Component{Name: "dotfiles", Source: "archive:dotfiles"}
	got, cleanup, err := syncSource(d, c)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if got != archive {
		t.Fatalf("got %q want %q", got, archive)
	}
}

func TestWriteTarIncludesFilesAndSymlinks(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(src, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "sub", "b.txt"), []byte("world"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.txt", filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}

	tarPath, err := writeTar(src)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tarPath)

	f, err := os.Open(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tr := tar.NewReader(f)
	names := map[string]tar.Header{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names[hdr.Name] = *hdr
	}
	for _, want := range []string{"a.txt", "sub", "sub/b.txt", "link"} {
		if _, ok := names[want]; !ok {
			t.Errorf("tar missing %q (have %v)", want, names)
		}
	}
	if names["link"].Typeflag != tar.TypeSymlink || names["link"].Linkname != "a.txt" {
		t.Errorf("bad symlink header: %+v", names["link"])
	}
	if names["sub/b.txt"].Mode != 0o600 {
		t.Errorf("mode not preserved: %o", names["sub/b.txt"].Mode)
	}
}

func TestSyncRemoteScriptSyntax(t *testing.T) {
	assertShellSyntax(t, syncRemoteScript)
}
