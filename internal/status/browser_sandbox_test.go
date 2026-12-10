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
}

// browserCheckExit runs the browser sandbox check against a host state.
// The check is run exactly as production runs it - `bash -lc` with the
// script - so the test exercises the real invocation, including the login
// shell's environment.
//
// The stub uname and cat make the host-dependent reads reproducible on any
// machine: the stub cat maps the two absolute paths the check reads onto
// files under a fake root, and a missing file makes cat fail, which is the
// "absent" case.
func browserCheckExit(t *testing.T, host browserHost) int {
	t.Helper()
	bin := t.TempDir()
	fakeRoot := t.TempDir()
	home := t.TempDir()

	write(t, filepath.Join(bin, "uname"), "#!/bin/sh\necho '"+host.OS+"'\n")
	write(t, filepath.Join(bin, "cat"), "#!/bin/sh\ncase \"$1\" in\n/proc/sys/kernel/apparmor_restrict_unprivileged_userns) exec /bin/cat \""+fakeRoot+"/restriction\" ;;\n/etc/apparmor.d/t3-chrome-headless-shell) exec /bin/cat \""+fakeRoot+"/profile\" ;;\n*) exec /bin/cat \"$@\" ;;\nesac\n")
	for _, stub := range []string{"uname", "cat"} {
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
	if host.ServiceEnv != "" {
		// Upstream reads {T3CODE_HOME}/service.env, and T3CODE_HOME defaults
		// to ~/.t3. The fake HOME is the home of the run, so the file lands
		// where the check will look for it.
		serviceHome := filepath.Join(home, ".t3")
		if host.T3CodeHome != "" {
			serviceHome = host.T3CodeHome
		}
		write(t, filepath.Join(serviceHome, "service.env"), host.ServiceEnv)
	}
	if host.UserdataServiceEnv != "" {
		write(t, filepath.Join(home, ".t3", "userdata", "service.env"), host.UserdataServiceEnv)
	}
	if host.Dropin != "" {
		write(t, filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "sandbox.conf"), host.Dropin)
	}

	cmd := exec.Command("bash", "-lc", t3BrowserSandboxCheck)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+home,
	)
	if host.T3CodeHome != "" {
		cmd.Env = append(cmd.Env, "T3CODE_HOME="+host.T3CodeHome)
	}
	if err := cmd.Run(); err == nil {
		return 0
	} else if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	} else {
		t.Fatal(err)
		return -1
	}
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
	foundProblem := false
	for _, problem := range r.Problems {
		if strings.Contains(problem, "probe t3 browser sandbox failed") {
			foundProblem = true
		}
	}
	if !foundProblem {
		t.Errorf("problems = %v, want the browser sandbox failure named", r.Problems)
	}
	if r.Machines[0].State != StateBlocked {
		t.Errorf("state = %q, want blocked", r.Machines[0].State)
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
