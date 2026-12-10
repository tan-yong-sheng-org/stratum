package apply

import (
	"archive/tar"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// applySync converges one kind=sync component: it resolves the source tree
// locally, ships it to the machine as a tar, and runs a remote script that
// mirrors or copies it into the destination.
//
// A component whose `targets` is the wildcard runs once per agent installed
// on the machine, because each agent has its own directories. A component
// with one named target runs once, as before.
func applySync(mc *ctx, c *config.Component, runDir string) error {
	if c.Source == "" || c.Destination == "" || c.Mode == "" {
		return fmt.Errorf("sync component needs source, destination and mode")
	}
	if c.Mode != "mirror" && c.Mode != "copy" {
		return fmt.Errorf("sync mode %q is not supported (mirror|copy)", c.Mode)
	}

	targets, err := mc.d.ResolveTargets(c, mc.m)
	if err != nil {
		return err
	}
	if c.Targets == config.TargetAllAgents && len(targets) == 0 {
		// Nothing to sync into: no agent is installed on this machine.
		fmt.Printf("[ok] component %s skipped: no agent installed\n", c.Name)
		return nil
	}
	if len(targets) == 0 {
		targets = []string{""}
	}

	for _, target := range targets {
		if err := applySyncTo(mc, c, runDir, target); err != nil {
			if target == "" {
				return err
			}
			return fmt.Errorf("target %s: %w", target, err)
		}
	}
	return nil
}

// applySyncTo ships the source tree to one target agent.
func applySyncTo(mc *ctx, c *config.Component, runDir, target string) error {
	dest, err := syncDestination(mc.d, c, target)
	if err != nil {
		return err
	}
	srcDir, cleanup, err := syncSource(mc.d, c)
	if err != nil {
		return err
	}
	defer cleanup()

	tarPath, err := writeTar(srcDir)
	if err != nil {
		return err
	}
	defer os.Remove(tarPath)

	remoteTar := runDir + "/sync-" + c.Name + ".tar"
	stage := runDir + "/sync-" + c.Name + "/stage"
	if err := mc.mkdir([]string{stage}); err != nil {
		return err
	}
	if err := mc.push(tarPath, remoteTar); err != nil {
		return fmt.Errorf("push sync archive: %w", err)
	}

	env := map[string]string{
		"STRATUM_SYNC_TAR":     remoteTar,
		"STRATUM_SYNC_STAGE":   stage,
		"STRATUM_SYNC_DEST":    dest,
		"STRATUM_SYNC_MODE":    c.Mode,
		"STRATUM_SYNC_RECEIPT": c.Receipt,
		"STRATUM_SYNC_BACKUP":  c.Backup,
	}
	// A component that invalidates another one tells the kit whether it
	// changed anything, by writing the marker file the kit names here.
	if len(c.Invalidates) > 0 {
		env[changeMarkerEnv] = changeMarkerPath(runDir, c.Name)
	}
	if err := mc.exec(syncRemoteScript, env); err != nil {
		return fmt.Errorf("sync script: %w", err)
	}
	if target == "" {
		fmt.Printf("[ok] component %s synced\n", c.Name)
	} else {
		fmt.Printf("[ok] component %s synced into %s\n", c.Name, target)
	}
	return nil
}

// syncDestination resolves {target.<field>} placeholders against the agent
// component named in target. An empty target means the component has no
// target agent, and the destination is used as written.
func syncDestination(d *config.Doc, c *config.Component, targetName string) (string, error) {
	dest := c.Destination
	if targetName == "" {
		return dest, nil
	}
	target := d.Components[targetName]
	if target == nil || target.Agent == nil {
		return "", fmt.Errorf("sync target %q is not an agent component", targetName)
	}
	fields := map[string]string{}
	if target.Agent.ConfigDir != "" {
		fields["config_dir"] = target.Agent.ConfigDir
	}
	if target.Agent.ExtensionsDir != "" {
		fields["extensions_dir"] = target.Agent.ExtensionsDir
	}
	if target.Agent.DotfilesDir != "" {
		fields["dotfiles_dir"] = target.Agent.DotfilesDir
	}
	if target.Agent.SkillsDir != "" {
		fields["skills_dir"] = target.Agent.SkillsDir
	}
	if target.Agent.ConfigPath != "" {
		fields["config_path"] = target.Agent.ConfigPath
	}
	if target.Agent.Route != "" {
		fields["route"] = target.Agent.Route
	}
	if target.Agent.RouteProbe != "" {
		fields["route_probe"] = target.Agent.RouteProbe
	}

	for {
		start := strings.Index(dest, "{target.")
		if start < 0 {
			break
		}
		end := strings.Index(dest[start:], "}")
		if end < 0 {
			return "", fmt.Errorf("sync destination %q has an unclosed {target. placeholder", c.Destination)
		}
		end += start
		field := dest[start+len("{target.") : end]
		value, ok := fields[field]
		if !ok {
			return "", fmt.Errorf("sync destination %q references unknown target field %q", c.Destination, field)
		}
		// A sync destination is a directory: the remote script makes it
		// one and unpacks a tree into it. config_path is the agent's own
		// configuration FILE, so naming it here would have the sync
		// treat that file as a directory - and in mirror mode delete
		// what it finds inside it.
		if field == "config_path" {
			return "", fmt.Errorf("sync destination %q uses %q, which is a file; the destination must be a directory (use config_dir, or a path under it)", c.Destination, field)
		}
		dest = dest[:start] + value + dest[end+1:]
	}
	return dest, nil
}

// syncSource materializes the desired tree locally and returns its directory
// plus a cleanup function.
func syncSource(d *config.Doc, c *config.Component) (string, func(), error) {
	noop := func() {}
	src := c.Source
	switch {
	case strings.HasPrefix(src, "archive:"):
		name := strings.TrimPrefix(src, "archive:")
		if name == "" || strings.ContainsAny(name, "/\\") {
			return "", noop, fmt.Errorf("invalid archive source %q", src)
		}
		for _, candidate := range []string{
			filepath.Join(d.Dir, "archives", name),
			filepath.Join(d.PluginDir("components", c.Key()), "archive"),
		} {
			if st, err := os.Stat(candidate); err == nil && st.IsDir() {
				return candidate, noop, nil
			}
		}
		return "", noop, fmt.Errorf("archive source %q not found (looked in archives/%s and components/%s/archive)", src, name, c.Name)
	case strings.HasPrefix(src, "git:"):
		url, ref := splitGitSource(strings.TrimPrefix(src, "git:"))
		dir, err := os.MkdirTemp("", "stratum-sync-git-")
		if err != nil {
			return "", noop, err
		}
		args := []string{"clone", "--depth", "1"}
		if ref != "" {
			args = append(args, "--branch", ref)
		}
		args = append(args, url, filepath.Join(dir, "tree"))
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			os.RemoveAll(dir)
			return "", noop, fmt.Errorf("git clone %s: %v: %s", src, err, strings.TrimSpace(string(out)))
		}
		return filepath.Join(dir, "tree"), func() { os.RemoveAll(dir) }, nil
	case strings.HasPrefix(src, "s3://"):
		dir, err := os.MkdirTemp("", "stratum-sync-s3-")
		if err != nil {
			return "", noop, err
		}
		outDir := filepath.Join(dir, "tree")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			os.RemoveAll(dir)
			return "", noop, err
		}
		args := []string{"s3", "sync", src, outDir, "--delete"}
		if out, err := exec.Command("aws", args...).CombinedOutput(); err != nil {
			os.RemoveAll(dir)
			return "", noop, fmt.Errorf("aws %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return outDir, func() { os.RemoveAll(dir) }, nil
	default:
		return "", noop, fmt.Errorf("unsupported sync source %q", src)
	}
}

// splitGitSource splits git:<url>[@ref]. A trailing @ref is recognized only
// when the suffix has no slash or colon, so scp-like git@host:path URLs are
// not mistaken for a ref.
func splitGitSource(s string) (url, ref string) {
	i := strings.LastIndex(s, "@")
	if i > 0 {
		candidate := s[i+1:]
		if candidate != "" && !strings.ContainsAny(candidate, "/:") {
			return s[:i], candidate
		}
	}
	return s, ""
}

// writeTar packs srcDir into a temporary tar file and returns its path.
func writeTar(srcDir string) (string, error) {
	f, err := os.CreateTemp("", "stratum-sync-*.tar")
	if err != nil {
		return "", err
	}
	path := f.Name()
	tw := tar.NewWriter(f)
	err = filepath.WalkDir(srcDir, func(path string, de os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		info, err := de.Info()
		if err != nil {
			return err
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if info.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			hdr.Typeflag = tar.TypeSymlink
			hdr.Linkname = link
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeReg {
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			defer in.Close()
			if _, err := io.Copy(tw, in); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := tw.Close(); err != nil {
		f.Close()
		os.Remove(path)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}

// syncRemoteScript runs on the target. It expects the tar already extracted
// under STRATUM_SYNC_STAGE and the contract vars below in the environment.
const syncRemoteScript = `set -euo pipefail
stage="$STRATUM_SYNC_STAGE"
tar_file="$STRATUM_SYNC_TAR"
dest="$STRATUM_SYNC_DEST"
mode="$STRATUM_SYNC_MODE"
receipt="$STRATUM_SYNC_RECEIPT"
backup="$STRATUM_SYNC_BACKUP"
# Expand a leading ~ in operator-supplied paths.
dest="${dest/#\~/$HOME}"
receipt="${receipt/#\~/$HOME}"
backup="${backup/#\~/$HOME}"
mkdir -p "$stage" "$dest"
tar -xf "$tar_file" -C "$stage"

case "$mode" in
mirror)
  find "$dest" -mindepth 1 -delete
  cp -a "$stage/." "$dest/"
  echo "[sync] mirror $stage -> $dest"
  ;;
copy)
  tmp_receipt="$(mktemp "${TMPDIR:-/tmp}/stratum-sync-receipt.XXXXXX")"
  trap 'rm -f "$tmp_receipt"' EXIT
  if [ -n "$receipt" ] && [ -f "$receipt" ]; then cp "$receipt" "$tmp_receipt"; fi
  (cd "$stage" && find . \( -type f -o -type l \) -print | sed 's|^\./||' | sort) | while IFS= read -r rel; do
    [ -n "$rel" ] || continue
    src="$stage/$rel"
    dst="$dest/$rel"
    mkdir -p "$(dirname "$dst")"
    if [ -e "$dst" ] || [ -L "$dst" ]; then
      if ! cmp -s "$src" "$dst" 2>/dev/null; then
        if [ -n "$backup" ]; then
          bdst="$backup/$rel"
          mkdir -p "$(dirname "$bdst")"
          if [ ! -e "$bdst" ] && [ ! -L "$bdst" ]; then cp -a "$dst" "$bdst"; fi
        fi
        rm -rf -- "$dst"
        cp -a "$src" "$dst"
      fi
    else
      cp -a "$src" "$dst"
    fi
    grep -Fxq "$rel" "$tmp_receipt" 2>/dev/null || printf '%s\n' "$rel" >> "$tmp_receipt"
  done
  if [ -n "$receipt" ]; then
    mkdir -p "$(dirname "$receipt")"
    sort -u "$tmp_receipt" > "$receipt.tmp"
    mv "$receipt.tmp" "$receipt"
    chmod 600 "$receipt"
  fi
  echo "[sync] copy $stage -> $dest"
  ;;
*)
  echo "unsupported sync mode: $mode" >&2
  exit 1
  ;;
esac
`
