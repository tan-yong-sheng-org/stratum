package main

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

func runStart(args []string) error { return runLifecycle(args, apply.Start, false) }

// runStop owns the --yes flag. start never asks for confirmation, so it
// does not accept the flag at all.
func runStop(args []string) error {
	yes, rest := takeYes(args)
	return runLifecycle(rest, apply.Stop, yes)
}

// takeYes strips --yes / -y from args and reports whether it was given.
func takeYes(args []string) (bool, []string) {
	yes := false
	kept := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--yes" || a == "-y" {
			yes = true
			continue
		}
		kept = append(kept, a)
	}
	return yes, kept
}

func runLifecycle(args []string, run func(*config.Doc, apply.LifecycleOptions) error, yes bool) error {
	dirArg, rest := splitDir(args)
	opts := apply.LifecycleOptions{}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		case rest[i] == "--all":
			opts.All = true
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}
	opts.Yes = yes

	doc, err := loadValidatedDoc(dirArg)
	if err != nil {
		return err
	}
	return run(doc, opts)
}

// loadValidatedDoc refuses a config with problems before a verb acts on
// it, and returns the loaded document otherwise.
func loadValidatedDoc(dirArg string) (*config.Doc, error) {
	dir := config.Dir(dirArg)
	if problems := config.Validate(dir); len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p.String())
		}
		return nil, fmt.Errorf("%d problem(s) in %s; fix them first", len(problems), dir)
	}
	return config.Load(dir)
}
