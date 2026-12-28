package sessionrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/session"
)

// fakeOriginScript is a shell-parsed origin that runs one command locally.
// The kit calls it as `exec <machine> -- <argv>`, where <argv> is the
// issue #109 shape: the @program@ marker plus the loader-clearing program
// that execs bash. The fixture refuses any other shape, so a regression
// that drops the marker fails the test instead of running unguarded.
const fakeOriginScript = `#!/usr/bin/env bash
case "$1" in
  exists) exit 0 ;;
  exec)
    shift 2
    [ "$1" = "--" ] && shift
    if [ "$1" != "@program@" ] || [ "$#" -ne 2 ]; then
      echo "fake origin: argv is not the issue #109 program shape: $*" >&2
      exit 97
    fi
    bash -c "$2"
    exit $?
    ;;
esac
exit 0
`

// fakeDoc is a document with one machine, "box", on an origin instance
// "work1" of type "fake". The fake origin is installed under the document
// directory, so the command runs on this machine.
func fakeDoc(t *testing.T) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(fakeOriginScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	instance := "work1"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{"box": {Origin: &instance}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec"}},
		},
	}
}

// agentStream is what an agent writes: a system line carrying a whole tool
// catalog, then the reply. The catalog is far bigger than the default
// capture window, so the reply only survives when the window is wide
// enough.
func agentStream(t *testing.T, dir, reply string) string {
	t.Helper()
	catalog := strings.Repeat("x", 200*1024)
	stream := `{"type":"message_start","message":{"role":"system","sections":{"tools":"<tools>` + catalog + `</tools>"}}}` + "\n" +
		`{"type":"message_end","message":{"role":"assistant","content":"` + reply + `"}}` + "\n"
	path := filepath.Join(dir, "stream.jsonl")
	if err := os.WriteFile(path, []byte(stream), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestRunKeepsAnAgentReplyPastTheDefaultWindow proves an agent's reply
// survives even though the agent writes a whole tool catalog first: the
// catalog is past the default capture window, and the reply that follows
// it is still in the event the session stores.
func TestRunKeepsAnAgentReplyPastTheDefaultWindow(t *testing.T) {
	d := fakeDoc(t)
	path := agentStream(t, d.Dir, "stratum-agent-reply")

	store := session.New(t.TempDir())
	rec, err := store.Create(session.KindAgent, "agent", "box", []string{"bash", "-lc", "cat " + path}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	out, err := Run(store, d, rec.ID, rec.Holder, []string{"hello"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if out.Exec.Truncated {
		t.Errorf("the agent's output was truncated; the reply past the catalog is lost")
	}
	if !strings.Contains(out.Exec.Stdout, "stratum-agent-reply") {
		t.Errorf("the reply is not in the captured output: %d bytes", len(out.Exec.Stdout))
	}

	events, err := store.Events(rec.ID)
	if err != nil {
		t.Fatal(err)
	}
	var last session.Event
	for _, ev := range events {
		if ev.Type == session.EventInput {
			last = ev
		}
	}
	if last.Stdout == "" {
		t.Fatalf("no input event was written to the session's stream")
	}
	if !strings.Contains(last.Stdout, "stratum-agent-reply") {
		t.Errorf("the stored event does not carry the reply: %d bytes", len(last.Stdout))
	}
}

// TestRunKeepsTheDefaultWindowForATerminal proves the wider window belongs
// to agent sessions alone: a terminal session still keeps the default
// window, so its output is cut and marked as cut.
func TestRunKeepsTheDefaultWindowForATerminal(t *testing.T) {
	d := fakeDoc(t)
	path := agentStream(t, d.Dir, "stratum-terminal-reply")

	store := session.New(t.TempDir())
	rec, err := store.Create(session.KindTerminal, "term", "box", []string{"bash", "-lc", "cat " + path}, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	out, err := Run(store, d, rec.ID, rec.Holder, []string{"hello"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !out.Exec.Truncated {
		t.Errorf("a terminal session kept %d bytes; the default window should still cut it", len(out.Exec.Stdout))
	}
	if strings.Contains(out.Exec.Stdout, "stratum-terminal-reply") {
		t.Errorf("the terminal output was not cut: it is %d bytes", len(out.Exec.Stdout))
	}
}
