package status

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// browserHost is one reproducible host state for the browser sandbox check.
// Every field is a file the check reads, so a test states the host's
// condition as data instead of as a shell invocation.
type browserHost struct {
	// OS is what uname reports.
	OS string
	// Restriction is the content of the kernel's
	// apparmor_restrict_unprivileged_userns flag. Empty means the flag is
	// absent, which is the case upstream treats as unrestricted.
	Restriction string
	// Profile is the content of the AppArmor profile. Empty means the
	// profile is absent.
	Profile string
	// ServiceEnv is written to upstream's {T3CODE_HOME}/service.env.
	ServiceEnv string
	// UserdataServiceEnv is written to the userdata/service.env stratum's
	// own install script uses.
	UserdataServiceEnv string
	// Dropin is written to a systemd drop-in under the unit's .d
	// directory.
	Dropin string
	// T3CodeHome overrides T3CODE_HOME. Empty means unset.
	T3CodeHome string
	// DropinHome is a T3 home that only the systemd drop-in names: the
	// browser and service.env are installed under it, the drop-in carries
	// Environment="T3CODE_HOME=<dir>", and the variable itself is NOT
	// exported, which is the shape of a probe that runs without the
	// unit's environment.
	DropinHome string
	// UID is what `id -u` reports. Empty means a non-root user.
	UID string
	// SudoUser is SUDO_USER. Empty means unset, which clears any value
	// the test process inherited.
	SudoUser string
	// Browser is the content of the installed chrome-headless-shell
	// executable. Empty means the browser is not installed yet, which the
	// check reports as "not blocked" rather than guessing.
	Browser string
}

// browserCheckExit runs the browser sandbox check against a host state.
// The check is run exactly as production runs it - `bash -lc` with the
// script - so the test exercises the real invocation.
//
// The stub uname and cat make the host-dependent reads reproducible on any
// machine: the stub cat maps the two absolute paths the check reads onto
// files under a fake root, and a missing file makes cat fail, which is the
// "absent" case.
func browserCheckExit(t *testing.T, host browserHost) int {
	t.Helper()
	bin, home, env := browserHostEnv(t, host)

	// The check runs with --noprofile and with PATH set inside the command,
	// so a login shell's startup files cannot reset PATH and make the test
	// read the host's real /proc and /etc instead of the stubs. The stubs
	// are then the code path under test on any machine.
	cmd := exec.Command("bash", "--noprofile", "-c",
		"export PATH='"+bin+"':\"$PATH\"; "+t3BrowserSandboxCheck)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+home,
	)
	cmd.Env = append(cmd.Env, env...)
	if err := cmd.Run(); err == nil {
		return 0
	} else if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	} else {
		t.Fatal(err)
		return -1
	}
}

// browserHostEnv builds the stubbed host: the bin directory holding the
// stub uname and cat, the fake HOME, and the extra environment the host
// state asks for. The check test and the argv-join test share it, so both
// run against the same stubs.
func browserHostEnv(t *testing.T, host browserHost) (bin string, home string, env []string) {
	t.Helper()
	bin = t.TempDir()
	fakeRoot := t.TempDir()
	home = t.TempDir()

	write(t, filepath.Join(bin, "uname"), "#!/bin/sh\necho '"+host.OS+"'\n")
	write(t, filepath.Join(bin, "cat"), "#!/bin/sh\ncase \"$1\" in\n/proc/sys/kernel/apparmor_restrict_unprivileged_userns) exec /bin/cat \""+fakeRoot+"/restriction\" ;;\n/etc/apparmor.d/t3-chrome-headless-shell) exec /bin/cat \""+fakeRoot+"/profile\" ;;\n*) exec /bin/cat \"$@\" ;;\nesac\n")
	// The check calls `id -u` to decide whether it must drop privileges
	// before launching the browser. A stub keeps that decision a property
	// of the host state instead of of the user running the test: without
	// it a root-run suite would take the exit-3 path on every launch case.
	uid := host.UID
	if uid == "" {
		uid = "1000"
	}
	write(t, filepath.Join(bin, "id"), "#!/bin/sh\necho '"+uid+"'\n")
	for _, stub := range []string{"uname", "cat", "id"} {
		if err := os.Chmod(filepath.Join(bin, stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if host.Restriction != "" {
		write(t, filepath.Join(fakeRoot, "restriction"), host.Restriction)
	}
	if host.Profile != "" {
		write(t, filepath.Join(fakeRoot, "profile"), host.Profile)
	}
	// The T3 home the check resolves: T3CODE_HOME when exported, the
	// drop-in's value when only that names it, ~/.t3 otherwise.
	base := filepath.Join(home, ".t3")
	if host.T3CodeHome != "" {
		base = host.T3CodeHome
	} else if host.DropinHome != "" {
		base = host.DropinHome
	}
	if host.ServiceEnv != "" {
		// Upstream reads {T3CODE_HOME}/service.env, and T3CODE_HOME defaults
		// to ~/.t3. The fake HOME is the home of the run, so the file lands
		// where the check will look for it.
		write(t, filepath.Join(base, "service.env"), host.ServiceEnv)
	}
	if host.UserdataServiceEnv != "" {
		write(t, filepath.Join(home, ".t3", "userdata", "service.env"), host.UserdataServiceEnv)
	}
	dropin := host.Dropin
	if host.DropinHome != "" {
		// The shape install.sh writes: the home in the drop-in, not in
		// the probing shell's environment.
		dropin = "[Service]\nEnvironment=\"T3CODE_HOME=" + host.DropinHome + "\"\n" + dropin
	}
	if dropin != "" {
		write(t, filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "sandbox.conf"), dropin)
	}
	if host.T3CodeHome != "" {
		env = append(env, "T3CODE_HOME="+host.T3CodeHome)
	}
	// Appended unconditionally so a SUDO_USER the test process inherited
	// cannot leak into a case that means it unset.
	env = append(env, "SUDO_USER="+host.SudoUser)
	if host.Browser != "" {
		// The check looks for the browser under the resolved T3 base
		// dir, which is T3CODE_HOME when exported, the drop-in's value
		// when only that names it, and ~/.t3 otherwise.
		dir := filepath.Join(base, "tools", "chrome-headless-shell", "linux", "1.0.0")
		write(t, filepath.Join(dir, "chrome-headless-shell"), host.Browser)
		if err := os.Chmod(filepath.Join(dir, "chrome-headless-shell"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin, home, env
}

func TestT3BrowserSandboxCheckStates(t *testing.T) {
	cases := []struct {
		name string
		host browserHost
		want int
	}{
		{name: "non-linux host", host: browserHost{OS: "Darwin", Restriction: "1"}, want: 0},
		{name: "userns unrestricted", host: browserHost{OS: "Linux", Restriction: "0"}, want: 0},
		{name: "restriction flag absent", host: browserHost{OS: "Linux"}, want: 0},
		{name: "profile present", host: browserHost{OS: "Linux", Restriction: "1", Profile: "profile t3-chrome-headless-shell {}\n"}, want: 0},
		{name: "sandbox disabled in upstream service env", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "sandbox disabled in the userdata service env", host: browserHost{OS: "Linux", Restriction: "1", UserdataServiceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "sandbox disabled by a systemd drop-in", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "sandbox disabled with a quoted value", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=\"0\"\n"}, want: 0},
		{name: "sandbox disabled with an export prefix", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "export T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "sandbox disabled with leading whitespace", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "  T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "sandbox enabled is not an opt-out", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=1\n"}, want: 1},
		{name: "opt-out commented out", host: browserHost{OS: "Linux", Restriction: "1", ServiceEnv: "# T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 1},
		{name: "blocked", host: browserHost{OS: "Linux", Restriction: "1"}, want: 1},
		// The launch test: a profile on disk is not proof the sandbox
		// starts. Only the browser's own "No usable sandbox" answer is.
		{name: "browser not installed yet is not blocked", host: browserHost{OS: "Linux", Restriction: "1", Profile: "profile t3-chrome-headless-shell {}\n"}, want: 0},
		{name: "browser launches with the sandbox", host: browserHost{OS: "Linux", Restriction: "1", Profile: "profile t3-chrome-headless-shell {}\n", Browser: "#!/bin/sh\necho '<html></html>'\nexit 0\n"}, want: 0},
		{name: "browser refuses with no usable sandbox", host: browserHost{OS: "Linux", Restriction: "1", Profile: "profile t3-chrome-headless-shell {}\n", Browser: "#!/bin/sh\necho 'FATAL:zygote_host_impl_linux.cc(130)] No usable sandbox!' >&2\nexit 1\n"}, want: 2},
		// A launch that fails for another reason proves no sandbox block,
		// but it also proves no healthy sandbox: an unrecognised failure
		// is unverified (exit 3), not a block and not healthy.
		{name: "browser fails for another reason is not a sandbox block", host: browserHost{OS: "Linux", Restriction: "1", Profile: "profile t3-chrome-headless-shell {}\n", Browser: "#!/bin/sh\necho 'error while loading shared libraries' >&2\nexit 127\n"}, want: 3},
		// The verdict order the docs state: the missing-profile verdict
		// comes BEFORE the browser is looked for, so a fresh host that
		// never ran `sudo t3 browser setup` is told to run it, whatever
		// state its browser is in. Upstream's own check answers the same
		// way - the setup installs the browser and the profile together.
		// This case pins that order: the browser here launches cleanly,
		// so if the browser were looked for first the check would exit 0
		// (healthy) instead of exit 1 (profile missing).
		{name: "missing profile still wins over a launching browser", host: browserHost{OS: "Linux", Restriction: "1", Browser: "#!/bin/sh\necho '<html></html>'\nexit 0\n"}, want: 1},
		// systemd allows several assignments on one Environment= line.
		{name: "drop-in with several assignments", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=T3CODE_SERVER_BROWSER_SANDBOX=0 PATH=/x\n"}, want: 0},
		{name: "drop-in with the opt-out quoted and grouped", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=\"PATH=/x\" \"T3CODE_SERVER_BROWSER_SANDBOX=0\"\n"}, want: 0},
		{name: "drop-in with the opt-out last", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=PATH=/x T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 0},
		{name: "drop-in with a different variable is not an opt-out", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=OTHER_T3CODE_SERVER_BROWSER_SANDBOX=0\n"}, want: 1},
		{name: "drop-in with the sandbox enabled is not an opt-out", host: browserHost{OS: "Linux", Restriction: "1", Dropin: "[Service]\nEnvironment=T3CODE_SERVER_BROWSER_SANDBOX=1\n"}, want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := browserCheckExit(t, tc.host); got != tc.want {
				t.Errorf("exit = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestT3BrowserSandboxCheckReadsACustomT3CodeHome pins that the opt-out is
// read from the home upstream reads, which is T3CODE_HOME when it is set.
func TestT3BrowserSandboxCheckReadsACustomT3CodeHome(t *testing.T) {
	host := browserHost{OS: "Linux", Restriction: "1", T3CodeHome: t.TempDir(), ServiceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=0\n"}
	// The check reads {T3CODE_HOME}/service.env, so this host is opted out.
	if got := browserCheckExit(t, host); got != 0 {
		t.Errorf("exit = %d, want 0 for an opted-out host under a custom T3CODE_HOME", got)
	}
}

// browserFixture is liveFixture plus a t3 component and an origin adapter
// that answers the browser sandbox check with $BROWSER_CODE, so a test can
// place the host on either side of the gap.
func browserFixture(t *testing.T, browserCode string) string {
	t.Helper()
	dir := liveFixture(t)
	path := filepath.Join(dir, "config.toml")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b = []byte(strings.Replace(string(b), `components = ["pi", "magpie", "routing"]`, `components = ["t3"]`, 1))
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "components", "t3", "component.toml"), `
name = "t3"
version = "1.0.0"
min_kit_version = 1
kind = "install"
install = "install.sh"
probe = "t3 --version"
`)
	write(t, filepath.Join(dir, "origins", "instabox", "origin.sh"), "#!/bin/sh\nfor last; do :; done\ncase \"$last\" in\n*apparmor_restrict_unprivileged_userns*) exit \"$BROWSER_CODE\" ;;\nesac\nexit 0\n")
	if err := os.Chmod(filepath.Join(dir, "origins", "instabox", "origin.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BROWSER_CODE", browserCode)
	return dir
}

func browserProbe(t *testing.T, r *Report) (Probe, bool) {
	t.Helper()
	if len(r.Machines) != 1 {
		t.Fatalf("machines = %d, want 1", len(r.Machines))
	}
	for _, p := range r.Machines[0].Probes {
		if p.Component == "t3 browser sandbox" {
			return p, true
		}
	}
	return Probe{}, false
}

func TestLiveReportsT3BrowserSandboxBlocked(t *testing.T) {
	dir := browserFixture(t, "1")
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	p, found := browserProbe(t, r)
	if !found {
		t.Fatalf("no t3 browser sandbox probe in %+v", r.Machines[0].Probes)
	}
	if p.OK {
		t.Errorf("probe OK = true, want false for a blocked sandbox")
	}
	if !strings.Contains(p.Command, "sudo t3 browser setup") {
		t.Errorf("probe command = %q, want it to name the remedy", p.Command)
	}
	// The setup is best-effort by contract: a host without passwordless
	// sudo still gets a working T3 server, just not the built-in browser.
	// A blocked sandbox is therefore a degraded capability, not a broken
	// host: it must not become a Problem, and it must not block the
	// machine.
	if !p.Advisory {
		t.Errorf("probe Advisory = false, want true for a blocked sandbox")
	}
	for _, problem := range r.Problems {
		if strings.Contains(problem, "browser sandbox") {
			t.Errorf("problems = %v, want none for a blocked sandbox", r.Problems)
		}
	}
	if r.Machines[0].State == StateBlocked {
		t.Errorf("state = %q, want not blocked for a degraded capability", r.Machines[0].State)
	}
	joined := strings.Join(r.Machines[0].Notes, "\n")
	if !strings.Contains(joined, "browser sandbox") {
		t.Errorf("notes = %q, want the degraded capability named", joined)
	}
}

func TestLiveReportsT3BrowserSandboxBlockedInAContainerGuest(t *testing.T) {
	// Exit 2 is the container case: the AppArmor profile is on disk inside
	// the guest, but the guest's HOST still denies user namespaces, so the
	// browser cannot sandbox. The remedy is on the host, not in the guest,
	// and the message has to say so - `sudo t3 browser setup` inside the
	// guest is what already failed.
	dir := browserFixture(t, "2")
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	p, found := browserProbe(t, r)
	if !found {
		t.Fatalf("no t3 browser sandbox probe in %+v", r.Machines[0].Probes)
	}
	if p.OK {
		t.Errorf("probe OK = true, want false when the browser cannot sandbox")
	}
	if !strings.Contains(p.Command, "container's HOST") {
		t.Errorf("probe command = %q, want it to name the container host remedy", p.Command)
	}
	if !p.Advisory {
		t.Errorf("probe Advisory = false, want true: the host is healthy, one capability is missing")
	}
}

func TestLiveReportsT3BrowserSandboxConfigured(t *testing.T) {
	dir := browserFixture(t, "0")
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	p, found := browserProbe(t, r)
	if !found {
		t.Fatalf("no t3 browser sandbox probe in %+v", r.Machines[0].Probes)
	}
	if !p.OK {
		t.Errorf("probe OK = false, want true for a configured sandbox")
	}
	for _, problem := range r.Problems {
		if strings.Contains(problem, "browser sandbox") {
			t.Errorf("problems = %v, want none for a configured sandbox", r.Problems)
		}
	}
}

func TestLiveOmitsBrowserSandboxProbeWithoutT3(t *testing.T) {
	dir := liveFixture(t)
	d, err := config.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	r, err := Live(d, "box")
	if err != nil {
		t.Fatal(err)
	}
	if _, found := browserProbe(t, r); found {
		t.Errorf("browser sandbox probe present for a machine with no t3 component: %+v", r.Machines[0].Probes)
	}
}

// The check must survive an origin adapter's argv -> shell-command join.
// The instabox adapter joins argv with bash's `printf ' %q'`, which renders
// an argument containing a newline as `$'...\n...'` ANSI-C quoting. A POSIX
// shell on the far side does not understand that form and collapses the
// newline, so a multi-line script arrives as one mangled word.
//
// The join is reproduced with bash's OWN printf, not with Go's %q: Go's
// quoting is not what the adapter sends, and a difference between the two
// (Go expands nothing, bash renders the ANSI-C form) would let a quoting
// regression in the adapter pass this test while the real probe breaks.
// The command is then run the way a remote shell runs it, under `sh`.
//
// The result is asserted against a stubbed host, so a mangled join cannot
// pass by landing on exit 1: the blocked host is expected to exit 1 and
// the unrestricted host is expected to exit 0, and each has to come out
// the way the HOST says, not the way a broken command happens to exit.
func TestT3BrowserSandboxCheckSurvivesTheAdapterArgvJoin(t *testing.T) {
	if strings.ContainsAny(t3BrowserSandboxCheck, "\n") {
		t.Fatalf("the check must be a single line: a newline becomes ANSI-C quoting that a POSIX shell mangles")
	}
	cases := []struct {
		name string
		host browserHost
		want int
	}{
		{name: "unrestricted host", host: browserHost{OS: "Linux", Restriction: "0"}, want: 0},
		{name: "blocked host", host: browserHost{OS: "Linux", Restriction: "1"}, want: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bin, home, env := browserHostEnv(t, c.host)
			// Reproduce the adapter's join with bash's own printf, so the
			// transmitted string is byte-identical to what the adapter
			// sends.
			joinedOut, err := exec.Command("bash", "-c", `printf ' %q' "$@"`, "join",
				"bash", "-lc", t3BrowserSandboxCheck).Output()
			if err != nil {
				t.Fatalf("joining argv the way the adapter does: %v", err)
			}
			joined := strings.TrimPrefix(string(joinedOut), " ")
			cmd := exec.Command("sh", "-c", joined)
			cmd.Env = append(os.Environ(),
				"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
				"HOME="+home,
			)
			cmd.Env = append(cmd.Env, env...)
			out, err := cmd.CombinedOutput()
			code := 0
			if err != nil {
				ee, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("the joined command did not run: %v\n%s", err, out)
				}
				code = ee.ExitCode()
			}
			if code != c.want {
				t.Fatalf("the joined command exited %d, want %d; the host is %+v\ncommand:\n%s\noutput:\n%s",
					code, c.want, c.host, joined, out)
			}
		})
	}
}
