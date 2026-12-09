package status

// t3BrowserSandboxCheck is the remote command that reports whether the T3
// component's built-in browser can start its sandbox on the machine. It
// mirrors upstream's own detection (`t3 browser setup`): the sandbox is
// blocked only when the kernel restricts unprivileged user namespaces AND
// the AppArmor profile is missing, and the operator can opt out with
// T3CODE_SERVER_BROWSER_SANDBOX=0 in the server environment. The command
// exits 0 when the browser can start and 1 when it cannot, so the probe
// contract stays "exit 0 is healthy".
//
// Every host-dependent read goes through an external command (uname, cat,
// grep) rather than a shell builtin on an absolute path, so the check can
// be exercised in a test with stub binaries. The profile path and the
// restriction flag are upstream's constants; see the t3 package's
// PreviewBrowserHost.
const t3BrowserSandboxCheck = `[ "$(uname -s)" = Linux ] || exit 0
[ "$(cat /proc/sys/kernel/apparmor_restrict_unprivileged_userns 2>/dev/null)" = 1 ] || exit 0
cat /etc/apparmor.d/t3-chrome-headless-shell >/dev/null 2>&1 && exit 0
grep -qs '^T3CODE_SERVER_BROWSER_SANDBOX=0' "$HOME/.t3/userdata/service.env" 2>/dev/null && exit 0
exit 1
`

// t3BrowserSandboxProbe probes the browser sandbox of one machine's t3
// component. The component's own probe covers `t3 --version`; this covers
// the host setup the browser needs on first use, which the install script
// runs best-effort and which a host without passwordless sudo - or one
// applied before that step existed - still lacks. Without it the gap is
// invisible until a user opens a browser tab.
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
