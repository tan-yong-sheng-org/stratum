package main

import (
	"fmt"
	"io"
)

// The command line help: the only description of the command line that
// ships with the binary.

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
