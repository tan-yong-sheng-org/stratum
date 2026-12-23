package main

import (
	"fmt"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/kit"
)

// runKit dispatches the kit subcommands: status, sync and budget.
//
// The kit holds the built-in plugins - the origin adapters, the component
// installers, the client link scripts and the schemas. It is program code,
// separate from the fleet config (ADR-002).
func runKit(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("kit needs status, sync or budget")
	}
	dirArg, rest := splitDir(args[1:])
	dir := config.Dir(dirArg)

	switch args[0] {
	case "status":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return kitStatus(dir)
	case "sync":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return kitSync(dir)
	case "budget":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return kitBudget(dir)
	default:
		return fmt.Errorf("unknown kit command %q (want status, sync or budget)", args[0])
	}
}

// kitStatus reports how the installed kit compares to its source.
func kitStatus(dir string) error {
	source, installed, err := kitPaths(dir)
	if err != nil {
		return err
	}
	rep, err := kit.Status(source, installed)
	if err != nil {
		return err
	}
	fmt.Print(kit.FormatReport(rep))
	return nil
}

// kitSync copies the kit source's plugins into the installed kit.
func kitSync(dir string) error {
	source, installed, err := kitPaths(dir)
	if err != nil {
		return err
	}
	if source == installed {
		return fmt.Errorf("the kit source and the installed kit are the same directory (%s); nothing to sync", source)
	}

	res, err := kit.Sync(source, installed)
	if err != nil {
		return err
	}
	fmt.Printf("kit synced  %s -> %s\n", source, res.Installed)
	fmt.Printf("  copied   %d plugin(s)\n", len(res.Copied))
	for _, p := range res.Copied {
		fmt.Printf("    %s\n", p)
	}
	if len(res.Removed) > 0 {
		fmt.Printf("  removed  %d plugin(s)\n", len(res.Removed))
		for _, p := range res.Removed {
			fmt.Printf("    %s\n", p)
		}
	}
	if res.SchemasSynced {
		fmt.Printf("  schemas  synced\n")
	}
	return nil
}

// kitBudget measures the kit source's shipped files against the token
// budget. A file over the limit is a failure: it has to be split, not
// trimmed.
func kitBudget(dir string) error {
	source, _, err := kitPaths(dir)
	if err != nil {
		return err
	}
	rep, err := kit.Budget(source)
	if err != nil {
		return err
	}
	fmt.Print(kit.FormatBudget(rep))
	if rep.BudgetExceeded() {
		return fmt.Errorf("%d shipped file(s) are over the token limit", len(rep.Over))
	}
	return nil
}

// kitPaths resolves the kit source and the installed kit directory for a
// config directory.
func kitPaths(dir string) (source, installed string, err error) {
	installed = config.KitDir(dir)

	// The source comes from the config, so the config has to be readable.
	cfg, err := config.Load(dir)
	if err != nil {
		return "", "", err
	}

	source = config.KitSource(dir, cfg.Config.Kit.KitSource)
	if source == "" {
		return "", "", fmt.Errorf("cannot resolve the kit source for %s", dir)
	}
	return source, installed, nil
}
