package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// KitDir resolves the directory that holds the built-in plugins and their
// schemas. Built-ins are program code, not fleet state, so they live apart
// from the fleet config directory (ADR-002).
//
// Resolution order:
//  1. $STRATUM_KIT_DIR            explicit override (development, tests)
//  2. configDir                   when it carries plugin directories. This
//     keeps a self-contained config directory (the repo checkout, an
//     unmigrated fleet config) working unchanged.
//  3. ~/.stratum/kit              the installed kit home
//  4. configDir                   last resort: nothing found anywhere, so
//     the config dir is the only place left to look.
func KitDir(configDir string) string {
	if v := os.Getenv("STRATUM_KIT_DIR"); v != "" {
		return v
	}
	if configDirHasPlugins(configDir) {
		return configDir
	}
	home, err := os.UserHomeDir()
	if err == nil {
		candidate := filepath.Join(home, ".stratum", "kit")
		if st, err := os.Stat(candidate); err == nil && st.IsDir() {
			return candidate
		}
	}
	return configDir
}

// KitSource resolves the directory the built-in plugins are synced from.
//
// Resolution order:
//  1. [kit].kit_source in the fleet config, when it is set
//  2. $STRATUM_KIT_SOURCE          explicit override (development, tests)
//  3. the config directory, when it carries plugin directories
//  4. the kit directory itself, when nothing else holds the plugins
//
// The kit source is where `stratum kit sync` reads from. It is separate
// from the kit directory, which is where the plugins are installed.
func KitSource(configDir string, configured string) string {
	if configured != "" {
		return configured
	}
	if v := os.Getenv("STRATUM_KIT_SOURCE"); v != "" {
		return v
	}
	if configDirHasPlugins(configDir) {
		return configDir
	}
	return KitDir(configDir)
}

// configDirHasPlugins reports whether configDir carries built-in plugin
// directories (origins/, components/ or clients/). A directory that does is
// treated as self-contained and used as its own kit home.
func configDirHasPlugins(configDir string) bool {
	for _, axis := range []string{"origins", "components", "clients"} {
		entries, err := os.ReadDir(filepath.Join(configDir, axis))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				return true
			}
		}
	}
	return false
}

// UserPluginHome resolves the root of the user plugin home: $STRATUM_USER_HOME,
// then ~/.stratum/plugins. User-authored plugin bundles live under
// <UserPluginHome>/<axis>/<key>/ and are registered as "user/<key>".
func UserPluginHome() string {
	if v := os.Getenv("STRATUM_USER_HOME"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".stratum", "plugins")
}

// loadBuiltins reads the built-in plugins from root into doc. root is the
// kit directory: it holds origins/, components/ and clients/ subdirectories,
// each with plugin subdirectories carrying the usual manifests.
func (d *Doc) loadBuiltins(root string) error {
	if err := d.loadOriginPlugins(root); err != nil {
		return err
	}
	if err := d.loadComponentPlugins(root); err != nil {
		return err
	}
	return d.loadClientPlugins(root)
}

func (d *Doc) loadOriginPlugins(root string) error {
	dirs, err := pluginDirs(root, "origins")
	if err != nil {
		return err
	}
	for _, name := range dirs {
		o, err := decodeFile[OriginPlugin](filepath.Join(root, "origins", name, "origin.toml"))
		if err != nil {
			return fmt.Errorf("origins/%s/origin.toml: %w", name, err)
		}
		o.key = name
		d.Origins[name] = o
		d.PluginDirs["origins/"+name] = filepath.Join(root, "origins", name)
	}
	return nil
}

func (d *Doc) loadComponentPlugins(root string) error {
	dirs, err := pluginDirs(root, "components")
	if err != nil {
		return err
	}
	for _, name := range dirs {
		c, err := decodeFile[Component](filepath.Join(root, "components", name, "component.toml"))
		if err != nil {
			return fmt.Errorf("components/%s/component.toml: %w", name, err)
		}
		c.key = name
		d.Components[name] = c
		d.PluginDirs["components/"+name] = filepath.Join(root, "components", name)
	}
	return nil
}

func (d *Doc) loadClientPlugins(root string) error {
	dirs, err := pluginDirs(root, "clients")
	if err != nil {
		return err
	}
	for _, name := range dirs {
		c, err := decodeFile[ClientPlugin](filepath.Join(root, "clients", name, "client.toml"))
		if err != nil {
			return fmt.Errorf("clients/%s/client.toml: %w", name, err)
		}
		c.key = name
		d.Clients[name] = c
		d.PluginDirs["clients/"+name] = filepath.Join(root, "clients", name)
	}
	return nil
}

// SchemaDir resolves the directory holding the JSON Schemas: the kit
// directory's schema/ subdirectory, falling back to the config directory's
// schema/ for an unmigrated layout.
func SchemaDir(configDir string) string {
	kit := KitDir(configDir)
	candidate := filepath.Join(kit, "schema")
	if st, err := os.Stat(candidate); err == nil && st.IsDir() {
		return candidate
	}
	return filepath.Join(configDir, "schema")
}

// IsUserKey reports whether key is a namespaced user plugin reference.
func IsUserKey(key string) bool {
	return strings.HasPrefix(key, "user/")
}
