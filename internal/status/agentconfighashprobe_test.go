package status

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// agentHashProbeFixture builds a doc whose origin adapter is a script the
// test writes, so the probe's REPLY can be shaped exactly: a partial
// reply, a reply that omits a path, or a probe that never finishes.
//
// The adapter ignores the probe the caller sends and prints what the
// fixture says, which is the stage the reply is parsed at.
func agentHashProbeFixture(t *testing.T, adapter string) (*config.Doc, config.Machine) {
	t.Helper()
	dir := t.TempDir()
	originDir := filepath.Join(dir, "origins", "local")
	if err := os.MkdirAll(originDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(originDir, "origin.sh"), []byte(adapter), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"secrets":{},"origins":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	origin := "work"
	m := config.Machine{Origin: &origin, Components: []string{"pi"}}
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{"work": {Type: "local"}},
			Machines: map[string]config.Machine{"up": m},
		},
	}
	return d, m
}

// agentHashProbeAgent is the contract the probe tests declare: two
// portable paths under the agent's config dir.
func agentHashProbeAgent() *config.AgentContract {
	return &config.AgentContract{
		ConfigDir:     "~/.pi/agent",
		PortablePaths: []string{"config.json", "skills"},
	}
}

// TestAgentConfigHashesKeepsThePathsThatHashedOnANonZeroExit: a probe
// that fails at the end still hashed the paths it printed before it
// failed. Those hashes are the fleet's evidence; throwing them away
// because the exit status was non-zero would hide real drift behind one
// failure.
func TestAgentConfigHashesKeepsThePathsThatHashedOnANonZeroExit(t *testing.T) {
	adapter := "#!/bin/sh\n" +
		"printf '%s\\t%s\\n' '$HOME/.pi/agent/config.json' " + hash64("a") + "\n" +
		"exit 3\n"
	d, m := agentHashProbeFixture(t, adapter)

	hashes, err := agentConfigHashes(d, "up", m, agentHashProbeAgent())
	if err == nil {
		t.Fatal("a non-zero exit must be reported as a problem")
	}
	if !strings.Contains(err.Error(), "exit 3") {
		t.Errorf("the error does not name the exit status: %v", err)
	}
	if hashes["$HOME/.pi/agent/config.json"] != hash64("a") {
		t.Errorf("the hash that printed was thrown away: %v", hashes)
	}
}

// TestAgentConfigHashesReportsAnUnansweredPathAsAProblem: a reachable
// probe that answers for only some of the declared paths has NOT said
// that the others are missing. "missing" means the machine does not have
// the file; silence means the probe did not answer, which is a hashing
// problem and must not become a false missing verdict.
func TestAgentConfigHashesReportsAnUnansweredPathAsAProblem(t *testing.T) {
	adapter := "#!/bin/sh\n" +
		"printf '%s\\t%s\\n' '$HOME/.pi/agent/config.json' " + hash64("a") + "\n" +
		"exit 0\n"
	d, m := agentHashProbeFixture(t, adapter)

	hashes, err := agentConfigHashes(d, "up", m, agentHashProbeAgent())
	if err == nil {
		t.Fatal("a path the probe never answered for must be reported")
	}
	if !strings.Contains(err.Error(), "$HOME/.pi/agent/skills") {
		t.Errorf("the error does not name the unanswered path: %v", err)
	}
	// The unanswered path carries the ERROR sentinel, not an empty
	// hash: an empty hash means missing, and that is not what was
	// observed.
	if hashes["$HOME/.pi/agent/skills"] != agentConfigHashError {
		t.Errorf("the unanswered path is not reported as a hashing problem: %v", hashes)
	}
	// The path that DID answer is still compared.
	if hashes["$HOME/.pi/agent/config.json"] != hash64("a") {
		t.Errorf("the hash that printed was thrown away: %v", hashes)
	}
}

// TestAgentConfigHashesTimesOutOnAProbeThatNeverFinishes: the timeout
// has to bound the CALL, not just the adapter. A child that inherited
// the probe's output pipe keeps that pipe open after the adapter is
// gone, so a read that waits for the pipe to close would outlive the
// deadline by as long as the child lives.
func TestAgentConfigHashesTimesOutOnAProbeThatNeverFinishes(t *testing.T) {
	oldTimeout, oldDelay := agentConfigHashTimeout, agentConfigHashWaitDelay
	agentConfigHashTimeout = 300 * time.Millisecond
	agentConfigHashWaitDelay = 200 * time.Millisecond
	t.Cleanup(func() {
		agentConfigHashTimeout, agentConfigHashWaitDelay = oldTimeout, oldDelay
	})

	// The adapter prints one hash, leaves a child holding the output
	// pipe, and exits. The pipe stays open, so the read cannot finish.
	// The child's pid is recorded so the test can kill it: a `sleep 30`
	// left behind would hold the pipe for half a minute after the test
	// has moved on.
	pidFile := filepath.Join(t.TempDir(), "probe-child.pid")
	adapter := "#!/bin/sh\n" +
		"printf '%s\\t%s\\n' '$HOME/.pi/agent/config.json' " + hash64("a") + "\n" +
		"sleep 30 & echo $! > " + shellEscape(pidFile) + "\n" +
		"exit 0\n"
	d, m := agentHashProbeFixture(t, adapter)
	t.Cleanup(func() {
		if b, err := os.ReadFile(pidFile); err == nil {
			if pid := strings.TrimSpace(string(b)); pid != "" {
				_ = exec.Command("kill", pid).Run()
			}
		}
	})

	start := time.Now()
	hashes, err := agentConfigHashes(d, "up", m, agentHashProbeAgent())
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("a probe that never finishes must be reported as a timeout")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("the error is not a timeout: %v", err)
	}
	// The hash the probe printed before it hung is still evidence, so it
	// is kept: a timeout says the probe did not finish, not that what it
	// printed was wrong.
	if hashes["$HOME/.pi/agent/config.json"] != hash64("a") {
		t.Errorf("the hash that printed was thrown away: %v", hashes)
	}
	// The deadline bounds the call: the child holds the pipe for 30s, so
	// a call that waited for it would take far longer than this.
	if elapsed > 10*time.Second {
		t.Errorf("the timeout did not bound the call: it took %s", elapsed)
	}
}
