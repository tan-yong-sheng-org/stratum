package apply

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// fakeQuotaOrigin wires a Doc to a throwaway origin plugin script that
// answers the usage verb with a given JSON body, so checkQuota can be
// exercised without a network.
func fakeQuotaOrigin(t *testing.T, usageJSON string) (*config.Doc, config.Machine, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo '[]'; exit 0 ;;\n  usage) cat <<'JSON'\n" + usageJSON + "\nJSON\nexit 0 ;;\n  create) echo created; exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	instance := "fake-acct"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{instance: {Type: "fake"}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "list", "exec", "push", "create", "usage"}},
		},
	}
	m := config.Machine{Origin: &instance}
	scriptPath := filepath.Join(pluginDir, "origin.sh")
	return d, m, scriptPath
}

func TestAsQuotaRecognizesQuotaErr(t *testing.T) {
	qe := &quotaErr{Machine: "box", Instance: "work1", Machines: 1, MaxMachines: 1}
	err := error(qe)
	got, ok := asQuota(err)
	if !ok {
		t.Fatal("asQuota did not recognize a quotaErr")
	}
	if got.Machine != "box" || got.Instance != "work1" {
		t.Errorf("asQuota = %+v, want machine=box instance=work1", got)
	}
}

func TestAsQuotaIgnoresOtherErrors(t *testing.T) {
	if _, ok := asQuota(nil); ok {
		t.Error("asQuota recognized nil")
	}
	if _, ok := asQuota(errors.New("some other error")); ok {
		t.Error("asQuota recognized a non-quota error")
	}
}

func TestQuotaErrMessage(t *testing.T) {
	qe := &quotaErr{Instance: "work1", Machines: 1, MaxMachines: 1}
	msg := qe.Error()
	if !strings.Contains(msg, "work1") {
		t.Errorf("message does not name the instance: %q", msg)
	}
	if !strings.Contains(msg, "1/1") {
		t.Errorf("message does not show usage/limit: %q", msg)
	}
}

func TestCheckQuotaRefusesWhenAtLimit(t *testing.T) {
	usageJSON := `{"machines":1,"snapshots":0,"limits":{"maxMachines":1,"maxSnapshots":5,"maxStoredGiB":200,"maxRunning":0}}`
	d, m, scriptPath := fakeQuotaOrigin(t, usageJSON)
	_ = m

	env := map[string]string{}
	err := checkQuota(d, "fake-acct", "fake", scriptPath, env, "box")
	if err == nil {
		t.Fatal("checkQuota did not refuse when at the machine limit")
	}
	qe, ok := asQuota(err)
	if !ok {
		t.Fatalf("checkQuota returned %T, want *quotaErr", err)
	}
	if qe.Machines != 1 || qe.MaxMachines != 1 {
		t.Errorf("quotaErr = %+v, want machines=1 maxMachines=1", qe)
	}
}

func TestCheckQuotaAllowsWhenUnderLimit(t *testing.T) {
	usageJSON := `{"machines":0,"snapshots":0,"limits":{"maxMachines":1,"maxSnapshots":5,"maxStoredGiB":200,"maxRunning":0}}`
	d, m, scriptPath := fakeQuotaOrigin(t, usageJSON)
	_ = m

	env := map[string]string{}
	err := checkQuota(d, "fake-acct", "fake", scriptPath, env, "box")
	if err != nil {
		t.Fatalf("checkQuota refused when under the limit: %v", err)
	}
}

func TestCheckQuotaAllowsWhenUnlimited(t *testing.T) {
	usageJSON := `{"machines":5,"snapshots":0,"limits":{"maxMachines":0,"maxSnapshots":0,"maxStoredGiB":0,"maxRunning":0}}`
	d, m, scriptPath := fakeQuotaOrigin(t, usageJSON)
	_ = m

	env := map[string]string{}
	err := checkQuota(d, "fake-acct", "fake", scriptPath, env, "box")
	if err != nil {
		t.Fatalf("checkQuota refused when maxMachines is 0 (unlimited): %v", err)
	}
}

func TestCheckQuotaAllowsWhenUsageFails(t *testing.T) {
	// A usage verb that exits non-zero must not block the create: the
	// preflight is best-effort.
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  usage) echo 'error' >&2; exit 2 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{"fake-acct": {Type: "fake"}},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"usage"}},
		},
	}
	scriptPath := filepath.Join(pluginDir, "origin.sh")
	err := checkQuota(d, "fake-acct", "fake", scriptPath, map[string]string{}, "box")
	if err != nil {
		t.Fatalf("checkQuota blocked the create when usage failed: %v", err)
	}
}

func TestEnsureOriginRefusesWhenQuotaExceeded(t *testing.T) {
	usageJSON := `{"machines":1,"snapshots":0,"limits":{"maxMachines":1,"maxSnapshots":5,"maxStoredGiB":200,"maxRunning":0}}`
	d, m, scriptPath := fakeQuotaOrigin(t, usageJSON)
	_ = scriptPath

	// ensureOrigin resolves the script via originScript(d, inst.Type),
	// which looks in the plugin dir. The fake origin already has
	// origin.sh, so we need to wire the doc's plugin dir correctly.
	// The fakeQuotaOrigin helper sets this up; ensureOrigin should
	// find the script and call usage before create.
	_, err := ensureOrigin(d, "box", m, Options{})
	if err == nil {
		t.Fatal("ensureOrigin did not refuse when the account is at its machine limit")
	}
	if _, ok := asQuota(err); !ok {
		t.Fatalf("ensureOrigin returned %T, want *quotaErr", err)
	}
}

// A quota deferral must not be reported as a cooldown: there is no wake
// time, and "cooling down until 0001-01-01" would tell the operator the
// account is paused.
//
// The check goes through the real apply loop, so it covers the call
// site and not just the reporter.
func TestDeferQuotaDoesNotPrintACooldown(t *testing.T) {
	usageJSON := `{"machines":3,"snapshots":0,"limits":{"maxMachines":3,"maxSnapshots":5,"maxStoredGiB":200,"maxRunning":0}}`
	d, m, _ := fakeQuotaOrigin(t, usageJSON)
	// The apply loop looks the machine up in the config.
	d.Config.Machines = map[string]config.Machine{"box": m}

	out := captureStdout(t, func() {
		// The origin is at its limit, so the create is refused with a
		// quotaErr and the machine is deferred.
		steps := []plan.Step{{Machine: "box", Kind: plan.KindOrigin, Target: "fake-acct", Action: "ensure exists"}}
		err := applyMachines(d, []string{"box"}, byMachine(steps), Options{})
		if err == nil {
			t.Error("the run succeeded although a machine was deferred")
		}
		t.Logf("applyMachines err = %v", err)
	})
	if strings.Contains(out, "cooling down") {
		t.Errorf("a quota deferral was reported as a cooldown: %s", out)
	}
	if strings.Contains(out, "0001-01-01") {
		t.Errorf("a quota deferral printed a zero wake time: %s", out)
	}
	if !strings.Contains(out, "machine limit") {
		t.Errorf("the deferral does not say why: %s", out)
	}
	if out == "" {
		t.Errorf("nothing was reported for the deferred machine")
	}
}

// The usage preflight must not hang the apply run on a stuck endpoint.
func TestCheckQuotaTimesOutOnAStuckUsageVerb(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo '[]'; exit 0 ;;\n  usage) sleep 300 ;;\n  create) echo created; exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	instance := "fake-acct"
	d := &config.Doc{
		Dir:     dir,
		Config:  &config.Config{Origins: map[string]config.Origin{instance: {Type: "fake"}}},
		Origins: map[string]*config.OriginPlugin{"fake": {Name: "fake", Verbs: []string{"exists", "list", "exec", "push", "create", "usage"}}},
	}
	_ = config.Machine{Origin: &instance}
	scriptPath := filepath.Join(pluginDir, "origin.sh")

	// Shorten the bound so the test does not pay the production
	// preflight budget on every run of the suite. The bound under test
	// is the one the fleet uses, 30s; what this test observes is that
	// the preflight GIVES UP at whichever bound it was given, so the
	// deadline here is a stand-in, not a change of behaviour.
	restore := quotaUsageTimeout
	quotaUsageTimeout = 2 * time.Second
	t.Cleanup(func() { quotaUsageTimeout = restore })

	start := time.Now()
	err := checkQuota(d, "fake-acct", "fake", scriptPath, map[string]string{}, "box")
	if err != nil {
		t.Fatalf("a stuck usage verb refused the create: %v", err)
	}
	// A tight bound: the preflight must give up close to the deadline
	// it was given, not merely before some loose limit. The slack
	// covers the WaitDelay the capture adds on top of the deadline.
	if elapsed := time.Since(start); elapsed > 4*time.Second {
		t.Errorf("the preflight took %v against a 2s deadline; it must be bounded", elapsed)
	}
}

// captureStdout runs fn with stdout redirected and returns what it
// printed.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	done := make(chan string, 1)
	go func() {
		var b strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				b.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		done <- b.String()
	}()
	fn()
	w.Close()
	os.Stdout = orig
	return <-done
}
