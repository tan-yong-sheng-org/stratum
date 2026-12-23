package apply

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
)

func gateDoc(t *testing.T, parallel int, interval string) *config.Doc {
	t.Helper()
	return &config.Doc{
		Dir: t.TempDir(),
		Config: &config.Config{
			Deploy: config.Deploy{MaxParallelCreates: parallel, CreateInterval: interval},
		},
	}
}

func TestCreateGateSerializesByDefault(t *testing.T) {
	d := gateDoc(t, 0, "")

	g1, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}

	got := make(chan *createGate, 1)
	go func() {
		g, err := acquireCreate(d, "instabox")
		if err != nil {
			t.Error(err)
		}
		got <- g
	}()

	select {
	case <-got:
		t.Fatal("second create acquired a slot while the first was held")
	case <-time.After(150 * time.Millisecond):
	}

	g1.release()
	select {
	case g2 := <-got:
		g2.release()
	case <-time.After(10 * time.Second):
		t.Fatal("second create never acquired the slot after release")
	}
}

func TestCreateGateAllowsConfiguredParallelism(t *testing.T) {
	d := gateDoc(t, 2, "")

	g1, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}
	defer g1.release()
	g2, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}

	got := make(chan *createGate, 1)
	go func() {
		g, err := acquireCreate(d, "instabox")
		if err != nil {
			return
		}
		got <- g
	}()
	select {
	case g3 := <-got:
		g3.release()
		t.Fatal("third create acquired a slot with max_parallel_creates = 2")
	case <-time.After(150 * time.Millisecond):
	}

	// Free both slots and drain the waiting goroutine, so no acquire is
	// still blocked when the test returns.
	g2.release()
	g1.release()
	select {
	case g3 := <-got:
		g3.release()
	case <-time.After(10 * time.Second):
		t.Fatal("third create never acquired a slot after the others released")
	}
}

func TestCreateGateScopesByProviderType(t *testing.T) {
	d := gateDoc(t, 1, "")
	g1, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}
	defer g1.release()

	g2, err := acquireCreate(d, "sandscale")
	if err != nil {
		t.Fatalf("another provider type was blocked: %v", err)
	}
	g2.release()
}

func TestCreateGateSpacesCreates(t *testing.T) {
	d := gateDoc(t, 2, "300ms")

	g1, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}
	g1.release()

	start := time.Now()
	g2, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}
	g2.release()
	if elapsed := time.Since(start); elapsed < 250*time.Millisecond {
		t.Fatalf("creates were %s apart, want >= 300ms", elapsed)
	}
}

func TestCreateGateFirstCreateIsNotDelayed(t *testing.T) {
	d := gateDoc(t, 1, "5s")
	start := time.Now()
	g, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatal(err)
	}
	g.release()
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Fatalf("first create waited %s on an empty stamp", elapsed)
	}
}

func TestParseCooldown(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	lock := `{"error":"machine_cooldown","message":"created at the same moment","retryAfterSeconds":86400}`

	at, ok := parseCooldown(lock, now)
	if !ok {
		t.Fatal("machine_cooldown was not recognized")
	}
	if want := now.Add(24 * time.Hour); !at.Equal(want) {
		t.Errorf("retry at %s, want %s", at, want)
	}

	at, ok = parseCooldown("abuse_lockstep: locked until 2026-12-07T10:51:08Z", now)
	if !ok || !at.Equal(time.Date(2026, 12, 7, 10, 51, 8, 0, time.UTC)) {
		t.Errorf("abuse_lockstep parse = %s, %v", at, ok)
	}

	if _, ok := parseCooldown("quota exceeded: maxMachines 1", now); ok {
		t.Error("a non-cooldown error was parsed as a cooldown")
	}
}

func TestCooldownRecordLifecycle(t *testing.T) {
	d := &config.Doc{Dir: t.TempDir(), Config: &config.Config{}}
	now := time.Now()

	if _, _, ok := activeCooldown(d, "work3", now); ok {
		t.Fatal("a missing cooldown reported as active")
	}

	until := now.Add(time.Hour)
	if err := recordCooldown(d, "work3", "machine_cooldown", until); err != nil {
		t.Fatal(err)
	}
	c, at, ok := activeCooldown(d, "work3", now)
	if !ok || !at.Equal(until.Truncate(time.Second)) || c.Reason != "machine_cooldown" {
		t.Fatalf("activeCooldown = %+v, %s, %v", c, at, ok)
	}
	if _, _, ok := activeCooldown(d, "work3", now.Add(2*time.Hour)); ok {
		t.Error("an expired cooldown still reported as active")
	}

	clearCooldown(d, "work3")
	if _, _, ok := activeCooldown(d, "work3", now); ok {
		t.Error("clearCooldown left the record behind")
	}
}

// fakeOrigin wires a Doc to a throwaway origin plugin script, so ensureOrigin
// can be exercised without a network.
func fakeOriginMachine(t *testing.T, createBody string) (*config.Doc, config.Machine, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "create-ran")
	// The origin holds no other machine, so the create guard sees an
	// empty list and lets the create through. The guard's own tests
	// build an origin that DOES hold an unlisted machine.
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) exit 1 ;;\n  list) echo '[]'; exit 0 ;;\n  create) " + createBody + " ;;\nesac\nexit 0\n"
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
			"fake": {Name: "fake", Verbs: []string{"exists", "list", "exec", "push", "create"}},
		},
	}
	m := config.Machine{Origin: &instance}
	return d, m, marker
}

func TestEnsureOriginSkipsCreateDuringCooldown(t *testing.T) {
	d, m, marker := fakeOriginMachine(t, "touch "+`"$STRATUM_TEST_MARKER"`+"; exit 0")
	t.Setenv("STRATUM_TEST_MARKER", marker)

	instance := *m.Origin
	if err := recordCooldown(d, instance, "machine_cooldown", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	_, err := ensureOrigin(d, "box", m, Options{})
	if err == nil || !strings.Contains(err.Error(), "cooling down") {
		t.Fatalf("ensureOrigin = %v, want a cooldown refusal", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("create ran while the origin was cooling down")
	}

	clearCooldown(d, instance)
	created, err := ensureOrigin(d, "box", m, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Error("ensureOrigin did not report the create")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("create did not run after the cooldown was cleared")
	}
}

func TestEnsureOriginRecordsProviderCooldown(t *testing.T) {
	d, m, _ := fakeOriginMachine(t, `echo '{"error":"machine_cooldown","retryAfterSeconds":3600}'; exit 1`)

	_, err := ensureOrigin(d, "box", m, Options{})
	if err == nil || !strings.Contains(err.Error(), "cooling down") {
		t.Fatalf("ensureOrigin = %v, want a cooldown error", err)
	}
	// A per-sandbox code cools one machine, not the account: writing it
	// at instance scope would refuse every other create on the origin.
	if _, _, ok := activeCooldown(d, *m.Origin, time.Now()); ok {
		t.Error("a per-sandbox cooldown was recorded as an account lock")
	}
	_, at, ok := cooldownstate.ActiveMachine(d.Dir, "box", time.Now())
	if !ok {
		t.Fatal("the provider cooldown was not recorded")
	}
	if wait := time.Until(at); wait < 50*time.Minute || wait > 61*time.Minute {
		t.Errorf("recorded cooldown is %s away, want about 1h", wait)
	}
}

// An account lock in the provider text is recorded at instance scope:
// it refuses every create on the origin, not one machine.
func TestEnsureOriginRecordsAnAccountLockAtInstanceScope(t *testing.T) {

	d, m, _ := fakeOriginMachine(t, `echo '{"error":"abuse_lockstep","retryAfterSeconds":3600}'; exit 1`)

	_, err := ensureOrigin(d, "box", m, Options{})
	if err == nil || !strings.Contains(err.Error(), "cooling down") {
		t.Fatalf("ensureOrigin = %v, want a cooldown error", err)
	}
	_, at, ok := activeCooldown(d, *m.Origin, time.Now())
	if !ok {
		t.Fatal("the account lock was not recorded")
	}
	if wait := time.Until(at); wait < 50*time.Minute || wait > 61*time.Minute {
		t.Errorf("recorded cooldown is %s away, want about 1h", wait)
	}
	if _, _, ok := cooldownstate.ActiveMachine(d.Dir, "box", time.Now()); ok {
		t.Error("an account lock was recorded as one machine sleeping")
	}
}

func TestEnsureOriginSurfacesCreateOutput(t *testing.T) {
	d, m, _ := fakeOriginMachine(t, `echo 'quota exceeded: maxMachines 1' >&2; exit 3`)

	_, err := ensureOrigin(d, "box", m, Options{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "exited 3") || !strings.Contains(err.Error(), "maxMachines") {
		t.Errorf("error lost the plugin detail: %v", err)
	}
	if _, _, ok := activeCooldown(d, *m.Origin, time.Now()); ok {
		t.Error("a non-cooldown failure recorded a cooldown")
	}
}

// The point of the gate is that it holds across processes: two `stratum
// apply --host` runs are two binaries. This re-executes the test binary as a
// second process that owns the slot, then proves the parent cannot take it.
func TestCreateGateHoldsAcrossProcesses(t *testing.T) {
	dir := t.TempDir()
	child := exec.Command(os.Args[0], "-test.run=TestCreateGateHelperProcess")
	child.Env = append(os.Environ(), "STRATUM_GATE_CHILD=1", "STRATUM_GATE_DIR="+dir)
	stdin, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	child.Stderr = os.Stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = stdin.Close()
		_ = child.Wait()
	}()

	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || !strings.Contains(line, "locked") {
		t.Fatalf("child did not take the slot: %q %v", line, err)
	}

	d := &config.Doc{Dir: dir, Config: &config.Config{}}
	got := make(chan *createGate, 1)
	go func() {
		g, err := acquireCreate(d, "instabox")
		if err == nil {
			got <- g
		}
	}()
	select {
	case g := <-got:
		g.release()
		t.Fatal("parent took the slot while another process held it")
	case <-time.After(150 * time.Millisecond):
	}

	_ = stdin.Close()
	if err := child.Wait(); err != nil {
		t.Fatalf("child process: %v", err)
	}
	select {
	case g := <-got:
		g.release()
	case <-time.After(10 * time.Second):
		t.Fatal("parent never got the slot after the child exited")
	}
}

func TestCreateGateHelperProcess(t *testing.T) {
	if os.Getenv("STRATUM_GATE_CHILD") != "1" {
		t.Skip("helper process for TestCreateGateHoldsAcrossProcesses")
	}
	d := &config.Doc{Dir: os.Getenv("STRATUM_GATE_DIR"), Config: &config.Config{}}
	g, err := acquireCreate(d, "instabox")
	if err != nil {
		t.Fatalf("child acquire: %v", err)
	}
	fmt.Println("locked")
	_, _ = io.Copy(io.Discard, os.Stdin)
	g.release()
}
