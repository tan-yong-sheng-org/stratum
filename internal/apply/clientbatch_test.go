package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// batchDoc builds a Doc with one client whose link_batch script is the
// given body. The script is run as `bash link-batch.sh <access> -` with the
// batch lines on stdin.
func batchDoc(t *testing.T, script string) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	clientDir := filepath.Join(dir, "clients", "t3")
	if err := os.MkdirAll(clientDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(clientDir, "link-batch.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return &config.Doc{
		Dir: dir,
		Clients: map[string]*config.ClientPlugin{
			"t3": {Name: "t3", Scripts: config.ClientScripts{LinkBatch: "link-batch.sh"}},
		},
	}
}

func TestLinkPairingReadsThePairingLine(t *testing.T) {
	url, token, ok := linkPairing("\nhttps://a.example\ttok-a\t2026-01-01T00:00:00Z\n")
	if !ok || url != "https://a.example" || token != "tok-a" {
		t.Fatalf("linkPairing = %q %q %v", url, token, ok)
	}
}

func TestLinkPairingRejectsAMissingToken(t *testing.T) {
	if _, _, ok := linkPairing("https://a.example\n"); ok {
		t.Fatal("linkPairing accepted a line with no token")
	}
}

// TestClientLinkerGroupsByClientAndAccess: two machines at the same access
// share one batch; a different access is a second batch.
func TestClientLinkerGroupsByClientAndAccess(t *testing.T) {
	d := batchDoc(t, "#!/usr/bin/env bash\nexit 0\n")
	l := newClientLinker(d)
	for _, m := range []string{"box-a", "box-b"} {
		if err := l.add("t3", m, "full-access", m, "hash-"+m,
			"https://"+m+".example\ttok\t2026-01-01T00:00:00Z\n"); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.add("t3", "box-c", "read-only", "box-c", "hash-box-c",
		"https://box-c.example\ttok\t2026-01-01T00:00:00Z\n"); err != nil {
		t.Fatal(err)
	}
	if len(l.order) != 2 {
		t.Fatalf("groups = %d, want 2 (one per access)", len(l.order))
	}
	for _, g := range l.groups {
		if g.access == "full-access" && len(g.reqs) != 2 {
			t.Fatalf("full-access group has %d requests, want 2", len(g.reqs))
		}
	}
}

// TestClientLinkerFlushRecordsLinkedMachines: the batch script reports each
// machine on stdin as linked; flush writes each machine's hash sidecar.
func TestClientLinkerFlushRecordsLinkedMachines(t *testing.T) {
	script := `#!/usr/bin/env bash
while IFS="$(printf '\t')" read -r m u tok label; do
  [ -n "$m" ] || continue
  echo "STRATUM_LINK_OK	$m"
done
exit 0
`
	d := batchDoc(t, script)
	l := newClientLinker(d)
	if err := l.add("t3", "box-a", "full-access", "box-a", "hash-a",
		"https://a.example\ttok-a\t2026-01-01T00:00:00Z\n"); err != nil {
		t.Fatal(err)
	}
	if err := l.add("t3", "box-b", "full-access", "box-b", "hash-b",
		"https://b.example\ttok-b\t2026-01-01T00:00:00Z\n"); err != nil {
		t.Fatal(err)
	}
	if err := l.flush(); err != nil {
		t.Fatalf("flush: %v", err)
	}
	for _, tc := range []struct{ machine, hash string }{{"box-a", "hash-a"}, {"box-b", "hash-b"}} {
		data, err := os.ReadFile(clientHashPath(d, "t3", tc.machine))
		if err != nil {
			t.Fatalf("hash sidecar for %s: %v", tc.machine, err)
		}
		if strings.TrimSpace(string(data)) != tc.hash {
			t.Fatalf("hash for %s = %q, want %q", tc.machine, data, tc.hash)
		}
	}
}

// TestClientLinkerFlushReportsTheFailingMachine: a machine the script marks
// failed is reported by name and gets no hash sidecar; the linked one does.
func TestClientLinkerFlushReportsTheFailingMachine(t *testing.T) {
	script := `#!/usr/bin/env bash
while IFS="$(printf '\t')" read -r m u tok label; do
  [ -n "$m" ] || continue
  if [ "$m" = box-b ]; then
    echo "STRATUM_LINK_FAIL	$m	unreachable: did not answer"
  else
    echo "STRATUM_LINK_OK	$m"
  fi
done
exit 1
`
	d := batchDoc(t, script)
	l := newClientLinker(d)
	for _, m := range []string{"box-a", "box-b"} {
		if err := l.add("t3", m, "full-access", m, "hash-"+m,
			"https://"+m+".example\ttok\t2026-01-01T00:00:00Z\n"); err != nil {
			t.Fatal(err)
		}
	}
	err := l.flush()
	if err == nil {
		t.Fatal("flush succeeded with a failing machine")
	}
	if !strings.Contains(err.Error(), "box-b") {
		t.Fatalf("flush error does not name box-b: %v", err)
	}
	if _, statErr := os.Stat(clientHashPath(d, "t3", "box-b")); !os.IsNotExist(statErr) {
		t.Fatalf("box-b must not record a link that failed")
	}
	if _, statErr := os.Stat(clientHashPath(d, "t3", "box-a")); statErr != nil {
		t.Fatalf("box-a should record its link: %v", statErr)
	}
}
