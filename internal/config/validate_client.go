package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/version"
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
		// The record directory is named after the resolved record
		// segment, not the raw key: a qualified key like user/t3
		// records under client-links/user-t3. Validate that segment,
		// the same way the apply helpers do.
		segment := d.ClientRecordSegment(clientName)
		if !plainKeyName(segment) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("client name %q resolves to record segment %q, which is not a plain file name", clientName, segment)})
		} else if !referenced[clientName] {
			// Loaded but not named by any machine (an ejected copy of a
			// built-in): no link record is ever written for it, so it
			// cannot collide on disk.
		} else if other, dup := seenSegments[strings.ToLower(segment)]; dup {
			problem := Problem{at,
				fmt.Sprintf("client %q resolves to record segment %q, already used by %q; link records would collide", clientName, segment, other)}
			// A qualified client whose scripts predate the record
			// directory variable keeps the bare segment, because its
			// record is written there. Say so, and say what fixes it:
			// the operator has to re-eject the bundle.
			if strings.Contains(clientName, "/") && !d.clientScriptsUseRecordDir(clientName) {
				problem.Msg += fmt.Sprintf("; %q comes from a source and needs a record directory of its own, but its scripts do not read STRATUM_CLIENT_RECORD_DIR - re-eject the plugin to update them", clientName)
			}
			problems = append(problems, problem)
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
		for _, p := range c.Preflight {
			where := fmt.Sprintf("preflight %q", p.ID)
			switch p.Kind {
			case "binary", "min_version":
				if p.Failure != "" {
					problems = append(problems, Problem{at, where + " is a " + p.Kind + " check, which takes no failure"})
				}
				if p.Bin == "" {
					problems = append(problems, Problem{at, where + " names no bin"})
				}
				if p.Command != "" {
					problems = append(problems, Problem{at, where + " is a " + p.Kind + " check, which takes a bin, not a command"})
				}
				if p.Kind == "min_version" {
					if p.MinVersion == "" {
						problems = append(problems, Problem{at, where + " is a min_version check with no min_version"})
					} else if !version.Valid(p.MinVersion) {
						// A version the comparison cannot read would fail
						// every link at run time with "could not
						// compare". It is a config error, so it is
						// caught here.
						problems = append(problems, Problem{at,
							fmt.Sprintf("%s has min_version = %q, which is not an X.Y.Z version", where, p.MinVersion)})
					}
				} else if p.MinVersion != "" {
					problems = append(problems, Problem{at, where + " is a binary check, which takes no min_version"})
				}
				if p.Bin != "" && !isCommandName(p.Bin) {
					problems = append(problems, Problem{at,
						fmt.Sprintf("%s has bin = %q, which is not a command name", where, p.Bin)})
				}
			case "probe":
				if p.Command == "" {
					problems = append(problems, Problem{at, where + " is a probe check with no command"})
				}
				if p.Bin != "" {
					problems = append(problems, Problem{at, where + " is a probe check, which takes a command, not a bin"})
				}
				if p.MinVersion != "" {
					problems = append(problems, Problem{at, where + " is a probe check, which takes no min_version"})
				}
				switch p.Failure {
				case "", "incompatible", "wrong_mode", "no_link":
				default:
					problems = append(problems, Problem{at, fmt.Sprintf("%s has failure = %q, which is not incompatible, wrong_mode or no_link", where, p.Failure)})
				}
			default:
				problems = append(problems, Problem{at, fmt.Sprintf("%s has kind = %q, which is not binary, min_version or probe", where, p.Kind)})
			}
			if p.ID == "" {
				problems = append(problems, Problem{at, "a preflight check has no id"})
			}
			switch p.Severity {
			case "", "blocking", "warning":
			default:
				problems = append(problems, Problem{at, fmt.Sprintf("%s has severity = %q, which is not blocking or warning", where, p.Severity)})
			}
			switch p.Side {
			case "", "local", "remote":
			default:
				problems = append(problems, Problem{at, fmt.Sprintf("%s has side = %q, which is not local or remote", where, p.Side)})
			}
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
			"link_batch":    c.Scripts.LinkBatch,
		} {
			if rel == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(d.PluginDir("clients", clientName), rel)); err != nil {
				problems = append(problems, Problem{at,
					fmt.Sprintf("scripts.%s = %q does not exist", script, rel)})
			}
		}
		for _, rel := range c.Scripts.Aux {
			if rel == "" {
				continue
			}
			if _, err := os.Stat(filepath.Join(d.PluginDir("clients", clientName), rel)); err != nil {
				problems = append(problems, Problem{at,
					fmt.Sprintf("scripts.aux names %q, which does not exist", rel)})
			}
		}
		problems = append(problems, d.clientIgnoredOverrides(c, at)...)
	}

	return problems
}

// clientLinkerKeys are the [config] keys the linker itself reads. A
// client that names one of them in ignored_overrides would lose it: the
// key is deleted from the merged config after the override merge, so the
// linker would fall back to its default AND the value would be missing
// from the link hash - a changed setting would not even re-link.
var clientLinkerKeys = []string{"public_url", "port", "ttl", "label", "access"}

// clientIgnoredOverrides checks the ignored_overrides list of a client.
//
// The list names keys the client accepts but does not use, so they stay
// out of the link hash. It must not name a key the linker reads.
func (d *Doc) clientIgnoredOverrides(c *ClientPlugin, at string) []Problem {
	var problems []Problem
	for _, k := range c.IgnoredOverrides {
		if k == "" {
			problems = append(problems, Problem{at,
				"ignored_overrides lists an empty key"})
			continue
		}
		for _, linkerKey := range clientLinkerKeys {
			if k == linkerKey {
				problems = append(problems, Problem{at,
					fmt.Sprintf("ignored_overrides lists %q, but the linker reads that key", k)})
			}
		}
	}
	return problems
}

// isCommandName reports whether s is a bare command name: letters, digits
// and the punctuation real binaries use (. _ + -), with no path separator,
// whitespace or shell metacharacter, and not starting with a dash. It is
// the same rule the preflight checks apply before a bin reaches a shell.
func isCommandName(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.' || r == '_' || r == '+' || r == '-':
		default:
			return false
		}
	}
	return true
}
