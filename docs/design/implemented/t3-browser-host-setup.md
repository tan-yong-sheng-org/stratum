The host side of the T3 server's built-in browser: what stratum runs on
a machine so Chrome's sandbox can start, and how it proves the sandbox
actually launches rather than trusting a file. Split out of
[`t3-host.md`](t3-host.md), which is at the per-file size budget.

Upstream reference: `pingdotgg/t3code` `PreviewBrowserHost` and
`cli/browser.ts`, verified at
`493222f76ef45097226b8069b10581cb92261d9a`; upstream PR #38233 adds the
same launch test.

# T3 browser host setup

The server's built-in browser downloads a headless Chromium on first use,
and Chrome's sandbox needs the host to allow it. On Ubuntu 23.10+ and
minimal containers the kernel restricts unprivileged user namespaces, so
the browser cannot start until an AppArmor profile is installed. Upstream
provides `sudo t3 browser setup` for exactly this; it is a one-time,
passwordless-sudo host step that stratum's model must run for the operator.

`config/components/t3/browser-setup.sh` runs `sudo -n env "PATH=$PATH" t3
browser setup`, called from `install.sh` right after `t3 service install`.
It is best-effort: a host without passwordless sudo still gets a working T3
server, just without the browser, and the script says so with a `[WARN]`
rather than failing the apply. The `env "PATH=$PATH"` prefix keeps the
user's PATH so the setup finds the t3 the kit installed rather than a
different one in root's PATH.

A successful `t3 browser setup` is not proof the sandbox works: upstream
reports success when the AppArmor profile is on disk, and on a container
guest the profile can be on disk inside the guest while the guest's HOST
still denies user namespaces. `browser-setup.sh` therefore launches the
installed browser once (`--headless --dump-dom about:blank`, 15 second
cap) and, when Chrome answers "No usable sandbox", warns with the
container-host remedy instead of reporting a clean setup. It lives in its
own file because `install.sh` is at the per-file size budget.

The step is bounded. `t3 browser setup` runs `apt-get update` and
`apt-get install` for the browser's libraries and fonts, which on a fresh
host with a slow mirror can outlive the origin exec timeout
(STRATUM_ORIGIN_EXEC_TIMEOUT, 600s by default); a timeout there kills the
exec and the whole apply with it. The command therefore gets its own
ceiling, derived from that timeout rather than hard-coded: half the
configured budget, capped at 300 seconds, so a fixed ceiling can never sit
above the exec timeout and let the outer timeout fire first. A slow host
loses the browser and not the deploy. The step is idempotent, so an
operator can re-run it.

`config/components/t3/uninstall.sh` undoes the security-relevant part of
the setup: it removes the AppArmor profile at
`/etc/apparmor.d/t3-chrome-headless-shell` and unloads it, because the
profile relaxes the host's user-namespace restriction and leaving it
behind means an uninstalled host is not the host the operator had before
the deploy. The apt packages the setup installed are shared system
libraries that other software may use, so they are left in place.

`stratum status --live` reports the state per machine. The component's own
probe covers `t3 --version`; a second probe, `t3 browser sandbox`, reports
whether the browser can actually start its sandbox. It is blocked when
Chrome's own "No usable sandbox" comes back from the launch, with the
AppArmor profile missing, or - the container case - with the profile on
disk inside a guest whose HOST still denies user namespaces. A profile on
disk is not proof, because upstream's own check is a file-exists test and
has the same gap; upstream PR pingdotgg/t3code#38233 adds the launch test
this mirrors. The probe therefore launches the installed
`chrome-headless-shell` with `--headless --dump-dom about:blank` and reads
the answer, capped at 15 seconds, and only Chrome's own signature counts
as blocked - a browser that fails for another reason (a missing library,
say) is not a sandbox block, it is an unverified check.

The verdicts are decided in this order, and the order matters:

1. The operator opted out (`T3CODE_SERVER_BROWSER_SANDBOX=0`): exit 0,
   nothing to report.
2. The kernel restricts unprivileged user namespaces AND the AppArmor
   profile is missing: exit 1, blocked, remedy `sudo t3 browser setup` on
   the host. This verdict comes BEFORE the browser is looked for, because
   upstream's own check answers the same way - `sudo t3 browser setup`
   installs the browser and the profile together, so a host that has not
   run it yet is told to run it, whatever state its browser is in. A fresh
   Ubuntu 23.10+ host with no browser yet therefore reads as blocked, not
   as "not installed yet".
3. The browser is installed and was launched: its answer decides. "No
   usable sandbox" with the profile on disk is exit 2 (the container case);
   a launch that failed for any other reason is exit 3 (unverified).
4. The browser is not installed (and the profile is present, or the kernel
   does not restrict user namespaces): exit 0. "Not installed yet" is a
   different state from "installed and cannot start", and with nothing
   installed there is nothing to sandbox.

The launch runs whenever the browser is installed, NOT only when the
kernel's `apparmor_restrict_unprivileged_userns` flag reads 1. That flag
covers one denial mechanism; a host can deny user namespaces another way
(`kernel.unprivileged_userns_clone=0`, `user.max_user_namespaces=0`, a
seccomp policy), and the flag reads 0 there while the sandbox is just as
blocked. Gating the launch on the flag reported those hosts healthy
without ever testing them. The flag now only picks the remedy after a
failed launch: exit 1 when the profile is missing (the remedy is
`sudo t3 browser setup` on the host) and exit 2 when the profile is on
disk but the launch still failed (the container case - load the profile
on the container's HOST with `apparmor_parser -r
/etc/apparmor.d/t3-chrome-headless-shell` there, or set
`T3CODE_SERVER_BROWSER_SANDBOX=0` in the server's environment; running
`sudo t3 browser setup` inside the guest is what already failed).

Exit 3 is the third state: the check could not verify anything. That is
a root probe with no `SUDO_USER` to drop to (Chrome refuses to sandbox as
root and says so instead of "No usable sandbox"), the browser's own
root refusal arriving anyway, or a launch that failed for a reason
nobody recognised - a missing shared library, an exec format error, the
15s timeout killing it. A launch that failed silently proves nothing
about the sandbox either, so an unrecognised launch result is exit 3
rather than a fall-through to healthy. Nothing was proven either way, so
exit 3 is an ordinary failure, not an advisory note. The report names both
remedies, because the triggers differ: a broken install or a timeout
needs `sudo t3 browser setup` again on the host, while a root probe needs
the check run as the machine's user.

The T3 home is resolved the way upstream resolves it: `T3CODE_HOME` from
the environment, then from the systemd drop-in `install.sh` writes
(`Environment="T3CODE_HOME=..."`), then `~/.t3`. A probe that runs without
the unit's environment would otherwise look under `~/.t3`, find no
browser, and report healthy while the real home holds one.

The opt-out is read from every place an operator may have put it:
upstream's `{T3CODE_HOME}/service.env` (which upstream reads as
`~/.t3/service.env`), the `~/.t3/userdata/service.env` this kit's install
script writes, and a systemd drop-in under the unit's `.d` directory - the
user, system and vendor directories systemd itself reads, matching the
opt-out anywhere on an `Environment=` line, because systemd allows several
assignments on one line. The same drop-in scan resolves `T3CODE_HOME` for
the browser and service.env lookups, in the quoted, unquoted and
whole-assignment-quoted forms systemd accepts.

The check's script is ONE line, by requirement rather than by taste. An
origin adapter joins argv into one shell command with bash's
`printf ' %q'`, which renders an argument containing a newline as
`$'...\n...'` ANSI-C quoting; a POSIX shell on the far side does not
understand that form and collapses the newline, so a multi-line script
arrives as one mangled word and every host reads as blocked. A single line
survives the join under every shell.

The sandbox probe is ADVISORY when it CONFIRMS the sandbox is blocked, not
when it fails to run. The setup is best-effort by contract, so a host
without passwordless sudo still gets a working T3 server, just without
the browser: reporting that as a failed probe would call a
successfully-deployed host broken, and the operator could not clear it
without passwordless sudo. A blocked sandbox is a Note
("degraded: t3 browser sandbox ...") that names the remedy, so the gap is
visible before a user opens a browser tab, and the machine's own state and
the report's Problems stay clean. An advisory note is a claim that the
host is healthy and one capability is missing, so a probe that could not
VERIFY anything - the host unreachable, the origin misconfigured, the
check itself incomplete (exit 3 or any unexpected code) - is an ordinary
failure instead: it proves no such thing about the host.
`stratum doctor` stays config-level and does not reach the host; the
kit-version check already flags a host applied before this step existed as
behind.
