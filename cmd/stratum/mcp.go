package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/mcp"
)

// mcpArgs is one parsed `stratum mcp` invocation.
type mcpArgs struct {
	Dir   string
	Hosts []string
}

// parseMCPArgs reads the config directory and the machine names out of the
// arguments.
//
// A machine name that is empty or that looks like a flag is refused, so
// "--host --cwd" cannot swallow a flag as a machine name and "--host="
// cannot quietly mean the whole fleet.
//
// The flag repeats: "--host a --host b" scopes the server to those two
// machines, so one project sees the hosts it owns and nothing else. The
// same machine named twice is one machine: serving it twice would list it
// twice and reach its origin twice for one call.
func parseMCPArgs(args []string) (mcpArgs, error) {
	var a mcpArgs
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--host":
			if i+1 >= len(args) {
				return a, fmt.Errorf("--host needs a machine name")
			}
			v := args[i+1]
			if v == "" || strings.HasPrefix(v, "-") {
				return a, fmt.Errorf("--host needs a machine name")
			}
			a.Hosts = append(a.Hosts, v)
			i++
		case strings.HasPrefix(args[i], "--host="):
			v := strings.TrimPrefix(args[i], "--host=")
			if v == "" || strings.HasPrefix(v, "-") {
				return a, fmt.Errorf("--host needs a machine name")
			}
			a.Hosts = append(a.Hosts, v)
		case strings.HasPrefix(args[i], "-"):
			return a, fmt.Errorf("unexpected argument %q", args[i])
		default:
			if a.Dir != "" {
				return a, fmt.Errorf("unexpected argument %q", args[i])
			}
			a.Dir = args[i]
		}
	}
	a.Hosts = dedupeHosts(a.Hosts)
	return a, nil
}

// dedupeHosts drops repeated machine names.
//
// The same machine named twice is one machine: serving it twice would list
// it twice and reach its origin twice for one call.
func dedupeHosts(hosts []string) []string {
	if len(hosts) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(hosts))
	out := make([]string, 0, len(hosts))
	for _, h := range hosts {
		if seen[h] {
			continue
		}
		seen[h] = true
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

// checkMCPHosts refuses a machine name that the config does not hold.
//
// A host that names nothing would serve an empty scope that quietly
// answers "no machine" to every tool call.
func checkMCPHosts(doc *config.Doc, hosts []string) error {
	for _, host := range hosts {
		if _, ok := doc.Config.Machines[host]; !ok {
			return fmt.Errorf("no machine named %q in %s", host, doc.Dir)
		}
	}
	return nil
}

// runMCP serves the machine tools to an MCP client over stdio.
//
// stdout is the JSON-RPC channel and carries nothing else. Every
// diagnostic, including the problems in a config that cannot be served,
// goes to stderr.
func runMCP(args []string) error {
	a, err := parseMCPArgs(args)
	if err != nil {
		return err
	}
	dir := config.Dir(a.Dir)
	if problems := config.Validate(dir); len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them first", len(problems), dir)
	}
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	// A host that names no machine would otherwise serve an empty scope
	// that quietly answers "no machine" to every tool call.
	if err := checkMCPHosts(doc, a.Hosts); err != nil {
		return err
	}
	return mcp.Serve(os.Stdin, os.Stdout, doc, mcp.Options{Hosts: a.Hosts})
}
