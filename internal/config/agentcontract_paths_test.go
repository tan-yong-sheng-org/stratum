package config

import (
	"strings"
	"testing"
)

// --- control characters ---------------------------------------------------

// TestValidateAgentConfigPathsRejectsControlCharacters: a declared path is
// printed by the probe as "<path>\t<hash>", so a TAB or a NEWLINE in the
// path collides with the delimiter and makes the parsed output ambiguous.
// A path carrying one could forge a hash line, so it must be rejected
// before it ever reaches a machine.
func TestValidateAgentConfigPathsRejectsControlCharacters(t *testing.T) {
	for _, bad := range []string{"config\t.json", "skills\nAGENTS.md", "a\rb", "bell\x07", "del\x7f"} {
		c := &Component{
			Name: "pi", Kind: KindAgent,
			Agent: &AgentContract{
				ConfigDir:     "~/.pi/agent",
				PortablePaths: []string{bad},
			},
		}

		problems := ValidateAgentContract("at", c)
		var joined []string
		for _, p := range problems {
			joined = append(joined, p.Msg)
		}
		if !strings.Contains(strings.Join(joined, "\n"), "control character") {
			t.Errorf("path %q: problems = %v, want a control character problem", bad, joined)
		}
	}
}

// TestValidateAgentConfigPathsAcceptsOrdinaryPaths: the control-character
// check must not reject a path that merely looks unusual.
func TestValidateAgentConfigPathsAcceptsOrdinaryPaths(t *testing.T) {
	c := &Component{
		Name: "pi", Kind: KindAgent,
		Agent: &AgentContract{
			ConfigDir:     "~/.pi/agent",
			PortablePaths: []string{"config.json", "skills/", "a b/c-d_e.json"},
		},
	}

	if problems := ValidateAgentContract("at", c); len(problems) != 0 {
		t.Errorf("problems = %v, want none", problems)
	}
}

// --- root path ------------------------------------------------------------

// TestAgentConfigPathKeyKeepsTheRoot: the filesystem root must canonicalize
// to the root. Trimming the trailing slash off "/" would leave an empty
// path, which cleans to "." and would name the current directory instead.
func TestAgentConfigPathKeyKeepsTheRoot(t *testing.T) {
	a := &AgentContract{ConfigDir: "~/.pi/agent"}

	for _, in := range []string{"/", "//"} {
		got := AgentConfigPathKey(a, in)
		if got != "/" {
			t.Errorf("AgentConfigPathKey(%q) = %q, want %q", in, got, "/")
		}
	}
}

// TestAgentConfigPathKeyNeverYieldsDot: a path that cleans to "." names the
// directory the probe runs in. It must have no key rather than the key ".".
func TestAgentConfigPathKeyNeverYieldsDot(t *testing.T) {
	a := &AgentContract{ConfigDir: ""}

	if got := AgentConfigPathKey(a, "."); got != "" {
		t.Errorf("AgentConfigPathKey(%q) = %q, want no key", ".", got)
	}
}

// --- $ prefixed names -----------------------------------------------------

// TestAgentConfigPathKeyResolvesNonHomeDollarNames: only $HOME is
// home-rooted. "$FOO/bar" names a variable the probe's shell never
// expands, so treating it as rooted would make the key a path nothing on
// the machine has. It is a relative declaration and resolves against the
// agent's config dir.
func TestAgentConfigPathKeyResolvesNonHomeDollarNames(t *testing.T) {
	a := &AgentContract{ConfigDir: "~/.pi/agent"}

	got := AgentConfigPathKey(a, "$FOO/bar")
	want := "$HOME/.pi/agent/$FOO/bar"
	if got != want {
		t.Errorf("AgentConfigPathKey(%q) = %q, want %q", "$FOO/bar", got, want)
	}
	if strings.HasPrefix(got, "$FOO") {
		t.Errorf("AgentConfigPathKey(%q) = %q, want it resolved against the config dir", "$FOO/bar", got)
	}
}

// TestAgentConfigPathKeyKeepsHomeRooted: $HOME and ~ still collapse to the
// one home-rooted spelling, so the probe expands it.
func TestAgentConfigPathKeyKeepsHomeRooted(t *testing.T) {
	a := &AgentContract{ConfigDir: "~/.pi/agent"}

	for _, in := range []string{"$HOME/x", "~/x"} {
		got := AgentConfigPathKey(a, in)
		if got != "$HOME/x" {
			t.Errorf("AgentConfigPathKey(%q) = %q, want %q", in, got, "$HOME/x")
		}
	}
}
