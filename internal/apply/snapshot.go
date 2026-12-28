// Snapshot save and list are the origin's snapshot verbs, exposed so a
// prepared machine can be captured without running the vendor CLI by hand
// and pasting its id into config.toml.
//
// Restore is deliberately absent: creating a machine from a snapshot stays
// declarative through origin_settings.snapshot, so the kit never grows a
// second way to create a machine. The verb produces an id; apply consumes
// one.

package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// SnapshotOptions names the machine whose origin takes or lists the
// snapshot, and the optional snapshot name.
type SnapshotOptions struct {
	Host string // the machine whose origin answers
	Name string // optional snapshot name for save
}

// SnapshotSave captures a snapshot of a prepared machine and prints the
// origin's answer: the snapshot id to put in origin_settings.snapshot.
func SnapshotSave(d *config.Doc, opts SnapshotOptions) error {
	return snapshot(d, opts, "save")
}

// SnapshotList lists the account's snapshots. The machine only chooses
// which origin answers: snapshots belong to the account, not the machine.
func SnapshotList(d *config.Doc, opts SnapshotOptions) error {
	return snapshot(d, opts, "list")
}

func snapshot(d *config.Doc, opts SnapshotOptions, sub string) error {
	t, err := snapshotTarget(d, opts.Host)
	if err != nil {
		return err
	}

	args := []string{"snapshot", sub}
	if sub == "save" {
		args = append(args, t.name)
		if opts.Name != "" {
			args = append(args, opts.Name)
		}
	}

	out, code, err := runCapture(t.script, args, t.env)
	if err != nil {
		return fmt.Errorf("%s: origin snapshot %s: %w", t.name, sub, err)
	}
	// Only a snapshot that stores something moves the provider's meter; the
	// list sub-command is a read.
	if sub == "save" {
		countInstanceVerb(d, t.instance, "snapshot")
	}
	if code != 0 {
		return fmt.Errorf("%s: origin snapshot %s exited %d: %s", t.name, sub, code, strings.TrimSpace(out))
	}
	// The output is the payload - an id, or a JSON list - so print it as
	// the origin wrote it rather than wrapping it in a sentence.
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	fmt.Print(out)
	return nil
}

// snapshotTarget resolves the one machine a snapshot run reads, refusing
// before anything runs when the machine, its origin, or the origin's
// snapshot verb is missing.
func snapshotTarget(d *config.Doc, name string) (lifecycleTarget, error) {
	if name == "" {
		return lifecycleTarget{}, fmt.Errorf("name a machine with --host")
	}
	m, ok := d.Config.Machines[name]
	if !ok {
		return lifecycleTarget{}, fmt.Errorf("no machine named %q", name)
	}
	if m.Origin == nil {
		return lifecycleTarget{}, fmt.Errorf("machine %q has no origin; stratum cannot snapshot it", name)
	}
	instance := *m.Origin
	inst, ok := d.Config.Origins[instance]
	if !ok {
		return lifecycleTarget{}, fmt.Errorf("origin %q is not declared in config.toml [origins]", instance)
	}
	plugin := d.Origins[inst.Type]
	if plugin == nil {
		return lifecycleTarget{}, fmt.Errorf("origin plugin %q is not loaded", inst.Type)
	}
	if !hasVerb(plugin.Verbs, "snapshot") {
		return lifecycleTarget{}, fmt.Errorf("origin %s (%s) does not support the %q verb", instance, inst.Type, "snapshot")
	}
	script, err := originScript(d, inst.Type)
	if err != nil {
		return lifecycleTarget{}, err
	}
	env, err := originEnv(d, instance, inst, m)
	if err != nil {
		return lifecycleTarget{}, err
	}
	return lifecycleTarget{name: name, instance: instance, typ: inst.Type, script: script, env: env}, nil
}
