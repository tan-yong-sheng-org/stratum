package apply

import "strings"

// Placeholder values that a committed auth.json ships with. A config dir
// copied from the repository (rather than the deployed ~/.config/stratum)
// carries these, and they must fail loudly: otherwise the operator sees a
// remote 401 from the provider and cannot tell a dead key from a template
// that was never filled in.
//
// The check is deliberately narrow. It matches whole values, not substrings,
// so a real key that happens to contain one of these words is unaffected.
var placeholderValues = map[string]bool{
	"replace_me":   true,
	"todo":         true,
	"fixme":        true,
	"changeme":     true,
	"your-token":   true,
	"your-api-key": true,
}

// IsPlaceholder reports whether v is a template value rather than a real
// credential. Comparison is case-insensitive and ignores surrounding
// whitespace, because these are typed by hand into JSON.
//
// It is exported so the web surface can tell "still the template" from
// "missing", using the same list the CLI applies.
func IsPlaceholder(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return false
	}
	return placeholderValues[v]
}
