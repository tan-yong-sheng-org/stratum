package apply

import (
	"errors"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/usage"
)

// countedVerbs are the origin verbs that consume provider resources. The
// read-only queries - exists, list, info, usage, ssh-config, url, secrets -
// are left out: they do not move the provider's meter, so counting them
// would bury the numbers that matter.
var countedVerbs = map[string]bool{
	"create":   true,
	"start":    true,
	"stop":     true,
	"delete":   true,
	"exec":     true,
	"push":     true,
	"pull":     true,
	"snapshot": true,
}

// countInstanceVerb records one invocation of an origin verb.
//
// The tally is best-effort: it must never fail an apply, so a write error is
// dropped on purpose.
func countInstanceVerb(d *config.Doc, instance, verb string) {
	if d == nil || instance == "" || !countedVerbs[verb] {
		return
	}
	_ = usage.Count(d.Dir, instance, verb)
}

// countVerb records one invocation of a verb on this context's origin.
func (c *ctx) countVerb(verb string) {
	if c == nil || c.d == nil {
		return
	}
	countInstanceVerb(c.d, originInstance(c.d, c.m), verb)
}

// originRan reports whether an origin call reached the origin.
//
// A call that failed before its script started did not reach the provider, so
// there is nothing to count. A call that was cut short after the script
// started did: the provider metered it, so the tally carries it.
func originRan(err error) bool {
	if err == nil {
		return true
	}
	var started *originStartedError
	return errors.As(err, &started)
}
