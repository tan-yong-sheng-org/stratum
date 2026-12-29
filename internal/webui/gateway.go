package webui

// The gateway form.
//
// Round 10 answer F: for one key, the gateway form writes the address into
// the provider's own config, the secret's name into the fleet's secrets
// table, and the value into the fleet's auth.json.
//
// The rules are the ones the two editors already follow: the file's own
// text is edited, so its comments survive; nothing lands until the text
// passes the check; and the value never comes back - not in a reply, not
// in a diff, not in a log line.
//
// Nothing is hardcoded. A component qualifies when its manifest declares
// one setting that holds an http address and one secret to go with it, so
// a new provider gets a form without this file changing.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// authFileName is the file the kit keeps its credentials in.
const authFileName = "auth.json"

// authSecretPrefix is where a secret's value sits in auth.json.
const authSecretPrefix = "auth.json://secrets."

// GatewayForm is the form for one provider's gateway.
type GatewayForm struct {
	// Key is the component's registration key.
	Key string `json:"key"`
	// URLKey is the name of the setting the address goes in.
	URLKey string `json:"url_key"`
	// URL is the address the provider talks to today.
	URL string `json:"url"`
	// Secret is the name of the secret the provider's key goes under.
	Secret string `json:"secret"`
	// Source says where the value comes from.
	Source string `json:"source"`
	// Place says where that is, in words.
	Place string `json:"place"`
	// State says what is known about the value: "set", "missing",
	// "template" or "elsewhere".
	State string `json:"state"`
	// Writable says the form can take a value. It is false when the
	// value comes from somewhere else, and when one is already saved.
	Writable bool `json:"writable"`
}

// The states a value can be in.
const (
	// gatewaySet means a real value is already saved.
	gatewaySet = "set"
	// gatewayMissing means there is no value yet.
	gatewayMissing = "missing"
	// gatewayTemplate means the value is still the template's placeholder.
	gatewayTemplate = "template"
	// gatewayElsewhere means the value comes from somewhere this form
	// does not write.
	gatewayElsewhere = "elsewhere"
)

// gatewayFor picks the setting and the secret a component's gateway form
// writes.
//
// A component qualifies when its manifest declares one setting that holds
// an http address, and one secret to go with it. A component that declares
// neither gets no form.
func gatewayFor(c *config.Component) (urlKey, secret string, ok bool) {
	if c == nil {
		return "", "", false
	}
	for key, v := range c.Config {
		if !strings.HasSuffix(strings.ToLower(key), "url") {
			continue
		}
		s, isString := v.(string)
		if !isString || !isHTTPAddress(s) {
			continue
		}
		if urlKey != "" {
			// Two address settings: this form does not know which one
			// the provider wants.
			return "", "", false
		}
		urlKey = key
	}
	if urlKey == "" || len(c.SecretBindings) != 1 {
		return "", "", false
	}
	for name := range c.SecretBindings {
		secret = name
	}
	return urlKey, secret, true
}

// isHTTPAddress says whether an address is one a provider can talk to.
func isHTTPAddress(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

// secretSource says where a secret's value comes from.
//
// The fleet's own table is the truth. A secret with no table gets the
// default, which is the kit's own store.
func secretSource(d *config.Doc, name string) string {
	if d != nil && d.Config != nil {
		if reg, ok := d.Config.Secrets[name]; ok && reg.Source != "" {
			return reg.Source
		}
	}
	return authSecretPrefix + name
}

// authSecretName says which key in auth.json a secret's value is read
// from, and whether it is read from auth.json at all.
func authSecretName(source string) (string, bool) {
	if !strings.HasPrefix(source, authSecretPrefix) {
		return "", false
	}
	name := strings.TrimPrefix(source, authSecretPrefix)
	if name == "" {
		return "", false
	}
	return name, true
}

// gatewayForm is the form for a component's gateway.
//
// A component that does not declare one gets none.
func gatewayForm(d *config.Doc, c *config.Component, auth authDoc) *GatewayForm {
	urlKey, secret, ok := gatewayFor(c)
	if !ok {
		return nil
	}
	source := secretSource(d, secret)
	place, _ := secretPlace(d, secret)
	f := &GatewayForm{
		Key:    c.Key(),
		URLKey: urlKey,
		URL:    componentURL(d, c, urlKey),
		Secret: secret,
		Source: source,
		Place:  place,
		State:  gatewayElsewhere,
	}
	target, fromAuth := authSecretName(source)
	if !fromAuth {
		return f
	}
	switch auth.secretState(target) {
	case credSet:
		f.State = gatewaySet
	case credTemplate:
		f.State = gatewayTemplate
	default:
		f.State = gatewayMissing
	}
	f.Writable = f.State != gatewaySet
	return f
}

// componentURL is the address a component talks to today.
//
// The overlay's own text is the truth: it is what the file says. A
// component with no overlay yet uses the manifest's own default.
func componentURL(d *config.Doc, c *config.Component, urlKey string) string {
	path := filepath.Join(d.PluginDir("components", c.Key()), overlayFileName)
	if raw, err := os.ReadFile(path); err == nil {
		var doc map[string]any
		if err := toml.Unmarshal(raw, &doc); err == nil {
			if table, ok := doc["config"].(map[string]any); ok {
				if v, ok := table[urlKey].(string); ok {
					return v
				}
			}
		}
	}
	if v, ok := c.Config[urlKey].(string); ok {
		return v
	}
	return ""
}

// authDoc is the fleet's auth.json, kept as raw values so the keys this
// page knows nothing about survive a write untouched.
type authDoc map[string]json.RawMessage

// readAuthDoc reads the fleet's auth.json.
//
// A file that is not there is an empty document. A file that cannot be
// parsed is an error: the write path needs the whole file, and guessing
// would lose what is in it.
func readAuthDoc(dir string) (authDoc, error) {
	raw, err := os.ReadFile(filepath.Join(dir, authFileName))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return authDoc{}, nil
		}
		return nil, err
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return authDoc{}, nil
	}
	var doc authDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = authDoc{}
	}
	return doc, nil
}

// secretState says what is known about one secret's value.
func (d authDoc) secretState(name string) credentialState {
	raw, ok := d["secrets"]
	if !ok {
		return credMissing
	}
	var secrets map[string]string
	if err := json.Unmarshal(raw, &secrets); err != nil {
		return credMissing
	}
	v, ok := secrets[name]
	if !ok || strings.TrimSpace(v) == "" {
		return credMissing
	}
	if apply.IsPlaceholder(v) {
		return credTemplate
	}
	return credSet
}

// withSecret returns the auth.json text with a value set.
//
// The other keys are kept exactly as they were, so a fleet's origins and
// any key this page knows nothing about survive the write. The keys are
// written in the order JSON sorts them in, which is not the order they
// were in: a JSON object has no order of its own.
func (d authDoc) withSecret(name, value string) ([]byte, error) {
	out := make(authDoc, len(d)+1)
	for k, v := range d {
		out[k] = v
	}
	secrets := map[string]string{}
	if raw, ok := out["secrets"]; ok && len(raw) > 0 {
		if err := json.Unmarshal(raw, &secrets); err != nil {
			return nil, err
		}
	}
	secrets[name] = value
	raw, err := json.Marshal(secrets)
	if err != nil {
		return nil, err
	}
	out["secrets"] = raw
	text, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(text, '\n'), nil
}

// composeSecretTable adds a secret's table to the fleet config.
//
// The table says where the value comes from. It is only added when the
// secret is not in the file yet: a secret that is already there keeps the
// source it has.
func composeSecretTable(text, name, source string) (string, bool) {
	if secretDeclared(text, name) {
		return text, false
	}
	lines := strings.Split(text, "\n")
	block := []string{"[secrets." + name + "]", "source = " + tomlString(source)}
	out := insertTable(lines, sectionInsertAt(lines, secretHeader), block)
	return strings.Join(out, "\n"), true
}

// secretDeclared says whether the fleet config already declares a secret by
// that name.
//
// A declaration can take more than one shape: a table of its own
// ([secrets.NAME]), a key inside the [secrets] table, or a dotted key. The
// file is parsed so every shape is found. A file that does not parse falls
// back to the line scan, because a broken file must not get a second
// table either.
func secretDeclared(text, name string) bool {
	var doc struct {
		Secrets map[string]any `toml:"secrets"`
	}
	if err := toml.Unmarshal([]byte(text), &doc); err != nil {
		for _, line := range strings.Split(text, "\n") {
			if tableName(line) == "[secrets."+name+"]" {
				return true
			}
		}
		return false
	}
	_, ok := doc.Secrets[name]
	return ok
}

// secretHeader says whether a line opens a secret's own table.
func secretHeader(line string) bool {
	name := tableName(line)
	return name == "[secrets]" || strings.HasPrefix(name, "[secrets.")
}

// composeOverlayURL puts an address into a component's own config.
//
// The file's own text is edited, so its comments survive. The address goes
// under [config], which is the table the kit merges over the manifest.
func composeOverlayURL(text, urlKey, address string) string {
	lines := strings.Split(text, "\n")
	set := urlKey + " = " + tomlString(address)

	head := -1
	for i, line := range lines {
		if tableName(line) == "[config]" {
			head = i
			break
		}
	}
	if head < 0 {
		// There is no [config] table yet, so one goes at the end.
		out := lines
		for len(out) > 0 && strings.TrimSpace(out[len(out)-1]) == "" {
			out = out[:len(out)-1]
		}
		out = append(out, "", "[config]", set)
		return strings.Join(out, "\n") + "\n"
	}

	// The table ends at the next table header.
	end := len(lines)
	for i := head + 1; i < len(lines); i++ {
		if tableName(lines[i]) != "" {
			end = i
			break
		}
	}
	if idx := findKey(lines, head+1, end, urlKey); idx >= 0 {
		out := append([]string{}, lines...)
		out[idx] = set
		return strings.Join(out, "\n")
	}
	return strings.Join(insertLine(lines, head+1, set), "\n")
}

// tomlString quotes a value as a TOML basic string.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteString(`\u`)
				const hex = "0123456789ABCDEF"
				b.WriteByte('0')
				b.WriteByte('0')
				b.WriteByte(hex[(r>>4)&0xf])
				b.WriteByte(hex[r&0xf])
				continue
			}
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
