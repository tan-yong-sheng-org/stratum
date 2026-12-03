package apply

import "testing"

func TestIsPlaceholder(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"REPLACE_ME", true},
		{"replace_me", true},
		{"  REPLACE_ME  ", true},
		{"TODO", true},
		{"FIXME", true},
		{"CHANGEME", true},
		{"your-token", true},
		{"your-api-key", true},
		{"", false},
		{"ibk_realkey123", false},
		{"REPLACE_ME-ish", false}, // substring must not match
		{"prefix_REPLACE_ME", false},
	}
	for _, c := range cases {
		if got := isPlaceholder(c.in); got != c.want {
			t.Errorf("isPlaceholder(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
