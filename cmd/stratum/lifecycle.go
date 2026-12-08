package main

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

func runStart(args []string) error { return runLifecycle(args, apply.Start) }

func runStop(args []string) error { return runLifecycle(args, apply.Stop) }

func runLifecycle(args []string, run func(*config.Doc, apply.LifecycleOptions) error) error {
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
		case rest[i] == "--yes" || rest[i] == "-y":
			opts.Yes = true
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}

	dir := config.Dir(dirArg)
	if problems := config.Validate(dir); len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them first", len(problems), dir)
	}
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	return run(doc, opts)
}
