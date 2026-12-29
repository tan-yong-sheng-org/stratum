package main

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// runStart starts the fleet. It never asks for confirmation, so it takes
// no --yes: a flag it ignored would tell the caller it confirmed
// something nobody asked.
func runStart(args []string) error {
	dirArg, rest := splitDir(args)
	opts, unknown, err := parseLifecycleArgs(rest)
	if err != nil {
		return err
	}
	if err := rejectUnknown(unknown); err != nil {
		return err
	}
	return runLifecycle(dirArg, opts, apply.Start)
}

// stopRunner is the runner a stop calls. A test replaces it to capture
// the options a stop would run with, so the wiring is checked without
// touching a machine.
var stopRunner = apply.Stop

// runStop stops the fleet. It asks for confirmation, so it takes --yes.
func runStop(args []string) error {
	dirArg, rest := splitDir(args)
	opts, unknown, err := parseLifecycleArgs(rest)
	if err != nil {
		return err
	}
	opts.Yes, unknown = takeYes(unknown)
	if err := rejectUnknown(unknown); err != nil {
		return err
	}
	return runLifecycle(dirArg, opts, stopRunner)
}

// runLifecycle loads the config a lifecycle verb works on and runs it.
func runLifecycle(dirArg string, opts apply.LifecycleOptions, run func(*config.Doc, apply.LifecycleOptions) error) error {
	doc, err := loadValidatedDoc(dirArg)
	if err != nil {
		return err
	}
	return run(doc, opts)
}

// parseLifecycleArgs reads the options every lifecycle verb accepts.
//
// The options are read in one pass, so the value that follows --host is
// that value even when it reads like a flag: a machine named "-y" stays
// reachable as "stop --host -y".
//
// An argument that is not one of those options is returned, not
// rejected: which flags a verb takes is the verb's own business, and
// only stop takes --yes.
//
// A --host with no value is refused with the message the other parsers
// give, so the operator is told what is missing.
func parseLifecycleArgs(args []string) (apply.LifecycleOptions, []string, error) {
	opts := apply.LifecycleOptions{}
	var unknown []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--host":
			if i+1 >= len(args) {
				return opts, unknown, fmt.Errorf("--host needs a value")
			}
			opts.Host = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--host="):
			opts.Host = strings.TrimPrefix(args[i], "--host=")
		case args[i] == "--all":
			opts.All = true
		default:
			unknown = append(unknown, args[i])
		}
	}
	return opts, unknown, nil
}

// takeYes claims the confirmation flag from the arguments the other
// options did not take.
//
// Only stop calls this: start never asks for confirmation, so it has
// nothing to claim and rejects the flag instead.
func takeYes(args []string) (bool, []string) {
	yes := false
	var rest []string
	for _, arg := range args {
		switch {
		case arg == "--yes" || arg == "-y":
			yes = true
		default:
			rest = append(rest, arg)
		}
	}
	return yes, rest
}

// rejectUnknown reports the first argument no verb claimed.
func rejectUnknown(args []string) error {
	if len(args) == 0 {
		return nil
	}
	return fmt.Errorf("unexpected argument %q", args[0])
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
