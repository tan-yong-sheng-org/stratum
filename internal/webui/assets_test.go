package webui

// The page draws itself from the files in assets/. A file that the page names
// and the surface does not serve is a 404 in the browser, and a file that is
// served with the wrong type is refused by the browser. Both look like a
// broken page, so the checks below pin them.

import (
	"net/http"
	"regexp"
	"testing"
)

// assetRef finds the stylesheets and scripts the page names.
var assetRef = regexp.MustCompile(`(?:href|src)="([^"]+\.(?:css|js))"`)

// TestEveryAssetThePageAsksForIsServed checks that every stylesheet and
// script the page names is served and is in the embed.
func TestEveryAssetThePageAsksForIsServed(t *testing.T) {
	page, err := assetFS.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{}
	for _, name := range assetNames {
		served[name] = true
	}
	refs := assetRef.FindAllStringSubmatch(string(page), -1)
	if len(refs) == 0 {
		t.Fatal("the page names no stylesheets and no scripts")
	}
	for _, m := range refs {
		name := m[1]
		if !served[name] {
			t.Errorf("the page asks for %s and the surface does not serve it", name)
			continue
		}
		if _, err := assetFS.ReadFile("assets/" + name); err != nil {
			t.Errorf("the page asks for %s and it is not in the embed: %v", name, err)
		}
	}
}

// TestTheServedAssetsHaveTheirContentType checks that a stylesheet and a
// script come back with the type the browser expects.
func TestTheServedAssetsHaveTheirContentType(t *testing.T) {
	_, ts, token := newTest(t)
	for _, tc := range []struct{ name, want string }{
		{"app.css", "text/css; charset=utf-8"},
		{"app.js", "text/javascript; charset=utf-8"},
	} {
		resp := get(t, ts, "/"+tc.name, map[string]string{"Authorization": "Bearer " + token})
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: got %d, want 200", tc.name, resp.StatusCode)
			continue
		}
		if got := resp.Header.Get("Content-Type"); got != tc.want {
			t.Errorf("%s: content type %q, want %q", tc.name, got, tc.want)
		}
	}
}
