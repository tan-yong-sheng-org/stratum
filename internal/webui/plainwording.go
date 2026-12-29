package webui

// The wording the screens share: how a problem, a note, an origin, a secret
// place and a count are put into words.

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// plainProblem rewrites one internal status problem into a sentence the
// operator can act on. An origin that did not answer stays a different
// thing from a machine that is gone.
func plainProblem(d *config.Doc, p string) Issue {
	switch {
	case strings.HasPrefix(p, "machine ") && strings.Contains(p, " is missing on origin "):
		rest := strings.TrimPrefix(p, "machine ")
		name, origin, _ := strings.Cut(rest, " is missing on origin ")
		return Issue{
			Title: name + " is gone",
			Body:  "The origin " + originName(origin) + " does not list it any more.",
		}
	case strings.HasPrefix(p, "origin plugin ") && strings.HasSuffix(p, " manifest missing"):
		kind := strings.TrimSuffix(strings.TrimPrefix(p, "origin plugin "), " manifest missing")
		return Issue{
			Title: "The " + kind + " plugin files are missing",
			Body:  "The kit has no " + kind + " plugin in it, so it cannot reach that origin.",
		}
	case strings.HasPrefix(p, "origin ") && strings.HasSuffix(p, " is not declared"):
		inst := strings.TrimSuffix(strings.TrimPrefix(p, "origin "), " is not declared")
		return Issue{
			Title: inst + " is not declared",
			Body:  "The config names an origin it does not define. Check the origins block in the fleet's config.toml.",
		}
	case strings.HasPrefix(p, "origin ") && strings.Contains(p, ": list output: "):
		inst, detail, _ := strings.Cut(strings.TrimPrefix(p, "origin "), ": list output: ")
		return Issue{
			Title: "The origin " + originName(inst) + " did not answer",
			Body:  listFailure(detail) + credentialTail(d, inst),
		}
	case strings.HasPrefix(p, "origin ") && strings.Contains(p, ": "):
		inst, detail, _ := strings.Cut(strings.TrimPrefix(p, "origin "), ": ")
		return Issue{
			Title: "The origin " + originName(inst) + " did not answer",
			Body:  listFailure(detail) + credentialTail(d, inst),
		}
	case strings.HasPrefix(p, "agent config drift: "):
		return Issue{
			Title: "The agent config has drifted",
			Body:  strings.TrimPrefix(p, "agent config drift: ") + ".",
		}
	case strings.Contains(p, ": probe ") && strings.HasSuffix(p, " failed"):
		name, rest, _ := strings.Cut(p, ": probe ")
		return Issue{
			Title: "A check failed on " + name,
			Body:  "The check for " + strings.TrimSuffix(rest, " failed") + " did not pass.",
		}
	default:
		return Issue{Title: p}
	}
}

// plainNote rewrites one internal status note into a sentence the operator
// can act on. The raw note names the internal origin key, which is not a
// word an operator uses. A note that reports nothing wrong is dropped: the
// block says what needs attention, not what is fine.
//
// The second return value says whether the note belongs on the page at all.
func plainNote(n string) (string, bool) {
	switch {
	case strings.HasPrefix(n, "origin ") && strings.HasSuffix(n, " could not be listed"):
		inst := strings.TrimSuffix(strings.TrimPrefix(n, "origin "), " could not be listed")
		return "The origin " + originName(inst) + " did not answer, so this machine's state is unknown.", true
	case strings.HasPrefix(n, "origin ") && strings.HasSuffix(n, " is not declared; remote state unknown"):
		return "The config names an origin it does not define, so this machine's state is unknown.", true
	case strings.HasPrefix(n, "origin plugin ") && strings.HasSuffix(n, " manifest missing; remote state unknown"):
		kind := strings.TrimSuffix(strings.TrimPrefix(n, "origin plugin "), " manifest missing; remote state unknown")
		return "The kit has no " + kind + " plugin in it, so this machine's state is unknown.", true
	case n == "live skipped: no origin (ssh machines are not probed)":
		return "Stratum did not check whether it is live: it is reached directly, so there is no origin to ask.", true
	case strings.HasPrefix(n, "live: unreachable: origin exec exited "):
		code := strings.TrimPrefix(n, "live: unreachable: origin exec exited ")
		return "Stratum asked its origin to check the machine, and the answer was an error (code " + code + ").", true
	case strings.HasPrefix(n, "live: "):
		return "Stratum asked its origin to check the machine, and it did not answer.", true
	case strings.HasPrefix(n, "agent "):
		// The status layer writes "agent <name> <state>: <path>", where the
		// state is match, drift or missing.
		rest := strings.TrimPrefix(n, "agent ")
		if i := strings.Index(rest, ": "); i > 0 {
			who, path := rest[:i], rest[i+2:]
			name, state := who, ""
			if j := strings.LastIndex(who, " "); j > 0 {
				name, state = who[:j], who[j+1:]
			}
			switch state {
			case "match":
				// Nothing is wrong here. The row says what needs attention.
				return "", false
			case "missing":
				return "The agent " + name + " is not set up on this machine yet: " + path + " is missing.", true
			case "drift":
				return "The agent " + name + " does not match the rest of the fleet: " + path + " is different here.", true
			}
		}
	}
	return n, true
}

// plainNotes rewrites a list of notes, so the surface never shows the
// internal wording of the status layer.
func plainNotes(notes []string) []string {
	out := make([]string, 0, len(notes))
	for _, n := range notes {
		if s, keep := plainNote(n); keep {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// originName says an origin as a name, so a sentence about it reads as a
// sentence. The name is the instance: the account the operator set up.
// Instance names are often plain English words ("work", "here"), and
// without the quotes "The origin work did not answer" reads as a broken
// sentence.
func originName(origin string) string {
	inst := origin
	if i := strings.LastIndex(inst, "/"); i >= 0 {
		inst = inst[i+1:]
	}
	return "'" + inst + "'"
}

// startFailure turns a raw plugin error into a sentence the operator can
// act on. The plugin prints the file and the key path; the operator needs
// the name of the value and where to put it.
func startFailure(err error, d *config.Doc, machine string) string {
	msg := err.Error()
	if i := strings.Index(msg, " is not set"); i > 0 {
		name := strings.TrimSpace(msg[:i])
		name = strings.TrimPrefix(name, "[FAIL]")
		name = strings.TrimSpace(name)
		if j := strings.Index(name, "]"); j >= 0 {
			name = strings.TrimSpace(name[j+1:])
		}
		if name != "" {
			return "This machine cannot run yet: the value " + name +
				" is not set. The Home screen says where to set it."
		}
	}
	// A missing auth.json used to reach the operator as a raw file path.
	// Say which value is missing and where it goes instead.
	if strings.HasPrefix(msg, "auth.json:") {
		if hint := originCredentialHint(d, machineOrigin(d, machine)); hint != "" {
			return "This machine cannot run yet: " + hint
		}
		dir := ""
		if d != nil {
			dir = d.Dir
		}
		return "This machine cannot run yet: this fleet has no auth.json file. " +
			"Create " + filepath.Join(dir, "auth.json") + " first."
	}
	return msg
}

// originLabel names where a machine lives, the way the operator says it.
// It is the origin, named by the account they set up. A machine with no
// origin is reached directly at an address.
func originLabel(origin string) string {
	if origin == "" || origin == "none" {
		return "no origin"
	}
	inst := origin
	kind := ""
	if i := strings.LastIndex(inst, "/"); i >= 0 {
		kind = inst[:i]
		inst = inst[i+1:]
	}
	if kind == "" {
		return "reached directly at " + inst
	}
	// The status layer marks a machine stratum took over with " (adopted)".
	// That is internal bookkeeping, so it is trimmed off the instance name
	// rather than shown in a label where it would read as noise.
	inst = strings.TrimSuffix(inst, " (adopted)")
	label := "origin " + originName(inst)
	switch kind {
	case "local":
		label += " (this computer)"
	case "ssh":
		label += " (another computer)"
	}
	return label
}

// listFailure turns the raw listing error into a sentence. The status
// layer reports a shell exit code; an operator needs to know the listing
// stopped, not read a fragment like "list exited 2".
func listFailure(detail string) string {
	if code, ok := strings.CutPrefix(detail, "list exited "); ok {
		return "Stratum asked that origin which machines it has, and the answer was an error (code " + code + ")."
	}
	return detail + "."
}

// secretPlaces says where the values of the named secrets go, in the words
// a first-time operator can act on. The config says where a value comes
// from; the default is the auth.json file in the config directory. Secrets
// that share one place are named together under it, so the sentence does
// not repeat the same file once per secret.
func secretPlaces(d *config.Doc, names []string) string {
	var order []string
	group := map[string][]string{}
	for _, name := range names {
		where, key := secretPlace(d, name)
		if _, ok := group[where]; !ok {
			order = append(order, where)
		}
		if key != "" {
			group[where] = append(group[where], key)
		}
	}
	var parts []string
	for _, where := range order {
		keys := group[where]
		if len(keys) == 0 {
			parts = append(parts, where)
			continue
		}
		parts = append(parts, where+", in the secrets section under "+listNames(keys))
	}
	return strings.Join(parts, " and ")
}

// listNames joins names the way a person reads a list: a, b and c.
func listNames(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// secretPlace says where one secret's value goes, and the key it sits
// under when the place holds more than one secret.
func secretPlace(d *config.Doc, name string) (string, string) {
	src := secretSource(d, name)
	switch {
	case strings.HasPrefix(src, "auth.json://"):
		return "the auth.json file in " + d.Dir, name
	case strings.HasPrefix(src, "env://"):
		return "the " + strings.TrimPrefix(src, "env://") + " environment variable", ""
	case strings.HasPrefix(src, "file://"):
		return "the file " + strings.TrimPrefix(src, "file://"), ""
	default:
		return "wherever the config points for " + name, ""
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}
