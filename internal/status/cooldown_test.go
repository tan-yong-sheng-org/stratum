package status

import (
	"strings"
	"testing"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/cooldown"
)

func cooldownDoc(t *testing.T) *config.Doc {
	t.Helper()
	dir := t.TempDir()
	inst := "work"
	return &config.Doc{
		Dir: dir,
		Config: &config.Config{
			Origins:  map[string]config.Origin{inst: {Type: "instabox"}},
			Machines: map[string]config.Machine{"box": {Origin: &inst}},
		},
	}
}

// A machine whose origin is cooling down is DRIFT, not a failure: the
// host is not broken, it is asleep, and doctor still exits zero.
func TestDoctorReportsACoolingDownOriginAsDrift(t *testing.T) {
	d := cooldownDoc(t)
	at := time.Now().Add(time.Hour)
	if err := cooldown.Save(d.Dir, "work", "machine_cooldown", at); err != nil {
		t.Fatal(err)
	}

	c, found := doctorCooldownCheck(d, []string{"box"})
	if !found {
		t.Fatal("the cooling-down origin was not reported")
	}
	if c.State != StateDrift {
		t.Errorf("state = %q, want %q: a cooldown is drift, not failure", c.State, StateDrift)
	}
	if !strings.Contains(c.Details[0], "box") {
		t.Errorf("the detail does not name the machine: %q", c.Details[0])
	}
	if !strings.Contains(c.Details[0], at.UTC().Format(time.RFC3339)) {
		t.Errorf("the detail does not carry the wake time: %q", c.Details[0])
	}
}

// No cooldown means no check: the report does not carry an empty one.
func TestDoctorOmitsTheCooldownCheckWhenThereIsNoCooldown(t *testing.T) {
	d := cooldownDoc(t)
	if _, found := doctorCooldownCheck(d, []string{"box"}); found {
		t.Error("a cooldown check was reported with no cooldown in force")
	}
}

// An expired cooldown is not in force, so nothing is reported.
func TestDoctorIgnoresAnExpiredCooldown(t *testing.T) {
	d := cooldownDoc(t)
	if err := cooldown.Save(d.Dir, "work", "machine_cooldown", time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, found := doctorCooldownCheck(d, []string{"box"}); found {
		t.Error("an expired cooldown was reported")
	}
}

// A cooldown on an origin the selection does not use is not the
// operator's problem.
func TestDoctorIgnoresACooldownOnAnUnselectedOrigin(t *testing.T) {
	d := cooldownDoc(t)
	other := "other"
	d.Config.Machines["elsewhere"] = config.Machine{Origin: &other}
	if err := cooldown.Save(d.Dir, "other", "machine_cooldown", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, found := doctorCooldownCheck(d, []string{"box"}); found {
		t.Error("a cooldown on an unselected origin was reported")
	}
}
