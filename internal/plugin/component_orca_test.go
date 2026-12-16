package plugin

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The Orca component installs a headless server. Two things about it
// are contracts the fleet depends on, and both are checked here
// against the real files rather than against a description of them:
// the unit the component owns (the kit wires the machine's environment
// into it and restarts it), and the digest pin on the executable it
// downloads.

// orcaDir returns the Orca component's directory.
func orcaDir(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../../config/components/orca")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the orca component is not present: %v", err)
	}
	return dir
}

// The manifest must name the unit the installer actually creates. The
// installer creates orca-serve.service; naming anything else leaves the
// unit invisible to the kit's environment wiring and restart.
func TestOrcaManifestNamesTheInstalledUnit(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(orcaDir(t), "component.toml"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(data)
	if !strings.Contains(manifest, `service_unit = "orca-serve.service"`) {
		t.Errorf("the manifest does not declare service_unit = \"orca-serve.service\":\n%s", manifest)
	}
}

// The probe must succeed for an install the component actually made.
// The systemd service is optional (service = false), so probing the
// service would report every service-less install as broken.
func TestOrcaProbeDoesNotRequireTheOptionalService(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(orcaDir(t), "component.toml"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(data)
	if !strings.Contains(manifest, `probe = "orca-ide --version"`) {
		t.Errorf("the manifest does not probe the binary itself:\n%s", manifest)
	}
	if strings.Contains(manifest, "serve service status") {
		t.Errorf("the probe requires the optional systemd service")
	}
}

// The AppImage is executable from disk and runs as the operator on
// every apply, so the download has to be pinned and the mismatch has
// to be fatal. Both install.sh and update.sh download it.
func TestOrcaDownloadsAreDigestPinned(t *testing.T) {
	dir := orcaDir(t)
	for _, script := range []string{"install.sh", "update.sh"} {
		t.Run(script, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(dir, script))
			if err != nil {
				t.Fatal(err)
			}
			text := string(data)
			if !strings.Contains(text, "ORCA_APPIMAGE_SHA256_V1_4_308_X86_64=") {
				t.Errorf("%s does not pin the AppImage digest", script)
			}
			if !strings.Contains(text, "ORCA_APPIMAGE_SHA256_V1_4_308_ARM64=") {
				t.Errorf("%s does not pin the arm64 AppImage digest", script)
			}
			if !strings.Contains(text, "sha256sum") && !strings.Contains(text, "shasum -a 256") {
				t.Errorf("%s does not compute a digest", script)
			}
			if !strings.Contains(text, "digest mismatch") {
				t.Errorf("%s does not fail on a digest mismatch", script)
			}
			// The temp file must not be at a predictable path.
			if strings.Contains(text, "mktemp /tmp/orca-ide-") {
				t.Errorf("%s writes to a predictable temp path", script)
			}
			if !strings.Contains(text, `mktemp "$HOME/.local/bin/.stratum-orca-ide.`) {
				t.Errorf("%s does not use a unique temp path in the destination directory", script)
			}
		})
	}
}

// The digest pin must be the real one. This is the digest the GitHub
// release API reports for the v1.4.308 orca-linux.AppImage asset, and
// the one the downloaded asset hashes to.
func TestOrcaDigestPinMatchesTheKnownAsset(t *testing.T) {
	const want = "927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"
	data, err := os.ReadFile(filepath.Join(orcaDir(t), "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	idx := strings.Index(text, `ORCA_APPIMAGE_SHA256_V1_4_308_X86_64="`)
	if idx < 0 {
		t.Fatalf("install.sh does not pin a digest")
	}
	rest := text[idx+len(`ORCA_APPIMAGE_SHA256_V1_4_308_X86_64="`):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		t.Fatalf("the digest pin is malformed")
	}
	if got := rest[:end]; got != want {
		t.Errorf("the pinned digest is %s, want %s", got, want)
	}
}

// The scripts must not leave the downloaded executable behind on any
// exit path, and the installed binary must be replaced only after the
// digest has been checked. Both install.sh and update.sh download and
// replace the executable, so both are driven here.
func TestOrcaInstallRefusesAnUnpinnedAsset(t *testing.T) {
	dir := orcaDir(t)
	for _, scriptName := range []string{"install.sh", "update.sh"} {
		t.Run(scriptName, func(t *testing.T) {
			// A stand-in for curl that serves a file whose digest is not the
			// pinned one. It writes the bytes to the -o target, the way the
			// real curl does, so the digest check runs on the stated bytes.
			//
			// The release-API call still has to answer, because the script
			// resolves "latest" to a concrete version before it looks up the
			// pin. The stand-in answers that one and serves the wrong bytes for
			// the asset.
			fake := t.TempDir()
			writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
			curl := filepath.Join(fake, "curl")
			script := `#!/usr/bin/env bash
case "$*" in
  *api.github.com*) printf '{"tag_name": "v1.4.308"}'; exit 0 ;;
esac
out=""
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then out="$a"; fi
  prev="$a"
done
if [ -n "$out" ]; then printf 'not the pinned bytes' > "$out"; else printf 'not the pinned bytes'; fi
`
			writeExec(t, curl, script)

			home := t.TempDir()
			cmd := exec.Command("bash", filepath.Join(dir, scriptName))
			cmd.Env = []string{
				"HOME=" + home,
				"PATH=" + fake + ":" + os.Getenv("PATH"),
				"STRATUM_COMPONENT_SERVICE=false",
			}
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s accepted an asset whose digest does not match the pin:\n%s", scriptName, out)
			}
			if !strings.Contains(string(out), "digest mismatch") {
				t.Errorf("the failure does not say the digest did not match:\n%s", out)
			}
			// The unverified bytes must not have been installed.
			if _, err := os.Stat(filepath.Join(home, ".local", "bin", "orca-ide")); err == nil {
				t.Errorf("%s installed the binary even though the digest did not match", scriptName)
			}
			// And the temp file must not be left behind either.
			leftovers, _ := filepath.Glob(filepath.Join(home, ".local", "bin", ".stratum-orca-ide.*"))
			if len(leftovers) > 0 {
				t.Errorf("%s left a temp file behind: %v", scriptName, leftovers)
			}
		})
	}
}

// writeExec writes an executable stand-in command.
func writeExec(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// The release publishes an AppImage per architecture. Downloading the
// x86_64 asset on an arm64 host installs a binary that cannot run, and
// the failure then reads as "the binary did not work" instead of "this
// architecture is not supported". So the scripts must choose the asset
// by the host's architecture, and must refuse an architecture upstream
// does not publish for.
//
// The check runs the scripts with a stand-in uname and reads the URL
// they actually download from. A text check would pass with the
// branches swapped.
func TestOrcaSelectsTheAssetByArchitecture(t *testing.T) {
	dir := orcaDir(t)
	for _, arch := range []struct {
		uname string
		asset string
	}{
		{"x86_64", "orca-linux.AppImage"},
		{"amd64", "orca-linux.AppImage"},
		{"aarch64", "orca-linux-arm64.AppImage"},
		{"arm64", "orca-linux-arm64.AppImage"},
	} {
		for _, script := range []string{"install.sh", "update.sh"} {
			t.Run(script+"/"+arch.uname, func(t *testing.T) {
				url := orcaDownloadURL(t, dir, script, arch.uname)
				want := arch.asset
				if !strings.Contains(url, want) {
					t.Errorf("%s on %s downloaded %s, want the %s asset", script, arch.uname, url, want)
				}
				// The other architecture's asset must not be the one
				// chosen.
				other := "orca-linux.AppImage"
				if want == other {
					other = "orca-linux-arm64.AppImage"
				}
				if strings.Contains(url, other) {
					t.Errorf("%s on %s downloaded %s, which is the %s asset", script, arch.uname, url, other)
				}
			})
		}
	}
}

// orcaDownloadURL runs one of the scripts with a stand-in uname that
// reports the given architecture, and returns the URL it tried to
// download.
//
// The stand-in curl records the URL and fails, so nothing is
// downloaded: the script stops at the download, which is where the
// asset has already been chosen.
func orcaDownloadURL(t *testing.T, dir, script, arch string) string {
	t.Helper()
	fake := t.TempDir()
	uname := filepath.Join(fake, "uname")
	if err := os.WriteFile(uname, []byte("#!/usr/bin/env bash\necho "+arch+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	urlFile := filepath.Join(fake, "url")
	curl := filepath.Join(fake, "curl")
	curlScript := `#!/usr/bin/env bash
# The release-API call answers with the pinned version, so the script
# gets as far as the asset download.
case "$*" in
  *api.github.com*) printf '{"tag_name": "v1.4.308"}'; exit 0 ;;
esac
for a in "$@"; do
  case "$a" in
    http*) printf '%s' "$a" > "` + urlFile + `" ;;
  esac
done
exit 1
`
	if err := os.WriteFile(curl, []byte(curlScript), 0o755); err != nil {
		t.Fatal(err)
	}

	home := t.TempDir()
	cmd := exec.Command("bash", filepath.Join(dir, script))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + fake + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_SERVICE=false",
	}
	// The download fails on purpose; the URL was recorded first.
	cmd.CombinedOutput()

	data, err := os.ReadFile(urlFile)
	if err != nil {
		t.Fatalf("%s on %s recorded no download URL: %v", script, arch, err)
	}
	return string(data)
}

// Both architectures must be pinned, each to its own digest. The
// digests are parsed out of the assignment, not merely looked for as
// text: a comment above the pin carries the same hex string, so a
// text check passes on an empty or wrong assignment.
func TestOrcaPinsBothArchitectureAssets(t *testing.T) {
	dir := orcaDir(t)
	const (
		x86 = "927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"
		arm = "8c73bd461b4598662e836081199bed465a8d17a95ec357497fcb7c3f5d24136f"
	)
	for _, script := range []string{"install.sh", "update.sh"} {
		t.Run(script, func(t *testing.T) {
			text := readFile(t, filepath.Join(dir, script))
			if got := shellValue(text, "ORCA_APPIMAGE_SHA256_V1_4_308_X86_64"); got != x86 {
				t.Errorf("%s pins the x86_64 digest as %q, want %s", script, got, x86)
			}
			if got := shellValue(text, "ORCA_APPIMAGE_SHA256_V1_4_308_ARM64"); got != arm {
				t.Errorf("%s pins the arm64 digest as %q, want %s", script, got, arm)
			}
		})
	}
}

// shellValue reads the value of a NAME="value" assignment out of a
// shell script.
func shellValue(script, name string) string {
	idx := strings.Index(script, name+"=\"")
	if idx < 0 {
		return ""
	}
	rest := script[idx+len(name+"=\""):]
	end := strings.Index(rest, "\"")
	if end < 0 {
		return ""
	}
	return rest[:end]
}

// A host whose architecture upstream does not publish for must be
// refused by name, before anything is downloaded. Both scripts make
// the same choice.
func TestOrcaRefusesAnUnsupportedArchitecture(t *testing.T) {
	dir := orcaDir(t)
	for _, scriptName := range []string{"install.sh", "update.sh"} {
		t.Run(scriptName, func(t *testing.T) {
			fake := t.TempDir()
			// A stand-in for uname that reports an architecture upstream has no
			// asset for.
			writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho ppc64le\n")
			home := t.TempDir()
			cmd := exec.Command("bash", filepath.Join(dir, scriptName))
			cmd.Env = []string{
				"HOME=" + home,
				"PATH=" + fake + ":" + os.Getenv("PATH"),
				"STRATUM_COMPONENT_SERVICE=false",
			}
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s ran on an unsupported architecture:\n%s", scriptName, out)
			}
			if !strings.Contains(string(out), "does not support this host's architecture") {
				t.Errorf("the failure does not name the architecture problem:\n%s", out)
			}
			if !strings.Contains(string(out), "ppc64le") {
				t.Errorf("the failure does not say which architecture it saw:\n%s", out)
			}
		})
	}
}

// The digest pin has to be keyed by VERSION. Upstream publishes new
// releases, and the asset can be replaced in place, so a pin that is
// only "the latest digest" either fails closed forever (no version can
// ever pass) or is silently refreshed (which is not a pin at all).
// A version with no reviewed digest must be refused, not installed.
func TestOrcaRefusesAVersionWithNoReviewedDigest(t *testing.T) {
	dir := orcaDir(t)
	for _, scriptName := range []string{"install.sh", "update.sh"} {
		t.Run(scriptName, func(t *testing.T) {
			// Stub uname so the test checks only the version refusal, not the
			// host's architecture.
			fake := t.TempDir()
			writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
			home := t.TempDir()
			cmd := exec.Command("bash", filepath.Join(dir, scriptName), "9.9.9")
			cmd.Env = []string{
				"HOME=" + home,
				"PATH=" + fake + ":" + os.Getenv("PATH"),
				"STRATUM_COMPONENT_SERVICE=false",
			}
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s ran for a version with no reviewed digest:\n%s", scriptName, out)
			}
			if !strings.Contains(string(out), "no reviewed AppImage digest is pinned") {
				t.Errorf("the failure does not say the version has no reviewed digest:\n%s", out)
			}
			if !strings.Contains(string(out), "9.9.9") {
				t.Errorf("the failure does not name the version:\n%s", out)
			}
			// Nothing may be installed.
			if _, err := os.Stat(filepath.Join(home, ".local", "bin", "orca-ide")); err == nil {
				t.Errorf("the binary was installed for an unreviewed version")
			}
		})
	}
}

// The manifest pins a concrete version, and that version must be the
// one whose digest is reviewed. Otherwise the manifest and the pin
// disagree, and every apply fails closed for no visible reason.
func TestOrcaManifestPinsTheReviewedVersion(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(orcaDir(t), "component.toml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, `install_version = "1.4.308"`) {
		t.Errorf("the manifest does not pin the reviewed version:\n%s", text)
	}
	if strings.Contains(text, `install_version = "latest"`) {
		t.Errorf("the manifest installs an unpinned version:\n%s", text)
	}
	// The version the manifest names must be one the scripts know.
	for _, script := range []string{"install.sh", "update.sh"} {
		data, err := os.ReadFile(filepath.Join(orcaDir(t), script))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "1.4.308)") {
			t.Errorf("%s does not know the version the manifest pins", script)
		}
	}
}

// orcaPinnedX86Digest is the reviewed digest for the x86_64 1.4.308
// asset, as the stand-in hash commands below report it.
const orcaPinnedX86Digest = "927dc38bae2c514266687a07f7ba877c34f9b9a278fb249cc0ac6fb36719dff0"

// The update replaces the installed binary only when it differs from
// the pinned build. When the installed binary already hashes to the
// pinned digest, re-downloading and restarting would drop the live
// terminals and agent sessions the service keeps alive.
func TestOrcaUpdateSkipsWhenTheInstalledBinaryAlreadyMatchesThePin(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
	writeExec(t, filepath.Join(fake, "sha256sum"),
		"#!/usr/bin/env bash\necho \""+orcaPinnedX86Digest+"  $1\"\n")
	logPath := filepath.Join(t.TempDir(), "calls.log")
	writeExec(t, filepath.Join(fake, "curl"), "#!/usr/bin/env bash\necho \"curl $*\" >> \""+logPath+"\"\nexit 1\n")
	writeExec(t, filepath.Join(fake, "systemctl"), "#!/usr/bin/env bash\necho \"systemctl $*\" >> \""+logPath+"\"\nexit 1\n")

	home := t.TempDir()
	installed := filepath.Join(home, ".local", "bin", "orca-ide")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("already the pinned build"), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", filepath.Join(dir, "update.sh"), "1.4.308")
	cmd.Env = []string{"HOME=" + home, "PATH=" + fake + ":" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("update.sh failed when the binary already matched the pin: %v:\n%s", err, out)
	}
	if !strings.Contains(string(out), "nothing to update") {
		t.Errorf("update.sh did not say it had nothing to update:\n%s", out)
	}
	if data, err := os.ReadFile(logPath); err == nil {
		t.Errorf("update.sh re-downloaded or restarted although the binary matched the pin:\n%s", data)
	}
}

// The update restarts the service after replacing the binary. A
// failed systemctl status check (no user bus, for example) is not
// "not running": treating it that way lets the update succeed while
// the running process keeps using the old executable.
func TestOrcaUpdateReportsAFailedServiceCheck(t *testing.T) {
	dir := orcaDir(t)
	for _, tc := range []struct {
		name        string
		isActive    string
		wantErr     bool
		wantRestart bool
	}{
		{name: "active", isActive: "echo active; exit 0", wantRestart: true},
		{name: "inactive", isActive: "echo inactive; exit 3"},
		{name: "bus failure", isActive: "echo 'Failed to connect to bus: No medium found'; exit 1", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := t.TempDir()
			writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
			// The installed binary hashes to something else; the downloaded
			// temp file hashes to the pinned digest.
			writeExec(t, filepath.Join(fake, "sha256sum"), `#!/usr/bin/env bash
case "$1" in
  */orca-ide) echo "0000000000000000000000000000000000000000000000000000000000000000  $1" ;;
  *) echo "`+orcaPinnedX86Digest+`  $1" ;;
esac
`)
			logPath := filepath.Join(t.TempDir(), "calls.log")
			writeExec(t, filepath.Join(fake, "curl"), `#!/usr/bin/env bash
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then printf 'new build' > "$a"; fi
  prev="$a"
done
exit 0
`)
			writeExec(t, filepath.Join(fake, "systemctl"), `#!/usr/bin/env bash
echo "$*" >> "`+logPath+`"
case "$*" in
  *is-active*) `+tc.isActive+` ;;
  *restart*) exit 0 ;;
  *) exit 0 ;;
esac
`)
			home := t.TempDir()
			installed := filepath.Join(home, ".local", "bin", "orca-ide")
			if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(installed, []byte("old build"), 0o755); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("bash", filepath.Join(dir, "update.sh"), "1.4.308")
			cmd.Env = []string{"HOME=" + home, "PATH=" + fake + ":" + os.Getenv("PATH")}
			out, err := cmd.CombinedOutput()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("update.sh succeeded although the service state could not be read:\n%s", out)
				}
				if !strings.Contains(string(out), "could not determine the state") {
					t.Errorf("the failure does not say the service state could not be read:\n%s", out)
				}
			} else if err != nil {
				t.Fatalf("update.sh failed: %v:\n%s", err, out)
			}
			log, _ := os.ReadFile(logPath)
			gotRestart := strings.Contains(string(log), "restart orca-serve.service")
			if gotRestart != tc.wantRestart {
				t.Errorf("restart called = %v, want %v; systemctl log:\n%s", gotRestart, tc.wantRestart, log)
			}
		})
	}
}

// The service is optional, so an absent unit is not a failure. But a
// real uninstall failure must stop the teardown before the binary is
// removed: otherwise orca-serve.service stays registered and points at
// a deleted executable.
func TestOrcaUninstallKeepsTheBinaryWhenServiceUninstallFails(t *testing.T) {
	dir := orcaDir(t)
	for _, tc := range []struct {
		name          string
		loadState     string
		uninstallRC   string
		wantErr       bool
		wantUninstall bool
		wantRemoved   bool
	}{
		{name: "absent optional service", loadState: "not-found", uninstallRC: "1", wantUninstall: false, wantRemoved: true},
		{name: "installed service uninstalls", loadState: "loaded", uninstallRC: "0", wantUninstall: true, wantRemoved: true},
		{name: "installed service uninstall fails", loadState: "loaded", uninstallRC: "1", wantErr: true, wantUninstall: true, wantRemoved: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := t.TempDir()
			writeExec(t, filepath.Join(fake, "systemctl"), `#!/usr/bin/env bash
case "$*" in
  *"show --property=LoadState"*) echo "`+tc.loadState+`" ;;
  *) exit 0 ;;
esac
`)
			home := t.TempDir()
			bin := filepath.Join(home, ".local", "bin", "orca-ide")
			if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
				t.Fatal(err)
			}
			logPath := filepath.Join(t.TempDir(), "calls.log")
			writeExec(t, bin, `#!/usr/bin/env bash
echo "$*" >> "`+logPath+`"
case "$*" in
  *uninstall*) exit `+tc.uninstallRC+` ;;
esac
exit 0
`)

			cmd := exec.Command("bash", filepath.Join(dir, "uninstall.sh"))
			cmd.Env = []string{"HOME=" + home, "PATH=" + fake + ":" + os.Getenv("PATH")}
			out, err := cmd.CombinedOutput()
			if tc.wantErr && err == nil {
				t.Fatalf("uninstall.sh succeeded although the service uninstall failed:\n%s", out)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("uninstall.sh failed: %v:\n%s", err, out)
			}
			log, _ := os.ReadFile(logPath)
			gotUninstall := strings.Contains(string(log), "serve service uninstall")
			if gotUninstall != tc.wantUninstall {
				t.Errorf("service uninstall called = %v, want %v; orca-ide log:\n%s", gotUninstall, tc.wantUninstall, log)
			}
			_, statErr := os.Stat(bin)
			removed := statErr != nil
			if removed != tc.wantRemoved {
				t.Errorf("binary removed = %v, want %v", removed, tc.wantRemoved)
			}
		})
	}
}

// A restart that fails after the binary was replaced leaves a pending
// marker. The next update must retry the restart even though the
// installed binary already hashes to the pinned digest, and must not
// re-download the AppImage to do so.
func TestOrcaUpdateRetriesAPendingRestartAfterAFailedRestart(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
	writeExec(t, filepath.Join(fake, "sha256sum"), `#!/usr/bin/env bash
if [ "$(cat "$1")" = "new build" ]; then
  echo "`+orcaPinnedX86Digest+`  $1"
else
  echo "0000000000000000000000000000000000000000000000000000000000000000  $1"
fi
`)
	curlLog := filepath.Join(t.TempDir(), "curl.log")
	writeExec(t, filepath.Join(fake, "curl"), `#!/usr/bin/env bash
echo "curl $*" >> "`+curlLog+`"
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then printf 'new build' > "$a"; fi
  prev="$a"
done
exit 0
`)
	restartRC := filepath.Join(t.TempDir(), "restart.rc")
	if err := os.WriteFile(restartRC, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	restartLog := filepath.Join(t.TempDir(), "systemctl.log")
	writeExec(t, filepath.Join(fake, "systemctl"), `#!/usr/bin/env bash
echo "$*" >> "`+restartLog+`"
case "$*" in
  *is-active*) echo active; exit 0 ;;
  *restart*) exit "$(cat "`+restartRC+`")" ;;
esac
exit 0
`)

	home := t.TempDir()
	installed := filepath.Join(home, ".local", "bin", "orca-ide")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("old build"), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func() ([]byte, error) {
		cmd := exec.Command("bash", filepath.Join(dir, "update.sh"), "1.4.308")
		cmd.Env = []string{"HOME=" + home, "PATH=" + fake + ":" + os.Getenv("PATH")}
		return cmd.CombinedOutput()
	}

	if out, err := run(); err == nil {
		t.Fatalf("update.sh succeeded although the restart failed:\n%s", out)
	}
	pending := filepath.Join(home, ".local", "state", "stratum", "orca-serve", "restart-pending")
	if _, err := os.Stat(pending); err != nil {
		t.Fatalf("a failed restart must leave the pending marker: %v", err)
	}

	if err := os.WriteFile(restartRC, []byte("0"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := run()
	if err != nil {
		t.Fatalf("the second update failed to retry the restart: %v:\n%s", err, out)
	}
	if !strings.Contains(string(out), "retrying the pending restart") {
		t.Errorf("the second update did not say it was retrying the restart:\n%s", out)
	}
	curl, _ := os.ReadFile(curlLog)
	if n := strings.Count(string(curl), "curl "); n != 1 {
		t.Errorf("curl ran %d times, want 1: the retry must not re-download:\n%s", n, curl)
	}
	log, _ := os.ReadFile(restartLog)
	if n := strings.Count(string(log), "restart orca-serve.service"); n != 2 {
		t.Errorf("restart called %d times, want 2 (once per update):\n%s", n, log)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Errorf("the pending marker still exists after a successful restart: %v", err)
	}
}

// A failed service uninstall says why: the service binary's own output
// is printed to stderr before the [FAIL] line, not discarded.
func TestOrcaUninstallPrintsTheReasonTheServiceUninstallFailed(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	writeExec(t, filepath.Join(fake, "systemctl"), "#!/usr/bin/env bash\necho loaded\n")
	home := t.TempDir()
	installed := filepath.Join(home, ".local", "bin", "orca-ide")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	writeExec(t, installed, `#!/usr/bin/env bash
echo "Error: unit orca-serve.service is masked" >&2
exit 1
`)
	cmd := exec.Command("bash", filepath.Join(dir, "uninstall.sh"))
	cmd.Env = []string{"HOME=" + home, "PATH=" + fake + ":" + os.Getenv("PATH")}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("uninstall.sh succeeded although the service uninstall failed:\n%s", out)
	}
	if !strings.Contains(string(out), "unit orca-serve.service is masked") {
		t.Errorf("the failure does not show why the uninstall failed:\n%s", out)
	}
	if _, statErr := os.Stat(installed); statErr != nil {
		t.Errorf("the binary was removed after a failed service uninstall: %v", statErr)
	}
}

// The pending-restart marker follows XDG_STATE_HOME, like the other
// components' state files, and lives in this component's own
// subdirectory.
func TestOrcaUpdateUsesTheXDGStateDirectoryForThePendingRestartMarker(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	writeExec(t, filepath.Join(fake, "uname"), "#!/usr/bin/env bash\necho x86_64\n")
	writeExec(t, filepath.Join(fake, "sha256sum"), `#!/usr/bin/env bash
if [ "$(cat "$1")" = "new build" ]; then
  echo "`+orcaPinnedX86Digest+`  $1"
else
  echo "0000000000000000000000000000000000000000000000000000000000000000  $1"
fi
`)
	writeExec(t, filepath.Join(fake, "curl"), `#!/usr/bin/env bash
prev=""
for a in "$@"; do
  if [ "$prev" = "-o" ]; then printf 'new build' > "$a"; fi
  prev="$a"
done
exit 0
`)
	restartRC := filepath.Join(t.TempDir(), "restart.rc")
	if err := os.WriteFile(restartRC, []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeExec(t, filepath.Join(fake, "systemctl"), `#!/usr/bin/env bash
case "$*" in
  *is-active*) echo active; exit 0 ;;
  *restart*) exit "$(cat "`+restartRC+`")" ;;
esac
exit 0
`)

	home := t.TempDir()
	state := filepath.Join(t.TempDir(), "state")
	installed := filepath.Join(home, ".local", "bin", "orca-ide")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, []byte("old build"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", filepath.Join(dir, "update.sh"), "1.4.308")
	cmd.Env = []string{
		"HOME=" + home,
		"XDG_STATE_HOME=" + state,
		"PATH=" + fake + ":" + os.Getenv("PATH"),
	}
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("update.sh succeeded although the restart failed:\n%s", out)
	}
	pending := filepath.Join(state, "stratum", "orca-serve", "restart-pending")
	if _, err := os.Stat(pending); err != nil {
		t.Fatalf("the pending marker is not under XDG_STATE_HOME: %v", err)
	}
	stale := filepath.Join(home, ".local", "state", "stratum", "orca-serve", "restart-pending")
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("the pending marker was also written under the home state dir: %v", err)
	}
}

// The uninstall removes the pending-restart marker, so a stale marker
// cannot survive an uninstall and make the next update restart the
// service once for nothing.
func TestOrcaUninstallRemovesThePendingRestartMarker(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	writeExec(t, filepath.Join(fake, "systemctl"), "#!/usr/bin/env bash\necho not-found\n")
	home := t.TempDir()
	state := filepath.Join(t.TempDir(), "state")
	installed := filepath.Join(home, ".local", "bin", "orca-ide")
	if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
		t.Fatal(err)
	}
	writeExec(t, installed, "#!/usr/bin/env bash\nexit 0\n")
	pending := filepath.Join(state, "stratum", "orca-serve", "restart-pending")
	if err := os.MkdirAll(filepath.Dir(pending), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pending, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("bash", filepath.Join(dir, "uninstall.sh"))
	cmd.Env = []string{
		"HOME=" + home,
		"XDG_STATE_HOME=" + state,
		"PATH=" + fake + ":" + os.Getenv("PATH"),
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("uninstall.sh failed: %v:\n%s", err, out)
	}
	if _, err := os.Stat(pending); !os.IsNotExist(err) {
		t.Errorf("the pending marker survived the uninstall: %v", err)
	}
}
