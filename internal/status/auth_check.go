// The origin credential check.
//
// An origin instance's credential lives in auth.json and can expire or be
// revoked while the config stays exactly the same. Only the plugin that
// owns the credential can ask the vendor about it, so the kit runs the
// plugin's optional "auth-check" verb and reports the answer. The kit
// never talks to a vendor itself, and never prints a credential value.

package status

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// authCheckVerb is the optional verb a plugin declares to say "ask the
// vendor whether this credential still works".
const authCheckVerb = "auth-check"

// authCheckTimeout bounds one credential check. The check talks to a
// vendor over the network and runs once per origin instance, so it gets
// a short leash: a vendor that does not answer must not hold up the
// whole doctor run.
const authCheckTimeout = 10 * time.Second

// doctorAuthCheck asks every origin instance that carries a credential
// whether the credential still works.
//
// The plugin owns the exit-code contract: 0 means the vendor accepted the
// credential, 1 means it rejected it (expired, revoked, or wrong scope),
// and any other code means the plugin could not tell. A rejected
// credential fails the check; a vendor that cannot be reached is only a
// detail, because a network problem must not look like an expired key.
//
// The check is read-only and runs on the machine that holds auth.json,
// not on the fleet: the credential is a local secret, and the point is to
// find out before an apply needs it.
func doctorAuthCheck(d *config.Doc) (Check, bool) {
	auth, err := loadAuth(d.Dir)
	if err != nil {
		// No auth.json: the secrets check already reports that there is
		// nothing to resolve.
		return Check{}, false
	}

	names := make([]string, 0, len(d.Config.Origins))
	for name := range d.Config.Origins {
		names = append(names, name)
	}
	sort.Strings(names)

	var details []string
	checked, rejected := 0, 0
	for _, name := range names {
		inst := d.Config.Origins[name]
		plugin := d.Origins[inst.Type]
		if plugin == nil || !hasVerb(plugin.Verbs, authCheckVerb) {
			continue
		}
		values := auth.Origins[name]
		if len(values) == 0 {
			// No credential for this instance: the secrets check owns
			// that finding, and a check with nothing to ask is noise.
			continue
		}
		checked++
		script, env, err := originForInstance(d, name, inst, nil)
		if err != nil {
			// No adapter to ask: the credential is unverified, not
			// rejected, so the check stays green and says why.
			details = append(details, fmt.Sprintf("%s: could not verify the credential (%v)", name, err))
			continue
		}
		out, code, err := runOriginCaptureTimeout(script, []string{authCheckVerb, name}, env, authCheckTimeout)
		if err != nil {
			details = append(details, fmt.Sprintf("%s: could not verify the credential (%v)", name, err))
			continue
		}
		switch code {
		case 0:
			details = append(details, fmt.Sprintf("%s: credential accepted", name))
		case 1:
			msg := fmt.Sprintf("%s: credential rejected%s", name, credentialDetail(out, values))
			if plugin.Auth != nil && plugin.Auth.Login != "" {
				msg += fmt.Sprintf(" - re-authenticate with %q", plugin.Auth.Login)
			}
			rejected++
			details = append(details, msg)
		default:
			details = append(details, fmt.Sprintf("%s: could not verify the credential%s", name, credentialDetail(out, values)))
		}
	}
	if checked == 0 {
		return Check{}, false
	}

	state := StateOK
	summary := fmt.Sprintf("%d credential(s) accepted", checked-rejected)
	if rejected > 0 {
		state = StateFailed
		summary = fmt.Sprintf("%d of %d credential(s) rejected", rejected, checked)
	}
	return Check{
		Subject: "origin auth",
		State:   state,
		Summary: summary,
		Details: details,
	}, true
}

// credentialDetail turns what the plugin printed into a detail line.
//
// The plugin may quote an authenticated request, so every credential
// value is redacted before the text reaches the report: a doctor output
// ends up in a terminal, a CI log, or a bug report.
func credentialDetail(out string, values map[string]any) string {
	msg := firstLine(out)
	if msg == "" {
		return ""
	}
	for _, v := range values {
		s, ok := v.(string)
		// A value too short to be a credential is skipped: replacing it
		// would mangle the message it appears in.
		if !ok || len(s) < 8 {
			continue
		}
		msg = strings.ReplaceAll(msg, s, "[redacted]")
	}
	if len(msg) > 160 {
		msg = msg[:160] + "..."
	}
	return ": " + msg
}

// firstLine returns the first non-empty line of some output.
func firstLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return line
		}
	}
	return ""
}
