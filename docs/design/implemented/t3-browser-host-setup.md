The host side of the T3 server's built-in browser: what stratum runs on
a machine so Chrome's sandbox can start, and how it proves the sandbox
actually launches rather than trusting a file. Split out of
[`components.md`](components.md), which is at the per-file size budget.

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
whether the browser can actually start its sandbox. It is blocked only
when the kernel restricts unprivileged user namespaces AND the browser
cannot start: with the AppArmor profile missing, or - the container case -
with the profile on disk inside a guest whose HOST still denies user
namespaces. A profile on disk is not proof, because upstream's own check is
a file-exists test and has the same gap; upstream PR pingdotgg/t3code#38233
adds the launch test this mirrors. The probe therefore launches the
installed `chrome-headless-shell` with `--headless --dump-dom about:blank`
and reads the answer, capped at 15 seconds, and only Chrome's own "No
usable sandbox" counts as blocked - a browser that fails for another
reason (a missing library, say) is not a sandbox block. A host with no
browser installed yet is not blocked either: "not installed yet" is a
different state from "installed and cannot start".

The two blocked states carry different remedies, so the probe exits 1 for
a missing profile and 2 for a profile that is on disk but ineffective, and
the report names the right one. Exit 2 tells the operator to load the
profile on the container's HOST (`apparmor_parser -r
/etc/apparmor.d/t3-chrome-headless-shell` there) or to set
`T3CODE_SERVER_BROWSER_SANDBOX=0` in the server's environment; running
`sudo t3 browser setup` inside the guest is what already failed.

The opt-out is read from every place an operator may have put it:
upstream's `{T3CODE_HOME}/service.env` (which upstream reads as
`~/.t3/service.env`), the `~/.t3/userdata/service.env` this kit's install
script writes, and a systemd drop-in under the unit's `.d` directory - the
user, system and vendor directories systemd itself reads, matching the
opt-out anywhere on an `Environment=` line, because systemd allows several
assignments on one line.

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
RUN at all (the host unreachable, the origin misconfigured) is an
ordinary failure instead - it proves no such thing about the host.
`stratum doctor` stays config-level and does not reach the host; the
kit-version check already flags a host applied before this step existed as
behind.
