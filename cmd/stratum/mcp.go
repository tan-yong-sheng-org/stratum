package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/mcp"
)

// runMCP serves the machine tools to an MCP client over stdio.
//
// stdout is the JSON-RPC channel and carries nothing else. Every
// diagnostic, including the problems in a config that cannot be served,
// goes to stderr.
func runMCP(args []string) error {
	dirArg := ""
	host := ""
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--host" && i+1 < len(args):
			host = args[i+1]
			i++
		case strings.HasPrefix(args[i], "--host="):
			host = strings.TrimPrefix(args[i], "--host=")
		case strings.HasPrefix(args[i], "-"):
			return fmt.Errorf("unexpected argument %q", args[i])
		default:
			if dirArg != "" {
				return fmt.Errorf("unexpected argument %q", args[i])
			}
			dirArg = args[i]
		}
	}
	dir := config.Dir(dirArg)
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
	return mcp.Serve(os.Stdin, os.Stdout, doc, mcp.Options{Host: host})
}
