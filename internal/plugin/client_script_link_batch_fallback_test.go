package plugin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestLinkBatchFallsBackWithoutFrom: a t3 with no `environment link --from`
// makes link-batch.sh fall back to link.sh per machine, which still links
// and records.
func TestLinkBatchFallsBackWithoutFrom(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	state := filepath.Join(dir, "state")
	for _, p := range []string{home, filepath.Join(state, "client-links", "t3")} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// No --from: `environment link --from -` exits 2; the single form links.
	shim := filepath.Join(bin, "t3")
	body := `#!/usr/bin/env bash
case "$1 $2" in
  "environment link")
    if [ "$3" = "--from" ]; then exit 2; fi
    echo "linked $3"
    exit 0
    ;;
  "environment list") printf '%s\n' '[{"environmentId":"env-a","label":"box-a","urls":["https://a.example"]}]'; exit 0 ;;
esac
exit 2
`
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	script, err := filepath.Abs("../../config/clients/t3/link-batch.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", "-")
	cmd.Env = append(os.Environ(),
		"PATH="+bin+":"+os.Getenv("PATH"),
		"HOME="+home,
		"STRATUM_STATE_DIR="+state,
	)
	cmd.Stdin = strings.NewReader("box-a\thttps://a.example\ttok-a\tbox-a\n")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("running link-batch.sh: %v", err)
		}
	}
	if code != 0 {
		t.Fatalf("link-batch.sh exited %d: %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "STRATUM_LINK_OK\tbox-a") {
		t.Fatalf("no OK verdict for box-a: %q", out.String())
	}
	rec, rerr := os.ReadFile(filepath.Join(state, "client-links", "t3", "box-a.json"))
	if rerr != nil {
		t.Fatalf("box-a record: %v", rerr)
	}
	if !strings.Contains(string(rec), "env-a") {
		t.Fatalf("box-a record: %q", rec)
	}
}
