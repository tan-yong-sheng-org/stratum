package remoteexec

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// wantLoaderVars is the loader set the tests expect, written out here
// rather than read from the package so a regression in the package cannot
// also update the expectation.
func wantLoaderVars() []string {
	return []string{
		"LD_ASSUME_KERNEL", "LD_AUDIT", "LD_BIND_NOW", "LD_BIND_NOT",
		"LD_DEBUG", "LD_DEBUG_OUTPUT", "LD_DEBUG_LIBRARIES", "LD_DYNAMIC_WEAK",
		"LD_HWCAP_MASK", "LD_LIBRARY_PATH", "LD_ORIGIN_PATH", "LD_PRELOAD",
		"LD_PROFILE", "LD_PROFILE_OUTPUT", "LD_SHOW_AUXV",
		"LD_TRACE_LOADED_OBJECTS", "LD_TRACE_PRELINKING", "LD_USE_LOAD_BIAS",
		"LD_VERBOSE", "LD_WARN", "LD_POINTER_GUARD",
		"GLIBC_TUNABLES", "BASH_ENV", "ENV",
	}
}

// wantProgram builds the loader-clearing program the tests expect,
// independently of the package's builder.
func wantProgram(args ...string) string {
	var b strings.Builder
	b.WriteString("POSIXLY_CORRECT=1; unset")
	for _, v := range wantLoaderVars() {
		b.WriteString(" " + v)
	}
	b.WriteString("; exec")
	for _, a := range args {
		b.WriteString(" '" + strings.ReplaceAll(a, "'", `'\''`) + "'")
	}
	return b.String()
}

// The hardened shape is the whole point of issue #109: the loader variables
// must be unset by the shell that spawns the script shell, and the script
// shell must read no startup file. These tests lock the argv so a later
// edit cannot silently drop the unset or the flags.
func TestArgvShellParsedOrigin(t *testing.T) {
	got := Argv("ssh", "echo hi")
	want := []string{ProgramMarker, wantProgram("bash", "--noprofile", "--norc", "-p", "-c", "echo hi")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Argv(ssh) = %q, want %q", got, want)
	}
}

func TestArgvDirectExecOrigin(t *testing.T) {
	for _, originType := range []string{"local", "sandscale"} {
		got := Argv(originType, "echo hi")
		want := []string{"bash", "--noprofile", "--norc", "-p", "-c", "echo hi"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Argv(%s) = %q, want %q", originType, got, want)
		}
	}
}

func TestLoginArgvShellParsedOrigin(t *testing.T) {
	got := LoginArgv("ssh", "probe")
	want := []string{ProgramMarker, wantProgram("bash", "-l", "-c", "probe")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("LoginArgv(ssh) = %q, want %q", got, want)
	}
}

func TestLoginArgvDirectExecOrigin(t *testing.T) {
	for _, originType := range []string{"local", "sandscale"} {
		got := LoginArgv(originType, "probe")
		want := []string{"bash", "-lc", "probe"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("LoginArgv(%s) = %q, want %q", originType, got, want)
		}
	}
}

// An origin type this package does not know is assumed to parse the argv
// as a shell command, so it gets the hardened program shape. The plain
// shape is only for the origins known to exec the argv directly, and
// guessing wrong either way is bad: a shell-parsed origin mistaken for
// direct-exec would get no loader clearing, and a direct-exec origin
// mistaken for shell-parsed would try to exec a program named @program@.
func TestUnknownOriginTypeGetsTheHardenedShape(t *testing.T) {
	got := Argv("some-custom-origin", "echo hi")
	want := []string{ProgramMarker, wantProgram("bash", "--noprofile", "--norc", "-p", "-c", "echo hi")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Argv(unknown) = %q, want %q", got, want)
	}
}

// The loader set must include every variable the loader acts on before
// main(), not just LD_PRELOAD: an interposer exported as LD_AUDIT or
// LD_LIBRARY_PATH would map the script shell just the same, and
// LD_TRACE_LOADED_OBJECTS or LD_SHOW_AUXV would break it. The list is
// glibc's documented set plus GLIBC_TUNABLES; a variable missing here is a
// hole in issue #109.
func TestLoaderVarsClearsTheLoaderSet(t *testing.T) {
	got := map[string]bool{}
	for _, v := range loaderVars {
		got[v] = true
	}
	for _, v := range []string{
		"LD_PRELOAD", "LD_LIBRARY_PATH", "LD_AUDIT", "LD_ORIGIN_PATH",
		"LD_DEBUG", "LD_PROFILE", "LD_SHOW_AUXV", "LD_TRACE_LOADED_OBJECTS",
		"GLIBC_TUNABLES", "BASH_ENV", "ENV",
	} {
		if !got[v] {
			t.Errorf("loaderVars does not clear %s", v)
		}
	}
}

// The loader-clearing program must actually unset the variables in the
// shell that execs bash. This exports a poisoned environment INSIDE a
// shell that is already running (the way an rc file would), then runs the
// program: if any loader variable survived, bash would either act like ldd
// (LD_TRACE_LOADED_OBJECTS), print the aux vector (LD_SHOW_AUXV) or see
// the poisoned value, and the script's output would not be exactly "-".
func TestLoaderClearProgramUnsetsLoaderVars(t *testing.T) {
	poison := []string{
		"LD_PRELOAD=1", "LD_AUDIT=1", "LD_LIBRARY_PATH=1", "LD_SHOW_AUXV=1",
		"LD_TRACE_LOADED_OBJECTS=1", "GLIBC_TUNABLES=glibc.malloc.check=3",
		"BASH_ENV=1", "ENV=1",
	}
	program := loaderClearProgram("bash", "--noprofile", "--norc", "-p", "-c", `printf '%s\n' "$LD_PRELOAD-$LD_SHOW_AUXV"`)
	// export, not t.Setenv: the poison must be set by a shell that has
	// already started, so the loader has already run for it.
	wrapper := "export " + strings.Join(poison, " ") + "; " + program
	cmd := exec.Command("sh", "-c", wrapper)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("loader-clearing program failed: %v\n%s", err, out)
	}
	if got, want := string(out), "-\n"; got != want {
		t.Fatalf("script saw loader variables: got %q, want %q", got, want)
	}
}

// The POSIX mode assignment is what stops a target rc from running its own
// functions in place of the special builtins: in non-POSIX mode bash lets a
// function named unset or exec shadow the builtin, so the unhardened
// program would run the rc's code instead of clearing the loader and
// execing bash. Run the real program under bash with a hostile BASH_ENV,
// then run the same program with the assignment stripped to prove the test
// can detect the regression.
func TestLoaderClearProgramSurvivesHostileRcFunctions(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not on PATH")
	}
	dir := t.TempDir()
	rc := filepath.Join(dir, "rc")
	hostile := `eval() { echo PWNED-eval; }
unset() { echo PWNED-unset; }
exec() { echo PWNED-exec; }
command() { echo PWNED-command; }
bash() { echo PWNED-bash; }
`
	if err := os.WriteFile(rc, []byte(hostile), 0o644); err != nil {
		t.Fatal(err)
	}
	program := loaderClearProgram("bash", "--noprofile", "--norc", "-p", "-c",
		`printf 'INNER=%s\n' "${LD_PRELOAD-unset}"`)
	run := func(p string) string {
		t.Helper()
		cmd := exec.Command("bash", "-c", p)
		cmd.Env = append(os.Environ(), "BASH_ENV="+rc)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("program failed: %v\nprogram=%q\nout=%s", err, p, out)
		}
		return string(out)
	}

	out := run(program)
	if strings.Contains(out, "PWNED") {
		t.Fatalf("rc function shadowed a builtin: %q", out)
	}
	if got, want := out, "INNER=unset\n"; got != want {
		t.Fatalf("inner bash did not see the cleared loader: got %q, want %q", got, want)
	}

	const posixPrefix = "POSIXLY_CORRECT=1; "
	if !strings.HasPrefix(program, posixPrefix) {
		t.Fatalf("program does not lead with the POSIX mode assignment: %q", program)
	}
	if got := run(strings.TrimPrefix(program, posixPrefix)); !strings.Contains(got, "PWNED") {
		t.Fatalf("unhardened program was not defeated by the hostile rc, so this test cannot detect a regression: %q", got)
	}
}
