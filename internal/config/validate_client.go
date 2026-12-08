package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// clientRefs checks the clients in the fleet against each other.
//
// A client names scripts that must exist and the machines it is linked
// to. The record directory is named after the resolved plugin segment, so
// two clients whose segments differ only in case would share one directory.
// Only clients a machine actually references are compared: a loaded but
// unreferenced copy writes no record and cannot collide on disk.
func (d *Doc) clientRefs() []Problem {
	var problems []Problem

	cfg := d.Config

	referenced := map[string]bool{}
	for _, m := range cfg.Machines {
		for _, client := range m.Clients {
			referenced[client] = true
		}
	}
	seenSegments := map[string]string{}
	for _, clientName := range sortedKeys(d.Clients) {
		c := d.Clients[clientName]
		at := "clients/" + clientName + "/client.toml"
		// The record directory is named after the resolved plugin
		// segment, not the raw key: a namespaced key like user/t3
		// records under client-links/t3. Validate that segment, the
		// same way the apply helpers do.
		segment := filepath.Base(d.PluginDir("clients", clientName))
		if segment == "." || segment == string(filepath.Separator) || segment == "" {
			segment = clientName
		}
		if !plainKeyName(segment) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("client name %q resolves to record segment %q, which is not a plain file name", clientName, segment)})
		} else if !referenced[clientName] {
			// Loaded but not named by any machine (an ejected copy of a
			// built-in): no link record is ever written for it, so it
			// cannot collide on disk.
		} else if other, dup := seenSegments[strings.ToLower(segment)]; dup {
			problems = append(problems, Problem{at,
				fmt.Sprintf("client %q resolves to record segment %q, already used by %q; link records would collide", clientName, segment, other)})
		} else {
			// The record directory is not case-sensitive on every
			// platform (macOS APFS and HFS+ are by default), so the
			// segments are compared in lower case: t3 and T3 would
			// share one client-links directory.
			seenSegments[strings.ToLower(segment)] = clientName
		}
		if !pluginNameOK(c.Name, clientName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", c.Name, clientName)})
		}
		if c.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", c.MinKitVersion, KitVersion)})
		}
		for _, ref := range c.Requires {
			if _, ok := d.Components[ref]; !ok {
				problems = append(problems, Problem{at,
					fmt.Sprintf("requires names %q, which is not a component", ref)})
			}
		}
		for script, rel := range map[string]string{
			"link":          c.Scripts.Link,
			"unlink":        c.Scripts.Unlink,
			"remote_link":   c.Scripts.RemoteLink,
			"remote_unlink": c.Scripts.RemoteUnlink,
		} {
			if rel == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(d.PluginDir("clients", clientName), rel)); err != nil {
				problems = append(problems, Problem{at,
					fmt.Sprintf("scripts.%s = %q does not exist", script, rel)})
			}
		}
	}

	return problems
}
