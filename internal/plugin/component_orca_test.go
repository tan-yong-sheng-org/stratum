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
		t.Skipf("the orca component is not present: %v", err)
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
			if !strings.Contains(text, "mktemp \"${TMPDIR:-/tmp}/stratum-orca-ide.") {
				t.Errorf("%s does not use a unique temp path", script)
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
// digest has been checked.
func TestOrcaInstallRefusesAnUnpinnedAsset(t *testing.T) {
	dir := orcaDir(t)
	// A stand-in for curl that serves a file whose digest is not the
	// pinned one. The install must fail and must not install it.
	//
	// The release-API call still has to answer, because the script
	// resolves "latest" to a concrete version before it looks up the
	// pin. The stand-in answers that one and serves the wrong bytes for
	// the asset.
	fake := t.TempDir()
	bin := filepath.Join(fake, "curl")
	script := `#!/usr/bin/env bash
case "$*" in
  *api.github.com*) printf '{"tag_name": "v1.4.308"}' ;;
  *) printf 'not the pinned bytes' ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	home := t.TempDir()
	cmd := exec.Command("bash", filepath.Join(dir, "install.sh"))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + fake + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_SERVICE=false",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("install.sh accepted an asset whose digest does not match the pin:\n%s", out)
	}
	if !strings.Contains(string(out), "digest mismatch") {
		t.Errorf("the failure does not say the digest did not match:\n%s", out)
	}
	// The unverified bytes must not have been installed.
	if _, err := os.Stat(filepath.Join(home, ".local", "bin", "orca-ide")); err == nil {
		t.Errorf("install.sh installed the binary even though the digest did not match")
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
// refused by name, before anything is downloaded.
func TestOrcaRefusesAnUnsupportedArchitecture(t *testing.T) {
	dir := orcaDir(t)
	fake := t.TempDir()
	// A stand-in for uname that reports an architecture upstream has no
	// asset for.
	uname := filepath.Join(fake, "uname")
	if err := os.WriteFile(uname, []byte("#!/usr/bin/env bash\necho ppc64le\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	cmd := exec.Command("bash", filepath.Join(dir, "install.sh"))
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + fake + ":" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_SERVICE=false",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the install ran on an unsupported architecture:\n%s", out)
	}
	if !strings.Contains(string(out), "does not support this host's architecture") {
		t.Errorf("the failure does not name the architecture problem:\n%s", out)
	}
	if !strings.Contains(string(out), "ppc64le") {
		t.Errorf("the failure does not say which architecture it saw:\n%s", out)
	}
}

// The digest pin has to be keyed by VERSION. Upstream publishes new
// releases, and the asset can be replaced in place, so a pin that is
// only "the latest digest" either fails closed forever (no version can
// ever pass) or is silently refreshed (which is not a pin at all).
// A version with no reviewed digest must be refused, not installed.
func TestOrcaRefusesAVersionWithNoReviewedDigest(t *testing.T) {
	dir := orcaDir(t)
	home := t.TempDir()
	cmd := exec.Command("bash", filepath.Join(dir, "install.sh"), "9.9.9")
	cmd.Env = []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"STRATUM_COMPONENT_SERVICE=false",
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the install ran for a version with no reviewed digest:\n%s", out)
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
