package apply

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestSafeRelPath(t *testing.T) {
	valid := []string{".config/stratum/machine.env", ".profile", "a/b-c_d.1"}
	for _, p := range valid {
		if !safeRelPath(p) {
			t.Errorf("safeRelPath(%q) = false, want true", p)
		}
	}
	invalid := []string{"", "/abs/path", "../escape", "a/../b", "a;b", "a$(x)", "a b", "a'b"}
	for _, p := range invalid {
		if safeRelPath(p) {
			t.Errorf("safeRelPath(%q) = true, want false", p)
		}
	}
}

func TestKitEnvInstallScript(t *testing.T) {
	script := kitEnvInstallScript("/tmp/stratum-x/secrets/machine.env")
	for _, want := range []string{
		"chmod 600 '/tmp/stratum-x/secrets/machine.env'",
		kitEnvProfileLine,
		"STRATUM_KIT_RECEIPT",
		kitReceiptName,
		"install -m 600",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("install script missing %q\n---\n%s", want, script)
		}
	}
	// The profile line must be appended at most once.
	if !strings.Contains(script, "grep -qF -- "+shellQuote(kitEnvProfileLine)) {
		t.Errorf("install script lost the canonical-line idempotency check\n%s", script)
	}
	assertShellSyntax(t, script)
}

func TestKitTeardownScriptFullReceipt(t *testing.T) {
	r := kitReceipt{
		Version: 1,
		MachineEnv: &kitEnvLanding{
			Path:        ".config/stratum/machine.env",
			Mode:        "0600",
			SHA256:      strings.Repeat("a", 64),
			Profile:     ".profile",
			ProfileLine: kitEnvProfileLine,
		},
		WrittenAt: "2026-12-02T00:00:00Z",
	}
	script, err := kitTeardownScript(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		// The digest tool is chosen and vetted on the target, not looked
		// up by name. A name lookup would let the caller pick the program
		// that decides whether its own file is deleted.
		`stratum_digest "$HOME/.config/stratum/machine.env"`,
		"/usr/bin/sha256sum",
		// The file-mutating commands are pinned to absolute paths too:
		// the digest chooses WHICH file to delete, these decide WHETHER.
		`"$stratum_grep" -qxF -- `,
		`"$stratum_grep" -vxF -- `,
		`"$stratum_rm" -f "$HOME/.config/stratum/stratum.json"`,
		`"$stratum_rmdir" "$HOME/.config/stratum"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("teardown script missing %q\n---\n%s", want, script)
		}
	}
	// The profile line is removed only on an exact match.
	if !strings.Contains(script, "-qxF") {
		t.Errorf("teardown must check the exact line before removing it\n%s", script)
	}
	assertShellSyntax(t, script)
}

func TestKitTeardownScriptEmptyReceipt(t *testing.T) {
	script, err := kitTeardownScript(kitReceipt{Version: 1})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "machine.env") {
		t.Errorf("empty receipt must not touch machine.env\n%s", script)
	}
	if !strings.Contains(script, kitReceiptName) {
		t.Errorf("empty receipt must still remove the receipt\n%s", script)
	}
}

func TestKitTeardownScriptRejectsUnsafePath(t *testing.T) {
	r := kitReceipt{MachineEnv: &kitEnvLanding{Path: "../escape", Profile: ".profile"}}
	if _, err := kitTeardownScript(r); err == nil {
		t.Fatal("expected unsafe path error")
	}
	r = kitReceipt{MachineEnv: &kitEnvLanding{Path: ".config/stratum/machine.env", Profile: "a;rm -rf /", SHA256: strings.Repeat("a", 64)}}
	if _, err := kitTeardownScript(r); err == nil {
		t.Fatal("expected unsafe profile error")
	}
	r = kitReceipt{MachineEnv: &kitEnvLanding{Path: ".config/stratum/machine.env", Profile: ".profile", SHA256: "not-a-hash"}}
	if _, err := kitTeardownScript(r); err == nil {
		t.Fatal("expected invalid hash error")
	}
}

func assertShellSyntax(t *testing.T, script string) {
	t.Helper()
	cmd := exec.Command("bash", "-n")
	cmd.Stdin = strings.NewReader(script)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generated shell script has invalid syntax: %v: %s\n%s", err, output, script)
	}
}

func TestKitReceiptRoundTrip(t *testing.T) {
	r := kitReceipt{
		Version: 1,
		MachineEnv: &kitEnvLanding{
			Path:        ".config/stratum/machine.env",
			Mode:        "0600",
			SHA256:      strings.Repeat("d", 64),
			Profile:     ".profile",
			ProfileLine: kitEnvProfileLine,
		},
		WrittenAt: "2026-12-02T17:24:00Z",
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back kitReceipt
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatal(err)
	}
	if back.MachineEnv == nil || back.MachineEnv.SHA256 != strings.Repeat("d", 64) ||
		back.MachineEnv.ProfileLine != kitEnvProfileLine {
		t.Fatalf("round trip lost data: %+v", back)
	}
	// The receipt must never carry a secret value: only paths, mode, hash.
	if strings.Contains(string(data), "export ") {
		t.Fatalf("receipt contains env content: %s", data)
	}
}
