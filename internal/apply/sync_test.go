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

// The receipt is a file the kit owns: the copy writes the list of files
// it wrote into it, and the uninstall deletes it. Pointing it at the
// agent's own configuration file would overwrite that file with a list of
// paths, and then delete it on uninstall.
func TestSyncReceiptRejectsConfigPath(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigPath: "~/.pi/agent/hooks.json"}},
	}}
	c := &config.Component{Name: "pi-hooks", Targets: "pi", Receipt: "{target.config_path}"}
	if _, err := resolveSyncPaths(d, c, "pi"); err == nil {
		t.Fatal("a config_path receipt was accepted, but the receipt must be a file of its own")
	} else if !strings.Contains(err.Error(), "the agent's own configuration file") {
		t.Errorf("error = %v, want it to say the receipt is the agent's own configuration file", err)
	}
}

// The backup is a directory: the copy puts the operator's displaced files
// into it. config_path is a file, so the copy could not create the backup
// and would abort.
func TestSyncBackupRejectsConfigPath(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigPath: "~/.pi/agent/hooks.json"}},
	}}
	c := &config.Component{Name: "pi-hooks", Targets: "pi", Backup: "{target.config_path}"}
	if _, err := resolveSyncPaths(d, c, "pi"); err == nil {
		t.Fatal("a config_path backup was accepted, but the backup must be a directory")
	} else if !strings.Contains(err.Error(), "must be a directory") {
		t.Errorf("error = %v, want it to say the backup must be a directory", err)
	}
}

// A sync with no target agent uses its paths literally, so a path that
// happens to be named "{target.config_path}" is a perfectly good path
// name. The refusal applies only where the placeholder would actually be
// substituted.
func TestSyncPathsAcceptConfigPathWithoutATarget(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigPath: "~/.pi/agent/hooks.json"}},
	}}
	c := &config.Component{
		Name:        "shared",
		Destination: "/srv/{target.config_path}",
		Receipt:     "/srv/{target.config_path}/receipt",
		Backup:      "/srv/{target.config_path}/backup",
	}
	if _, err := resolveSyncPaths(d, c, ""); err != nil {
		t.Errorf("a targetless sync was refused: %v", err)
	}
}

// A sync path does not have to spell out "{target.config_path}" to land on
// the agent's own configuration file: that file usually sits in the agent's
// config directory, so "{target.config_dir}/config.json" names it, and so
// does the same path written with "$HOME" instead of "~".
//
// The kit writes to all three of a sync component's paths - the
// destination is made into a directory, the receipt is overwritten with the
// list of files the kit wrote, and the backup is filled with the files the
// kit displaced - so none of them may resolve to that file.
func TestSyncPathsRefuseTheAgentsConfigFile(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{
			ConfigDir:  "~/.pi/agent",
			ConfigPath: "~/.pi/agent/config.json",
		}},
	}}
	for _, tc := range []struct {
		name string
		set  func(c *config.Component)
	}{
		{"destination", func(c *config.Component) { c.Destination = "{target.config_dir}/config.json" }},
		{"receipt", func(c *config.Component) { c.Receipt = "{target.config_dir}/config.json" }},
		{"backup", func(c *config.Component) { c.Backup = "{target.config_dir}/config.json" }},
		{"destination written with $HOME", func(c *config.Component) { c.Destination = "$HOME/.pi/agent/config.json" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &config.Component{Name: "bundle", Targets: "pi"}
			tc.set(c)
			_, err := resolveSyncPaths(d, c, "pi")
			if err == nil {
				t.Fatalf("a sync %s that lands on the agent's own configuration file was accepted", tc.name)
			}
			if !strings.Contains(err.Error(), "the agent's own configuration file") {
				t.Errorf("error = %v, want it to say the path is the agent's own configuration file", err)
			}
		})
	}
}

// The control: a path under the agent's config directory that is not the
// agent's configuration file is still a valid destination.
func TestSyncDestinationAcceptsAPathUnderTheConfigDirectory(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{
			ConfigDir:  "~/.pi/agent",
			ConfigPath: "~/.pi/agent/config.json",
		}},
	}}
	c := &config.Component{Name: "bundle", Targets: "pi", Destination: "{target.config_dir}/skills"}
	got, err := syncDestination(d, c, "pi")
	if err != nil {
		t.Fatalf("a destination under the agent's config directory was refused: %v", err)
	}
	if got != "~/.pi/agent/skills" {
		t.Errorf("got %q, want ~/.pi/agent/skills", got)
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

// A copy-mode sync component that targets every agent needs its own receipt
// and backup per agent: one shared receipt is deleted by the first uninstall
// and leaves the other agents' files behind.
func TestSyncReceiptAndBackupResolveTargetFields(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Agent: &config.AgentContract{ConfigDir: "~/.pi/agent"}},
		"codex": {Name: "codex", Agent: &config.AgentContract{ConfigDir: "~/.codex"}},
	}}
	c := &config.Component{
		Name:    "bundle",
		Targets: config.TargetAllAgents,
		Receipt: "{target.config_dir}/.stratum/receipt",
		Backup:  "{target.config_dir}/.stratum/backup",
	}
	pi, err := resolveSyncPaths(d, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	codex, err := resolveSyncPaths(d, c, "codex")
	if err != nil {
		t.Fatal(err)
	}
	if pi.receipt != "~/.pi/agent/.stratum/receipt" {
		t.Errorf("pi receipt = %q", pi.receipt)
	}
	if codex.receipt != "~/.codex/.stratum/receipt" {
		t.Errorf("codex receipt = %q", codex.receipt)
	}
	if pi.backup == codex.backup {
		t.Errorf("pi and codex share one backup path %q", pi.backup)
	}
}

// A field name the agent contract does not have is a typo, in the receipt as
// much as in the destination.
func TestSyncReceiptRejectsAnUnknownTargetField(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi": {Name: "pi", Agent: &config.AgentContract{ConfigDir: "~/.pi/agent"}},
	}}
	c := &config.Component{
		Name:    "bundle",
		Targets: config.TargetAllAgents,
		Receipt: "{target.configdir}/.stratum/receipt",
	}
	if _, err := resolveSyncPaths(d, c, "pi"); err == nil || !strings.Contains(err.Error(), "unknown target field") {
		t.Fatalf("expected an unknown field error, got %v", err)
	}
}

// A receipt that names a directory the agent does not declare means the
// agent cannot host the component. The error names the field, so the caller
// can skip that agent.
func TestSyncReceiptOnAnAgentWithoutTheFieldCannotHost(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"codex": {Name: "codex", Agent: &config.AgentContract{ConfigDir: "~/.codex"}},
	}}
	c := &config.Component{
		Name:    "bundle",
		Targets: config.TargetAllAgents,
		Receipt: "{target.skills_dir}/.stratum/receipt",
	}
	_, err := resolveSyncPaths(d, c, "codex")
	field, ok := cannotHost(err)
	if !ok {
		t.Fatalf("expected a cannot-host error, got %v", err)
	}
	if field != "skills_dir" {
		t.Errorf("missing field = %q, want skills_dir", field)
	}
}

// The environment the remote script reads carries the paths resolved for the
// target it is about to write, so two targets of one component do not share
// a receipt.
func TestSyncEnvGivesEachTargetItsOwnReceipt(t *testing.T) {
	d := &config.Doc{Components: map[string]*config.Component{
		"pi":    {Name: "pi", Agent: &config.AgentContract{ConfigDir: "~/.pi/agent"}},
		"codex": {Name: "codex", Agent: &config.AgentContract{ConfigDir: "~/.codex"}},
	}}
	c := &config.Component{
		Name:    "bundle",
		Targets: config.TargetAllAgents,
		Mode:    "copy",
		Receipt: "{target.config_dir}/.stratum/receipt",
		Backup:  "{target.config_dir}/.stratum/backup",
	}
	pi, err := resolveSyncPaths(d, c, "pi")
	if err != nil {
		t.Fatal(err)
	}
	codex, err := resolveSyncPaths(d, c, "codex")
	if err != nil {
		t.Fatal(err)
	}
	piEnv := syncEnv(c, pi, "/run/sync.tar", "/run/stage")
	codexEnv := syncEnv(c, codex, "/run/sync.tar", "/run/stage")
	if piEnv["STRATUM_SYNC_RECEIPT"] == codexEnv["STRATUM_SYNC_RECEIPT"] {
		t.Errorf("both targets share one receipt %q", piEnv["STRATUM_SYNC_RECEIPT"])
	}
}

// syncTargetFixture is a document with two agents on one machine, served by
// the fake origin: pi, which declares a skills directory, and codex, which
// does not. A component that syncs into {target.skills_dir} can host pi but
// not codex.
type syncTargetFixture struct {
	doc     *config.Doc
	machine config.Machine
	dir     string
	runDir  string
}

func newSyncTargetFixture(t *testing.T) *syncTargetFixture {
	t.Helper()
	dir := t.TempDir()
	writeFakeOrigin(t, dir)

	archive := filepath.Join(dir, "archives", "bundle")
	if err := os.MkdirAll(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(archive, "SKILL.md"), []byte("# bundle\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	instance := "work1"
	m := config.Machine{Origin: &instance, Components: []string{"pi", "codex"}}
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": m},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec", "push"}},
		},
		Components: map[string]*config.Component{
			"pi": {Name: "pi", Kind: config.KindAgent, Agent: &config.AgentContract{
				ConfigDir: filepath.Join(dir, "agents", "pi"),
				SkillsDir: filepath.Join(dir, "agents", "pi", "skills"),
			}},
			"codex": {Name: "codex", Kind: config.KindAgent, Agent: &config.AgentContract{
				ConfigDir: filepath.Join(dir, "agents", "codex"),
			}},
		},
	}
	runDir := filepath.Join(dir, "run")
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		t.Fatal(err)
	}
	return &syncTargetFixture{doc: d, machine: m, dir: dir, runDir: runDir}
}

// bundleComponent is a copy-mode sync component that syncs into a directory
// under the target agent's skills directory.
func bundleComponent(targets string) *config.Component {
	return &config.Component{
		Name:        "bundle",
		Kind:        config.KindSync,
		Source:      "archive:bundle",
		Destination: "{target.skills_dir}/bundle",
		Mode:        "copy",
		Receipt:     "{target.config_dir}/.stratum/bundle.receipt",
		Backup:      "{target.config_dir}/.stratum/bundle-backup",
		Targets:     targets,
	}
}

// A wildcard sync component skips an agent that cannot host it - the agent
// does not declare the directory the component syncs into - and still syncs
// into the agent that can.
func TestApplySyncSkipsAnAgentThatCannotHostTheComponent(t *testing.T) {
	f := newSyncTargetFixture(t)
	mc, err := newCtx(f.doc, "box", f.machine)
	if err != nil {
		t.Fatal(err)
	}
	if err := applySync(mc, bundleComponent(config.TargetAllAgents), f.runDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "agents", "pi", "skills", "bundle", "SKILL.md")); err != nil {
		t.Errorf("pi did not get the bundle: %v", err)
	}
	if _, err := os.Stat(filepath.Join(f.dir, "agents", "codex", "skills")); !os.IsNotExist(err) {
		t.Errorf("codex has a skills directory, but the component cannot host there")
	}
	if _, err := os.Stat(filepath.Join(f.dir, "agents", "pi", ".stratum", "bundle.receipt")); err != nil {
		t.Errorf("pi has no receipt: %v", err)
	}
}

// Naming an agent that cannot host the component is an error: the operator
// asked for the files to land there.
func TestApplySyncNamedTargetWithoutTheFieldIsAnError(t *testing.T) {
	f := newSyncTargetFixture(t)
	mc, err := newCtx(f.doc, "box", f.machine)
	if err != nil {
		t.Fatal(err)
	}
	err = applySync(mc, bundleComponent("codex"), f.runDir)
	if err == nil {
		t.Fatal("codex was synced into, but it declares no skills_dir")
	}
	if !strings.Contains(err.Error(), "skills_dir") {
		t.Errorf("error = %v, want it to name the missing field", err)
	}
}

// A field name outside the agent contract is a typo, and a typo is an error
// for a wildcard target too: skipping it would hide the mistake.
func TestApplySyncWildcardRejectsAnUnknownTargetField(t *testing.T) {
	f := newSyncTargetFixture(t)
	mc, err := newCtx(f.doc, "box", f.machine)
	if err != nil {
		t.Fatal(err)
	}
	c := bundleComponent(config.TargetAllAgents)
	c.Destination = "{target.skill_dir}/bundle"
	err = applySync(mc, c, f.runDir)
	if err == nil {
		t.Fatal("a typo in the target field was accepted")
	}
	if !strings.Contains(err.Error(), "unknown target field") {
		t.Errorf("error = %v, want it to say the target field is unknown", err)
	}
}
