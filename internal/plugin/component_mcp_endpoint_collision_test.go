package plugin

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Two labels can slug to the same server-name base: "Box A" and "Box-A"
// both become "box-a". The suffix then has to come from the environment's
// identity, not its position in the list, because a reorder of `t3
// environment list` would otherwise swap which environment owns which
// name.
//
// The test asserts both halves: the colliding names carry an id-derived
// suffix, and the same environment keeps the same name when the list
// comes back in the other order. It lives in its own file so the
// endpoint test file stays under the file-size gate.

func TestMCPEndpointKeepsCollidingNamesWithTheirOwnEnvironment(t *testing.T) {
	f := newMCPFixture(t)
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required by the component")
	}

	// One server per environment id, so each address confirms the
	// environment it belongs to.
	newServer := func(eid string) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/.well-known/t3/environment" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"environmentId":"` + eid + `"}`))
		}))
	}
	first := newServer("env-aaaaaa")
	defer first.Close()
	second := newServer("env-bbbbbb")
	defer second.Close()

	forward := `[{"environmentId":"env-aaaaaa","label":"Box A","urls":["` + first.URL + `"]},` +
		`{"environmentId":"env-bbbbbb","label":"Box-A","urls":["` + second.URL + `"]}]`
	reverse := `[{"environmentId":"env-bbbbbb","label":"Box-A","urls":["` + second.URL + `"]},` +
		`{"environmentId":"env-aaaaaa","label":"Box A","urls":["` + first.URL + `"]}]`

	// The name the environment got: the address identifies it, so the
	// map's iteration order does not matter.
	nameOf := func(t *testing.T, cli string, eid string) string {
		t.Helper()
		want := map[string]string{"env-aaaaaa": first.URL + "/mcp", "env-bbbbbb": second.URL + "/mcp"}[eid]
		for name, url := range f.servers(t, cli) {
			if url == want {
				return name
			}
		}
		t.Fatalf("%s registered no address for %s", cli, eid)
		return ""
	}

	if err := os.WriteFile(f.envs, []byte(forward), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err := f.run(t, "install", map[string]string{"SERVER_NAME": "t3"})
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	firstNames := map[string]string{}
	otherNames := map[string]string{}
	for _, cli := range []string{"pi", "codex"} {
		got := f.servers(t, cli)
		if len(got) != 2 {
			t.Fatalf("%s servers = %v, want both colliding environments", cli, got)
		}
		for name := range got {
			if !strings.HasPrefix(name, "t3-box-a") {
				t.Errorf("%s registered %q, want a name built from the label", cli, name)
			}
		}
		firstNames[cli] = nameOf(t, cli, "env-aaaaaa")
		otherNames[cli] = nameOf(t, cli, "env-bbbbbb")
	}
	if firstNames["pi"] == otherNames["pi"] {
		t.Fatal("the two colliding environments were registered under the same name")
	}

	// The same list, the other way round: each environment must keep the
	// name it had.
	if err := os.WriteFile(f.envs, []byte(reverse), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err = f.run(t, "install", map[string]string{"SERVER_NAME": "t3"})
	if err != nil {
		t.Fatalf("the second install failed: %v\n%s", err, out)
	}
	for _, cli := range []string{"pi", "codex"} {
		// The count is asserted before the names: a leftover entry
		// pointing at the same address would otherwise hide behind
		// the name lookup, which takes the first match.
		if got := f.servers(t, cli); len(got) != 2 {
			t.Fatalf("%s servers = %v after the list order changed, want both colliding environments", cli, got)
		}
		if got := nameOf(t, cli, "env-aaaaaa"); got != firstNames[cli] {
			t.Errorf("%s renamed %s to %s when the list order changed", cli, firstNames[cli], got)
		}
		if got := nameOf(t, cli, "env-bbbbbb"); got != otherNames[cli] {
			t.Errorf("%s renamed %s to %s when the list order changed", cli, otherNames[cli], got)
		}
	}
}
