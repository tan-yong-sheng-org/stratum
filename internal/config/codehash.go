// The digest of a component's code: what the kit would run for it.
//
// The config hash answers "what was the component told to do". It does not
// answer "what does the kit's own code do", and those are different
// questions. A kit release that fixes a component's install.sh changes
// nothing in the config, so every host looks unchanged and the fix never
// reaches anyone.
//
// The digest is split by the COMMAND that carries it, because one digest
// cannot say which command an operator has to run. A kit release that
// fixes a component's update.sh does not change its install.sh, and
// re-running install.sh carries that fix nowhere. So there is one digest
// per command:
//
//   - Install is what `stratum apply` runs.
//   - Update is what `stratum update` runs.
//
// The digest covers the DECLARED script path, not a fixed file name. The
// kit runs the name the manifest gives it, so the digest has to hash the
// same file the kit would run: a component whose manifest says
// `install = "setup.sh"` must be hashed on setup.sh.
//
// It is a digest, not a version number, because a script can change
// without the version being bumped, and a version can be bumped without
// the script changing.

package config

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CodeHashes is a component's code digest, split by the command that
// carries it.
//
// A component with no update script has no update digest: there is
// nothing for `stratum update` to run, so nothing for it to be behind on.
type CodeHashes struct {
	// Install is the digest of the code `stratum apply` runs.
	Install string
	// Update is the digest of the code `stratum update` runs.
	Update string
}

// codeRoles are the commands the kit runs a component's scripts for.
const (
	roleInstall = "install"
	roleUpdate  = "update"
)

// recipeKind reports whether a component is installed by a RECIPE rather
// than by running a script.
//
// A sync component ships a tree to an agent and a package component hands
// an artifact to an agent. Neither runs an install script, so the digest
// has to cover the recipe, or the component's digest is permanently empty
// and apply never notices that the recipe changed.
func recipeKind(kind string) bool {
	return kind == KindSync || kind == KindPackage
}

// ComponentCodeHashes returns the digests of a component's code, one per
// command that runs it.
//
// It returns empty digests when the script directory cannot be read. Empty
// means "unknown", and unknown is never "unchanged": a caller that compares
// an empty digest against an empty one must not conclude that nothing
// changed.
//
// The declared version is an INPUT to the digest, not a precondition for
// having one. A component with no version still has scripts, and those
// scripts decide what the host runs. Refusing a digest there would leave
// the component permanently "unknown", and the skip rule reads unknown as
// "never unchanged" - so an ordinary user plugin that omits version would
// re-run its install script on every apply.
func (d *Doc) ComponentCodeHashes(c *Component) CodeHashes {
	if c == nil {
		return CodeHashes{}
	}
	dir := d.PluginDir("components", c.Key())
	return CodeHashes{
		Install: d.roleDigest(c, dir, roleInstall),
		Update:  d.roleDigest(c, dir, roleUpdate),
	}
}

// InstallCodeHash returns the digest of the code `stratum apply` runs for
// the component, and nothing else.
//
// It exists so a caller can ask for one command's digest without paying
// for the other: the skip decision needs the install digest, and only a
// component that is going to run needs the update digest. A no-op apply
// used to hash every component's scripts - and for a sync component with a
// local archive, its whole tree - only to skip it.
func (d *Doc) InstallCodeHash(c *Component) string {
	if c == nil {
		return ""
	}
	return d.roleDigest(c, d.PluginDir("components", c.Key()), roleInstall)
}

// UpdateCodeHash returns the digest of the code `stratum update` runs for
// the component, and nothing else.
func (d *Doc) UpdateCodeHash(c *Component) string {
	if c == nil {
		return ""
	}
	return d.roleDigest(c, d.PluginDir("components", c.Key()), roleUpdate)
}

// roleDigest computes the digest for one command's code.
//
// The digest names the script the command runs, then the content of the
// files that code consists of: the script itself and the helpers beside
// it. The scripts of the OTHER commands are left out. The kit pushes a
// component's whole directory to the host every time it runs any of that
// component's scripts, so a change to a script the kit does not re-run
// cannot leave a stale copy on the host - but it also cannot be carried
// by this command, and hashing it here would make apply re-run install
// for a fix that lives in update.sh.
//
// config.toml and component.toml are left out too: the merged config
// already covers config.toml, and component.toml's own fields are either
// covered by the merged config or named explicitly in the digest.
func (d *Doc) roleDigest(c *Component, dir, role string) string {
	script := c.Install
	if role == roleUpdate {
		script = c.Update
		if script == "" {
			// The component has no update script, so `stratum update`
			// skips it. There is no update code to be behind on.
			return ""
		}
	}
	if script == "" && role == roleInstall {
		// A component with no install script has no install code, unless
		// it installs a container image or ships a recipe of its own
		// instead of running a script.
		if c.Container == nil && !recipeKind(c.Kind) {
			return ""
		}
	}
	files, ok := d.codeFiles(c, dir, role)
	if !ok {
		return ""
	}
	var sb strings.Builder

	// The install version is the $1 argument every script receives, so it
	// is an input to the code, not only to the config. It is not part of
	// the merged config, so nothing else covers it.
	sb.WriteString("install_version=")
	sb.WriteString(c.InstallVersion)
	sb.WriteString("\n")

	// The declared version is the component's own version. A bump means
	// the kit ships a different component. It is part of BOTH digests: the
	// version says which component is installed, and both commands act on
	// that same component. Leaving it out of the update digest would make
	// a version bump invisible to `stratum update` and route it to the
	// install side instead.
	sb.WriteString("version=")
	sb.WriteString(c.Version)
	sb.WriteString("\n")

	sb.WriteString("script=")
	sb.WriteString(script)
	sb.WriteString("\n")

	if role == roleInstall && c.Container != nil {
		// A container component installs an image, not a script. The
		// whole recipe is part of the code apply runs: the image, the
		// command, the volumes, the ports and the environment all change
		// what the container does, and none of them are in the merged
		// config. Hashing only the image would let a changed command or
		// a changed mount look unchanged, so apply would skip the
		// component and the new recipe would never reach the host.
		sb.WriteString("container_image=")
		sb.WriteString(c.Container.Image)
		sb.WriteString("\n")
		for _, arg := range c.Container.Command {
			sb.WriteString("container_command=")
			sb.WriteString(arg)
			sb.WriteString("\n")
		}
		for _, v := range c.Container.Volumes {
			sb.WriteString("container_volume=")
			sb.WriteString(v)
			sb.WriteString("\n")
		}
		for _, p := range c.Container.Ports {
			sb.WriteString("container_port=")
			sb.WriteString(fmt.Sprint(p))
			sb.WriteString("\n")
		}
		for _, k := range sortedMapKeys(c.Container.Environment) {
			sb.WriteString("container_env=")
			sb.WriteString(k)
			sb.WriteString("=")
			sb.WriteString(c.Container.Environment[k])
			sb.WriteString("\n")
		}
	}

	// The RECIPE is what the command does, not what it is told to do. A
	// sync component ships a tree and a package component hands an
	// artifact to an agent, and both are described by fields that are
	// NOT in the merged config hash. Without them a kit release that
	// repoints a sync source or a package at a new artifact would leave
	// the digest byte-identical, and apply would skip the component.
	switch c.Kind {
	case KindSync:
		sb.WriteString("sync_source=")
		sb.WriteString(c.Source)
		sb.WriteString("\n")
		sb.WriteString("sync_destination=")
		sb.WriteString(c.Destination)
		sb.WriteString("\n")
		sb.WriteString("sync_mode=")
		sb.WriteString(c.Mode)
		sb.WriteString("\n")
		sb.WriteString("sync_receipt=")
		sb.WriteString(c.Receipt)
		sb.WriteString("\n")
		sb.WriteString("sync_backup=")
		sb.WriteString(c.Backup)
		sb.WriteString("\n")
		sb.WriteString("targets=")
		sb.WriteString(c.Targets)
		sb.WriteString("\n")
		// A local archive source ships a tree of files, and the tree's
		// CONTENT is what lands on the host. The source NAME does not
		// change when the files inside it do, so the tree is hashed.
		if files, ok := d.syncArchiveFiles(c); ok {
			for _, f := range files {
				sb.WriteString("archive_entry=")
				sb.WriteString(f.name)
				sb.WriteString(" ")
				sb.WriteString(f.hash)
				sb.WriteString("\n")
			}
		}
	case KindPackage:
		// The source is substituted into the target agent's install
		// template, so it IS the command. The targets say which agent
		// gets it, so they are part of it too.
		sb.WriteString("package_source=")
		sb.WriteString(c.Source)
		sb.WriteString("\n")
		sb.WriteString("targets=")
		sb.WriteString(c.Targets)
		sb.WriteString("\n")
	}

	// The files are hashed in a fixed order so the digest does not depend
	// on directory listing order.
	for _, f := range files {
		sb.WriteString("file=")
		sb.WriteString(f.name)
		sb.WriteString(" ")
		sb.WriteString(f.hash)
		sb.WriteString("\n")
	}
	return hashBytes([]byte(sb.String()))
}

// codeFile is one file of a component's code, with its content hash.
type codeFile struct {
	name string
	hash string
}

// codeFiles lists the files that are part of one command's code.
//
// It returns false when a file cannot be read. A script that exists but
// cannot be read is not the same as an absent script, and hashing it as
// absent would claim "unchanged" about code nobody could look at.
// Unknown is the honest answer, and unknown never reads as unchanged.
func (d *Doc) codeFiles(c *Component, dir, role string) ([]codeFile, bool) {
	script := c.Install
	if role == roleUpdate {
		script = c.Update
	}
	excluded := excludedPaths(c, role)

	// The declared script is hashed by its declared path, so a manifest
	// that names a script in a subdirectory is covered.
	seen := map[string]bool{}
	var out []codeFile
	add := func(rel string) bool {
		rel = filepath.ToSlash(filepath.Clean(rel))
		if rel == "." || rel == "" || seen[rel] {
			return true
		}
		seen[rel] = true
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		if err != nil {
			if os.IsNotExist(err) {
				// The script is absent. That is a knowable state, not
				// an unknown one: the kit would fail to run it, and a
				// later kit release that ships the script has to change
				// the digest so the host re-runs the install.
				out = append(out, codeFile{name: rel, hash: "absent"})
				return true
			}
			// The script exists but cannot be read. That is not the
			// same as absent, and hashing it as absent would claim
			// "unchanged" about code nobody could look at. Unknown is
			// the honest answer, and unknown never reads as unchanged.
			return false
		}
		out = append(out, codeFile{name: rel, hash: hashBytes(data)})
		return true
	}

	if script != "" {
		if !add(script) {
			return nil, false
		}
	}

	// The helpers beside the scripts are part of the code too: a script
	// that calls them runs whatever they now say.
	//
	// The helpers are the files in the DECLARED SCRIPT'S DIRECTORY, not
	// only the ones at the top of the component directory. A manifest
	// that names `scripts/setup.sh` has its helpers in `scripts/`, and a
	// helper there is code the script runs. Scanning only the top level
	// would leave a changed `scripts/lib.sh` invisible.
	helpers, ok := helperFiles(dir, script, excluded, seen)
	if !ok {
		return nil, false
	}
	for _, h := range helpers {
		if !add(h) {
			return nil, false
		}
	}
	return out, true
}

// helperFiles lists the helper files that belong to a command's code.
//
// The declared script's directory is the unit: the files next to the
// script the command runs. When the script sits at the top of the
// component directory, that is the component directory itself.
//
// A script in a subdirectory changes which directory is scanned. The
// excluded paths are compared by their full relative path, so the other
// command's script is still left out even when it lives in the same
// subdirectory.
func helperFiles(dir, script string, excluded map[string]bool, seen map[string]bool) ([]string, bool) {
	base := filepath.Dir(script)
	if base == "." {
		base = ""
	}
	scanDir := dir
	if base != "" {
		scanDir = filepath.Join(dir, base)
	}
	entries, err := os.ReadDir(scanDir)
	if err != nil {
		if os.IsNotExist(err) {
			// The script's directory does not exist. There are no
			// helpers to hash, and the script itself was already
			// recorded as absent or unreadable.
			return nil, true
		}
		return nil, false
	}
	var helpers []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		rel := name
		if base != "" {
			rel = filepath.ToSlash(filepath.Join(base, name))
		}
		if excluded[rel] || seen[rel] {
			continue
		}
		helpers = append(helpers, rel)
	}
	sort.Strings(helpers)
	return helpers, true
}

// excludedPaths are the files that are NOT part of one command's code.
//
// The manifest and the config overlay are excluded because the merged
// config hash already covers them.
//
// The scripts of the other commands are excluded because they are pushed
// fresh to the host every time they run, and because hashing them here
// would make this command re-run for a fix that lives in the other one.
// A path that is BOTH this command's script and another command's script
// is kept: the command runs it, so it is part of this command's code.
//
// The RESTART script belongs to the INSTALL side: apply runs it, when
// another component invalidates this one. Leaving it out of both digests
// meant a kit release that fixed a restart script changed neither digest,
// so apply skipped the component and the fix never reached a host.
//
// The exclusion is by FULL RELATIVE PATH only. Excluding by base name
// would hide a helper with the same name in another directory, which is
// exactly the file a sourced helper could be.
func excludedPaths(c *Component, role string) map[string]bool {
	excluded := map[string]bool{
		"component.toml": true,
		"config.toml":    true,
	}
	own := c.Install
	others := []string{c.Uninstall, c.Update}
	if role == roleUpdate {
		own = c.Update
		others = []string{c.Install, c.Uninstall}
	}
	for _, path := range others {
		if path == "" || path == own {
			continue
		}
		excluded[filepath.ToSlash(filepath.Clean(path))] = true
	}
	return excluded
}

// syncArchiveFiles lists the entries of a LOCAL sync source's tree, with
// hashes that cover entry type, permissions, symlink targets, and file
// contents.
//
// A sync source that names a local archive ships that tree's content to the
// host. The source NAME does not change when the files inside it do, so
// the tree is hashed; otherwise a kit release that changed a shipped file
// would leave the digest unchanged.
//
// It returns false when the tree cannot be read, which makes the digest
// unknown rather than wrong. A remote source (git, s3) is not a local
// tree and is covered by its name alone.
func (d *Doc) syncArchiveFiles(c *Component) ([]codeFile, bool) {
	src := c.Source
	if !strings.HasPrefix(src, "archive:") {
		return nil, true
	}
	name := strings.TrimPrefix(src, "archive:")
	if name == "" || strings.ContainsAny(name, "/\\") {
		return nil, false
	}
	var root string
	for _, candidate := range []string{
		filepath.Join(d.Dir, "archives", name),
		filepath.Join(d.PluginDir("components", c.Key()), "archive"),
	} {
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			root = candidate
			break
		}
	}
	if root == "" {
		return nil, false
	}
	var out []codeFile
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		var data []byte
		entryType := "file"
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			entryType = "symlink"
			var target string
			target, err = os.Readlink(path)
			data = []byte(target)
		case info.IsDir():
			entryType = "directory"
		case info.Mode().IsRegular():
			data, err = os.ReadFile(path)
		default:
			return fmt.Errorf("unsupported archive entry type: %s", path)
		}
		if err != nil {
			return err
		}
		metadata := fmt.Sprintf("%s\x00%o\x00%s", entryType, info.Mode().Perm(), data)
		out = append(out, codeFile{
			name: filepath.ToSlash(rel),
			hash: hashBytes([]byte(metadata)),
		})
		return nil
	})
	if err != nil {
		return nil, false
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, true
}

// sortedMapKeys returns a map's keys in a fixed order, so a digest that
// covers a map does not depend on Go's map iteration order.
func sortedMapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// hashBytes returns the hex sha256 of data.
func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
