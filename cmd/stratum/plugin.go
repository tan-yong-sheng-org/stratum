package main

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plugin"
)

// runPlugin dispatches the plugin subcommands: eject, diff, reset and list.
//
// The user plugin home holds copies of built-in plugins the operator owns.
// A user plugin shadows a built-in only when the config names it with the
// "user/" prefix, so a local edit never silently changes what a machine
// gets (ADR-004).
func runPlugin(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("plugin needs eject, diff, reset or list")
	}
	dirArg, rest := splitDir(args[1:])
	dir := config.Dir(dirArg)

	switch args[0] {
	case "eject":
		return pluginEject(dir, rest)
	case "diff":
		return pluginDiff(dir, rest)
	case "reset":
		return pluginReset(dir, rest)
	case "list":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return pluginList(dir)
	default:
		return fmt.Errorf("unknown plugin command %q", args[0])
	}
}

// pluginEject copies a built-in plugin into the user plugin home.
//
// Usage: stratum plugin eject [dir] <axis>/<name> [key]
func pluginEject(dir string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("plugin eject needs <axis>/<name>, for example components/pi")
	}
	ref := args[0]
	key := ""
	if len(args) > 1 {
		key = args[1]
	}
	if len(args) > 2 {
		return fmt.Errorf("unexpected argument %q", args[2])
	}

	axis, name, err := plugin.ParseRef(ref)
	if err != nil {
		return err
	}
	kitDir := config.KitDir(dir)
	res, err := plugin.Eject(kitDir, config.UserPluginHome(), axis, name, key)
	if err != nil {
		return err
	}
	fmt.Printf("ejected  %s/%s -> %s\n", res.Axis, res.Name, res.Key)
	fmt.Printf("  from   %s\n", res.From)
	fmt.Printf("  to     %s\n", res.To)
	fmt.Printf("  files  %d\n", len(res.Files))
	fmt.Printf("\nReference it as %q in config.toml to use your copy.\n", res.Key)
	return nil
}

// pluginDiff compares an ejected plugin with the built-in it came from.
//
// Usage: stratum plugin diff [dir] <axis>/<name>
func pluginDiff(dir string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("plugin diff needs <axis>/<name>, for example components/pi")
	}
	if len(args) > 1 {
		return fmt.Errorf("unexpected argument %q", args[1])
	}
	axis, name, err := plugin.ParseRef(args[0])
	if err != nil {
		return err
	}

	kitDir := config.KitDir(dir)
	userHome := config.UserPluginHome()
	diffs, err := plugin.Diff(kitDir, userHome, axis, name)
	if err != nil {
		return err
	}
	if diffs == nil {
		fmt.Printf("%s/%s is not ejected; nothing to compare with the built-in.\n", axis, name)
		return nil
	}

	changed := 0
	for _, d := range diffs {
		if d.State != plugin.StateSame {
			changed++
		}
		fmt.Printf("  %-40s %s\n", d.Path, d.State)
	}
	if changed == 0 {
		fmt.Printf("\n%s/%s matches the built-in.\n", axis, name)
	} else {
		fmt.Printf("\n%s/%s differs from the built-in in %d file(s).\n", axis, name, changed)
	}
	return nil
}

// pluginReset deletes an ejected plugin.
//
// Usage: stratum plugin reset [dir] <axis>/<name>
func pluginReset(dir string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("plugin reset needs <axis>/<name>, for example components/pi")
	}
	if len(args) > 1 {
		return fmt.Errorf("unexpected argument %q", args[1])
	}
	axis, name, err := plugin.ParseRef(args[0])
	if err != nil {
		return err
	}
	path, err := plugin.Reset(config.UserPluginHome(), axis, name)
	if err != nil {
		return err
	}
	fmt.Printf("reset  %s/%s (removed %s)\n", axis, name, path)
	fmt.Println("The built-in takes over again. A config that still names it will fail validation.")
	return nil
}

// pluginList lists the ejected plugins.
func pluginList(dir string) error {
	list, err := plugin.List(config.UserPluginHome())
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Println("no user plugins")
		return nil
	}
	fmt.Printf("user plugins in %s\n", config.UserPluginHome())
	for _, p := range list {
		fmt.Printf("  %s\n", p)
	}
	return nil
}
