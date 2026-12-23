package plugin

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// linkBatchFixture runs the real link-batch.sh against a fake t3 CLI whose
// `environment link --from -` answers one result per pairing line.
type linkBatchFixture struct {
	dir   string
	home  string
	state string
	bin   string
}

func newLinkBatchFixture(t *testing.T, listOutput, failURL string) *linkBatchFixture {
	t.Helper()
	f := &linkBatchFixture{dir: t.TempDir()}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(f.state, "client-links", "t3"), 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	// failURL is the one pairing line the fake CLI refuses; empty fails none.
	shim := filepath.Join(bin, "t3")
	body := `#!/usr/bin/env bash
case "$1 $2" in
  "environment link")
    failed=0
    while IFS= read -r line; do
      [ -n "$line" ] || continue
      url="${line%% *}"
      if [ "$url" = "` + failURL + `" ]; then
        echo "$url: unreachable: $url did not answer."
        failed=1
      else
        echo "$url: linked test (env) with full-access access"
      fi
    done
    echo ""
    if [ "$failed" = 0 ]; then echo "2 of 2 linked."; exit 0; else echo "1 of 2 linked."; exit 1; fi
    ;;
  "environment list") printf '%s\n' '` + listOutput + `'; exit 0 ;;
esac
exit 2
`
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// run executes link-batch.sh with the given tab-separated batch lines on
// stdin (the `-` form the kit uses, so no token touches a file).
func (f *linkBatchFixture) run(t *testing.T, batch string) (string, string, int) {
	t.Helper()
	script, err := filepath.Abs("../../config/clients/t3/link-batch.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script, "full-access", "-")
	cmd.Env = append(os.Environ(),
		"PATH="+f.bin+":"+os.Getenv("PATH"),
		"HOME="+f.home,
		"STRATUM_STATE_DIR="+f.state,
	)
	cmd.Stdin = strings.NewReader(batch)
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
	return out.String(), errb.String(), code
}

func (f *linkBatchFixture) record(t *testing.T, machine string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.state, "client-links", "t3", machine+".json"))
	if err != nil {
		return ""
	}
	return string(data)
}

const batchList = `[{"environmentId":"env-a","label":"box-a","urls":["https://a.example"]},{"environmentId":"env-b","label":"box-b","urls":["https://b.example"]}]`

// TestLinkBatchLinksEveryMachineAndRecordsIds: two machines in one batch
// both link and both records name their environment.
func TestLinkBatchLinksEveryMachineAndRecordsIds(t *testing.T) {
	f := newLinkBatchFixture(t, batchList, "")
	batch := "box-a\thttps://a.example\ttok-a\tbox-a\nbox-b\thttps://b.example\ttok-b\tbox-b\n"
	out, _, code := f.run(t, batch)
	if code != 0 {
		t.Fatalf("link-batch.sh exited %d", code)
	}
	for _, m := range []string{"box-a", "box-b"} {
		if !strings.Contains(out, "STRATUM_LINK_OK\t"+m) {
			t.Fatalf("no OK verdict for %s: %q", m, out)
		}
	}
	if got := f.record(t, "box-a"); !strings.Contains(got, "env-a") {
		t.Fatalf("box-a record: %q", got)
	}
	if got := f.record(t, "box-b"); !strings.Contains(got, "env-b") {
		t.Fatalf("box-b record: %q", got)
	}
}

// TestLinkBatchReportsTheFailingMachine: a bad pairing line fails that
// machine only; the other still links and records, and the exit code is 1.
func TestLinkBatchReportsTheFailingMachine(t *testing.T) {
	f := newLinkBatchFixture(t, batchList, "https://b.example")
	batch := "box-a\thttps://a.example\ttok-a\tbox-a\nbox-b\thttps://b.example\ttok-b\tbox-b\n"
	out, _, code := f.run(t, batch)
	if code != 1 {
		t.Fatalf("link-batch.sh exited %d, want 1", code)
	}
	if !strings.Contains(out, "STRATUM_LINK_OK\tbox-a") {
		t.Fatalf("box-a should have linked: %q", out)
	}
	if !strings.Contains(out, "STRATUM_LINK_FAIL\tbox-b") {
		t.Fatalf("box-b should have failed: %q", out)
	}
	if got := f.record(t, "box-a"); !strings.Contains(got, "env-a") {
		t.Fatalf("box-a record: %q", got)
	}
	if got := f.record(t, "box-b"); got != "" {
		t.Fatalf("box-b must not record a link that failed: %q", got)
	}
}

// TestLinkBatchRejectsAnEmptyBatch: no pairing lines is a hard failure,
// not a silent success.
func TestLinkBatchRejectsAnEmptyBatch(t *testing.T) {
	f := newLinkBatchFixture(t, batchList, "")
	if _, _, code := f.run(t, "# only a comment\n\n"); code == 0 {
		t.Fatal("link-batch.sh succeeded on an empty batch")
	}
}

// newLinkBatchCustomFixture builds a fixture whose fake t3 `environment link
// --from -` runs the given case body (with $line, $url and $tok set per
// pairing line) instead of the standard one.
func newLinkBatchCustomFixture(t *testing.T, linkCase, listOutput string) *linkBatchFixture {
	t.Helper()
	f := &linkBatchFixture{dir: t.TempDir()}
	f.home = filepath.Join(f.dir, "home")
	f.state = filepath.Join(f.dir, "state")
	if err := os.MkdirAll(f.home, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(f.state, "client-links", "t3"), 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(f.dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	shim := filepath.Join(bin, "t3")
	body := `#!/usr/bin/env bash
case "$1 $2" in
  "environment link")
` + linkCase + `
    ;;
  "environment list") printf '%s\n' '` + listOutput + `'; exit 0 ;;
esac
exit 2
`
	if err := os.WriteFile(shim, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	f.bin = bin
	return f
}

// TestLinkBatchMatchesResultsByURL: a notice line t3 prints before the
// per-entry results must not shift every machine's outcome onto its
// neighbour.
func TestLinkBatchMatchesResultsByURL(t *testing.T) {
	linkCase := `    echo "NOTICE: a t3 notice that is not a result"
    while IFS= read -r line; do
      [ -n "$line" ] || continue
      url="${line%% *}"
      echo "$url: linked test (env) with full-access access"
    done
    echo ""
    echo "2 of 2 linked."; exit 0`
	f := newLinkBatchCustomFixture(t, linkCase, batchList)
	batch := "box-a\thttps://a.example\ttok-a\tbox-a\nbox-b\thttps://b.example\ttok-b\tbox-b\n"
	out, _, code := f.run(t, batch)
	if code != 0 {
		t.Fatalf("link-batch.sh exited %d", code)
	}
	for _, m := range []string{"box-a", "box-b"} {
		if !strings.Contains(out, "STRATUM_LINK_OK\t"+m) {
			t.Fatalf("no OK verdict for %s: %q", m, out)
		}
	}
}

// TestLinkBatchRedactsTokens: a pairing token t3 echoes back in a result
// reason must not reach the terminal.
func TestLinkBatchRedactsTokens(t *testing.T) {
	linkCase := `    failed=0
    while IFS= read -r line; do
      [ -n "$line" ] || continue
      url="${line%% *}"
      tok="${line#* }"
      if [ "$url" = "https://b.example" ]; then
        echo "$url: unreachable: bad token $tok did not answer."
        failed=1
      else
        echo "$url: linked test (env) with full-access access"
      fi
    done
    echo ""
    if [ "$failed" = 0 ]; then echo "2 of 2 linked."; exit 0; else echo "1 of 2 linked."; exit 1; fi`
	f := newLinkBatchCustomFixture(t, linkCase, batchList)
	batch := "box-a\thttps://a.example\ttok-a\tbox-a\nbox-b\thttps://b.example\ttok-b\tbox-b\n"
	out, errOut, code := f.run(t, batch)
	if code != 1 {
		t.Fatalf("link-batch.sh exited %d, want 1", code)
	}
	if strings.Contains(out, "tok-b") || strings.Contains(errOut, "tok-b") {
		t.Fatalf("a pairing token leaked: stdout=%q stderr=%q", out, errOut)
	}
	// Positive assertions: box-a really linked and box-b's reason really
	// carried the token (now redacted), so the redaction is exercised rather
	// than passing on an empty "no result" outcome.
	if !strings.Contains(out, "STRATUM_LINK_OK\tbox-a") {
		t.Fatalf("box-a should have linked: %q", out)
	}
	if !strings.Contains(out, "STRATUM_LINK_FAIL\tbox-b\tunreachable: bad token <redacted>") {
		t.Fatalf("box-b reason should be redacted, got: %q", out)
	}
}
