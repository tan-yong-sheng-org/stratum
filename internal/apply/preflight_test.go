package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// preflightDoc builds a minimal Doc with one origin plugin that declares an
// auth key, plus an auth.json whose contents the test controls.
func preflightDoc(t *testing.T, authJSON string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	if authJSON != "" {
		if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(authJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	originType := "fake"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{
				"work": {Type: originType},
			},
			Secrets: map[string]config.Secret{
				"gh": {Source: "auth.json://secrets.gh"},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			originType: {
				Name: originType,
				Auth: &config.Auth{Keys: []string{"api_key"}},
			},
		},
	}
}

func TestPreflightPassesWhenEverythingResolves(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"x"},"origins":{"work":{"api_key":"k"}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"GH_TOKEN": "gh"}}
	if err := preflight(d, "box", m, nil); err != nil {
		t.Fatalf("preflight = %v, want nil", err)
	}
}

func TestPreflightCatchesMissingSecretBeforeOrigin(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{},"origins":{"work":{"api_key":"k"}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"GH_TOKEN": "gh"}}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want an error for the missing secret")
	}
	if !strings.Contains(err.Error(), "secret_env GH_TOKEN") {
		t.Errorf("error does not name the secret_env entry: %v", err)
	}
	// The origin credential is present, so it must NOT be blamed.
	if strings.Contains(err.Error(), "origin work") {
		t.Errorf("error blames the origin, which has its key: %v", err)
	}
}

func TestPreflightCatchesMissingOriginCredential(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"x"},"origins":{"work":{}}}`)
	m := config.Machine{Origin: strPtr("work")}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want an error for the missing origin key")
	}
	if !strings.Contains(err.Error(), "api_key") {
		t.Errorf("error does not name the missing key: %v", err)
	}
}

// TestPreflightPointsAtTheSignupURL covers the case where the origin
// declares where to get credentials: the error must name that page, so the
// operator does not have to guess.
func TestPreflightPointsAtTheSignupURL(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"x"},"origins":{"work":{}}}`)
	d.Origins["fake"].Auth.SignupURL = "https://example.invalid/signup"
	m := config.Machine{Origin: strPtr("work")}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want an error for the missing origin key")
	}
	if !strings.Contains(err.Error(), "https://example.invalid/signup") {
		t.Errorf("error does not name the signup URL: %v", err)
	}
}

func TestPreflightIgnoresSshMachine(t *testing.T) {
	// An ssh/address machine has no origin plugin credentials to check.
	d := preflightDoc(t, `{}`)
	m := config.Machine{} // no Origin
	if err := preflight(d, "box", m, nil); err != nil {
		t.Fatalf("preflight = %v, want nil for an ssh machine", err)
	}
}

func TestPreflightReportsEveryProblem(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{},"origins":{"work":{}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"A": "gh", "B": "gh"}}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want errors")
	}
	// One missing registry entry may be reported once, but the origin problem
	// must be there too: preflight collects rather than stopping at the first.
	if !strings.Contains(err.Error(), "api_key") {
		t.Errorf("error does not include the origin problem: %v", err)
	}
}

func strPtr(s string) *string { return &s }

func TestPreflightRejectsPlaceholderSecret(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"REPLACE_ME"},"origins":{"work":{"api_key":"k"}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"GH_TOKEN": "gh"}}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want an error for the placeholder secret")
	}
	if !strings.Contains(err.Error(), "placeholder") {
		t.Errorf("error does not mention the placeholder: %v", err)
	}
	// The message must name the config dir, so the operator can tell a
	// committed template from a deployed config.
	if !strings.Contains(err.Error(), d.Dir) {
		t.Errorf("error does not name the config dir: %v", err)
	}
}

func TestPreflightRejectsPlaceholderOriginCredential(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"x"},"origins":{"work":{"api_key":"REPLACE_ME"}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"GH_TOKEN": "gh"}}
	err := preflight(d, "box", m, nil)
	if err == nil {
		t.Fatal("preflight = nil, want an error for the placeholder origin credential")
	}
	if !strings.Contains(err.Error(), "placeholder") {
		t.Errorf("error does not mention the placeholder: %v", err)
	}
	if !strings.Contains(err.Error(), "api_key") {
		t.Errorf("error does not name the credential key: %v", err)
	}
}

func TestPreflightAcceptsRealOriginCredential(t *testing.T) {
	d := preflightDoc(t, `{"secrets":{"gh":"x"},"origins":{"work":{"api_key":"ibk_abc123"}}}`)
	m := config.Machine{Origin: strPtr("work"), SecretEnv: map[string]string{"GH_TOKEN": "gh"}}
	if err := preflight(d, "box", m, nil); err != nil {
		t.Fatalf("preflight = %v, want nil for a real credential", err)
	}
}
