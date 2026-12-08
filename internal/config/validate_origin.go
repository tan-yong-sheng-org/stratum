package config

import (
	"fmt"
)

// originRefs checks the origins in the fleet.
//
// An origin names the kit version it needs and its own directory. Both are
// compared with what this kit understands.
func (d *Doc) originRefs() []Problem {
	var problems []Problem

	for _, originName := range sortedKeys(d.Origins) {
		o := d.Origins[originName]
		at := "origins/" + originName + "/origin.toml"
		if o.MinKitVersion > KitVersion {
			problems = append(problems, Problem{at,
				fmt.Sprintf("min_kit_version = %d is newer than this kit (%d)", o.MinKitVersion, KitVersion)})
		}
		if !pluginNameOK(o.Name, originName) {
			problems = append(problems, Problem{at,
				fmt.Sprintf("name = %q does not match its directory %q", o.Name, originName)})
		}
	}

	return problems
}
