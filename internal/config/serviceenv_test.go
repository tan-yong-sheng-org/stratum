package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The t3 component's service.env handling is shell, not Go, so these
// tests drive the shipped script directly: they extract the block that
// manages service.env and run it against a temporary HOME, so a change
// to the real script is what is under test.
//
// The path matters: upstream t3code reads {baseDir}/service.env, where
// baseDir is T3CODE_HOME when set and ~/.t3 otherwise. stratum used to
// write ~/.t3/userdata/service.env, which upstream never read, so
// T3CODE_HOST and T3CODE_PORT were silently ignored. See issue #72.

const t3InstallScript = "../../config/components/t3/install.sh"
const t3UninstallScript = "../../config/components/t3/uninstall.sh"

// serviceEnvBlock returns the part of install.sh that manages
// service.env: from the SERVICE_ENV_DIR assignment through the two
// set_service_env calls.
func serviceEnvBlock(t *testing.T) string {
	t.Helper()
	script := readScript(t, t3InstallScript)
	start := strings.Index(script, "\nSERVICE_ENV_DIR=")
	end := strings.Index(script, "\nset_service_env T3CODE_PORT")
	if start < 0 || end < 0 || end <= start {
		t.Fatalf("could not find the service.env block in %s", t3InstallScript)
	}
	return script[start+1 : end+len("\nset_service_env T3CODE_PORT 3773")]
}

// dropinBlock returns the part of install.sh that writes the systemd
// drop-in. It follows the service.env block, which defines SERVICE_ENV_DIR.
func dropinBlock(t *testing.T) string {
	t.Helper()
	script := readScript(t, t3InstallScript)
	start := strings.Index(script, "\nDROPIN_DIR=")
	end := strings.Index(script, "\n# Let upstream install and start the service")
	if start < 0 || end < 0 || end <= start {
		t.Fatalf("could not find the drop-in block in %s", t3InstallScript)
	}
	return script[start+1 : end]
}

// uninstallServiceEnvBlock returns the part of uninstall.sh that removes
// stratum's service.env keys.
func uninstallServiceEnvBlock(t *testing.T) string {
	t.Helper()
	script := readScript(t, t3UninstallScript)
	start := strings.Index(script, "\nSERVICE_ENV_DIR=")
	if start < 0 {
		t.Fatalf("could not find the service.env block in %s", t3UninstallScript)
	}
	rest := script[start+1:]
	end := strings.Index(rest, "\nfi\n")
	if end < 0 {
		t.Fatalf("could not find the end of the service.env block in %s", t3UninstallScript)
	}
	return rest[:end+len("\nfi\n")]
}

// uninstallDropinBlock returns the part of uninstall.sh that reads the
// persisted T3CODE_HOME out of the systemd drop-in before removing it.
func uninstallDropinBlock(t *testing.T) string {
	t.Helper()
	script := readScript(t, t3UninstallScript)
	start := strings.Index(script, "\nDROPIN=")
	if start < 0 {
		t.Fatalf("could not find the drop-in block in %s", t3UninstallScript)
	}
	rest := script[start+1:]
	end := strings.Index(rest, "\nfi\n")
	if end < 0 {
		t.Fatalf("could not find the end of the drop-in block in %s", t3UninstallScript)
	}
	return rest[:end+len("\nfi\n")]
}

func readScript(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// runShell runs a shell snippet with HOME pointed at home. The working
// directory is a scratch directory, so a script that resolves a path
// relative to the working directory cannot write into the repository.
func runShell(t *testing.T, home, script string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func writeEnvFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readEnvFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	return err == nil
}

// TestServiceEnvGoesToThePathUpstreamReads pins the fix for issue #72:
// the file must land where upstream's readServiceEnvironment looks,
// which is {T3CODE_HOME}/service.env and not ~/.t3/userdata/service.env.
func TestServiceEnvGoesToThePathUpstreamReads(t *testing.T) {
	home := t.TempDir()
	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	correct := filepath.Join(home, ".t3", "service.env")
	if !exists(t, correct) {
		t.Fatalf("service.env was not written to %s", correct)
	}
	wrong := filepath.Join(home, ".t3", "userdata", "service.env")
	if exists(t, wrong) {
		t.Errorf("service.env was also written to %s; upstream never reads that path", wrong)
	}
	content := readEnvFile(t, correct)
	for _, want := range []string{"T3CODE_HOST=127.0.0.1", "T3CODE_PORT=3773"} {
		if !strings.Contains(content, want) {
			t.Errorf("service.env is missing %q\n%s", want, content)
		}
	}
}

// TestServiceEnvFollowsT3CodeHome checks that an operator who set
// T3CODE_HOME gets the file where upstream will look for it: upstream's
// base dir is T3CODE_HOME when set.
func TestServiceEnvFollowsT3CodeHome(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "custom-t3")
	block := serviceEnvBlock(t)
	script := "export T3CODE_HOME=" + shellQuote(base) + "\n" + block
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	if !exists(t, filepath.Join(base, "service.env")) {
		t.Fatalf("service.env was not written under T3CODE_HOME")
	}
}

// TestDropinCarriesT3CodeHome checks that the systemd unit sees the same
// T3CODE_HOME the deploy shell had. The unit does not inherit the
// deploying shell's environment, and upstream resolves its base dir from
// T3CODE_HOME in its own process: a unit without it reads ~/.t3/service.env
// while install.sh wrote $T3CODE_HOME/service.env, so T3CODE_HOST and
// T3CODE_PORT are silently ignored - issue #72 through the fixed path.
func TestDropinCarriesT3CodeHome(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "custom-t3")
	// serviceEnvBlock defines SERVICE_ENV_DIR; the drop-in block reads it.
	script := "export T3CODE_HOME=" + shellQuote(base) + "\n" +
		serviceEnvBlock(t) + "\n" + dropinBlock(t)
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("drop-in block failed: %v\n%s", err, out)
	}
	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	content := readEnvFile(t, dropin)
	if !strings.Contains(content, `Environment="T3CODE_HOME=`+base+`"`) {
		t.Errorf("the drop-in does not carry T3CODE_HOME=%s\n%s", base, content)
	}
	if !strings.Contains(content, "Environment=PATH=") {
		t.Errorf("the drop-in lost its PATH line\n%s", content)
	}
}

// TestDropinOmitsT3CodeHomeWhenUnset checks the other half: with no
// T3CODE_HOME in the deploy shell, the unit must not be given one. An
// empty value would make upstream resolve its base dir to the empty
// string rather than ~/.t3.
func TestDropinOmitsT3CodeHomeWhenUnset(t *testing.T) {
	home := t.TempDir()
	script := serviceEnvBlock(t) + "\n" + dropinBlock(t)
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("drop-in block failed: %v\n%s", err, out)
	}
	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	content := readEnvFile(t, dropin)
	if strings.Contains(content, "T3CODE_HOME") {
		t.Errorf("the drop-in carries a T3CODE_HOME the deploy shell did not have\n%s", content)
	}
}

// TestServiceEnvExpandsTildeInT3CodeHome checks that T3CODE_HOME=~/t3
// means the same path in stratum as it does upstream. Upstream expands a
// leading ~ before resolving its base dir (expandHomePath), so a literal
// "~" directory in the working directory would be a different path from
// the one upstream reads.
func TestServiceEnvExpandsTildeInT3CodeHome(t *testing.T) {
	home := t.TempDir()
	block := serviceEnvBlock(t)
	// The value is quoted so the shell does not expand the tilde itself:
	// the expansion under test is the script's, not bash's.
	script := "export T3CODE_HOME='~/custom-t3'\n" + block
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	want := filepath.Join(home, "custom-t3", "service.env")
	if !exists(t, want) {
		t.Fatalf("service.env was not written to %s; the tilde was not expanded", want)
	}
}

// TestLegacyServiceEnvKeysMigrate covers a host provisioned before the
// path fix: its stratum-owned keys live in the old file and must move,
// because upstream ignored them where they sat.
func TestLegacyServiceEnvKeysMigrate(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, ".t3", "userdata", "service.env")
	writeEnvFile(t, legacy, "T3CODE_HOST=127.0.0.1\nT3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\nT3CODE_PORT\n")

	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}

	migrated := filepath.Join(home, ".t3", "service.env")
	if !exists(t, migrated) {
		t.Fatalf("the legacy keys were not migrated to %s", migrated)
	}
	content := readEnvFile(t, migrated)
	for _, want := range []string{"T3CODE_HOST=127.0.0.1", "T3CODE_PORT=3773"} {
		if !strings.Contains(content, want) {
			t.Errorf("migrated service.env is missing %q\n%s", want, content)
		}
	}
	if exists(t, legacy) {
		t.Errorf("the legacy file survived although it held only stratum's keys")
	}
}

// TestLegacyServiceEnvKeepsOperatorKeys checks that the migration moves
// only the keys stratum owns: a key the operator wrote by hand stays in
// the legacy file, because it was never ours to move or delete.
func TestLegacyServiceEnvKeepsOperatorKeys(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, ".t3", "userdata", "service.env")
	writeEnvFile(t, legacy, "T3CODE_PORT=3773\nT3CODE_LAN=true\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_PORT\n")

	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}

	if !strings.Contains(readEnvFile(t, filepath.Join(home, ".t3", "service.env")), "T3CODE_PORT=3773") {
		t.Errorf("our key was not migrated")
	}
	if !exists(t, legacy) {
		t.Fatalf("the legacy file was removed although it held the operator's key")
	}
	if !strings.Contains(readEnvFile(t, legacy), "T3CODE_LAN=true") {
		t.Errorf("the operator's key was removed from the legacy file")
	}
	if strings.Contains(readEnvFile(t, legacy), "T3CODE_PORT=") {
		t.Errorf("our key was left in the legacy file")
	}
}

// TestLegacyMigrationDoesNotDuplicateKeys checks that a host already
// running the corrected path does not end up with the same key twice,
// and that the value in the file upstream reads is the effective one.
func TestLegacyMigrationDoesNotDuplicateKeys(t *testing.T) {
	home := t.TempDir()
	writeEnvFile(t, filepath.Join(home, ".t3", "userdata", "service.env"), "T3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".t3", "service.env"), "T3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_PORT\n")

	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	content := readEnvFile(t, filepath.Join(home, ".t3", "service.env"))
	if n := strings.Count(content, "T3CODE_PORT="); n != 1 {
		t.Errorf("T3CODE_PORT appears %d times in service.env, want 1\n%s", n, content)
	}
}

// TestServiceEnvOwnershipListSurvivesMigration checks that the migration
// does not lose the record of which keys are ours: without it a later
// uninstall could not remove them, and a later install could overwrite
// operator values as if stratum still owned them.
//
// The legacy file's own state is what distinguishes a migrated host from
// a rebuilt one. The values here are the same ones set_service_env writes,
// so the new file looks identical either way: with the migration deleted,
// the marker-consistency check removes the ownership list (the new file
// is absent) and set_service_env then recreates service.env and re-adds
// both keys to the marker. The assertions below would pass. What differs
// is the legacy file: the migration's sed removes our keys from it and
// its rm takes the file once nothing but whitespace is left, while a
// rebuild never touches it. Asserting the legacy file is gone is what
// makes this test fail when the migration is removed or runs after the
// marker check.
func TestServiceEnvOwnershipListSurvivesMigration(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, ".t3", "userdata", "service.env")
	writeEnvFile(t, legacy, "T3CODE_HOST=127.0.0.1\nT3CODE_PORT=3773\n")
	marker := filepath.Join(home, ".rb-t3-service-env")
	writeEnvFile(t, marker, "T3CODE_HOST\nT3CODE_PORT\n")

	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	if exists(t, legacy) {
		t.Errorf("the legacy file survived; the ownership list was rebuilt instead of migrated")
	}
	if !exists(t, marker) {
		t.Fatalf("the ownership list was removed by the migration")
	}
	got := readEnvFile(t, marker)
	for _, want := range []string{"T3CODE_HOST", "T3CODE_PORT"} {
		if !strings.Contains(got, want) {
			t.Errorf("the ownership list lost %q\n%s", want, got)
		}
	}
}

// TestLegacyMigrationStartsOnANewLine checks that a migrated key is not
// glued onto the operator's last line when service.env does not end with
// a newline. A hand-edited file often lacks the trailing newline; without
// the separator the key lands mid-line, set_service_env cannot see it at
// the start of a line, and it appends a second copy.
func TestLegacyMigrationStartsOnANewLine(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, ".t3", "userdata", "service.env")
	// No trailing newline on the existing file.
	writeEnvFile(t, filepath.Join(home, ".t3", "service.env"), "T3CODE_EXTRA=kept")
	writeEnvFile(t, legacy, "T3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_PORT\n")

	block := serviceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("service.env block failed: %v\n%s", err, out)
	}
	content := readEnvFile(t, filepath.Join(home, ".t3", "service.env"))
	if !strings.Contains(content, "T3CODE_EXTRA=kept\n") {
		t.Errorf("the operator's line was not preserved on its own line\n%s", content)
	}
	if n := strings.Count(content, "T3CODE_PORT="); n != 1 {
		t.Errorf("T3CODE_PORT appears %d times, want 1\n%s", n, content)
	}
}

// TestUninstallRemovesServiceEnvKeys checks that the uninstall still
// removes stratum's keys from the file upstream reads.
func TestUninstallRemovesServiceEnvKeys(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, ".t3", "service.env")
	writeEnvFile(t, target, "T3CODE_HOST=127.0.0.1\nT3CODE_PORT=3773\nT3CODE_LAN=true\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\nT3CODE_PORT\n")

	block := uninstallServiceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("uninstall service.env block failed: %v\n%s", err, out)
	}
	if !exists(t, target) {
		t.Fatalf("service.env was removed although the operator's key was in it")
	}
	content := readEnvFile(t, target)
	if strings.Contains(content, "T3CODE_HOST=") || strings.Contains(content, "T3CODE_PORT=") {
		t.Errorf("stratum's keys survived the uninstall\n%s", content)
	}
	if !strings.Contains(content, "T3CODE_LAN=true") {
		t.Errorf("the operator's key did not survive the uninstall\n%s", content)
	}
}

// TestUninstallRemovesLegacyServiceEnvKeys checks that the uninstall
// cleans the old path too, so a host provisioned before the fix does not
// keep a stale copy of stratum's keys.
func TestUninstallRemovesLegacyServiceEnvKeys(t *testing.T) {
	home := t.TempDir()
	legacy := filepath.Join(home, ".t3", "userdata", "service.env")
	writeEnvFile(t, legacy, "T3CODE_HOST=127.0.0.1\nT3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\nT3CODE_PORT\n")

	block := uninstallServiceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("uninstall service.env block failed: %v\n%s", err, out)
	}
	if exists(t, legacy) {
		t.Errorf("the legacy service.env survived the uninstall although it held only stratum's keys")
	}
}

// TestUninstallKeepsUpstreamManagedKeys checks that the keys upstream
// writes into service.env survive stratum's uninstall. Upstream writes
// T3CODE_LAN itself when it creates a service, and stratum's ownership
// list never names it, so the uninstall must leave it alone.
func TestUninstallKeepsUpstreamManagedKeys(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, ".t3", "service.env")
	writeEnvFile(t, target, "T3CODE_HOST=127.0.0.1\nT3CODE_LAN=false\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\n")

	block := uninstallServiceEnvBlock(t)
	if out, err := runShell(t, home, block); err != nil {
		t.Fatalf("uninstall service.env block failed: %v\n%s", err, out)
	}
	if !strings.Contains(readEnvFile(t, target), "T3CODE_LAN=false") {
		t.Errorf("the uninstall removed a key upstream manages")
	}
}

// TestUninstallUsesThePersistedT3CodeHome checks that the uninstall
// cleans the service.env the install wrote, when the install-time
// T3CODE_HOME was a custom one.
//
// The uninstalling shell normally has no T3CODE_HOME: the service reads
// it from the systemd drop-in, not from the shell that deployed it. The
// install persists the resolved path in that drop-in, so it is the only
// record of where service.env went. Without reading it, the uninstall
// looks in ~/.t3, finds nothing, removes the ownership marker, and
// leaves stratum's keys behind in the custom directory.
func TestUninstallUsesThePersistedT3CodeHome(t *testing.T) {
	home := t.TempDir()
	custom := filepath.Join(home, "custom-t3")
	target := filepath.Join(custom, "service.env")
	writeEnvFile(t, target, "T3CODE_HOST=127.0.0.1\nT3CODE_PORT=3773\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\nT3CODE_PORT\n")

	// The drop-in the install wrote, with the resolved custom path.
	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	writeEnvFile(t, dropin, "[Service]\nEnvironment=PATH=/usr/bin\nEnvironment=\"T3CODE_HOME="+custom+"\"\n")

	// One shell, so the path the drop-in block reads is still set when
	// the service.env block runs. The uninstall runs them in one
	// process; running them apart would not test that.
	script := uninstallDropinBlock(t) + "\n" + uninstallServiceEnvBlock(t)
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}

	if exists(t, target) {
		content := readEnvFile(t, target)
		if strings.Contains(content, "T3CODE_HOST=") || strings.Contains(content, "T3CODE_PORT=") {
			t.Errorf("stratum's keys survived the uninstall in the custom directory\n%s", content)
		}
	}
}

// TestUninstallPrefersThePersistedT3CodeHomeOverTheShell checks that
// the drop-in wins over a T3CODE_HOME the uninstalling shell happens
// to carry. The drop-in is what the service actually reads, so it is
// the directory the install wrote to; a shell value that disagrees
// would point the uninstall at the wrong service.env.
func TestUninstallPrefersThePersistedT3CodeHomeOverTheShell(t *testing.T) {
	home := t.TempDir()
	custom := filepath.Join(home, "custom-t3")
	target := filepath.Join(custom, "service.env")
	writeEnvFile(t, target, "T3CODE_HOST=127.0.0.1\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\n")

	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	writeEnvFile(t, dropin, "[Service]\nEnvironment=\"T3CODE_HOME="+custom+"\"\n")

	dropinBlock := uninstallDropinBlock(t)
	serviceBlock := uninstallServiceEnvBlock(t)
	script := dropinBlock + "\n" + serviceBlock
	cmd := exec.Command("bash", "-c", script)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "T3CODE_HOME=" + filepath.Join(home, "other-t3")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}

	if exists(t, target) {
		content := readEnvFile(t, target)
		if strings.Contains(content, "T3CODE_HOST=") {
			t.Errorf("the uninstall used the shell's T3CODE_HOME rather than the persisted one\n%s", content)
		}
	}
}

// TestUninstallExpandsTildeInThePersistedT3CodeHome checks that a
// drop-in holding a ~-prefixed path is expanded the way upstream
// expands it. The install writes the resolved path, but a hand-edited
// drop-in can hold the ~ form, and a literal "~" directory in the
// working directory would be a different path from the one upstream
// reads.
func TestUninstallExpandsTildeInThePersistedT3CodeHome(t *testing.T) {
	home := t.TempDir()
	target := filepath.Join(home, "t3", "service.env")
	writeEnvFile(t, target, "T3CODE_HOST=127.0.0.1\n")
	writeEnvFile(t, filepath.Join(home, ".rb-t3-service-env"), "T3CODE_HOST\n")

	dropin := filepath.Join(home, ".config", "systemd", "user", "t3code.service.d", "stratum.conf")
	writeEnvFile(t, dropin, "[Service]\nEnvironment=\"T3CODE_HOME=~/t3\"\n")

	script := uninstallDropinBlock(t) + "\n" + uninstallServiceEnvBlock(t)
	if out, err := runShell(t, home, script); err != nil {
		t.Fatalf("uninstall failed: %v\n%s", err, out)
	}

	if exists(t, target) {
		content := readEnvFile(t, target)
		if strings.Contains(content, "T3CODE_HOST=") {
			t.Errorf("the uninstall did not expand ~ in the persisted T3CODE_HOME\n%s", content)
		}
	}
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
