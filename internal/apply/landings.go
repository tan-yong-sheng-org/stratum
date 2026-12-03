// Kit landings: what the kit leaves on the target when it is done, and how
// it takes them back.
//
// Two things are landed under ~/.config/stratum: an env profile the user's
// shell can source, and a receipt naming every file the kit put there. The
// receipt is what makes the teardown safe - only what the receipt names is
// removed, and only from the paths it names.

package apply

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const kitLandingDir = ".config/stratum"

// kitReceiptName is the kit receipt file on the machine.
const kitReceiptName = "stratum.json"

// kitEnvProfileLine is the exact .profile line apply appends for machine.env.
// It uses $HOME literally so the receipt can store it verbatim and teardown
// can match it byte-for-byte.
const kitEnvProfileLine = `[ -f "$HOME/.config/stratum/machine.env" ] && . "$HOME/.config/stratum/machine.env"`

// kitReceipt records what apply landed on the machine outside any component,
// so delete can remove exactly those files. It contains no secret values.
type kitReceipt struct {
	Version    int            `json:"version"`
	MachineEnv *kitEnvLanding `json:"machine_env,omitempty"`
	WrittenAt  string         `json:"written_at"`
}

// kitEnvLanding describes the machine.env file apply wrote.
type kitEnvLanding struct {
	Path        string `json:"path"` // relative to $HOME
	Mode        string `json:"mode"`
	SHA256      string `json:"sha256"`
	Profile     string `json:"profile"`      // relative to $HOME
	ProfileLine string `json:"profile_line"` // exact line appended to it
}

// applySecretEnv writes machine.secret_env to ~/.config/stratum/machine.env
// and records the landing in the kit receipt. With no secret_env declared it
// removes a stale landing from an earlier apply instead.
func applySecretEnv(mc *ctx, secretsDir string) error {
	if len(mc.m.SecretEnv) == 0 {
		return teardownKitLandings(mc)
	}
	var sb strings.Builder
	for _, envName := range sortedKeys(mc.m.SecretEnv) {
		secretName := mc.m.SecretEnv[envName]
		value, err := resolveSecret(mc.d, secretName)
		if err != nil {
			return fmt.Errorf("secret_env %s -> %s: %w", envName, secretName, err)
		}
		sb.WriteString("export " + envName + "=" + shellQuote(value) + "\n")
	}
	content := sb.String()
	sum := sha256.Sum256([]byte(content))

	tmp, err := writeTemp(content)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	remoteTmp := secretsDir + "/machine.env"
	if err := mc.push(tmp, remoteTmp); err != nil {
		return fmt.Errorf("push machine.env: %w", err)
	}

	receipt, err := json.Marshal(kitReceipt{
		Version: 1,
		MachineEnv: &kitEnvLanding{
			Path:        kitLandingDir + "/machine.env",
			Mode:        "0600",
			SHA256:      hex.EncodeToString(sum[:]),
			Profile:     ".profile",
			ProfileLine: kitEnvProfileLine,
		},
		WrittenAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return err
	}

	script := kitEnvInstallScript(remoteTmp)
	if err := mc.exec(script, map[string]string{"STRATUM_KIT_RECEIPT": string(receipt)}); err != nil {
		return fmt.Errorf("install machine.env: %w", err)
	}
	fmt.Printf("[ok] machine.env written with %d var(s)\n", len(mc.m.SecretEnv))
	return nil
}

// kitEnvInstallScript installs the staged machine.env, appends the canonical
// .profile line once, and writes the kit receipt. The receipt travels as
// STRATUM_KIT_RECEIPT (the origin forwards STRATUM_* vars) so the landing and
// its record are written by one remote script.
func kitEnvInstallScript(remoteTmp string) string {
	return "set -e\n" +
		"dir=\"$HOME/" + kitLandingDir + "\"\n" +
		"file=\"$dir/machine.env\"\n" +
		"mkdir -p \"$dir\"\n" +
		"install -m 600 '" + remoteTmp + "' \"$file\"\n" +
		"chmod 600 '" + remoteTmp + "'\n" +
		"legacy_line=\"[ -f $file ] && . $file\"\n" +
		"if ! grep -qF -- " + shellQuote(kitEnvProfileLine) + " \"$HOME/.profile\" 2>/dev/null; then " +
		"if [ -f \"$HOME/.profile\" ] && grep -qF -- \"$legacy_line\" \"$HOME/.profile\"; then " +
		"grep -vF -- \"$legacy_line\" \"$HOME/.profile\" > \"$HOME/.profile.stratum.tmp\" && mv \"$HOME/.profile.stratum.tmp\" \"$HOME/.profile\"; fi; " +
		"printf '\\n%s\\n' " + shellQuote(kitEnvProfileLine) + " >> \"$HOME/.profile\"; fi\n" +
		"printf '%s' \"$STRATUM_KIT_RECEIPT\" > \"$dir/" + kitReceiptName + "\"\n" +
		"chmod 600 \"$dir/" + kitReceiptName + "\"\n"
}

// teardownKitLandings removes what apply landed outside any component: the
// machine.env file, its .profile line, and the kit receipt itself. It runs
// after component uninstalls so components can still use the env while they
// tear down. A machine with no receipt has nothing to do.
func teardownKitLandings(mc *ctx) error {
	out, err := mc.capture("cat \"$HOME/" + kitLandingDir + "/" + kitReceiptName + "\" 2>/dev/null || true")
	if err != nil {
		return err
	}
	out = strings.TrimSpace(out)
	if out == "" {
		return nil
	}
	var receipt kitReceipt
	if err := json.Unmarshal([]byte(out), &receipt); err != nil {
		return fmt.Errorf("parse kit receipt: %w", err)
	}
	script, err := kitTeardownScript(receipt)
	if err != nil {
		return err
	}
	if err := mc.exec(script, nil); err != nil {
		return fmt.Errorf("kit teardown: %w", err)
	}
	fmt.Printf("[ok] kit landings removed from %s\n", mc.name)
	return nil
}

// kitTeardownScript builds the remote script that undoes a kit receipt. Paths
// and the profile line come from the receipt, so they are validated before
// being interpolated into shell. The .profile line is removed only when it
// still matches byte-for-byte: an operator edit wins.
func kitTeardownScript(r kitReceipt) (string, error) {
	var sb strings.Builder
	if e := r.MachineEnv; e != nil {
		for _, p := range []string{e.Path, e.Profile} {
			if !safeRelPath(p) {
				return "", fmt.Errorf("kit receipt path %q is not a safe relative path", p)
			}
		}
		if e.Path != kitLandingDir+"/machine.env" || e.Profile != ".profile" || e.ProfileLine != kitEnvProfileLine {
			return "", fmt.Errorf("kit receipt contains an unexpected machine.env landing")
		}
		if !isSHA256(e.SHA256) {
			return "", fmt.Errorf("kit receipt has invalid machine.env sha256")
		}
		profileEdit := ""
		if e.ProfileLine != "" && !strings.Contains(e.ProfileLine, "'") {
			q := shellQuote(e.ProfileLine)
			profileEdit = "if [ -f \"$HOME/" + e.Profile + "\" ] && grep -qxF -- " + q + " \"$HOME/" + e.Profile + "\"; then " +
				"grep -vxF -- " + q + " \"$HOME/" + e.Profile + "\" > \"$HOME/" + e.Profile + ".stratum.tmp\" && " +
				"mv \"$HOME/" + e.Profile + ".stratum.tmp\" \"$HOME/" + e.Profile + "\"; fi; "
		}
		envPath := `"$HOME/` + e.Path + `"`
		receiptPath := `"$HOME/` + kitLandingDir + "/" + kitReceiptName + `"`
		// Preserve an operator-edited machine.env. Keep its receipt too so
		// uninstall-only leaves a recovery trail instead of orphaning it.
		sb.WriteString("remove_receipt=1; if [ -f " + envPath + " ]; then " +
			"if command -v sha256sum >/dev/null 2>&1; then actual=$(sha256sum " + envPath + " | cut -d' ' -f1); " +
			"if [ \"$actual\" = " + shellQuote(e.SHA256) + " ]; then rm -f " + envPath + "; " +
			profileEdit +
			"else printf '%s\\n' '[warn] machine.env changed; leaving it and the kit receipt in place' >&2; remove_receipt=0; fi; " +
			"else printf '%s\\n' '[warn] sha256sum unavailable; leaving machine.env and the kit receipt in place' >&2; remove_receipt=0; fi; " +
			"else " + profileEdit + "fi; ")
		sb.WriteString("if [ \"$remove_receipt\" = 1 ]; then rm -f " + receiptPath + "; rmdir \"$HOME/" + kitLandingDir + `" 2>/dev/null || true; fi`)
	} else {
		sb.WriteString("rm -f \"$HOME/" + kitLandingDir + "/" + kitReceiptName + "\"; ")
		sb.WriteString("rmdir \"$HOME/" + kitLandingDir + "\" 2>/dev/null || true")
	}
	return sb.String(), nil
}

// isSHA256 reports whether s is a 64-character hexadecimal SHA-256 digest.
