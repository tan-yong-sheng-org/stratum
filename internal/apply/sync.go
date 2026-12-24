package apply

import (
	"archive/tar"
	"errors"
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
		fmt.Printf("[skip] component %s: no agent installed\n", c.Name)
		return nil
	}
	if len(targets) == 0 {
		targets = []string{""}
	}

	skipped := 0
	for _, target := range targets {
		paths, err := resolveSyncPaths(mc.d, c, target)
		if err != nil {
			if field, ok := cannotHost(err); ok && c.Targets == config.TargetAllAgents {
				// The agent has no such directory, so it cannot host this
				// component. A wildcard target skips it; a named target
				// is an error, because naming an agent asks for the
				// component to land there.
				fmt.Printf("[skip] component %s: the agent %s has no %s\n", c.Name, target, field)
				skipped++
				continue
			}
			if target == "" {
				return err
			}
			return fmt.Errorf("target %s: %w", target, err)
		}
		if err := applySyncTo(mc, c, runDir, target, paths); err != nil {
			if target == "" {
				return err
			}
			return fmt.Errorf("target %s: %w", target, err)
		}
	}
	if skipped > 0 && skipped == len(targets) {
		fmt.Printf("[skip] component %s: no installed agent can host it\n", c.Name)
	}
	return nil
}

// applySyncTo ships the source tree to one target agent.
func applySyncTo(mc *ctx, c *config.Component, runDir, target string, paths syncPaths) error {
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

	env := syncEnv(c, paths, remoteTar, stage)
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

// targetCannotHostError marks a target agent that cannot host the
// component: the agent does not declare the agent-contract field a sync
// path names.
type targetCannotHostError struct {
	target string
	field  string
}

func (e *targetCannotHostError) Error() string {
	return fmt.Sprintf("target agent %q does not declare %q", e.target, e.field)
}

// cannotHost reports whether err says the target agent cannot host the
// component, and which field it is missing.
func cannotHost(err error) (field string, ok bool) {
	var e *targetCannotHostError
	if errors.As(err, &e) {
		return e.field, true
	}
	return "", false
}

// expandTargetPath expands the {target.<field>} placeholders in a sync
// path against the agent named in targetName. An empty target name leaves
// the path as written.
//
// A field name the agent contract does not have is a typo and is an error
// for every target. A field name the contract has but this agent does not
// declare means the agent cannot host the component: the error names the
// field so the caller can skip that agent.
func expandTargetPath(label string, d *config.Doc, targetName, path string) (string, error) {
	out, err := config.ExpandSyncPath(label, d, targetName, path)
	if err != nil {
		var lacks *config.AgentLacksFieldError
		if errors.As(err, &lacks) {
			return "", &targetCannotHostError{target: lacks.Target, field: lacks.Field}
		}
		return "", err
	}
	return out, nil
}

// configPathRefusal builds the error for a sync path that names the
// agent's own configuration file.
//
// The kit writes to all three of a sync component's paths, so none of
// them may be the file an agent keeps its own configuration in: the
// destination is made into a directory, the receipt is overwritten with
// the list of files the kit wrote, and the backup is filled with the
// files the kit displaced. The uninstall deletes the receipt, so a
// receipt on the agent's configuration file would take that file with it.
//
// The check above is on the raw manifest value, which catches the
// spelling "{target.config_path}". refuseAgentConfigPath catches the
// other ways of naming the same file, once the path is expanded.
func configPathRefusal(role, path, reason, advice string) error {
	return fmt.Errorf("sync %s %q uses %q, %s; %s", role, path, "config_path", reason, advice)
}

// refuseAgentConfigPath refuses a sync path that resolves to the agent's
// own configuration file.
//
// The kit writes to all three of a sync component's paths, so none of
// them may be the file an agent keeps its own configuration in: the
// destination is made into a directory, the receipt is overwritten with
// the list of files the kit wrote, and the backup is filled with the
// files the kit displaced. The uninstall deletes the receipt, so a
// receipt on the agent's configuration file would take that file with it.
//
// The manifest check catches the spelling "{target.config_path}". This
// one catches every other way of naming the same file: a path built from
// the agent's config_dir, a path that spells the home directory
// differently, a path that spells the file out in full.
func refuseAgentConfigPath(role, raw, resolved string, d *config.Doc, targetName, advice string) error {
	if targetName == "" {
		return nil
	}
	target := d.Components[targetName]
	if target == nil || target.Agent == nil || target.Agent.ConfigPath == "" {
		return nil
	}
	if !config.SamePath(resolved, target.Agent.ConfigPath) {
		return nil
	}
	return fmt.Errorf("sync %s %q resolves to %q, which is the agent's own configuration file; %s",
		role, raw, resolved, advice)
}

// syncDestination resolves {target.<field>} placeholders against the agent
// component named in target. An empty target means the component has no
// target agent, and the destination is used as written.
func syncDestination(d *config.Doc, c *config.Component, targetName string) (string, error) {
	if targetName != "" && strings.Contains(c.Destination, "{target.config_path}") {
		// A sync destination is a directory: the remote script makes it
		// one and unpacks a tree into it. config_path is the agent's own
		// configuration FILE, so naming it here would have the sync
		// treat that file as a directory - and in mirror mode delete
		// what it finds inside it.
		return "", configPathRefusal("destination", c.Destination, "which is a file",
			"the destination must be a directory (use config_dir, or a path under it)")
	}
	out, err := expandTargetPath("sync destination", d, targetName, c.Destination)
	if err != nil {
		return "", err
	}
	if err := refuseAgentConfigPath("destination", c.Destination, out, d, targetName,
		"the destination must be a directory (use config_dir, or a path under it)"); err != nil {
		return "", err
	}
	return out, nil
}

// syncReceiptPath resolves the receipt path of a copy-mode sync component
// for one target agent. The receipt names the files the kit wrote, so it
// needs its own path per agent: a receipt shared by several agents is
// deleted by the first uninstall and leaves the rest behind.
func syncReceiptPath(d *config.Doc, c *config.Component, targetName string) (string, error) {
	if targetName != "" && strings.Contains(c.Receipt, "{target.config_path}") {
		// The receipt is a file the kit owns: the copy writes the list of
		// files it wrote into it, and the uninstall deletes it. Pointing
		// it at the agent's own configuration file would overwrite that
		// file with a list of paths, and then delete it on uninstall.
		return "", configPathRefusal("receipt", c.Receipt, "which is the agent's own configuration file",
			"the receipt must be a file of its own (use a path under config_dir)")
	}
	out, err := expandTargetPath("sync receipt", d, targetName, c.Receipt)
	if err != nil {
		return "", err
	}
	if err := refuseAgentConfigPath("receipt", c.Receipt, out, d, targetName,
		"the receipt must be a file of its own (use a path under config_dir)"); err != nil {
		return "", err
	}
	return out, nil
}

// syncBackupPath resolves the backup directory of a copy-mode sync
// component for one target agent. The backup holds the operator's own
// files that the kit displaced, so it needs its own path per agent.
func syncBackupPath(d *config.Doc, c *config.Component, targetName string) (string, error) {
	if targetName != "" && strings.Contains(c.Backup, "{target.config_path}") {
		// The backup is a directory: the copy puts the operator's
		// displaced files into it. config_path is a file, so the copy
		// could not create the backup and would abort.
		return "", configPathRefusal("backup", c.Backup, "which is a file",
			"the backup must be a directory (use config_dir, or a path under it)")
	}
	out, err := expandTargetPath("sync backup", d, targetName, c.Backup)
	if err != nil {
		return "", err
	}
	if err := refuseAgentConfigPath("backup", c.Backup, out, d, targetName,
		"the backup must be a directory (use config_dir, or a path under it)"); err != nil {
		return "", err
	}
	return out, nil
}

// syncPaths holds the resolved paths of a sync component for one target.
type syncPaths struct {
	dest    string
	receipt string
	backup  string
}

// resolveSyncPaths resolves the destination, receipt and backup of a sync
// component for one target agent.
func resolveSyncPaths(d *config.Doc, c *config.Component, targetName string) (syncPaths, error) {
	dest, err := syncDestination(d, c, targetName)
	if err != nil {
		return syncPaths{}, err
	}
	receipt, err := syncReceiptPath(d, c, targetName)
	if err != nil {
		return syncPaths{}, err
	}
	backup, err := syncBackupPath(d, c, targetName)
	if err != nil {
		return syncPaths{}, err
	}
	return syncPaths{dest: dest, receipt: receipt, backup: backup}, nil
}

// syncEnv builds the environment the remote sync script reads. The paths
// are the ones resolved for this target, so two targets of the same
// component write to their own receipt and backup.
func syncEnv(c *config.Component, paths syncPaths, remoteTar, stage string) map[string]string {
	return map[string]string{
		"STRATUM_SYNC_TAR":     remoteTar,
		"STRATUM_SYNC_STAGE":   stage,
		"STRATUM_SYNC_DEST":    paths.dest,
		"STRATUM_SYNC_MODE":    c.Mode,
		"STRATUM_SYNC_RECEIPT": paths.receipt,
		"STRATUM_SYNC_BACKUP":  paths.backup,
	}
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
