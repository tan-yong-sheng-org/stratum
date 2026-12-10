package status

// t3BrowserSandboxCheck is the remote command that reports whether the T3
// component's built-in browser can start its sandbox on the machine. It
// mirrors upstream's own detection (PreviewBrowserHost.sandboxBlocked): the
// sandbox is blocked only when the kernel restricts unprivileged user
// namespaces AND the AppArmor profile is missing. The operator can opt out
// with T3CODE_SERVER_BROWSER_SANDBOX=0 in the server's environment.
//
// The command exits 0 when the browser can start and 1 when it cannot, so
// the probe contract stays "exit 0 is healthy".
//
// Every host-dependent read goes through an external command (uname, cat,
// grep) rather than a shell builtin on an absolute path, so the check can
// be exercised in a test with stub binaries.
//
// The opt-out is read from every place an operator may have put it:
// upstream's {T3CODE_HOME}/service.env, the userdata/service.env stratum's
// own install script writes, and a systemd drop-in under the unit's .d
// directory (the mechanism upstream documents for a systemd install). A
// host that opted out by any of them is not reported blocked. The profile
// path and the restriction flag are upstream's constants.
const t3BrowserSandboxCheck = `[ "$(uname -s)" = Linux ] || exit 0
[ "$(cat /proc/sys/kernel/apparmor_restrict_unprivileged_userns 2>/dev/null)" = 1 ] || exit 0
cat /etc/apparmor.d/t3-chrome-headless-shell >/dev/null 2>&1 && exit 0
sandbox_opt_out() {
  grep -qsE '^[[:space:]]*(export[[:space:]]+)?T3CODE_SERVER_BROWSER_SANDBOX="?0"?[[:space:]]*$' "$1"
}
for env_file in "${T3CODE_HOME:-$HOME/.t3}/service.env" "$HOME/.t3/userdata/service.env"; do
  [ -f "$env_file" ] || continue
  sandbox_opt_out "$env_file" && exit 0
done
for dropin in "$HOME"/.config/systemd/user/t3code.service.d/*.conf; do
  [ -f "$dropin" ] || continue
  grep -qsE '^[[:space:]]*Environment="?T3CODE_SERVER_BROWSER_SANDBOX=0"?[[:space:]]*$' "$dropin" && exit 0
done
exit 1
`

// t3BrowserSandboxProbe probes the browser sandbox of one machine's t3
// component. The component's own probe covers `t3 --version`; this covers
// the host setup the browser needs on first use, which the install script
// runs best-effort and which a host without passwordless sudo - or one
// applied before that step existed - still lacks. Without it the gap is
// invisible until a user opens a browser tab.
//
// A blocked sandbox is reported as a failed probe, the same as any other
// component probe that does not pass: the server is up and the fleet
// works, but one capability is unavailable until an operator runs one
// command on the host, and the command names the remedy.
func t3BrowserSandboxProbe(script, machine string, env map[string]string) Probe {
	code, err := runOrigin(script, []string{"exec", machine, "--", "bash", "-lc", t3BrowserSandboxCheck}, env)
	if err != nil {
		return Probe{Component: "t3 browser sandbox", OK: false, Command: "browser sandbox check (" + err.Error() + ")"}
	}
	command := "browser sandbox configured"
	if code != 0 {
		command = "browser sandbox blocked - run 'sudo t3 browser setup' on the host"
	}
	return Probe{Component: "t3 browser sandbox", OK: code == 0, Command: command}
}
