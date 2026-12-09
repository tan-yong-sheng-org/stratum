package status

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// browserCheckExit runs the browser sandbox check with stub uname and cat
// binaries, so each host state is reproducible on any machine. The stub cat
// maps the two absolute paths the check reads onto files under a fake root;
// a missing file makes cat fail, which is the "absent" case. The opt-out is
// read by the real grep from $HOME/.t3/userdata/service.env.
func browserCheckExit(t *testing.T, uname, restriction, profile, serviceEnv string) int {
	t.Helper()
	bin := t.TempDir()
	fakeRoot := t.TempDir()
	home := t.TempDir()

	write(t, filepath.Join(bin, "uname"), "#!/bin/sh\necho '"+uname+"'\n")
	write(t, filepath.Join(bin, "cat"), "#!/bin/sh\ncase \"$1\" in\n/proc/sys/kernel/apparmor_restrict_unprivileged_userns) exec /bin/cat \""+fakeRoot+"/restriction\" ;;\n/etc/apparmor.d/t3-chrome-headless-shell) exec /bin/cat \""+fakeRoot+"/profile\" ;;\n*) exec /bin/cat \"$@\" ;;\nesac\n")
	for _, stub := range []string{"uname", "cat"} {
		if err := os.Chmod(filepath.Join(bin, stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if restriction != "" {
		write(t, filepath.Join(fakeRoot, "restriction"), restriction)
	}
	if profile != "" {
		write(t, filepath.Join(fakeRoot, "profile"), profile)
	}
	if serviceEnv != "" {
		write(t, filepath.Join(home, ".t3", "userdata", "service.env"), serviceEnv)
	}

	cmd := exec.Command("bash", "-c", t3BrowserSandboxCheck)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"HOME="+home,
	)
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
		name        string
		uname       string
		restriction string
		profile     string
		serviceEnv  string
		want        int
	}{
		{name: "non-linux host", uname: "Darwin", restriction: "1", want: 0},
		{name: "userns unrestricted", uname: "Linux", restriction: "0", want: 0},
		{name: "restriction flag absent", uname: "Linux", restriction: "", want: 0},
		{name: "profile present", uname: "Linux", restriction: "1", profile: "profile t3-chrome-headless-shell {}\n", want: 0},
		{name: "sandbox disabled by operator", uname: "Linux", restriction: "1", serviceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=0\n", want: 0},
		{name: "sandbox enabled is not an opt-out", uname: "Linux", restriction: "1", serviceEnv: "T3CODE_SERVER_BROWSER_SANDBOX=1\n", want: 1},
		{name: "opt-out commented out", uname: "Linux", restriction: "1", serviceEnv: "# T3CODE_SERVER_BROWSER_SANDBOX=0\n", want: 1},
		{name: "blocked", uname: "Linux", restriction: "1", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := browserCheckExit(t, tc.uname, tc.restriction, tc.profile, tc.serviceEnv); got != tc.want {
				t.Errorf("exit = %d, want %d", got, tc.want)
			}
		})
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
