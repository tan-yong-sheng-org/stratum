// Sync uninstall: undo a kind = "sync" component using the receipt and
// backup its apply wrote.
//
// Only mode = "copy" is reversible. Copy never deletes, so its receipt names
// exactly the files it wrote, and its backup holds the operator's originals.
// Mirror has no receipt - it makes the destination match the source, deleting
// whatever else was there - so there is nothing safe to remove by name.

package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// uninstallSync removes a sync component's files on the machine.
//
// It is a no-op for a component that declares no receipt: without one the kit
// cannot name what it wrote, and guessing would delete the operator's files.
// A component whose `targets` is the wildcard runs once per installed agent,
// because each agent has its own directories and its own receipt.
func uninstallSync(mc *ctx, c *config.Component) error {
	if c.Mode != "copy" {
		fmt.Printf("[ok] component %s: mode %q has no receipt; nothing to remove\n", c.Name, c.Mode)
		return nil
	}
	if c.Receipt == "" {
		fmt.Printf("[warn] component %s: copy mode without a receipt; nothing to remove\n", c.Name)
		return nil
	}

	targets, err := mc.d.ResolveTargets(c, mc.m)
	if err != nil {
		return err
	}
	if c.Targets == config.TargetAllAgents && len(targets) == 0 {
		return nil
	}
	if len(targets) == 0 {
		targets = []string{""}
	}

	for _, target := range targets {
		paths, err := resolveSyncPaths(mc.d, c, target)
		if err != nil {
			if field, ok := cannotHost(err); ok && c.Targets == config.TargetAllAgents {
				// The agent was never synced into, so it has nothing to
				// remove either.
				fmt.Printf("[ok] component %s skipped for %s: the agent has no %s\n", c.Name, target, field)
				continue
			}
			if target == "" {
				return err
			}
			return fmt.Errorf("target %s: %w", target, err)
		}
		if err := uninstallSyncTo(mc, c, target, paths); err != nil {
			if target == "" {
				return err
			}
			return fmt.Errorf("target %s: %w", target, err)
		}
	}
	return nil
}

// uninstallSyncTo removes one target's files for a copy-mode sync component.
func uninstallSyncTo(mc *ctx, c *config.Component, target string, paths syncPaths) error {
	script := syncUninstallScript(paths.dest, paths.receipt, paths.backup)
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("uninstall sync %s: %w", c.Name, err)
	}
	if target == "" {
		fmt.Printf("[ok] component %s synced files removed\n", c.Name)
	} else {
		fmt.Printf("[ok] component %s synced files removed for %s\n", c.Name, target)
	}
	return nil
}

// syncUninstallScript builds the remote script that undoes a copy-mode sync.
//
// It restores the operator's originals from the backup before deleting the
// kit's copies: a backed-up path must come back before its kit version is
// removed, or the path is briefly absent. A receipt path with no backup was
// created by the kit, so it is simply deleted.
//
// A leading ~ in a path is expanded by the script, the same way the apply
// script expands it, so the uninstall looks where the apply wrote.
func syncUninstallScript(dest, receipt, backup string) string {
	return strings.Join([]string{
		"set -e",
		"receipt=" + shellQuote(receipt),
		"backup=" + shellQuote(backup),
		"dest=" + shellQuote(dest),
		`receipt="${receipt/#\~/$HOME}"`,
		`backup="${backup/#\~/$HOME}"`,
		`dest="${dest/#\~/$HOME}"`,
		`if [ ! -f "$receipt" ]; then echo "[ok] no receipt at $receipt; nothing to remove"; exit 0; fi`,
		`while IFS= read -r rel; do`,
		`  [ -n "$rel" ] || continue`,
		`  b="$backup/$rel"`,
		`  d="$dest/$rel"`,
		`  if [ -e "$b" ] || [ -L "$b" ]; then`,
		`    mkdir -p "$(dirname "$d")"`,
		`    rm -rf -- "$d"`,
		`    cp -a "$b" "$d"`,
		`  fi`,
		`done < "$receipt"`,
		`while IFS= read -r rel; do`,
		`  [ -n "$rel" ] || continue`,
		`  d="$dest/$rel"`,
		`  b="$backup/$rel"`,
		`  if [ ! -e "$b" ] && [ ! -L "$b" ] && { [ -e "$d" ] || [ -L "$d" ]; }; then`,
		`    rm -rf -- "$d"`,
		`  fi`,
		`done < "$receipt"`,
		`find "$dest" -type d -empty -delete 2>/dev/null || true`,
		`rm -f "$receipt"`,
		`echo "[ok] sync component removed: $receipt"`,
	}, "\n")
}
