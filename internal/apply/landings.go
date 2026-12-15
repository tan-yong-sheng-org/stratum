// Kit landings: what the kit leaves on the target when it is done, and how
// it takes them back.
//
// Two things are landed under ~/.config/stratum: an env profile the user's
// shell can source, and a receipt naming every file the kit put there. The
// receipt is what makes the teardown safe - only what the receipt names is
// removed, and only from the paths it names.
//
// The teardown also has to decide whether machine.env still holds the bytes
// apply wrote. That decision runs a digest tool ON THE TARGET, so the tool
// itself has to be trusted: a digest tool that lies makes an edited
// machine.env look unchanged, and the teardown then deletes it. The trust
// rule is in trusted_digest.go; it is the same rule #98 needs.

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
// .profile line if it is not there yet, and writes the kit receipt.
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
	if err := mc.execCleanEnv(script, nil); err != nil {
		return fmt.Errorf("kit teardown: %w", err)
	}
	fmt.Printf("[ok] kit landings removed from %s\n", mc.name)
	return nil
}

// kitTeardownScript builds the remote script that undoes a kit receipt. Paths
// and the profile line come from the receipt, so they are validated before
// being interpolated into shell. The .profile line is removed only when it
// still matches byte-for-byte: an operator edit wins.
//
// The digest tool that decides whether machine.env still matches the receipt
// is chosen by trustedDigestShell, so the decision cannot be made by a
// stand-in planted on the target. The commands that carry the decision out
// are pinned to absolute paths for the same reason.
func kitTeardownScript(r kitReceipt) (string, error) {
	var sb strings.Builder
	// The loader variables are cleared FIRST, before any helper runs. A
	// loader variable is not reached through PATH, so pinning the helper
	// does not stop it: LD_PRELOAD makes the dynamic loader run a library
	// the caller chose BEFORE the helper starts, and that library can
	// change what stat reports - which is the field every owner check
	// reads. Unsetting them is not the same as setting them empty: a
	// loader acts on the variable when it is PRESENT.
	sb.WriteString("unset LD_PRELOAD LD_LIBRARY_PATH LD_AUDIT LD_ORIGIN_PATH\n")
	// The interpreter of a candidate is the same hole as the loader: one
	// candidate is a PERL SCRIPT, and perl reads PERL5LIB into @INC and
	// PERL5OPT as switches before the script runs.
	sb.WriteString("unset PERL5LIB PERL5OPT PERLLIB PERL5SHELL\n")
	// The commands that carry the decision out are pinned to absolute
	// paths for the same reason. Which helpers are required depends on
	// the branch: a receipt with no machine.env only removes the receipt
	// and the directory, so it must not be blocked by a missing mv or
	// grep.
	//
	// The trust rule refuses a caller that IS the reference principal,
	// because that principal can rewrite any trusted tool. A service
	// running as that principal therefore cannot use this path: the
	// teardown must run as a distinct, non-reference user, and when it
	// cannot, it exits 12 and leaves the landing in place.
	if e := r.MachineEnv; e != nil {
		sb.WriteString(trustedFileHelpers("rm", "mv", "grep", "rmdir"))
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
			// grep -v exits 1 when it selects NO line, which happens when
			// the profile held only the canonical line. The old
			// `grep ... && mv ...` chain then never moved the temp file and
			// left the canonical line in place. Branch on the status
			// instead: either the rewrite happened or it did not.
			//
			// But status 1 is NOT an error here. It means the profile
			// held nothing but the canonical line, so the correct
			// rewrite is an EMPTY profile, and the empty temp file is
			// exactly that rewrite. Deleting it and leaving the
			// canonical line behind would keep a landing that the
			// teardown decided to remove, and the receipt would go
			// with it: the landing is orphaned.
			//
			// So status 0 and status 1 both move the temp file over the
			// profile, and only status 2 (a real error) refuses.
			profileEdit = "if [ -f \"$HOME/" + e.Profile + "\" ] && \"$stratum_grep\" -qxF -- " + q + " \"$HOME/" + e.Profile + "\"; then " +
				"\"$stratum_grep\" -vxF -- " + q + " \"$HOME/" + e.Profile + "\" > \"$HOME/" + e.Profile + ".stratum.tmp\"; " +
				"stratum_grep_status=$?; " +
				"if [ \"$stratum_grep_status\" -le 1 ]; then " +
				"\"$stratum_mv\" \"$HOME/" + e.Profile + ".stratum.tmp\" \"$HOME/" + e.Profile + "\" || { echo 'cannot rewrite the profile' >&2; exit 1; }; " +
				"else \"$stratum_rm\" -f \"$HOME/" + e.Profile + ".stratum.tmp\"; " +
				"echo 'cannot rewrite the profile' >&2; exit 1; fi; fi; "
		}
		envPath := `"$HOME/` + e.Path + `"`
		receiptPath := `"$HOME/` + kitLandingDir + "/" + kitReceiptName + `"`
		// The digest tool is chosen and vetted on the target by the trust
		// rule. If it cannot be trusted, the file is left alone: a
		// teardown that cannot verify must not delete.
		digest := trustedDigestRule(trustedDigestCandidates) + trustedDigestShell(envPath)
		// Preserve an operator-edited machine.env. Keep its receipt too so
		// uninstall-only leaves a recovery trail instead of orphaning it.
		//
		// The exit status is part of the result, and the two reasons for
		// keeping the landing are NOT the same thing.
		//
		// An OPERATOR EDIT is a decided outcome: the rule worked, the
		// file is not the one apply wrote, so it is left alone on purpose
		// and the receipt is kept as the recovery trail. That is a
		// successful teardown, and it exits 0.
		//
		// NO TRUSTED DIGEST TOOL is not a decision at all: the teardown
		// could not tell whether the file was apply's, so it must not
		// claim it removed the landing. The caller prints "[ok] kit
		// landings removed" when the script exits 0, so a silent no-op
		// would be reported as a removal that never happened. Exit 12
		// says the landing is still there and why.
		sb.WriteString("remove_receipt=1; unverifiable=0; if [ -f " + envPath + " ]; then " +
			digest +
			"if [ -z \"$actual\" ]; then " +
			"printf '%s\\n' '[warn] no trusted sha256 tool; leaving machine.env and the kit receipt in place' >&2; remove_receipt=0; unverifiable=1; " +
			"elif [ \"$actual\" = " + shellQuote(e.SHA256) + " ]; then \"$stratum_rm\" -f " + envPath + " || { echo 'cannot remove machine.env' >&2; exit 1; }; " +
			profileEdit +
			"else printf '%s\\n' '[warn] machine.env changed; leaving it and the kit receipt in place' >&2; remove_receipt=0; fi; " +
			"else " + profileEdit + "fi; ")
		// The receipt is removed only after every step above succeeded: an
		// early exit keeps it, so a failed machine.env removal or profile
		// rewrite leaves a recovery trail instead of orphaning the
		// landing.
		sb.WriteString("if [ \"$remove_receipt\" = 1 ]; then \"$stratum_rm\" -f " + receiptPath + " || { echo 'cannot remove the kit receipt' >&2; exit 1; }; \"$stratum_rmdir\" \"$HOME/" + kitLandingDir + "\" 2>/dev/null || true; " +
			"elif [ \"$unverifiable\" = 1 ]; then exit 12; fi")
	} else {
		sb.WriteString(trustedFileHelpers("rm", "rmdir"))
		sb.WriteString("\"$stratum_rm\" -f \"$HOME/" + kitLandingDir + "/" + kitReceiptName + "\" || { echo 'cannot remove the kit receipt' >&2; exit 1; }; ")
		sb.WriteString("\"$stratum_rmdir\" \"$HOME/" + kitLandingDir + "\" 2>/dev/null || true")
	}
	return sb.String(), nil
}

// isSHA256 reports whether s is a 64-character hexadecimal SHA-256 digest.
