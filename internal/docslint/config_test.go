package docslint

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestAuthTemplateMatchesThePluginDeclarations keeps config/auth.example.json
// in step with the origin plugins.
//
// The template is the first file an operator copies, so a field in it that
// no plugin reads is a value nobody uses, and a credential a plugin
// declares but the template omits is a field preflight then demands from a
// hand-written auth.json.
func TestAuthTemplateMatchesThePluginDeclarations(t *testing.T) {
	root := repoRoot(t)
	doc := loadRepoConfig(t, root)

	var tmpl struct {
		Origins map[string]map[string]any `json:"origins"`
	}
	raw := readRepoFile(t, "config/auth.example.json")
	if err := json.Unmarshal([]byte(raw), &tmpl); err != nil {
		t.Fatalf("parse config/auth.example.json: %v", err)
	}

	for _, name := range sortedOriginNames(tmpl.Origins) {
		creds := tmpl.Origins[name]
		inst, ok := doc.Config.Origins[name]
		if !ok {
			t.Errorf("config/auth.example.json names origin %q, which config.toml does not declare", name)
			continue
		}
		plugin := doc.Origins[inst.Type]
		if plugin == nil {
			t.Errorf("origin %q has unknown plugin type %q", name, inst.Type)
			continue
		}
		var declared []string
		if plugin.Auth != nil {
			declared = plugin.Auth.Keys
		}
		read := setOf(declared)
		for _, key := range sortedCredentialNames(creds) {
			if !read[key] {
				t.Errorf("config/auth.example.json: origins.%s.%s is not a credential the %s plugin reads (it reads %v)", name, key, inst.Type, declared)
			}
		}
		for _, key := range declared {
			if _, ok := creds[key]; !ok {
				t.Errorf("config/auth.example.json: origins.%s has no %s, which the %s plugin reads", name, key, inst.Type)
			}
		}
	}
}

// TestAuthKeysDoNotReuseInstanceFields keeps the plugin credential names
// clear of the names config.toml already owns.
//
// The instance fields are the structure of an origin instance: they are set
// in config.toml and reach the adapter as STRATUM_ORIGIN_<KEY>. A plugin
// that declares one of them as a credential asks for a value in auth.json
// that the kit reads from config.toml instead, so the operator fills in the
// same field twice.
func TestAuthKeysDoNotReuseInstanceFields(t *testing.T) {
	doc := loadRepoConfig(t, repoRoot(t))
	reserved := originFieldNames()
	for _, name := range sortedPluginNames(doc.Origins) {
		plugin := doc.Origins[name]
		if plugin == nil || plugin.Auth == nil {
			continue
		}
		for _, key := range plugin.Auth.Keys {
			if reserved[key] {
				t.Errorf("the %s plugin reads %q as a credential, but config.toml owns that name for an origin instance", name, key)
			}
		}
	}
}

// loadRepoConfig loads the repo's own config directory with the kit and
// user plugin homes pinned, so the check sees the shipped plugins and not
// whatever the machine running it has installed.
func loadRepoConfig(t *testing.T, root string) *config.Doc {
	t.Helper()
	dir := filepath.Join(root, "config")
	t.Setenv("STRATUM_KIT_DIR", dir)
	t.Setenv("STRATUM_USER_HOME", t.TempDir())
	doc, err := config.Load(dir)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	return doc
}

// originFieldNames returns the names config.toml owns for an origin
// instance: the scalar fields of config.Origin.
func originFieldNames() map[string]bool {
	out := map[string]bool{}
	typ := reflect.TypeOf(config.Origin{})
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if f.Type.Kind() != reflect.String {
			continue
		}
		if tag := f.Tag.Get("toml"); tag != "" && tag != "-" {
			out[tag] = true
		}
	}
	return out
}

// sortedOriginNames returns the origin instance names of the template in a
// stable order.
func sortedOriginNames(m map[string]map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortedCredentialNames returns the credential names of one template
// instance in a stable order.
func sortedCredentialNames(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortedPluginNames returns the plugin names in a stable order.
func sortedPluginNames(m map[string]*config.OriginPlugin) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
