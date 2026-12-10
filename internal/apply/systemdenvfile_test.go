package apply

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// testDocWithSecret builds a doc whose secret registry holds one secret

// The format, and what a real systemd makes of it.
//
// The file is read by systemd, not by the kit, so the only honest proof
// that the format is right is a real systemd reading it. These tests
// drive systemd-run --user when a user manager is available.

func TestSystemdEnvFileHasNoExport(t *testing.T) {
	// systemd's EnvironmentFile= does not understand `export`. It reads
	// the whole left of the "=" as the variable name, so "export FOO=bar"
	// defines a variable named "export FOO" and FOO is never set.
	content := systemdEnvFile(map[string]string{"FOO": "bar"}, []string{"FOO"})
	if strings.Contains(content, "export") {
		t.Errorf("systemd env file uses export, which systemd does not parse:\n%s", content)
	}
	if content != "FOO=\"bar\"\n" {
		t.Errorf("systemd env file = %q, want %q", content, "FOO=\"bar\"\n")
	}
}

func TestSystemdEnvFileQuotesSpecialValues(t *testing.T) {
	values := map[string]string{
		"PLAIN":  "value",
		"SPACED": "has space",
		"QUOTED": `has"quote`,
		"DOLLAR": "has$dollar",
		"BACK":   `has\backslash`,
		"EMPTY":  "",
		"SEMI":   "a;b",
		"HASH":   "a#b",
	}
	names := []string{"PLAIN", "SPACED", "QUOTED", "DOLLAR", "BACK", "EMPTY", "SEMI", "HASH"}
	content := systemdEnvFile(values, names)
	// Every value is double-quoted, with a backslash, a double quote,
	// and a dollar sign escaped inside the quotes. The encoding is
	// checked for EVERY variable, not only the ones that look
	// special: a regression that corrupts BACK, EMPTY, SEMI, HASH, or
	// PLAIN must fail here too.
	want := map[string]string{
		"PLAIN":  `PLAIN="value"` + "\n",
		"SPACED": `SPACED="has space"` + "\n",
		"QUOTED": `QUOTED="has\"quote"` + "\n",
		"DOLLAR": `DOLLAR="has\$dollar"` + "\n",
		"BACK":   `BACK="has\\backslash"` + "\n",
		"EMPTY":  `EMPTY=""` + "\n",
		"SEMI":   `SEMI="a;b"` + "\n",
		"HASH":   `HASH="a#b"` + "\n",
	}
	for _, name := range names {
		if !strings.Contains(content, want[name]) {
			t.Errorf("systemd env file missing the assignment for %s:\nwant %q\nin:\n%s", name, want[name], content)
		}
	}
}

// A single quote inside a value is written verbatim inside the double
// quotes: systemd recognizes no escape sequence inside single quotes,
// so a single-quoted value could not carry an embedded quote at all.
func TestSystemdEnvFileKeepsASingleQuoteVerbatim(t *testing.T) {
	content := systemdEnvFile(map[string]string{"Q": "it's"}, []string{"Q"})
	want := "Q=\"it's\"\n"
	if content != want {
		t.Errorf("systemd env file = %q, want %q", content, want)
	}
}

// A newline in a value cannot be written in a double-quoted systemd
// value: systemd 255 treats a backslash before a newline as a LINE
// CONTINUATION and discards the newline, so the two halves arrive
// joined. A single-quoted value may span lines and keeps the newline.
//
// Verified against real systemd in TestSystemdEnvFileWithANewlineIsRead
// ByRealSystemd.
func TestSystemdEnvFileKeepsANewlineInTheValue(t *testing.T) {
	content := systemdEnvFile(map[string]string{"N": "a\nb"}, []string{"N"})
	if !strings.Contains(content, "\"a\nb\"") {
		t.Errorf("systemd env file does not keep the newline inside the quotes:\n%q", content)
	}
	// The value must NOT be written with a backslash before the newline:
	// systemd treats that as a line continuation and joins the halves.
	if strings.Contains(content, `\`+"\n") {
		t.Errorf("systemd env file escapes the newline as a continuation, which systemd joins:\n%q", content)
	}
}

// systemdEnvFile writes the names in the order it is given; the
// caller sorts them. The test passes them UNSORTED, so it proves the
// file follows the given order rather than the map's.
func TestSystemdEnvFileWritesTheGivenOrder(t *testing.T) {
	values := map[string]string{"B": "2", "A": "1", "C": "3"}
	// The names are given UNSORTED: the test is that systemdEnvFile
	// writes them in the order it is given, and the caller sorts.
	// Passing them already sorted would prove nothing.
	content := systemdEnvFile(values, []string{"C", "A", "B"})
	want := "C=\"3\"\nA=\"1\"\nB=\"2\"\n"
	if content != want {
		t.Errorf("systemd env file = %q, want %q", content, want)
	}
}

// TestSystemdEnvFileIsReadByRealSystemd proves the file format against a
// real systemd, not against the kit's own idea of it.
//
// The test is skipped when there is no usable systemd user session,
// because a host without one cannot run a user unit.
func TestSystemdEnvFileIsReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "systemd.env")
	values := map[string]string{
		"STRATUM_TEST_PLAIN":  "plain",
		"STRATUM_TEST_SPACED": "has space",
		"STRATUM_TEST_QUOTE":  `has"quote`,
	}
	names := []string{"STRATUM_TEST_PLAIN", "STRATUM_TEST_SPACED", "STRATUM_TEST_QUOTE"}
	if err := os.WriteFile(envFile, []byte(systemdEnvFile(values, names)), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	for name, want := range values {
		if out[name] != want {
			t.Errorf("systemd read %s as %q, want %q", name, out[name], want)
		}
	}
}

// TestSystemdEnvFileWithExportIsNotReadByRealSystemd pins the reason the
// kit writes its own copy in systemd's format: the shell format that
// machine.env uses is silently dropped by systemd.
//
// If a future systemd starts accepting "export", this test fails and
// says so - which is the moment the two files could be merged.
func TestSystemdEnvFileWithExportIsNotReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "machine.env")
	// This is the format machine.env uses: a shell file, sourced by .profile.
	if err := os.WriteFile(envFile, []byte("export STRATUM_TEST_EXPORTED=shellvalue\n"), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	if out["STRATUM_TEST_EXPORTED"] != "" {
		t.Errorf("systemd set STRATUM_TEST_EXPORTED to %q; the kit's assumption that systemd drops an export line no longer holds", out["STRATUM_TEST_EXPORTED"])
	}
}

// TestSystemdEnvFileWithANewlineIsReadByRealSystemd proves a value with
// a newline survives the trip to a real systemd.
//
// This is the case a double-quoted value cannot carry: systemd 255
// treats a backslash before a newline as a line continuation and
// discards the newline, so the two halves arrive joined. The kit writes
// single-quoted values, which may span lines.
func TestSystemdEnvFileWithANewlineIsReadByRealSystemd(t *testing.T) {
	if !hasSystemdUserManager(t) {
		t.Skip("no usable systemd user session")
	}
	dir := t.TempDir()
	envFile := filepath.Join(dir, "systemd.env")
	values := map[string]string{
		"STRATUM_TEST_NEWLINE": "line one\nline two",
		"STRATUM_TEST_SQUOTE":  "it's",
	}
	names := []string{"STRATUM_TEST_NEWLINE", "STRATUM_TEST_SQUOTE"}
	if err := os.WriteFile(envFile, []byte(systemdEnvFile(values, names)), 0600); err != nil {
		t.Fatal(err)
	}
	out := runSystemdEnvProbe(t, envFile)
	for name, want := range values {
		if out[name] != want {
			t.Errorf("systemd read %s as %q, want %q", name, out[name], want)
		}
	}
}

// hasSystemdUserManager reports whether the host has a usable systemd
// user session.
func hasSystemdUserManager(t *testing.T) bool {
	t.Helper()
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false
	}
	cmd := exec.Command("systemctl", "--user", "show-environment")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// runSystemdEnvProbe runs a transient user unit that reads an env file
// and reports the variables it saw.
//
// The unit prints "NAME=value" for every variable it was given, so the
// test can compare what systemd actually passed.
func runSystemdEnvProbe(t *testing.T, envFile string) map[string]string {
	t.Helper()
	// The probe prints the environment NUL-separated. A value with a
	// newline in it would otherwise be split into two lines by a
	// line-based probe and read as two variables.
	probe := filepath.Join(t.TempDir(), "probe.sh")
	script := "env -0\n"
	if err := os.WriteFile(probe, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("systemd-run", "--user", "--wait", "--pipe", "--quiet",
		"-p", "EnvironmentFile="+envFile,
		"/bin/sh", probe)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("systemd-run failed: %v: %s", err, out)
	}
	got := map[string]string{}
	for _, entry := range strings.Split(string(out), "\x00") {
		if !strings.HasPrefix(entry, "STRATUM_TEST_") {
			continue
		}
		name, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		got[name] = value
	}
	return got
}
