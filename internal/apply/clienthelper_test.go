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
