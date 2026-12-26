package webui

// The gateway form.
//
// One save writes three places: the address into the provider's own
// config, the secret's name into the fleet's secrets table, and the value
// into the fleet's auth.json.
//
// The checks below are the promises the form makes. The value never comes
// back. A change that does not pass leaves the fleet as it was. An edit
// made somewhere else survives.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gatewayValue is the value the checks below type in. It is a fake, and
// no check lets it out of auth.json.
const gatewayValue = "gw-test-4f2c9b"

// gatewayFiles reads the three files a gateway save can change.
//
// A file that is not there reads as an empty string, so a file the save
// never creates and a file the save never touched look the same.
func gatewayFiles(t *testing.T, dir, kit string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for name, path := range map[string]string{
		"fleet":   filepath.Join(dir, "config.toml"),
		"overlay": overlayPath(kit, "magpie"),
		"auth":    filepath.Join(dir, "auth.json"),
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				out[name] = ""
				continue
			}
			t.Fatal(err)
		}
		out[name] = string(raw)
	}
	return out
}

// gatewayUnchanged says that nothing moved.
func gatewayUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	for _, name := range []string{"fleet", "overlay", "auth"} {
		if before[name] != after[name] {
			t.Errorf("the %s file changed:\nbefore:\n%s\nafter:\n%s", name, before[name], after[name])
		}
	}
}

// dropTable removes a table and the lines under it from a config text.
func dropTable(text, header string) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	skip := false
	for _, line := range lines {
		if name := tableName(line); name != "" {
			skip = name == header
		}
		if skip {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// TestGatewaySetWritesTheThreePlaces pins that one save lands in all
// three places: the address in the provider's own config, the secret's
// name in the fleet's secrets table, and the value in auth.json.
func TestGatewaySetWritesTheThreePlaces(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}

	files := gatewayFiles(t, dir, kit)

	// The address goes into the provider's own config, and that file's
	// own comments survive.
	if !strings.Contains(files["overlay"], `gateway_url = "http://127.0.0.1:4321"`) {
		t.Errorf("the address did not land in the provider's own config:\n%s", files["overlay"])
	}
	if !strings.Contains(files["overlay"], "# Your values for the magpie service.") {
		t.Errorf("the comments in the provider's own config did not survive:\n%s", files["overlay"])
	}

	// The value goes into auth.json and nowhere else.
	if !strings.Contains(files["auth"], gatewayValue) {
		t.Errorf("the value did not land in auth.json:\n%s", files["auth"])
	}
	if strings.Contains(files["overlay"], gatewayValue) {
		t.Errorf("the value landed in the provider's own config:\n%s", files["overlay"])
	}
	if strings.Contains(files["fleet"], gatewayValue) {
		t.Errorf("the value landed in the fleet config:\n%s", files["fleet"])
	}

	// The fleet's own secrets table keeps the key's name and says where
	// the value comes from.
	if !strings.Contains(files["fleet"], "[secrets.gateway-key]") {
		t.Errorf("the fleet's secrets table lost the key's name:\n%s", files["fleet"])
	}
	if !strings.Contains(files["fleet"], `source = "auth.json://secrets.gateway-key"`) {
		t.Errorf("the fleet's secrets table lost the source:\n%s", files["fleet"])
	}

	// auth.json is not readable by anyone else.
	info, err := os.Stat(filepath.Join(dir, "auth.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("auth.json mode: got %v, want 0600", info.Mode().Perm())
	}
}

// TestGatewayValueNeverComesBack pins that the value the operator typed
// is never sent back: not in the answer to the save, and not in the
// pages that are read afterwards.
func TestGatewayValueNeverComesBack(t *testing.T) {
	ts, token, _, _ := newOverlayTest(t)

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}
	if strings.Contains(string(out), gatewayValue) {
		t.Errorf("the answer to the save carries the value back:\n%s", out)
	}

	for _, path := range []string{"/api/apps", "/api/home", "/api/config"} {
		resp := get(t, ts, path, map[string]string{"Authorization": "Bearer " + token})
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(body), gatewayValue) {
			t.Errorf("%s carries the value back:\n%s", path, body)
		}
	}
}

// TestGatewayRefusesAnAddressThatIsNotAnAddress pins that an address the
// provider cannot talk to is refused, and that nothing is written.
func TestGatewayRefusesAnAddressThatIsNotAnAddress(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)
	before := gatewayFiles(t, dir, kit)

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "not-an-address", "value": gatewayValue})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("POST the gateway: got %d, want 422 (%s)", code, out)
	}
	if strings.Contains(string(out), gatewayValue) {
		t.Errorf("the refusal carries the value back:\n%s", out)
	}
	gatewayUnchanged(t, before, gatewayFiles(t, dir, kit))
}

// TestGatewayRefusesWhenAValueIsAlreadyThere pins that a value that is
// already in place is never replaced, and that the refusal leaves the
// three files as they were.
func TestGatewayRefusesWhenAValueIsAlreadyThere(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)
	if err := os.WriteFile(filepath.Join(dir, "auth.json"),
		[]byte(`{"secrets":{"gateway-key":"already-there"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	before := gatewayFiles(t, dir, kit)

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusConflict {
		t.Fatalf("POST the gateway: got %d, want 409 (%s)", code, out)
	}
	if strings.Contains(string(out), gatewayValue) {
		t.Errorf("the refusal carries the value back:\n%s", out)
	}
	gatewayUnchanged(t, before, gatewayFiles(t, dir, kit))
}

// TestGatewayAddsTheSecretTableWhenItIsMissing pins that a fleet whose
// secrets table has no entry for the key gains one, and that the tables
// that were already there are kept.
func TestGatewayAddsTheSecretTableWhenItIsMissing(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)

	path := filepath.Join(dir, "config.toml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := dropTable(string(raw), "[secrets.gateway-key]")
	if trimmed == string(raw) {
		t.Fatalf("the fixture has no secrets table to drop")
	}
	if err := os.WriteFile(path, []byte(trimmed), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}

	files := gatewayFiles(t, dir, kit)
	if !strings.Contains(files["fleet"], "[secrets.gateway-key]") {
		t.Errorf("the fleet's secrets table did not gain the key's name:\n%s", files["fleet"])
	}
	if !strings.Contains(files["fleet"], `source = "auth.json://secrets.gateway-key"`) {
		t.Errorf("the fleet's secrets table did not gain the source:\n%s", files["fleet"])
	}
	if !strings.Contains(files["fleet"], "[secrets.hub-key]") {
		t.Errorf("the fleet's other secrets tables did not survive:\n%s", files["fleet"])
	}
}

// TestGatewayKeepsAnEditMadeElsewhere pins that a save does not throw
// away work someone else did while the operator was on the page.
//
// The form carries no hash of the file it was shown, so the text it
// writes is the file's own text as it is at the time of the save, with
// the one key the operator changed.
func TestGatewayKeepsAnEditMadeElsewhere(t *testing.T) {
	ts, token, dir, kit := newOverlayTest(t)

	// Someone else adds a note to the provider's own config.
	path := overlayPath(kit, "magpie")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# a note from someone else\n"+string(raw)), 0o644); err != nil {
		t.Fatal(err)
	}

	// And someone else adds a note to the fleet config, and takes the
	// key's table out so the save has to write that file.
	fleet := filepath.Join(dir, "config.toml")
	fleetRaw, err := os.ReadFile(fleet)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := dropTable(string(fleetRaw), "[secrets.gateway-key]")
	if trimmed == string(fleetRaw) {
		t.Fatalf("the fixture has no secrets table to drop")
	}
	if err := os.WriteFile(fleet, []byte(trimmed+"\n# a note from someone else\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}

	files := gatewayFiles(t, dir, kit)
	if !strings.Contains(files["overlay"], "# a note from someone else") {
		t.Errorf("the note in the provider's own config did not survive:\n%s", files["overlay"])
	}
	if !strings.Contains(files["overlay"], `gateway_url = "http://127.0.0.1:4321"`) {
		t.Errorf("the address did not land:\n%s", files["overlay"])
	}
	if !strings.Contains(files["fleet"], "# a note from someone else") {
		t.Errorf("the note in the fleet config did not survive:\n%s", files["fleet"])
	}
	if !strings.Contains(files["fleet"], "[secrets.gateway-key]") {
		t.Errorf("the fleet's secrets table did not gain the key's name:\n%s", files["fleet"])
	}
}

// TestGatewayCreatesTheProviderConfigWhenThereIsNone pins that a
// provider with no config of its own gets one, with the address in it.
func TestGatewayCreatesTheProviderConfigWhenThereIsNone(t *testing.T) {
	ts, token, _, kit := newOverlayTest(t)

	path := overlayPath(kit, "magpie-hub-provider")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("the fixture already has a config for this provider")
	}

	code, out := postJSON(t, ts, token, "/api/components/magpie-hub-provider/gateway",
		map[string]string{"url": "http://127.0.0.1:5555"})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `gateway_url = "http://127.0.0.1:5555"`) {
		t.Errorf("the address did not land in the new config:\n%s", raw)
	}
	if !strings.Contains(string(raw), "[config]") {
		t.Errorf("the new config has no table for the values:\n%s", raw)
	}
}

// TestGatewayFormShowsWhereTheValueComesFrom pins that the page is told
// what is known about the value, and never the value itself.
func TestGatewayFormShowsWhereTheValueComesFrom(t *testing.T) {
	ts, token, _, _ := newOverlayTest(t)

	form := gatewayFormInApps(t, ts, token, "magpie")
	if form == nil {
		t.Fatalf("the magpie app has no gateway form")
	}
	if form.State != gatewayMissing {
		t.Errorf("state before the save: got %q, want %q", form.State, gatewayMissing)
	}
	if !form.Writable {
		t.Errorf("writable before the save: got false, want true")
	}
	if form.Source != "auth.json://secrets.gateway-key" {
		t.Errorf("source: got %q, want %q", form.Source, "auth.json://secrets.gateway-key")
	}
	if form.Place == "" {
		t.Errorf("place: got an empty string, want the place the value comes from")
	}

	// A component with no gateway of its own gets no form.
	if other := gatewayFormInApps(t, ts, token, "tailscale"); other != nil {
		t.Errorf("the tailscale app was given a gateway form: %+v", other)
	}

	// After the save the value is there, and the form says so and stops
	// offering to take one.
	code, out := postJSON(t, ts, token, "/api/components/magpie/gateway",
		map[string]string{"url": "http://127.0.0.1:4321", "value": gatewayValue})
	if code != http.StatusOK {
		t.Fatalf("POST the gateway: got %d, want 200 (%s)", code, out)
	}
	after := gatewayFormInApps(t, ts, token, "magpie")
	if after == nil {
		t.Fatalf("the magpie app has no gateway form after the save")
	}
	if after.State != gatewaySet {
		t.Errorf("state after the save: got %q, want %q", after.State, gatewaySet)
	}
	if after.Writable {
		t.Errorf("writable after the save: got true, want false")
	}
}

// gatewayFormInApps reads one app's gateway form the way the page is
// handed it.
func gatewayFormInApps(t *testing.T, ts *httptest.Server, token, key string) *GatewayForm {
	t.Helper()
	resp := get(t, ts, "/api/apps", map[string]string{"Authorization": "Bearer " + token})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/apps: got %d, want 200", resp.StatusCode)
	}
	var payload AppsPayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	for _, app := range payload.Apps {
		if app.Key == key {
			return app.Gateway
		}
	}
	return nil
}
