package apply

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	cooldownstate "github.com/tan-yong-sheng/stratum/internal/cooldown"
	"github.com/tan-yong-sheng/stratum/internal/plan"
)

// fleetCooldownFixture builds a fleet of two machines on one origin
// instance. The origin fails the push for "cold" with a cooldown and
// succeeds for "warm", and it records every machine it was asked about.
func fleetCooldownFixture(t *testing.T) (*config.Doc, string) {
	t.Helper()
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "origins", "fake")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	calls := filepath.Join(dir, "calls")
	script := `#!/usr/bin/env bash
case "$1" in
  exists) echo "$2" >> "$CALLS"; exit 0 ;;
  push)
    echo "push $2" >> "$CALLS"
    if [ "$2" = "cold" ]; then
      echo "    [COOLDOWN] instabox API push on $2 -> HTTP 409" >&2
      echo '    {"error":{"code":"machine_cooldown","message":"this sandbox has been idle"}}' >&2
      echo "STRATUM_COOLDOWN 712\t2099-12-08T21:08:06Z" >&2
      exit 3
    fi
    ;;
  exec)
    echo "exec $2" >> "$CALLS"
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "auth.json"), []byte(`{"origins":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CALLS", calls)

	// The component the plan asks for: an install script the kit can
	// push to the machine.
	compDir := filepath.Join(dir, "components", "thing")
	if err := os.MkdirAll(compDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compDir, "install.sh"), []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	instance := "work"
	d := &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins: map[string]config.Origin{instance: {Type: "fake"}},
			Machines: map[string]config.Machine{
				"cold": {Origin: &instance},
				"warm": {Origin: &instance},
			},
		},
		Origins: map[string]*config.OriginPlugin{
			"fake": {Name: "fake", Verbs: []string{"exists", "exec", "push"}},
		},
		Components: map[string]*config.Component{
			"thing": {Name: "thing", Kind: config.KindInstall, Install: "install.sh", Runtime: "bare"},
		},
		PluginDirs: map[string]string{"origins/fake": pluginDir, "components/thing": compDir},
	}
	return d, calls
}

// byMachine groups steps by machine, the way the plan does.
func byMachine(steps []plan.Step) map[string][]plan.Step {
	out := map[string][]plan.Step{}
	for _, s := range steps {
		out[s.Machine] = append(out[s.Machine], s)
	}
	return out
}

// The incident: a cooled-down machine must not stop the rest of the fleet.
// The machine that is cooling down is deferred, the others still run, and
// the run reports the deferral.
func TestACooledDownMachineDoesNotStopTheFleet(t *testing.T) {
	d, calls := fleetCooldownFixture(t)

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}

	// The push path is what the cooldown hits, so drive the machine
	// through the same place the kit does.
	err := applyMachines(d, []string{"cold", "warm"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although a machine was deferred")
	}
	if !strings.Contains(err.Error(), "cold") {
		t.Errorf("the failure does not name the deferred machine: %v", err)
	}

	// The warm machine must still have been reached: the whole point is
	// that one sleeping provider does not strand the fleet.
	c := callsFile(t, calls)
	if !strings.Contains(c, "warm") {
		t.Errorf("the rest of the fleet was not reached: %q", c)
	}

	// The cooldown is recorded at MACHINE scope: the account is fine,
	// this one sandbox sleeps.
	_, _, ok := cooldownstate.ActiveMachine(d.Dir, "cold", time.Now())
	if !ok {
		t.Error("no machine cooldown was recorded")
	}
	if _, _, ok := cooldownstate.Active(d.Dir, "work", time.Now()); ok {
		t.Error("an idle sandbox was recorded as an account-level cooldown")
	}
}

// The run still fails: a deferred machine is not an applied one.
func TestADeferredMachineMakesTheRunFail(t *testing.T) {
	d, _ := fleetCooldownFixture(t)
	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although a machine was deferred")
	}
}

// An account-scoped cooldown is recorded at instance scope: every
// machine on the account waits, not one sandbox.
func TestAnInstanceCooldownIsRecordedAtInstanceScope(t *testing.T) {
	d, _ := fleetCooldownFixture(t)
	pluginDir := filepath.Join(d.Dir, "origins", "fake")
	script := `#!/usr/bin/env bash
case "$1" in
  exists) echo "$2" >> "$CALLS"; exit 0 ;;
  push)
    echo "push $2" >> "$CALLS"
    echo '    {"error":{"code":"abuse_lockstep","message":"locked"}}' >&2
    printf 'STRATUM_INSTANCE_COOLDOWN 712\t2099-12-08T21:08:06Z\n' >&2
    exit 3 ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although a machine was deferred")
	}
	if _, _, ok := cooldownstate.Active(d.Dir, "work", time.Now()); !ok {
		t.Error("no instance cooldown was recorded for an account lock")
	}
	if _, _, ok := cooldownstate.ActiveMachine(d.Dir, "cold", time.Now()); ok {
		t.Error("an account lock was recorded as one machine sleeping")
	}
}

// A locked account is every machine on the instance: the machine that
// hit the lock is deferred, and so is the next one on the same instance,
// without a second doomed call.
func TestAnAccountLockDefersEveryMachineOnTheInstance(t *testing.T) {
	d, calls := fleetCooldownFixture(t)
	pluginDir := filepath.Join(d.Dir, "origins", "fake")
	// The instance record cannot be written: the cooldown directory is
	// a file. That is the only way to tell the run's short-circuit
	// apart from the record path, because both defer the second
	// machine. With no record, only the short-circuit can defer it.
	if err := os.MkdirAll(filepath.Join(d.Dir, "locks"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d.Dir, "locks", "cooldowns"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	script := `#!/usr/bin/env bash
case "$1" in
  exists) echo "$2" >> "$CALLS"; exit 0 ;;
  push)
    echo "push $2" >> "$CALLS"
    echo '    {"error":{"code":"abuse_lockstep","message":"locked"}}' >&2
    printf 'STRATUM_INSTANCE_COOLDOWN 712\t2099-12-08T21:08:06Z\n' >&2
    exit 3 ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold", "warm"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although machines were deferred")
	}
	c := callsFile(t, calls)
	if strings.Count(c, "push") != 1 {
		t.Errorf("the provider was called %d times for one locked account: %q",
			strings.Count(c, "push"), c)
	}
	if !strings.Contains(err.Error(), "warm") {
		t.Errorf("the failure does not name the second deferred machine: %v", err)
	}
	// The instance record could not be written, so the second machine
	// was deferred by the run's short-circuit alone. Without it, the
	// second machine would have reached the provider.
	if _, _, ok := activeCooldown(d, "work", time.Now()); ok {
		t.Error("the instance cooldown was written although the write should have failed")
	}
}

// A locked account recorded by an earlier run defers every machine on
// the instance, without a provider call.
func TestARecordedAccountLockDefersEveryMachineOnTheInstance(t *testing.T) {
	d, calls := fleetCooldownFixture(t)
	if err := cooldownstate.Save(d.Dir, "work", "locked", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold", "warm"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although machines were deferred")
	}
	c := callsFile(t, calls)
	if strings.Contains(c, "push") {
		t.Errorf("the provider was called for a locked account: %q", c)
	}
	if !strings.Contains(err.Error(), "warm") {
		t.Errorf("the failure does not name the deferred machine: %v", err)
	}
}

// A machine already known to be cooling down is deferred without
// touching the provider: the record exists so the fleet does not hammer
// a sleeping sandbox on every run.
func TestAMachineWithAnActiveCooldownIsDeferredWithoutACall(t *testing.T) {
	d, calls := fleetCooldownFixture(t)
	if err := cooldownstate.SaveMachine(d.Dir, "cold", "idle", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold", "warm"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although a machine was deferred")
	}
	c := callsFile(t, calls)
	if strings.Contains(c, "cold") {
		t.Errorf("the provider was called for a machine already cooling down: %q", c)
	}
	if !strings.Contains(c, "warm") {
		t.Errorf("the rest of the fleet was not reached: %q", c)
	}
}

// A successful apply clears a stale machine record: the provider lifted
// the cooldown early, or the machine was replaced. The record must be
// expired for the apply to run at all — an active one defers the
// machine without a call — so this seeds a past wake time.
func TestASuccessfulApplyClearsTheMachineCooldown(t *testing.T) {
	d, _ := fleetCooldownFixture(t)
	if err := cooldownstate.SaveMachine(d.Dir, "warm", "idle", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	path := cooldownstate.MachinePath(d.Dir, "warm")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the record was not seeded: %v", err)
	}

	steps := []plan.Step{
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}
	if err := applyMachines(d, []string{"warm"}, byMachine(steps), Options{}); err != nil {
		t.Fatalf("the apply failed: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("a successful apply left a stale cooldown record")
	}
}

// An ordinary failure still stops the run. Only a cooldown defers.
func TestAnOrdinaryFailureStillStopsTheRun(t *testing.T) {
	d, calls := fleetCooldownFixture(t)
	// Make the push fail in a way that is not a cooldown.
	pluginDir := d.PluginDirs["origins/fake"]
	if pluginDir == "" {
		pluginDir = filepath.Join(d.Dir, "origins", "fake")
	}
	script := "#!/usr/bin/env bash\ncase \"$1\" in\n  exists) echo \"$2\" >> \"$CALLS\"; exit 0 ;;\n  push) echo \"push $2\" >> \"$CALLS\"; echo boom >&2; exit 2 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(pluginDir, "origin.sh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	steps := []plan.Step{
		{Machine: "cold", Kind: plan.KindComponent, Target: "thing"},
		{Machine: "warm", Kind: plan.KindComponent, Target: "thing"},
	}
	err := applyMachines(d, []string{"cold", "warm"}, byMachine(steps), Options{})
	if err == nil {
		t.Fatal("the run succeeded although a machine failed")
	}
	if !strings.Contains(err.Error(), "cold") {
		t.Errorf("the failure does not name the machine that failed: %v", err)
	}
	c := callsFile(t, calls)
	if strings.Contains(c, "warm") {
		t.Errorf("the run continued past an ordinary failure: %q", c)
	}
}
