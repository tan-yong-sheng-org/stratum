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

	"stratum/internal/config"
)

// uninstallSync removes a sync component's files on the machine.
//
// It is a no-op for a component that declares no receipt: without one the kit
// cannot name what it wrote, and guessing would delete the operator's files.
func uninstallSync(mc *ctx, c *config.Component) error {
	if c.Mode != "copy" {
		fmt.Printf("[ok] component %s: mode %q has no receipt; nothing to remove\n", c.Name, c.Mode)
		return nil
	}
	if c.Receipt == "" {
		fmt.Printf("[warn] component %s: copy mode without a receipt; nothing to remove\n", c.Name)
		return nil
	}

	dest, err := syncDestination(mc.d, c)
	if err != nil {
		return err
	}
	receipt := expandHome(c.Receipt)
	backup := expandHome(c.Backup)

	script := syncUninstallScript(dest, receipt, backup)
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("uninstall sync %s: %w", c.Name, err)
	}
	fmt.Printf("[ok] component %s synced files removed\n", c.Name)
	return nil
}

// syncUninstallScript builds the remote script that undoes a copy-mode sync.
//
// It restores the operator's originals from the backup before deleting the
// kit's copies: a backed-up path must come back before its kit version is
// removed, or the path is briefly absent. A receipt path with no backup was
// created by the kit, so it is simply deleted.
func syncUninstallScript(dest, receipt, backup string) string {
	return strings.Join([]string{
		"set -e",
		"receipt=" + shellQuote(receipt),
		"backup=" + shellQuote(backup),
		"dest=" + shellQuote(dest),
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

// expandHome turns a leading ~ into $HOME for paths the manifest declares.
func expandHome(p string) string {
	if strings.HasPrefix(p, "~/") {
		return "$HOME/" + p[2:]
	}
	return p
}
