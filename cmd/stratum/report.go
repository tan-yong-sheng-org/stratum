package main

import (
	"fmt"
	"os"
	"strings"

	"stratum/internal/config"
	"stratum/internal/status"
)

func runGraph(args []string) error {
	dirArg, rest := splitDir(args)
	host, err := hostFlag(rest)
	if err != nil {
		return err
	}
	d, err := config.Load(config.Dir(dirArg))
	if err != nil {
		return err
	}
	r, err := status.Graph(d, host)
	if err != nil {
		return err
	}
	printReport(r)
	return nil
}

func runStatus(args []string) error {
	dirArg, rest := splitDir(args)
	host, err := hostFlag(rest)
	if err != nil {
		return err
	}
	d, err := config.Load(config.Dir(dirArg))
	if err != nil {
		return err
	}
	r, err := status.Status(d, host)
	if err != nil {
		return err
	}
	printReport(r)
	return nil
}

func runDoctor(args []string) error {
	dirArg, rest := splitDir(args)
	host, err := hostFlag(rest)
	if err != nil {
		return err
	}
	r, err := status.Doctor(config.Dir(dirArg), host)
	if err != nil {
		return err
	}
	printReport(r)
	if len(r.Problems) > 0 {
		return fmt.Errorf("doctor found %d problem(s)", len(r.Problems))
	}
	return nil
}

func hostFlag(args []string) (string, error) {
	host := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--host" && i+1 < len(args):
			host = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--host="):
			host = strings.TrimPrefix(args[i], "--host=")
		default:
			return "", fmt.Errorf("unexpected argument %q", args[i])
		}
	}
	return host, nil
}

func printReport(r *status.Report) {
	for _, line := range r.Lines {
		fmt.Println(line)
	}
	for _, problem := range r.Problems {
		fmt.Fprintln(os.Stderr, "problem: "+problem)
	}
}
