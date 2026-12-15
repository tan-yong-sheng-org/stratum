package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/kit"
)

// kitFixture builds a config directory with its own kit plugins and returns
// the config dir path.
func kitFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeKitFile(t, dir, "config.toml", `
[kit]
version = 1
`)
	writeKitFile(t, dir, "components/pi/component.toml", `
name = "pi"
version = "1.0.0"
min_kit_version = 1
kind = "install"
runtime = "bare"
install = "install.sh"
install_version = "latest"
`)
	writeKitFile(t, dir, "schema/config.schema.json", "{}")
	return dir
}

// writeKitFile writes a file under dir.
func writeKitFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestKitSourceResolution covers the resolution order: the configured source
// wins, then the env override, then a self-contained config dir.
func TestKitSourceResolution(t *testing.T) {
	dir := kitFixture(t)

	t.Run("self-contained config dir is its own source", func(t *testing.T) {
		t.Setenv("STRATUM_KIT_SOURCE", "")
		if got := config.KitSource(dir, ""); got != dir {
			t.Fatalf("KitSource = %q, want %q", got, dir)
		}
	})

	t.Run("configured source wins", func(t *testing.T) {
		t.Setenv("STRATUM_KIT_SOURCE", "/from/env")
		if got := config.KitSource(dir, "/from/config"); got != "/from/config" {
			t.Fatalf("KitSource = %q, want /from/config", got)
		}
	})

	t.Run("env override is used when config is silent", func(t *testing.T) {
		t.Setenv("STRATUM_KIT_SOURCE", "/from/env")
		if got := config.KitSource(dir, ""); got != "/from/env" {
			t.Fatalf("KitSource = %q, want /from/env", got)
		}
	})

	t.Run("clean config dir falls back to the kit dir", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("STRATUM_KIT_SOURCE", "")
		kit := filepath.Join(home, ".stratum", "kit")
		writeKitFile(t, home, ".stratum/kit/components/pi/component.toml", "name = \"pi\"\n")
		clean := t.TempDir()
		if got := config.KitSource(clean, ""); got != kit {
			t.Fatalf("KitSource = %q, want %q", got, kit)
		}
	})
}

// TestKitStatusOnSelfContainedDir checks that status on a config dir that
// is its own source reports no drift rather than failing.
func TestKitStatusOnSelfContainedDir(t *testing.T) {
	dir := kitFixture(t)
	t.Setenv("STRATUM_KIT_DIR", "")
	t.Setenv("STRATUM_KIT_SOURCE", "")

	out := captureStdout(t, func() {
		if err := kitStatus(dir); err != nil {
			t.Fatalf("kitStatus: %v", err)
		}
	})
	if !strings.Contains(out, "kit source") {
		t.Errorf("output missing the source line:\n%s", out)
	}
}

// TestKitSyncRefusesSelfSync checks that syncing a directory onto itself is
// refused rather than silently rewriting the source.
func TestKitSyncRefusesSelfSync(t *testing.T) {
	dir := kitFixture(t)
	t.Setenv("STRATUM_KIT_DIR", dir)
	t.Setenv("STRATUM_KIT_SOURCE", "")

	err := kitSync(dir)
	if err == nil {
		t.Fatal("sync onto itself must fail")
	}
	if !strings.Contains(err.Error(), "same directory") {
		t.Errorf("error = %q, want it to say the directories are the same", err)
	}
}

// TestKitBudgetPassesOnAFittingSource checks that the budget command
// succeeds and reports when every shipped file fits.
func TestKitBudgetPassesOnAFittingSource(t *testing.T) {
	dir := kitFixture(t)
	t.Setenv("STRATUM_KIT_DIR", "")
	t.Setenv("STRATUM_KIT_SOURCE", "")

	out := captureStdout(t, func() {
		if err := kitBudget(dir); err != nil {
			t.Fatalf("kitBudget: %v", err)
		}
	})
	if !strings.Contains(out, "token budget") {
		t.Errorf("output missing the budget line:\n%s", out)
	}
}

// TestKitBudgetFailsOnAnOversizeFile checks that a shipped file over the
// limit fails the command, so the gate can be run on a kit source.
func TestKitBudgetFailsOnAnOversizeFile(t *testing.T) {
	dir := kitFixture(t)
	t.Setenv("STRATUM_KIT_DIR", "")
	t.Setenv("STRATUM_KIT_SOURCE", "")

	// A file one byte over the limit.
	writeKitFile(t, dir, "components/pi/big.sh", strings.Repeat("a", kit.BudgetMaxBytes+1))

	err := kitBudget(dir)
	if err == nil {
		t.Fatal("an oversize shipped file must fail the budget")
	}
	if !strings.Contains(err.Error(), "over the token limit") {
		t.Errorf("error = %q, want it to say a file is over the token limit", err)
	}
}

// captureStdout runs fn with stdout captured.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		var sb strings.Builder
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				sb.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		done <- sb.String()
	}()
	fn()
	w.Close()
	os.Stdout = old
	return <-done
}

// TestRunKitNamesEveryVerb covers the two places a reader looks to learn
// which kit subcommands exist: the runKit doc comment and the error the
// command prints when it does not recognise the verb.
//
// A verb that exists in the switch but not in either message is a verb a
// user cannot discover. Both messages have to name all three.
func TestRunKitNamesEveryVerb(t *testing.T) {
	verbs := []string{"status", "sync", "budget"}

	// The error for no verb at all.
	err := runKit(nil)
	if err == nil {
		t.Fatal("runKit with no verb must fail")
	}
	for _, v := range verbs {
		if !strings.Contains(err.Error(), v) {
			t.Errorf("no-verb error %q does not name %q", err, v)
		}
	}

	// The error for a verb that does not exist.
	err = runKit([]string{"nope"})
	if err == nil {
		t.Fatal("runKit with an unknown verb must fail")
	}
	for _, v := range verbs {
		if !strings.Contains(err.Error(), v) {
			t.Errorf("unknown-verb error %q does not name %q", err, v)
		}
	}

	// The doc comment on runKit.
	doc := runKitDocComment(t)
	for _, v := range verbs {
		if !strings.Contains(doc, v) {
			t.Errorf("the runKit doc comment does not name %q:\n%s", v, doc)
		}
	}
}

// runKitDocComment returns the doc comment written above runKit in this
// package's source, so the test checks the comment a reader actually sees
// rather than a copy of it.
func runKitDocComment(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("kit.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(src), "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "func runKit(") {
			continue
		}
		var comment []string
		for j := i - 1; j >= 0; j-- {
			trimmed := strings.TrimSpace(lines[j])
			if strings.HasPrefix(trimmed, "//") {
				comment = append([]string{trimmed}, comment...)
				continue
			}
			break
		}
		return strings.Join(comment, "\n")
	}
	t.Fatal("could not find runKit in kit.go")
	return ""
}
