package apply

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeOrigin writes an origin.sh stub that answers the `url` verb with
// urlOut (exit code urlRC) and fails every other verb.
func fakeOrigin(t *testing.T, urlOut string, urlRC int) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "origin.sh")
	body := "#!/usr/bin/env bash\nif [ \"$1\" = url ]; then\n"
	if urlRC == 0 {
		body += "  printf '%s\\n' '" + urlOut + "'\n  exit 0\n"
	} else {
		body += "  echo 'stub: url verb failed' >&2\n  exit " + itoa(urlRC) + "\n"
	}
	body += "fi\nexit 2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func TestClientPortURL(t *testing.T) {
	mc := func(script string) *ctx { return &ctx{script: script, env: map[string]string{}} }

	// No port configured: never calls the origin.
	if got := clientPortURL(mc(fakeOrigin(t, "https://x", 0)), ""); got != "" {
		t.Fatalf("empty port: got %q", got)
	}

	// Origin answers: first line of stdout wins, whitespace trimmed.
	script := fakeOrigin(t, "https://3774-abc.instabox.tech", 0)
	if got := clientPortURL(mc(script), "3774"); got != "https://3774-abc.instabox.tech" {
		t.Fatalf("url verb: got %q", got)
	}

	// Origin without the verb (exit 2): no URL, tailscale fallback stays.
	script = fakeOrigin(t, "", 2)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("unsupported verb: got %q", got)
	}

	// Origin errors: no URL.
	script = fakeOrigin(t, "", 1)
	if got := clientPortURL(mc(script), "3774"); got != "" {
		t.Fatalf("failing verb: got %q", got)
	}
}
