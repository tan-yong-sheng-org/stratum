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

// A component that ships hooks content syncs into a directory under the
// agent's config directory. The config_path field names the agent's own
// configuration FILE, so it cannot be the destination: the sync unpacks
// a tree into a directory, and naming the file would have the sync
// treat that file as a directory.
func TestSyncDestinationRejectsConfigPath(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigPath: "~/.pi/agent/hooks.json"}},
	}}
	c := &config.Component{Name: "pi-hooks", Targets: "pi", Destination: "{target.config_path}"}
	_, err := syncDestination(d, c, "pi")
	if err == nil {
		t.Fatal("a config_path destination was accepted, but the destination must be a directory")
	}
	if !strings.Contains(err.Error(), "must be a directory") {
		t.Errorf("error = %v, want it to say the destination must be a directory", err)
	}
}

// A config_dir destination is the directory an agent's files live in, so
// it is a valid sync destination, and so is a path under it.
//
// The expected value is spelled out for each input, because a prefix
// check would pass even if the resolution dropped the suffix - which
// would send the content to the agent's config directory instead of the
// subdirectory it belongs in.
func TestSyncDestinationResolvesConfigDir(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigDir: "~/.pi/agent"}},
	}}
	cases := map[string]string{
		"{target.config_dir}":       "~/.pi/agent",
		"{target.config_dir}/hooks": "~/.pi/agent/hooks",
	}
	for dest, want := range cases {
		c := &config.Component{Name: "pi-hooks", Targets: "pi", Destination: dest}
		got, err := syncDestination(d, c, "pi")
		if err != nil {
			t.Fatalf("%s: %v", dest, err)
		}
		if got != want {
			t.Errorf("%s resolved to %q, want %q", dest, got, want)
		}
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

// A wildcard sync runs once per agent on the machine, and the agents do not
// all declare the same directories. An agent with no skills_dir cannot take
// a tree into one, so it is skipped and the operator is told - while the
// agents that do declare it still receive the tree.
//
// The skip is what makes this apply succeed: without it the destination
// cannot be resolved for the agent that declares no skills_dir, and the
// whole component fails.
func TestApplySyncWildcardSkipsAnAgentWithoutThePlace(t *testing.T) {
	dir := t.TempDir()
	writeFakeOrigin(t, dir)
	instance := "work1"
	skills := filepath.Join(dir, "pi-skills")
	src := filepath.Join(dir, "archives", "team")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "note.md"), []byte("team notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance, Components: []string{"pi", "codex"}}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec", "push"}},
		},
		Components: map[string]*config.Component{
			"pi":    {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{SkillsDir: skills}},
			"codex": {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{ConfigDir: filepath.Join(dir, "codex")}},
		},
	}
	c := &config.Component{Name: "team", Kind: config.KindSync, Targets: config.TargetAllAgents, Source: "archive:team", Destination: "{target.skills_dir}", Mode: "copy"}

	mc, err := newCtx(d, "box", d.Config.Machines["box"])
	if err != nil {
		t.Fatal(err)
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := applySync(mc, c, runDir); err != nil {
		t.Fatalf("applySync: %v", err)
	}

	// The agent that declares skills_dir received the tree.
	if _, err := os.Stat(filepath.Join(skills, "note.md")); err != nil {
		t.Errorf("the tree did not reach the agent that declares skills_dir: %v", err)
	}
	// The agent that declares none was left out: nothing was written into a
	// place it never named.
	if _, err := os.Stat(filepath.Join(dir, "codex")); err == nil {
		t.Error("the agent that declares no skills_dir received a tree")
	}
}

// A named target is not skipped: the operator asked for that agent by name,
// so a destination it cannot take is an error to report. An unknown field
// name is a config bug and stays loud in either case.
func TestSyncTargetSkipOnlySkipsTheWildcard(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Agent: &config.AgentContract{SkillsDir: "~/.pi/agent/skills"}},
		"codex": {Name: "codex", Agent: &config.AgentContract{ConfigDir: "~/.codex"}},
	}}
	wildcard := &config.Component{Name: "team", Kind: config.KindSync, Targets: config.TargetAllAgents, Destination: "{target.skills_dir}"}

	skipped, field := syncTargetSkip(d, wildcard, "codex")
	if !skipped || field != "skills_dir" {
		t.Errorf("codex: skipped = %v, field = %q, want true and skills_dir", skipped, field)
	}
	if skipped, field := syncTargetSkip(d, wildcard, "pi"); skipped || field != "" {
		t.Errorf("pi: skipped = %v, field = %q, want no skip", skipped, field)
	}

	named := &config.Component{Name: "team", Kind: config.KindSync, Targets: "codex", Destination: "{target.skills_dir}"}
	if skipped, _ := syncTargetSkip(d, named, "codex"); skipped {
		t.Error("a named target was skipped, but it must still fail")
	}

	bad := &config.Component{Name: "team", Kind: config.KindSync, Targets: config.TargetAllAgents, Destination: "{target.bogus}"}
	if skipped, _ := syncTargetSkip(d, bad, "pi"); skipped {
		t.Error("an unknown target field was skipped, but it must stay loud")
	}
}
