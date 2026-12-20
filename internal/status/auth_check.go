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
	"os"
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
// An instance with no credential at all is not checked - there is nothing
// to ask the vendor - but it is named in the details, so a missing
// credential is never a silent gap.
//
// The check is read-only and runs on the machine that holds auth.json,
// not on the fleet: the credential is a local secret, and the point is to
// find out before an apply needs it.
func doctorAuthCheck(d *config.Doc) (Check, bool) {
	auth, err := loadAuth(d.Dir)
	if err != nil {
		// No auth.json: there is no credential to check.
		return Check{}, false
	}

	names := make([]string, 0, len(d.Config.Origins))
	for name := range d.Config.Origins {
		names = append(names, name)
	}
	sort.Strings(names)

	var details []string
	var accepted, rejected, unverifiable, unchecked int
	instances := 0

	for _, name := range names {
		inst := d.Config.Origins[name]
		plugin := d.Origins[inst.Type]
		if plugin == nil || !hasVerb(plugin.Verbs, authCheckVerb) {
			continue
		}
		keys := authKeys(plugin)
		if len(keys) == 0 {
			// The plugin declares no credential, so there is nothing to check.
			continue
		}
		instances++

		values := credentialValues(auth.Origins[name], keys, plugin)
		if len(values) == 0 {
			unchecked++
			details = append(details, fmt.Sprintf("%s: no credential configured (auth.json origins.%s.%s), so there is nothing to check",
				name, name, strings.Join(keys, ", ")))
			continue
		}
		// Every value the runner hands to the plugin is redacted, not just
		// the declared credential: the runner passes the whole auth.json
		// entry for the instance to the adapter, so a plugin could print
		// another secret the instance holds.
		redact := redactionValues(auth.Origins[name], plugin)

		script, env, err := originForInstance(d, name, inst, nil)
		if err != nil {
			// No adapter to ask: the credential is unverified, not
			// rejected, so the check stays green and says why.
			unverifiable++
			details = append(details, fmt.Sprintf("%s: could not verify the credential (%v)", name, err))
			continue
		}
		out, code, err := runOriginCaptureTimeout(script, []string{authCheckVerb, name}, env, authCheckTimeout)
		if err != nil {
			unverifiable++
			details = append(details, fmt.Sprintf("%s: could not verify the credential (%v)", name, err))
			continue
		}
		switch code {
		case 0:
			accepted++
			details = append(details, fmt.Sprintf("%s: credential accepted", name))
		case 1:
			rejected++
			msg := fmt.Sprintf("%s: credential rejected%s", name, credentialDetail(out, redact))
			if plugin.Auth != nil && plugin.Auth.Login != "" {
				msg += fmt.Sprintf(" - re-authenticate with %q", plugin.Auth.Login)
			}
			details = append(details, msg)
		default:
			unverifiable++
			details = append(details, fmt.Sprintf("%s: could not verify the credential%s", name, credentialDetail(out, redact)))
		}
	}
	if instances == 0 {
		return Check{}, false
	}

	state := StateOK
	if rejected > 0 {
		state = StateFailed
	}
	return Check{
		Subject: "origin auth",
		State:   state,
		Summary: authSummary(accepted, rejected, unverifiable, unchecked),
		Details: details,
	}, true
}

// authSummary counts the outcomes separately: an inconclusive check must
// not be counted as an accepted credential.
func authSummary(accepted, rejected, unverifiable, unchecked int) string {
	var parts []string
	if accepted > 0 {
		parts = append(parts, fmt.Sprintf("%d accepted", accepted))
	}
	if rejected > 0 {
		parts = append(parts, fmt.Sprintf("%d rejected", rejected))
	}
	if unverifiable > 0 {
		parts = append(parts, fmt.Sprintf("%d unverifiable", unverifiable))
	}
	if unchecked > 0 {
		parts = append(parts, fmt.Sprintf("%d without a credential", unchecked))
	}
	if len(parts) == 0 {
		return "no credential to check"
	}
	return strings.Join(parts, ", ") + " credential(s)"
}

// authKeys returns the credential keys a plugin declares in its [auth]
// block. A plugin that declares none has no credential to check.
func authKeys(plugin *config.OriginPlugin) []string {
	if plugin.Auth == nil {
		return nil
	}
	return plugin.Auth.Keys
}

// credentialValues returns the credential values the kit can see for an
// instance: the auth.json entries under the plugin's declared keys, plus
// the values the environment carries under the plugin's declared env
// names. Only declared keys count - an unrelated entry in auth.json is
// not a credential, and treating it as one would report a check that
// never had anything to ask.
func credentialValues(values map[string]any, keys []string, plugin *config.OriginPlugin) []string {
	var out []string
	for _, key := range keys {
		if s, ok := values[key].(string); ok && s != "" {
			out = append(out, s)
		}
	}
	if plugin.Auth != nil {
		for _, name := range plugin.Auth.Env {
			if s := os.Getenv(name); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

// redactionValues returns every value that must never reach the report:
// all the auth.json values the runner hands to the adapter for this
// instance (the runner passes the whole entry, declared keys or not),
// plus the values the environment carries under the plugin's declared
// env names.
//
// Eligibility and redaction are deliberately different sets: a value
// only makes the instance worth checking when the plugin declares it,
// but every value the plugin can see is redacted from its output.
func redactionValues(values map[string]any, plugin *config.OriginPlugin) []string {
	var out []string
	for _, v := range values {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	if plugin != nil && plugin.Auth != nil {
		for _, name := range plugin.Auth.Env {
			if s := os.Getenv(name); s != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

// credentialDetail turns what the plugin printed into a detail line.
//
// The plugin may quote an authenticated request, so every credential
// value is redacted before the text reaches the report: a doctor output
// ends up in a terminal, a CI log, or a bug report.
func credentialDetail(out string, values []string) string {
	msg := firstLine(out)
	if msg == "" {
		return ""
	}
	// Longest first, so a short value cannot break up a longer one.
	sorted := make([]string, 0, len(values))
	for _, s := range values {
		if s == "" {
			continue
		}
		if len(s) < 2 {
			// A single character cannot be replaced without mangling the
			// whole message, and it cannot be left in either. Drop the
			// plugin's text; the summary still says what happened.
			return ""
		}
		sorted = append(sorted, s)
	}
	sort.Slice(sorted, func(i, j int) bool { return len(sorted[i]) > len(sorted[j]) })
	// One pass, so a replacement is never rewritten by a later rule.
	pairs := make([]string, 0, len(sorted)*2)
	for _, s := range sorted {
		pairs = append(pairs, s, "[redacted]")
	}
	if len(pairs) > 0 {
		msg = strings.NewReplacer(pairs...).Replace(msg)
	}
	if len(msg) > 160 {
		msg = msg[:160] + "..."
	}
	return ": " + msg
}

func firstLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		return line
	}
	return ""
}
