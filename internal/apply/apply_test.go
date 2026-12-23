package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

func TestEnvKey(t *testing.T) {
	cases := map[string]string{
		"api_key":      "API_KEY",
		"auto_suspend": "AUTO_SUSPEND",
		"gateway-url":  "GATEWAY_URL",
		"daemon_flags": "DAEMON_FLAGS",
		"template":     "TEMPLATE",
		"GH_TOKEN":     "GH_TOKEN",
	}
	for in, want := range cases {
		if got := envKey(in); got != want {
			t.Errorf("envKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnvValue(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{[]any{}, ""},
		{[]any{"--accept-dns=false"}, "--accept-dns=false"},
		{[]any{"a", "b"}, "a,b"},
		{false, "false"},
		{int64(4), "4"},
		{"x", "x"},
		// A list of plain scalars stays comma-separated.
		{[]any{"pi", "claudeAgent"}, "pi,claudeAgent"},
		// A list carrying a table has no comma form; it is JSON.
		{[]any{"pi", map[string]any{"driver": "claudeAgent"}}, `["pi",{"driver":"claudeAgent"}]`},
		// A table has no flat form either; it is JSON.
		{map[string]any{"defaultModelSelection": map[string]any{"model": "gpt-5"}},
			`{"defaultModelSelection":{"model":"gpt-5"}}`},
	}
	for _, c := range cases {
		if got := envValue(c.in); got != c.want {
			t.Errorf("envValue(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("simple"); got != "'simple'" {
		t.Errorf("shellQuote simple = %q", got)
	}
	if got := shellQuote("it's"); got != `'it'\''s'` {
		t.Errorf("shellQuote quote = %q", got)
	}
}

func TestComponentConfigMergeOrder(t *testing.T) {
	dir := t.TempDir()
	compDir := filepath.Join(dir, "components", "magpie")
	if err := os.MkdirAll(compDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Service-level config.toml overrides the manifest [config].
	if err := os.WriteFile(filepath.Join(compDir, "config.toml"),
		[]byte("[config]\ngateway_url = \"http://svc\"\ndaemon_flags = \"--svc\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &config.Component{
		Name:       "magpie",
		Config:     map[string]any{"gateway_url": "http://manifest", "daemon": true},
		PerMachine: []string{"daemon", "daemon_flags"},
	}
	d := &config.Doc{Dir: dir, Components: map[string]*config.Component{"magpie": c}}
	m := config.Machine{Overrides: map[string]map[string]any{
		"magpie": {"daemon": false},
	}}

	got, err := componentConfig(d, m, c)
	if err != nil {
		t.Fatal(err)
	}
	if got["gateway_url"] != "http://svc" {
		t.Errorf("gateway_url = %v, want service overlay to win", got["gateway_url"])
	}
	if got["daemon"] != false {
		t.Errorf("daemon = %v, want machine override false", got["daemon"])
	}
	if got["daemon_flags"] != "--svc" {
		t.Errorf("daemon_flags = %v, want service overlay", got["daemon_flags"])
	}
}

func TestComponentConfigIgnoresNonPerMachineOverride(t *testing.T) {
	dir := t.TempDir()
	c := &config.Component{
		Name:       "pi",
		Config:     map[string]any{"package": "@earendil-works/pi-coding-agent"},
		PerMachine: []string{"package_manager"},
	}
	d := &config.Doc{Dir: dir, Components: map[string]*config.Component{"pi": c}}
	m := config.Machine{Overrides: map[string]map[string]any{
		"pi": {"package": "evil", "package_manager": "bun"},
	}}
	got, err := componentConfig(d, m, c)
	if err != nil {
		t.Fatal(err)
	}
	if got["package"] != "@earendil-works/pi-coding-agent" {
		t.Errorf("package = %v, want manifest value (override ignored)", got["package"])
	}
	if got["package_manager"] != "bun" {
		t.Errorf("package_manager = %v, want override", got["package_manager"])
	}
}

func TestBuildRemoteScript(t *testing.T) {
	c := &config.Component{Name: "pi", Install: "install.sh", InstallVersion: "1.2.3"}
	got := buildRemoteScript("/tmp/stratum-abc/components/pi", c, "/tmp/stratum-abc/secrets")
	for _, want := range []string{
		"export PATH=\"$HOME/.local/bin:$HOME/.bun/bin:$HOME/.magpie/bin:$PATH\"",
		"cd '/tmp/stratum-abc/components/pi'",
		". '/tmp/stratum-abc/secrets/exec.env'",
		"bash 'install.sh' '1.2.3'",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("remote script missing %q:\n%s", want, got)
		}
	}
}

func TestResolveSecretAuthJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "auth.json"),
		[]byte(`{"secrets":{"github-token":"ghp_secret"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{Secrets: map[string]config.Secret{
			"github-token": {}, // empty source -> auth.json://secrets.github-token
		}},
	}
	got, err := resolveSecret(d, "github-token")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ghp_secret" {
		t.Errorf("resolveSecret = %q", got)
	}
}

func TestResolveSecretUnknown(t *testing.T) {
	d := &config.Doc{Dir: t.TempDir(), Config: &config.Config{Secrets: map[string]config.Secret{}}}
	if _, err := resolveSecret(d, "nope"); err == nil {
		t.Error("expected error for unknown secret")
	}
}
