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
	dirArg, rest := splitDir(args)
	addr := webui.DefaultAddr
	ttl := time.Duration(0)
	for i := 0; i < len(rest); i++ {
		arg := rest[i]
		switch {
		case arg == "--addr" && i+1 < len(rest):
			addr = rest[i+1]
			i++
		case strings.HasPrefix(arg, "--addr="):
			addr = strings.TrimPrefix(arg, "--addr=")
		case arg == "--session-ttl" && i+1 < len(rest):
			d, err := time.ParseDuration(rest[i+1])
			if err != nil {
				return fmt.Errorf("--session-ttl %q is not a duration: %w", rest[i+1], err)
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
			return fmt.Errorf("unexpected argument %q", arg)
		}
	}
	srv, err := webui.New(config.Dir(dirArg), ttl)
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
