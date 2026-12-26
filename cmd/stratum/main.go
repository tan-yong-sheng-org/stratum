// Command stratum manages a fleet of agent hosts from one configuration.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/buildinfo"
	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		// An empty message marks a status that is already reported on its
		// own stream (a remote command's own stderr, for example), so
		// nothing is added.
		if msg := err.Error(); msg != "" {
			fmt.Fprintln(os.Stderr, "stratum: "+msg)
		}
		os.Exit(exitCode(err))
	}
}

// exitStatus fails the process with a given code, printing msg (when it is
// not empty) as the usual "stratum: ..." line.
type exitStatus struct {
	Code int
	Msg  string
}

func (e exitStatus) Error() string { return e.Msg }

// ExitCode lets exitCode read the code back through errors.As, so a
// wrapped exitStatus still carries its code.
func (e exitStatus) ExitCode() int { return e.Code }

// exitCode keeps distinct outcomes distinguishable: client-preflight
// codes first (see clientcheck), then any error that names its own exit
// code (stratum exec passes the remote's through), everything else exit 1.
func exitCode(err error) int {
	if code, ok := clientcheck.ExitCode(err); ok {
		return code
	}
	var coded interface{ ExitCode() int }
	if errors.As(err, &coded) {
		return coded.ExitCode()
	}
	return 1
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage(os.Stdout)
		return nil
	}

	switch args[0] {
	case "version":
		// The version and the config format share one line: "stratum
		// 0.1.0 (config format 1)". Nothing in the repo parses this
		// output, so the line carries the build as well.
		fmt.Printf("stratum %s (config format %d)\n", buildinfo.String(), config.KitVersion)
		return nil
	case "config":
		return runConfig(args[1:])
	case "kit":
		return runKit(args[1:])
	case "plugin":
		return runPlugin(args[1:])
	case "plan":
		return runPlan(args[1:])
	case "apply":
		return runApply(args[1:])
	case "update":
		return runUpdate(args[1:])
	case "delete":
		return runDelete(args[1:])
	case "graph":
		return runGraph(args[1:])
	case "status":
		return runStatus(args[1:])
	case "inventory":
		return runInventory(args[1:])
	case "doctor":
		return runDoctor(args[1:])
	case "start":
		return runStart(args[1:])
	case "stop":
		return runStop(args[1:])
	case "exec":
		return runExec(args[1:])
	case "session":
		return runSession(args[1:])
	case "ssh":
		return runSSH(args[1:])
	case "mcp":
		return runMCP(args[1:])
	case "snapshot":
		return runSnapshot(args[1:])
	case "web":
		return runWeb(args[1:])
	default:
		usage(os.Stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `stratum - manage agent hosts from one configuration

Usage:
  stratum config validate [dir]      check the config directory
  stratum config show [dir]          print the resolved fleet
  stratum kit status [dir]           compare the installed kit with its source
  stratum kit sync [dir]             copy the kit source's plugins into the kit
  stratum kit budget [dir]           measure the kit source's files against the token budget
  stratum plugin list [dir]          list the ejected (user-owned) plugins
  stratum plugin eject [dir] AXIS/NAME [KEY]
                                 copy a built-in plugin into the user home
  stratum plugin diff [dir] AXIS/NAME
                                 compare an ejected plugin with the built-in
  stratum plugin reset [dir] AXIS/NAME
                                 delete an ejected plugin
  stratum plan [dir] [--host NAME] [--json] [-q]
                                 print the ordered deploy steps
  stratum apply [dir] [--host NAME] [--component NAME] [--dry-run] [--force]
                                 [--allow-unlisted INSTANCE:NAME]
                                 execute the deploy steps; unchanged components
                                 are skipped and already-linked clients are left
                                 alone, --force re-runs them all
                                 --allow-unlisted INSTANCE:NAME: create past the
                                 create guard for a machine the origin holds that
                                 the config does not name, asserting it disposable
  stratum update [dir] [--host NAME] [--component NAME] [--dry-run]
                                 [--allow-unlisted INSTANCE:NAME]
                                 upgrade components that declare update.sh;
                                 skips configure/sync (re-run install.sh IS
                                 their update) and components without update
                                 --allow-unlisted INSTANCE:NAME: create past the
                                 create guard for a machine the origin holds that
                                 the config does not name, asserting it disposable
  stratum delete [dir] --host NAME [--yes] [--uninstall-first] [--uninstall-only] [--purge] [--force]
                                 delete a remote machine
                                 --purge: the uninstalls also remove the state they
                                 created (config, providers, borrowed library)
                                 --force: delete a machine on an adopted origin,
                                 which is otherwise refused
  stratum graph [dir] [--host NAME] [--wide] [--json] [-q]
                                 print the ordered component graph
  stratum status [dir] [--host NAME] [--live] [--wide] [--json] [-q]
                                 fleet status: state per machine, why, and
                                 what to run next; --live also probes each
                                 machine's components over its origin
  stratum inventory [dir] [--host NAME] [--orphans] [--wide] [--json] [-q]
                                 declared machines against the provider
                                 account: running, stopped, missing, orphan
  stratum doctor [dir] [--host NAME] [--wide] [--json] [-q]
                                 check config, tools, secrets and machines
                                 --wide adds the columns that do not fit the
                                 default table
  stratum start [dir] --host NAME | --all
                                 power on existing machines
  stratum stop [dir] --host NAME | --all [--yes]
                                 power off machines (asks first)
  stratum exec [dir] --host NAME [--cwd DIR] [--timeout SECONDS] [--json] -- COMMAND [ARG...]
                                 run a command on one machine over the origin's
                                 exec verb and pass on its
                                 stdout, stderr and exit code; exit 124 means
                                 the command timed out
                                 --json writes one JSON object instead of the
                                 raw streams: the host, the remote's stdout
                                 and stderr, its exit_code (the remote's own
                                 status, -1 when there is none), timed_out
                                 and truncated
  stratum ssh [dir] --host NAME [--print] [-- SSH OPTION...]
                                 open an interactive session on one machine with
                                 the operator's own ssh client, using the
                                 origin's ssh-config block; --print writes the
                                 block instead of connecting
  stratum mcp [dir] [--host NAME]
                                 serve the machine tools to an MCP client over
                                 stdio; stdout carries the protocol only
  stratum snapshot save|list [dir] --host NAME [snapshot-name]
                                 capture a prepared machine as a snapshot and
                                 print its id, or list the account's snapshots;
                                 creating from one stays origin_settings.snapshot
  stratum web [--addr HOST:PORT] [--session-ttl DURATION]
                                 serve the local web surface on 127.0.0.1 and
                                 print the link with its one-time token;
                                 a session lives for DURATION (default 15m);
                                 the config directory is $STRATUM_CONFIG_DIR
  stratum session open --host NAME --kind KIND --name LABEL [--command ARG] [--ttl DURATION] [--json]
                                 record a session and print its id and its
                                 holder token; the config directory is the one
                                 $STRATUM_CONFIG_DIR names
  stratum session list [--json]
                                 list the session records, newest first
  stratum session show <id> [--json]
                                 show one session and its event stream
  stratum session input <id> [--holder TOKEN] [--json] [--] <arg>...
                                 run the session's command with the words
                                 appended, on the session's machine; put --
                                 before the words that start with a dash;
                                 the input is ignored when the caller does
                                 not hold the session
  stratum session watch <id> [--from SEQ] [--once] [--timeout DURATION] [--json]
                                 follow the session's event stream as it grows
  stratum session take <id> [--json]
                                 hand the session to a new holder and print
                                 the new token
  stratum session release <id> --holder TOKEN [--json]
                                 drop the holder, so any client may drive the
                                 session again
  stratum session close <id> [--holder TOKEN] [--json]
                                 close a session
  stratum version

The config directory is the [dir] argument, then $STRATUM_CONFIG_DIR, then
$XDG_CONFIG_HOME/stratum, then ~/.config/stratum.
`)
}

func runConfig(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("config needs validate or show")
	}
	dirArg, rest := splitDir(args[1:])
	dir := config.Dir(dirArg)

	switch args[0] {
	case "validate":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return validate(dir)
	case "show":
		if len(rest) > 0 {
			return fmt.Errorf("unexpected argument %q", rest[0])
		}
		return show(dir)
	default:
		return fmt.Errorf("unknown config command %q", args[0])
	}
}

func validate(dir string) error {
	problems := config.Validate(dir)
	if len(problems) == 0 {
		fmt.Printf("ok: %s\n", dir)
		return nil
	}
	for _, p := range problems {
		fmt.Println(p.String())
	}
	return fmt.Errorf("%d problem(s) in %s", len(problems), dir)
}

func show(dir string) error {
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	cfg := doc.Config

	fmt.Printf("config    %s\n", dir)
	fmt.Printf("kit       format %d, runtime %s\n", cfg.Kit.Version, orDash(cfg.Kit.DefaultRuntime))

	fmt.Println("\norigins")
	for _, name := range sortedKeys(cfg.Origins) {
		line := fmt.Sprintf("  %-14s %s", name, cfg.Origins[name].Type)
		if cfg.Origins[name].IsAdopted() {
			line += " (adopted)"
		}
		fmt.Println(line)
	}

	fmt.Println("\nmachines")
	for _, name := range sortedKeys(cfg.Machines) {
		m := cfg.Machines[name]
		where := "ssh " + m.Address
		if m.Origin != nil {
			inst := cfg.Origins[*m.Origin]
			where = fmt.Sprintf("origin %s (%s)", *m.Origin, inst.Type)
		}
		runtime := m.Runtime
		if runtime == "" {
			runtime = cfg.Kit.DefaultRuntime
		}
		fmt.Printf("  %-14s %-28s runtime %-7s components %s",
			name, where, orDash(runtime), strings.Join(m.Components, ","))
		if len(m.Clients) > 0 {
			fmt.Printf(" clients %s", strings.Join(m.Clients, ","))
		}
		if agents := doc.SortedAgents(m); len(agents) > 0 {
			fmt.Printf(" agents %s", strings.Join(agents, ","))
			if m.DefaultAgent != "" {
				fmt.Printf(" (default %s)", m.DefaultAgent)
			}
		}
		fmt.Println()
	}

	fmt.Println("\nsecrets")
	for _, name := range sortedKeys(cfg.Secrets) {
		s := cfg.Secrets[name]
		source := s.Source
		if source == "" {
			source = "auth.json://secrets." + name
		}
		required := "required"
		if !s.IsRequired() {
			required = "optional"
		}
		fmt.Printf("  %-20s %-45s %s\n", name, source, required)
	}
	return nil
}

// ownerSuffix renders the provenance of a step for the plan listing. A
// hand-declared step shows nothing; anything a stack touches shows every
// owner, so a shared component reads "[config.toml, fleet]" rather than
// looking stack-owned.
func ownerSuffix(owners []string) string {
	if len(owners) == 0 {
		return ""
	}
	if len(owners) == 1 && owners[0] == "config.toml" {
		return ""
	}
	return "  [" + strings.Join(owners, ", ") + "]"
}

func runPlan(args []string) error {
	dirArg, rest := splitDir(args)
	opts := plan.Options{}
	render := renderOptions{Color: colorEnabled()}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		case rest[i] == "--json":
			render.JSON = true
		case rest[i] == "-q", rest[i] == "--quiet":
			render.Quiet = true
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}

	dir := config.Dir(dirArg)
	problems := config.Validate(dir)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(os.Stderr, p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them before planning", len(problems), dir)
	}

	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	steps, err := plan.Build(doc, opts)
	if err != nil {
		return err
	}
	if render.Quiet && !render.JSON {
		fmt.Printf("%d step(s)\n", len(steps))
		return nil
	}
	renderPlan(os.Stdout, steps, render)
	return nil
}

func runApply(args []string) error {
	dirArg, rest := splitDir(args)
	opts := apply.Options{}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		case rest[i] == "--component" && i+1 < len(rest):
			opts.Component = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--component="):
			opts.Component = strings.TrimPrefix(rest[i], "--component=")
		case rest[i] == "--dry-run":
			opts.DryRun = true
		case rest[i] == "--force":
			opts.Force = true
		case rest[i] == "--allow-unlisted":
			if i+1 >= len(rest) {
				return fmt.Errorf("--allow-unlisted needs a machine name")
			}
			name, err := allowUnlistedName(rest[i+1])
			if err != nil {
				return err
			}
			opts.AllowUnlisted = append(opts.AllowUnlisted, name)
			i++
		case strings.HasPrefix(rest[i], "--allow-unlisted="):
			name, err := allowUnlistedName(strings.TrimPrefix(rest[i], "--allow-unlisted="))
			if err != nil {
				return err
			}
			opts.AllowUnlisted = append(opts.AllowUnlisted, name)
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}

	dir := config.Dir(dirArg)
	problems := config.Validate(dir)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them before applying", len(problems), dir)
	}
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	return apply.Run(doc, opts)
}

func runUpdate(args []string) error {
	dirArg, rest := splitDir(args)
	opts := apply.UpdateOptions{}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		case rest[i] == "--component" && i+1 < len(rest):
			opts.Component = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--component="):
			opts.Component = strings.TrimPrefix(rest[i], "--component=")
		case rest[i] == "--dry-run":
			opts.DryRun = true
		case rest[i] == "--allow-unlisted":
			if i+1 >= len(rest) {
				return fmt.Errorf("--allow-unlisted needs a machine name")
			}
			name, err := allowUnlistedName(rest[i+1])
			if err != nil {
				return err
			}
			opts.AllowUnlisted = append(opts.AllowUnlisted, name)
			i++
		case strings.HasPrefix(rest[i], "--allow-unlisted="):
			name, err := allowUnlistedName(strings.TrimPrefix(rest[i], "--allow-unlisted="))
			if err != nil {
				return err
			}
			opts.AllowUnlisted = append(opts.AllowUnlisted, name)
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}

	dir := config.Dir(dirArg)
	problems := config.Validate(dir)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them before updating", len(problems), dir)
	}
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	return apply.RunUpdate(doc, opts)
}

func runDelete(args []string) error {
	dirArg, rest := splitDir(args)
	opts := apply.DeleteOptions{}
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--host" && i+1 < len(rest):
			opts.Host = rest[i+1]
			i++
		case strings.HasPrefix(rest[i], "--host="):
			opts.Host = strings.TrimPrefix(rest[i], "--host=")
		case rest[i] == "--yes" || rest[i] == "-y":
			opts.Yes = true
		case rest[i] == "--uninstall-first":
			opts.UninstallFirst = true
		case rest[i] == "--uninstall-only":
			opts.UninstallOnly = true
		case rest[i] == "--purge":
			opts.Purge = true
		case rest[i] == "--force":
			opts.Force = true
		default:
			return fmt.Errorf("unexpected argument %q", rest[i])
		}
	}
	if opts.Host == "" {
		return fmt.Errorf("delete needs --host NAME")
	}

	dir := config.Dir(dirArg)
	problems := config.Validate(dir)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Println(p.String())
		}
		return fmt.Errorf("%d problem(s) in %s; fix them before deleting", len(problems), dir)
	}
	doc, err := config.Load(dir)
	if err != nil {
		return err
	}
	return apply.Delete(doc, opts)
}

// splitDir pulls one optional leading non-flag argument out of args.
func splitDir(args []string) (string, []string) {
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args[0], args[1:]
	}
	return "", args
}

// allowUnlistedName validates the INSTANCE:NAME given to --allow-unlisted.
//
// The flag asserts that one unlisted machine on one origin instance is
// disposable. The instance prefix is required: the same machine name on
// two origins is two different machines, and a bare name would waive both.
// A value that looks like a flag is refused: without that check
// "--allow-unlisted --dry-run" would swallow the flag as a name and turn
// an intended dry run into a real apply.
func allowUnlistedName(v string) (string, error) {
	if v == "" {
		return "", fmt.Errorf("--allow-unlisted needs INSTANCE:NAME")
	}
	if strings.HasPrefix(v, "-") {
		return "", fmt.Errorf("--allow-unlisted needs INSTANCE:NAME, got the flag %q", v)
	}
	inst, name, ok := strings.Cut(v, ":")
	if !ok || inst == "" || name == "" {
		return "", fmt.Errorf("--allow-unlisted needs INSTANCE:NAME (origin instance, colon, machine name), got %q", v)
	}
	// The name may itself contain colons: the guard's suggestion is
	// instance+":"+name, and splitting on the FIRST colon here is what
	// makes that round-trip.
	return v, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
