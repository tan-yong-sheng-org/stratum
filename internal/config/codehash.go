// The digest of a component's code: what the kit would run for it.
//
// The config hash answers "what was the component told to do". It does not
// answer "what does the kit's own code do", and those are different
// questions. A kit release that fixes a component's install.sh changes
// nothing in the config, so every host looks unchanged and the fix never
// reaches anyone.
//
// The digest covers the declared version and the content of the scripts
// the kit runs for the component. It is a digest, not a version number,
// because a script can change without the version being bumped, and a
// version can be bumped without the script changing. Either one changing
// means the host is running different code than the kit ships.

package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
)

// codeScripts are the scripts whose content is part of a component's code.
//
// The install script is the one that changes the host. The uninstall and
// update scripts are included because they are the same component's
// behaviour: a kit change to uninstall.sh is a kit change to what
// stratum does to the host, and it should show up in the same place.
var codeScripts = []string{"install.sh", "uninstall.sh", "update.sh", "restart.sh"}

// ComponentCodeHash returns the digest of a component's code.
//
// The digest covers the declared version and the content of the kit's
// scripts for the component. Two components with the same digest have the
// same code.
//
// It returns an empty string when the component's version is unknown or
// its script directory cannot be read. Empty means "unknown", and unknown
// is never "unchanged": a caller that compares an empty digest against an
// empty one must not conclude that nothing changed.
func (d *Doc) ComponentCodeHash(c *Component) string {
	if c == nil {
		return ""
	}
	// Both versions matter. The declared version is the component's own
	// version, and a kit release bumps it when it ships a change. The
	// install version is what the script was told to fetch, and it is
	// often a moving target like "latest" - which is exactly why it
	// cannot stand in for the declared version. A component whose
	// install_version is "latest" still has to show a kit change.
	version := c.Version
	if version == "" {
		return ""
	}

	dir := d.PluginDir("components", c.Key())
	var sb strings.Builder
	sb.WriteString("version=")
	sb.WriteString(version)
	sb.WriteString("\n")
	sb.WriteString("install_version=")
	sb.WriteString(c.InstallVersion)
	sb.WriteString("\n")

	// The scripts are hashed in a fixed order so the digest does not
	// depend on directory listing order.
	for _, name := range codeScripts {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				// The script exists but cannot be read. That is not the
				// same as absent, and hashing it as absent would claim
				// "unchanged" about code nobody could look at. Unknown
				// is the honest answer, and unknown never reads as
				// unchanged.
				return ""
			}
			// A component without this script is normal; record that
			// the script is absent so the digest still covers the set of
			// scripts that exist.
			sb.WriteString("script=" + name + " absent\n")
			continue
		}
		sb.WriteString("script=" + name + " ")
		sb.WriteString(hashBytes(data))
		sb.WriteString("\n")
	}
	return hashBytes([]byte(sb.String()))
}

// hashBytes returns the hex sha256 of data.
func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
