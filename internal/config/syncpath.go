package config

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// SyncPathFields lists the agent-contract fields a sync path may name
// with {target.<field>}. A name outside this list is a typo and is an
// error for every target. A name inside it that the target agent does
// not declare means the agent cannot host the component.
var SyncPathFields = []string{
	"config_dir",
	"config_path",
	"dotfiles_dir",
	"extensions_dir",
	"route",
	"route_probe",
	"skills_dir",
}

// UnknownSyncFieldError marks a sync path that names an agent-contract
// field the contract does not have.
type UnknownSyncFieldError struct {
	Label string
	Path  string
	Field string
}

func (e *UnknownSyncFieldError) Error() string {
	return fmt.Sprintf("%s %q references unknown target field %q", e.Label, e.Path, e.Field)
}

// AgentLacksFieldError marks a target agent that cannot host a component
// because it does not declare the agent-contract field a sync path names.
type AgentLacksFieldError struct {
	Target string
	Field  string
}

func (e *AgentLacksFieldError) Error() string {
	return fmt.Sprintf("target agent %q does not declare %q", e.Target, e.Field)
}

// AgentPathValues maps the agent-contract field names a sync path may use
// to the values this agent declares. A field the agent leaves empty is
// absent from the map.
func AgentPathValues(a *AgentContract) map[string]string {
	fields := map[string]string{}
	for field, value := range map[string]string{
		"config_dir":     a.ConfigDir,
		"config_path":    a.ConfigPath,
		"dotfiles_dir":   a.DotfilesDir,
		"extensions_dir": a.ExtensionsDir,
		"route":          a.Route,
		"route_probe":    a.RouteProbe,
		"skills_dir":     a.SkillsDir,
	} {
		if value != "" {
			fields[field] = value
		}
	}
	return fields
}

// ExpandSyncPath expands the {target.<field>} placeholders in a sync path
// against the agent component named in targetName. An empty target name
// leaves the path as written.
//
// A field name the agent contract does not have is a typo and is an error
// for every target. A field name the contract has but this agent does not
// declare means the agent cannot host the component.
func ExpandSyncPath(label string, d *Doc, targetName, path string) (string, error) {
	if targetName == "" {
		return path, nil
	}
	target := d.Components[targetName]
	if target == nil || target.Agent == nil {
		return "", fmt.Errorf("sync target %q is not an agent component", targetName)
	}
	fields := AgentPathValues(target.Agent)
	out := path
	for {
		start := strings.Index(out, "{target.")
		if start < 0 {
			break
		}
		end := strings.Index(out[start:], "}")
		if end < 0 {
			return "", fmt.Errorf("%s %q has an unclosed {target. placeholder", label, path)
		}
		end += start
		field := out[start+len("{target.") : end]
		value, ok := fields[field]
		if !ok {
			if !slices.Contains(SyncPathFields, field) {
				return "", &UnknownSyncFieldError{Label: label, Path: path, Field: field}
			}
			return "", &AgentLacksFieldError{Target: targetName, Field: field}
		}
		out = out[:start] + value + out[end+1:]
	}
	return out, nil
}

// SyncTargetAgents names the agent components a sync component targets.
// A named target is that one component, if it is an agent. The wildcard is
// every agent component in the doc, because the agents on the machine are
// only known at apply time. The names come back sorted, so a message that
// lists them does not change from run to run.
func SyncTargetAgents(d *Doc, targets string) []string {
	switch {
	case targets == "":
		return nil
	case targets != TargetAllAgents:
		t := d.Components[targets]
		if t == nil || t.Kind != KindAgent {
			return nil
		}
		return []string{targets}
	}
	names := []string{}
	for name, c := range d.Components {
		if c.Kind == KindAgent {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// SamePath reports whether two paths name the same file.
//
// The kit hands these paths to a remote shell, which expands a leading
// "~" itself, so "~/.pi/agent/config.json" and "$HOME/.pi/agent/config.json"
// name the same file on the host even though the strings differ.
func SamePath(a, b string) bool {
	return cleanRemotePath(a) == cleanRemotePath(b)
}

// cleanRemotePath writes a path the way the remote shell would see it: a
// leading "~" becomes the home directory token, and the rest is cleaned.
func cleanRemotePath(p string) string {
	p = strings.TrimSpace(p)
	switch {
	case p == "~":
		return "$HOME"
	case strings.HasPrefix(p, "~/"):
		p = "$HOME/" + strings.TrimPrefix(p, "~/")
	}
	return filepath.Clean(p)
}
