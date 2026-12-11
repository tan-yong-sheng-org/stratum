package plugin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

// orcaFixture runs the real orca link.sh against a fake orca-ide CLI.
//
// The orca plugin drives a third-party CLI whose JSON envelopes carry
// the environment list, so the fixture emits those envelopes and records
// what the script asked the CLI to do. That is what makes the tests
// below real: the script under test is the shipped shell script, not a
// reimplementation of it.
type orcaFixture struct {
	dir   string
	home  string
	state string
	bin   string
	// calls records every orca-ide invocation, one per line.
	calls string
	// addHasNoID makes the add envelope carry no environment id, so
	// the script has to look the environment up by name.
	addHasNoID bool
	// laterListJSON is the environment list the fake CLI answers with
	// from the second list call on. The first call is the decision
	// step's, so this makes the list change under the script.
	laterListJSON string
}

// orcaFixtureOpts changes what the fake orca-ide answers.
type orcaFixtureOpts struct {
	// addHasNoID makes the add envelope carry no environment id.
	addHasNoID bool
	// laterListJSON is the list the CLI answers with from the second
	// list call on.
	laterListJSON string
	// addErrorMessage makes the add REFUSE, with this text as the
	// reason. A real CLI refuses a rejected pairing code this way.
	addErrorMessage string
	// rmErrorMessage makes the rm REFUSE, with this text as the reason.
	rmErrorMessage string
}

// newOrcaFixture builds a fixture whose fake orca-ide answers with the
// given environment list envelope and accepts an add.
func newOrcaFixture(t *testing.T, listJSON string) *orcaFixture {
	t.Helper()
	return newOrcaFixtureOpts(t, listJSON, orcaFixtureOpts{})
}

// newOrcaFixtureOpts builds a fixture with the given options. The
// options change what the fake CLI answers, so the shim is written after
// they are known.
func newOrcaFixtureOpts(t *testing.T, listJSON string, opts orcaFixtureOpts) *orcaFixture {
	t.Helper()
	f := &orcaFixture{dir: t.TempDir(), addHasNoID: opts.addHasNoID, laterListJSON: opts.laterListJSON}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	f.calls = filepath.Join(f.dir, "calls")
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "orca-ide")
	addEnv := `{"ok":true,"result":{"environment":{"id":"env-new","name":"box"}}}`
	if f.addHasNoID {
		addEnv = `{"ok":true,"result":{"environment":{"name":"box"}}}`
	}
	addBody := "  \"environment add\") printf '%s\\n' '" + addEnv + "'; exit 0 ;;\n"
	if opts.addErrorMessage != "" {
		// A refusal: the envelope carries the reason, and the CLI
		// exits non-zero, the way a real one rejects a bad code.
		addEnv = `{"ok":false,"error":{"message":"` + opts.addErrorMessage + `"}}`
		addBody = "  \"environment add\") printf '%s\\n' '" + addEnv + "'; exit 1 ;;\n"
	}
	rmBody := "  \"environment rm\") printf '%s\\n' '{\"ok\":true,\"result\":{}}'; exit 0 ;;\n"
	if opts.rmErrorMessage != "" {
		// A refusal: the envelope carries the reason, and the CLI
		// exits non-zero, the way a real one refuses a selector.
		rmEnv := `{"ok":false,"error":{"message":"` + opts.rmErrorMessage + `"}}`
		rmBody = "  \"environment rm\") printf '%s\\n' '" + rmEnv + "'; exit 1 ;;\n"
	}
	listBody := "  \"environment list\") printf '%s\\n' '" + listJSON + "'; exit 0 ;;\n"
	if f.laterListJSON != "" {
		// The list changes between the decision step and the lookup.
		listBody = "  \"environment list\") " +
			"n=$(cat " + f.calls + ".lists 2>/dev/null | wc -l); " +
			"echo x >> " + f.calls + ".lists; " +
			"if [ \"$n\" -ge 1 ]; then printf '%s\\n' '" + f.laterListJSON + "'; " +
			"else printf '%s\\n' '" + listJSON + "'; fi; exit 0 ;;\n"
	}
	body := "#!/usr/bin/env bash\n" +
		"echo \"$*\" >> " + f.calls + "\n" +
		"case \"$1 $2\" in\n" +
		listBody +
		addBody +
		rmBody +
		"esac\n" +
		"exit 2\n"
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// run executes link.sh with a pairing line on stdin.
func (f *orcaFixture) run(t *testing.T, machine, label, code string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", label, "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("orca://pair?code=" + code + "\tws://host:1\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// runStdin runs link.sh with the given stdin, so a test can drive an
// offer that is not the usual tab-separated line.
func (f *orcaFixture) runStdin(t *testing.T, machine, label, code, stdin string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", label, "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// pathWithoutFlock returns a PATH that has every tool link.sh needs
// except flock, so the script takes its lock-directory fallback. The
// tools are symlinked into a directory of their own, because the
// directory that holds flock usually holds those tools too. bash is
// included: the fake CLI's shebang is /usr/bin/env bash, and env finds
// bash on PATH. Extra names are left out as well, so a test can drive
// the script down a path it takes only when a tool is absent.
func (f *orcaFixture) pathWithoutFlock(t *testing.T, absent ...string) string {
	t.Helper()
	shim := filepath.Join(f.dir, "shimbin-"+strings.Join(absent, "-"))
	if err := os.MkdirAll(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	skip := map[string]bool{}
	for _, name := range absent {
		skip[name] = true
	}
	for _, tool := range []string{"bash", "cat", "chmod", "cksum", "cut", "mkdir", "mktemp", "mv", "ps", "python3", "rm"} {
		if skip[tool] {
			continue
		}
		found, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not installed", tool)
		}
		if err := os.Symlink(found, filepath.Join(shim, tool)); err != nil {
			t.Fatal(err)
		}
	}
	// The fake CLI is on PATH too, or the script cannot run at all.
	if err := os.Symlink(filepath.Join(f.bin, "orca-ide"), filepath.Join(shim, "orca-ide")); err != nil {
		t.Fatal(err)
	}
	return shim
}

// runWithPath executes link.sh with the given PATH, so a test can
// exercise a path the script takes only when a tool is absent.
func (f *orcaFixture) runWithPath(t *testing.T, machine, label, code, path string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/link.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", label, "", machine)
	cmd.Env = append(os.Environ(),
		"PATH="+path,
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader("orca://pair?code=" + code + "\tws://host:1\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running link.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// runUnlink executes unlink.sh for the given machine.
func (f *orcaFixture) runUnlink(t *testing.T, machine string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/unlink.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, machine)
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running unlink.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// runUnlinkWithPath executes unlink.sh for the given machine with a
// specific PATH.
func (f *orcaFixture) runUnlinkWithPath(t *testing.T, machine, label, path string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/orca/unlink.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, machine, label)
	cmd.Env = append(os.Environ(),
		"PATH="+path,
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	exit := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exit = ee.ExitCode()
		} else {
			t.Fatalf("running unlink.sh: %v", err)
		}
	}
	return out.String(), errb.String(), exit
}

// pathWithHidingPs returns a PATH whose ps answers for the calling
// shell's own pid but hides every other process - the way a /proc
// mounted with hidepid hides another user's processes.
func (f *orcaFixture) pathWithHidingPs(t *testing.T) string {
	t.Helper()
	shim := filepath.Join(f.dir, "shimbin-hiding-ps")
	if err := os.MkdirAll(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"bash", "cat", "chmod", "cksum", "cut", "id", "mkdir", "mktemp", "mv", "python3", "rm"} {
		found, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not installed", tool)
		}
		if err := os.Symlink(found, filepath.Join(shim, tool)); err != nil {
			t.Fatal(err)
		}
	}
	// ps answers for the CALLING shell's own pid and for no other, which
	// is what a hidepid /proc looks like to a process that is not root.
	//
	// The caller's pid is $PPID, not $$: $$ in this shim is the shim's
	// own pid, so comparing against it made every -p answer "no such
	// process" - including `ps -p $$` inside link.sh, which is how the
	// scripts tell "the process is gone" from "the process table cannot
	// answer". With the shim always failing, the scripts took the
	// cannot-answer branch and the hidepid case was never simulated.
	hiding := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"  -p)\n" +
		"    shift\n" +
		"    [ \"$1\" = \"$PPID\" ] && exit 0\n" +
		"    exit 1\n" +
		"esac\n" +
		"exit 0\n"
	if err := os.WriteFile(filepath.Join(shim, "ps"), []byte(hiding), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.bin, "orca-ide"), filepath.Join(shim, "orca-ide")); err != nil {
		t.Fatal(err)
	}
	return shim
}

// callsMade returns the orca-ide invocations the script made.
func (f *orcaFixture) callsMade(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(f.calls)
	if err != nil {
		return nil
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// record returns the link record for a machine, or "".
func (f *orcaFixture) record(t *testing.T, machine string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "client-links", "orca", machine+".json"))
	if err != nil {
		return ""
	}
	return string(data)
}

// pathWithBrokenPs builds a PATH whose ps exists but cannot answer about a
// pid, the way BusyBox ps rejects -p ("invalid option -- 'p'"). Every other
// tool is symlinked as usual.
func (f *orcaFixture) pathWithBrokenPs(t *testing.T) string {
	t.Helper()
	shim := filepath.Join(f.dir, "shimbin-busybox-ps")
	if err := os.MkdirAll(shim, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"bash", "cat", "chmod", "cksum", "cut", "mktemp", "mkdir", "mv", "python3", "rm"} {
		found, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not installed", tool)
		}
		if err := os.Symlink(found, filepath.Join(shim, tool)); err != nil {
			t.Fatal(err)
		}
	}
	// BusyBox answers `ps` with a list but rejects `-p`, and says so on
	// stderr with a non-zero status.
	broken := "#!/bin/sh\n" +
		"for a in \"$@\"; do\n" +
		"  case \"$a\" in -p*) echo \"ps: invalid option -- 'p'\" >&2; exit 1 ;; esac\n" +
		"done\n" +
		"exit 0\n"
	if err := os.WriteFile(filepath.Join(shim, "ps"), []byte(broken), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(f.bin, "orca-ide"), filepath.Join(shim, "orca-ide")); err != nil {
		t.Fatal(err)
	}
	return shim
}

// TestOrcaAuxHelpersExist: link.sh sources its siblings, so a helper
// that is not in the client directory fails the link on the operator's
// machine, after the pairing code has been spent. The manifest names
// them in scripts.aux, and the kit checks that, but the check is only
// as good as the list: a helper that is written but not named would
// not be caught.
func TestOrcaAuxHelpersExist(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "clients", "orca")
	for _, name := range []string{"lock.sh", "orca_json.py", "record.sh", "register.sh"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("the orca client is missing %s: %v", name, err)
		}
	}
	// The manifest must name every helper the scripts source, so the
	// hash covers them and the validator sees them. The names are read
	// out of scripts.aux itself: the manifest's comments mention these
	// helpers too, and a substring check over the raw file would pass on
	// the prose alone.
	data, err := os.ReadFile(filepath.Join(dir, "client.toml"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Scripts struct {
			Aux []string `toml:"aux"`
		} `toml:"scripts"`
	}
	if err := toml.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("client.toml does not parse: %v", err)
	}
	for _, name := range []string{"lock.sh", "orca_json.py", "record.sh", "register.sh"} {
		found := false
		for _, aux := range manifest.Scripts.Aux {
			if aux == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("client.toml's scripts.aux does not name the helper %s: %q", name, manifest.Scripts.Aux)
		}
	}
}
