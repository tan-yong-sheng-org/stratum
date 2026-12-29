package webui

// The checks for the wording the screens share: a problem, a note, an
// origin and a secret place all read as sentences.

import (
	"errors"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// TestSecretPlacesNamesOnePlaceOnce checks that secrets which share a
// place are named together under it. The operator should not read the same
// file name once per secret.
func TestSecretPlacesNamesOnePlaceOnce(t *testing.T) {
	doc := &config.Doc{
		Dir:    "/tmp/fleet",
		Config: &config.Config{Secrets: map[string]config.Secret{}},
	}
	got := secretPlaces(doc, []string{"one", "two", "three"})
	if strings.Count(got, "/tmp/fleet") != 1 {
		t.Errorf("place should be named once: got %q", got)
	}
	for _, want := range []string{"one", "two", "three"} {
		if !strings.Contains(got, want) {
			t.Errorf("place should name %s: got %q", want, got)
		}
	}
}

// TestPlainProblemNamesTheProvider checks that an origin that did not
// answer reads as a sentence. Instance names are often plain English
// words, and an unquoted name reads as a broken sentence.
func TestPlainProblemNamesTheProvider(t *testing.T) {
	got := plainProblem(nil, "origin work: list output: list exited 2")
	want := "The origin 'work' did not answer"
	if got.Title != want {
		t.Errorf("title: got %q, want %q", got.Title, want)
	}
}

// TestPlainProblemExplainsTheExitCode checks that the body of a failed
// listing reads as a sentence. A raw "list exited 2" tells a first-time
// operator nothing about what stopped.
func TestPlainProblemExplainsTheExitCode(t *testing.T) {
	got := plainProblem(nil, "origin work: list exited 2")
	want := "Stratum asked that origin which machines it has, and the answer was an error (code 2)."
	if got.Body != want {
		t.Errorf("body: got %q, want %q", got.Body, want)
	}
}

// TestPlainNoteNamesTheOrigin checks that a raw status note is rewritten
// before it reaches the operator. The note names the internal origin key,
// which is not a word the operator uses.
func TestPlainNoteNamesTheOrigin(t *testing.T) {
	got, keep := plainNote("origin work could not be listed")
	want := "The origin 'work' did not answer, so this machine's state is unknown."
	if !keep {
		t.Fatal("the note should be kept")
	}
	if got != want {
		t.Errorf("note: got %q, want %q", got, want)
	}
	raw, keep := plainNote("something else entirely")
	if !keep || raw != "something else entirely" {
		t.Errorf("unrelated note should pass through: got %q", raw)
	}
}

// TestPlainNoteExplainsTheMachineNotes checks that the raw notes of the
// status layer reach the operator as sentences. A line of plumbing next to
// the Checks block reads as a second verdict on the same thing, and it
// contradicts the Checks when it does not.
func TestPlainNoteExplainsTheMachineNotes(t *testing.T) {
	cases := []struct {
		in, want string
		keep     bool
	}{
		{
			in:   "live: unreachable: origin exec exited 2",
			want: "Stratum asked its origin to check the machine, and the answer was an error (code 2).",
			keep: true,
		},
		{
			in:   "live skipped: no origin (ssh machines are not probed)",
			want: "Stratum did not check whether it is live: it is reached directly, so there is no origin to ask.",
			keep: true,
		},
		{
			in:   "agent pi missing: config.json",
			want: "The agent pi is not set up on this machine yet: config.json is missing.",
			keep: true,
		},
		{
			in:   "agent pi drift: config.json",
			want: "The agent pi does not match the rest of the fleet: config.json is different here.",
			keep: true,
		},
		{
			in:   "agent pi match: config.json",
			want: "",
			keep: false,
		},
	}
	for _, c := range cases {
		got, keep := plainNote(c.in)
		if keep != c.keep {
			t.Errorf("%q: kept %v, want %v", c.in, keep, c.keep)
			continue
		}
		if got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

// TestOriginLabelNamesTheInstance checks that a machine says where it lives
// the way the operator says it: by the account, not by the plugin type.
func TestOriginLabelNamesTheInstance(t *testing.T) {
	cases := []struct{ in, want string }{
		{"instabox/work", "origin 'work'"},
		{"ssh/personal", "origin 'personal' (another computer)"},
		{"local/here", "origin 'here' (this computer)"},
		{"none", "no origin"},
	}
	for _, c := range cases {
		got := originLabel(c.in)
		if !strings.Contains(got, c.want) {
			t.Errorf("originLabel(%q): got %q, want it to contain %q", c.in, got, c.want)
		}
	}
}

// TestStartFailureNamesTheMissingValue checks that a plugin error about a
// missing value reaches the operator as a sentence, not as a raw log line.
func TestStartFailureNamesTheMissingValue(t *testing.T) {
	got := startFailure(errors.New("[FAIL] INSTABOX_API_KEY is not set (auth.json origins.<instance>.api_key)"), nil, "")
	if !strings.Contains(got, "INSTABOX_API_KEY") {
		t.Errorf("should name the value: got %q", got)
	}
	if strings.Contains(got, "[FAIL]") || strings.Contains(got, "auth.json") {
		t.Errorf("should not show the raw plugin text: got %q", got)
	}
}
