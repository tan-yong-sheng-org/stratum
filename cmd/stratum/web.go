package main

// The `stratum web` verb: the local surface, served by this binary.
//
// The token is minted per run and printed once, in the URL. It is never
// written to disk and it dies with the process.

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/webui"
)

func runWeb(args []string) error {
	addr := webui.DefaultAddr
	ttl := time.Duration(0)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--addr" && i+1 < len(args):
			addr = args[i+1]
			i++
		case strings.HasPrefix(arg, "--addr="):
			addr = strings.TrimPrefix(arg, "--addr=")
		case arg == "--session-ttl" && i+1 < len(args):
			d, err := time.ParseDuration(args[i+1])
			if err != nil {
				return fmt.Errorf("--session-ttl %q is not a duration: %w", args[i+1], err)
			}
			ttl = d
			i++
		case strings.HasPrefix(arg, "--session-ttl="):
			d, err := time.ParseDuration(strings.TrimPrefix(arg, "--session-ttl="))
			if err != nil {
				return fmt.Errorf("--session-ttl %q is not a duration: %w", strings.TrimPrefix(arg, "--session-ttl="), err)
			}
			ttl = d
		default:
			if !strings.HasPrefix(arg, "-") {
				// The session verbs take no directory argument (ADR-017),
				// so this one takes none either. One config directory holds
				// the fleet, the credentials and the sessions, and it is the
				// directory the CLI already uses.
				return fmt.Errorf("stratum web takes no directory argument: set STRATUM_CONFIG_DIR to choose the config directory")
			}
			return fmt.Errorf("unexpected argument %q", arg)
		}
	}
	// The surface reads the same config directory the session verbs read, so
	// a session opened in the terminal is live here and one opened here is
	// drivable from the terminal.
	srv, err := webui.New(config.Dir(""), ttl)
	if err != nil {
		return err
	}
	ln, err := srv.Listen(addr)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "stratum web is on "+srv.URL())
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return srv.Serve(ctx, ln)
}
