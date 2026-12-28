package webui

// What to say about the credentials an origin needs.
//
// An origin's credential is read from auth.json, under
// origins.<instance>.<key>. The key name comes from the origin plugin's
// manifest. This file reads that file to learn whether the value is there.
// The value itself never leaves this package: it is not put on the page and
// it is not written to the log.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/apply"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// credentialState is what is known about one credential value.
type credentialState string

const (
	// credSet means a real value is there.
	credSet credentialState = "set"
	// credMissing means auth.json is there, but has no value for the key.
	credMissing credentialState = "missing"
	// credTemplate means the value is still the template placeholder.
	credTemplate credentialState = "template"
	// credNoFile means there is no auth.json at all.
	credNoFile credentialState = "no_file"
)

// authFile is the part of auth.json the surface needs: the credentials of
// each origin instance, keyed by instance and then by key.
type authFile struct {
	Origins map[string]map[string]json.RawMessage `json:"origins"`
}

// loadAuthFile reads auth.json from the fleet directory. A file that is not
// there is not an error: it means the fleet has no credentials at all.
func loadAuthFile(dir string) (*authFile, error) {
	data, err := os.ReadFile(filepath.Join(dir, "auth.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var f authFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// originConfig finds the fleet config's entry for one origin instance. A
// machine can name its origin "instabox/work" while the config keys it
// "work", so both spellings are tried.
func originConfig(d *config.Doc, instance string) (config.Origin, bool) {
	if d == nil || d.Config == nil || instance == "" {
		return config.Origin{}, false
	}
	if o, ok := d.Config.Origins[instance]; ok {
		return o, true
	}
	if i := strings.LastIndex(instance, "/"); i >= 0 {
		if o, ok := d.Config.Origins[instance[i+1:]]; ok {
			return o, true
		}
	}
	return config.Origin{}, false
}

// originPlugin finds the plugin manifest for one origin instance.
func originPlugin(d *config.Doc, instance string) *config.OriginPlugin {
	if d == nil {
		return nil
	}
	origin, ok := originConfig(d, instance)
	if !ok {
		return nil
	}
	return d.Origins[origin.Type]
}

// originCredentialKeys are the credential keys one origin instance needs. An
// origin whose plugin declares no keys needs no credential.
func originCredentialKeys(d *config.Doc, instance string) []string {
	plugin := originPlugin(d, instance)
	if plugin == nil || plugin.Auth == nil {
		return nil
	}
	return plugin.Auth.Keys
}

// machineOrigin names the origin instance one machine lives on.
func machineOrigin(d *config.Doc, machine string) string {
	if d == nil || d.Config == nil {
		return ""
	}
	m, ok := d.Config.Machines[machine]
	if !ok || m.Origin == nil {
		return ""
	}
	return *m.Origin
}

// readAuthFile reads auth.json from the fleet directory. It is a variable
// so that the test can count how many times the file is read.
var readAuthFile = loadAuthFile

// originCredentialState says what is known about one credential value.
// The auth file is read by the caller and passed in, so an origin that
// needs several keys does not read and parse the file again for each key.
func originCredentialState(f *authFile, instance, key string) credentialState {
	if f == nil {
		return credNoFile
	}
	raw, ok := f.Origins[instance][key]
	if !ok {
		return credMissing
	}
	val, ok := rawText(raw)
	if !ok || strings.TrimSpace(val) == "" {
		return credMissing
	}
	if apply.IsPlaceholder(val) {
		return credTemplate
	}
	return credSet
}

// rawText reads one JSON value as text. A value that is not a string counts
// as missing, the same way the CLI treats it.
func rawText(raw json.RawMessage) (string, bool) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	return s, true
}

// originCredentialHint says what to do about an origin's credential, in
// plain words. It returns an empty string when there is nothing to say:
// either the origin needs no credential, or every value it needs is there.
func originCredentialHint(d *config.Doc, instance string) string {
	keys := originCredentialKeys(d, instance)
	if len(keys) == 0 {
		return ""
	}
	plugin := originPlugin(d, instance)
	// The auth file is read once here, not once for each key.
	var f *authFile
	if d != nil {
		loaded, err := readAuthFile(d.Dir)
		if err == nil {
			f = loaded
		}
	}
	noFile := false
	var missing, template []string
	for _, key := range keys {
		switch originCredentialState(f, instance, key) {
		case credNoFile:
			noFile = true
		case credMissing:
			missing = append(missing, key)
		case credTemplate:
			template = append(template, key)
		}
	}
	dir := ""
	if d != nil {
		dir = d.Dir
	}
	switch {
	case noFile:
		return "This fleet has no auth.json file, so the origin " + originName(instance) +
			" has no credential. Create " + filepath.Join(dir, "auth.json") +
			" and put " + valueWords(keys) + " in it, under " +
			credentialPaths(instance, keys) + "." + loginHint(plugin)
	case len(missing) > 0:
		return "The origin " + originName(instance) + " needs " + valueWords(missing) +
			". It goes in the auth.json file in " + dir + ", under " +
			credentialPaths(instance, missing) + "." + loginHint(plugin)
	case len(template) > 0:
		return "The origin " + originName(instance) + " still has the template placeholder for " +
			listNames(template) + ", not a real value. Replace " + valueWords(template) +
			" in the auth.json file in " + dir + ", under " +
			credentialPaths(instance, template) + "."
	}
	return ""
}

// credentialTail adds the credential sentence to a message, when there is
// one to add.
func credentialTail(d *config.Doc, instance string) string {
	hint := originCredentialHint(d, instance)
	if hint == "" {
		return ""
	}
	return " " + hint
}

// credentialPaths names where the values go, the way the operator writes
// them in auth.json.
func credentialPaths(instance string, keys []string) string {
	paths := make([]string, 0, len(keys))
	for _, k := range keys {
		paths = append(paths, "origins."+instance+"."+k)
	}
	return listNames(paths)
}

// valueWords says how many values there are and what they are called.
func valueWords(keys []string) string {
	if len(keys) == 1 {
		return "the value " + keys[0]
	}
	return "the values " + listNames(keys)
}

// loginHint says how to get the value, when the plugin says how.
func loginHint(plugin *config.OriginPlugin) string {
	if plugin == nil || plugin.Auth == nil || plugin.Auth.Login == "" {
		return ""
	}
	return " Get the value with: " + plugin.Auth.Login + "."
}
