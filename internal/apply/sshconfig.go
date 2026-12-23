// The ssh_config grammar, and the host-key rule on top of it.
//
// An origin hands out the ssh_config block for a machine, and the kit
// writes that block into a file ssh reads with -F. The block is the only
// config ssh sees, so a directive in it decides what the operator's
// session is checked against. The kit therefore reads a block the way ssh
// reads it - the same keyword, the same values - and refuses a block
// that leaves the host key unverified.
//
// Both paths that hand a block to ssh use this file: the ssh path in
// ssh.go and the client link path in clienthash.go.

package apply

import (
	"fmt"
	"path"
	"strings"
)

// sshDirective is one directive of an ssh_config file: the keyword and
// the values ssh reads for it.
type sshDirective struct {
	Keyword string   // the keyword, lower-cased
	Values  []string // the values, unquoted
}

// sshParseLine reads one line of an ssh_config file the way ssh reads
// it, and returns the keyword and its values. ok is false for a blank
// line, a comment, and a line with no keyword.
//
// ssh takes a keyword and its value in several shapes: "Keyword value",
// "Keyword=value", "Keyword = value" and "Keyword= value" all name the
// same keyword, and a value may be written in quotes. A vendor's CLI
// writes one shape or the other, so the kit accepts all of them.
func sshParseLine(line string) (sshDirective, bool) {
	s := strings.TrimLeft(line, " \t")
	if s == "" || s[0] == '#' {
		return sshDirective{}, false
	}
	// The keyword ends at the first space, tab or '='.
	end := 0
	for end < len(s) && s[end] != ' ' && s[end] != '\t' && s[end] != '=' {
		end++
	}
	keyword := s[:end]
	if keyword == "" {
		return sshDirective{}, false
	}
	rest := strings.TrimLeft(s[end:], " \t")
	// The '=' may sit against the keyword or on its own, with spaces
	// around it. Either way it separates the keyword from its value.
	rest = strings.TrimLeft(strings.TrimPrefix(rest, "="), " \t")
	return sshDirective{
		Keyword: strings.ToLower(keyword),
		Values:  sshParseValues(rest),
	}, true
}

// sshParseValues reads the values of an ssh_config directive. A value is
// a run of non-space characters, or a run inside quotes - ssh strips the
// quotes, and a double-quoted value may hold an escaped quote.
func sshParseValues(s string) []string {
	var values []string
	for i := 0; i < len(s); {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			break
		}
		if s[i] == '"' || s[i] == '\'' {
			quote := s[i]
			i++
			var value strings.Builder
			for i < len(s) && s[i] != quote {
				if quote == '"' && s[i] == '\\' && i+1 < len(s) {
					i++
					value.WriteByte(s[i])
					i++
					continue
				}
				value.WriteByte(s[i])
				i++
			}
			if i < len(s) {
				i++ // the closing quote
			}
			values = append(values, value.String())
			continue
		}
		start := i
		for i < len(s) && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		values = append(values, s[start:i])
	}
	return values
}

// sshFirstDirective returns the first occurrence of a keyword in a
// block. ssh reads the first occurrence of a directive and ignores the
// later ones, so the first one is the value that decides what ssh does.
func sshFirstDirective(block, keyword string) (sshDirective, bool) {
	for _, line := range strings.Split(block, "\n") {
		d, ok := sshParseLine(line)
		if !ok || d.Keyword != keyword {
			continue
		}
		return d, true
	}
	return sshDirective{}, false
}

// sshHostKeyChecking are the StrictHostKeyChecking values the kit
// accepts: yes refuses an unknown host key, ask asks the operator, and
// accept-new takes a host key the first time and refuses a changed one.
// The other values - no and off - accept whatever host answers.
var sshHostKeyChecking = map[string]bool{
	"yes": true, "ask": true, "accept-new": true,
}

// sshKnownHostsDirectives are the ssh_config directives that name the
// files ssh reads host keys from.
var sshKnownHostsDirectives = []string{"userknownhostsfile", "globalknownhostsfile"}

// sshHostKeysVerified refuses a block that leaves the host key
// unverified.
//
// The block comes from the origin's control plane, and the kit hands it
// to ssh as the only config ssh reads, so a directive in it decides
// whether the operator's session is checked at all. StrictHostKeyChecking
// no (and off) accepts whatever host answers, and a known hosts file of
// /dev/null (or none) turns that source of keys off.
//
// The kit refuses such a block by name rather than dropping the
// directive: a dropped StrictHostKeyChecking leaves ssh's own default in
// place, and the default is not what the origin asked for.
//
// The block that is checked is the one ssh will read - the directives
// the kit kept - and the values are read the way ssh reads them: a
// quoted value is unquoted, and the first occurrence of a directive is
// the one that counts.
func sshHostKeysVerified(block string) error {
	if d, ok := sshFirstDirective(block, "stricthostkeychecking"); ok {
		switch {
		case len(d.Values) == 0:
			return fmt.Errorf("sets %q with no value, which ssh refuses", d.Keyword)
		case len(d.Values) > 1:
			return fmt.Errorf("sets %q to more than one value, which ssh refuses", d.Keyword)
		case !sshHostKeyChecking[strings.ToLower(d.Values[0])]:
			return fmt.Errorf("sets %q to %q, which leaves the host key unverified", d.Keyword, d.Values[0])
		}
	}
	for _, keyword := range sshKnownHostsDirectives {
		d, ok := sshFirstDirective(block, keyword)
		if !ok {
			continue
		}
		for _, value := range d.Values {
			switch {
			case value == "":
				return fmt.Errorf("points %q at an empty path, which turns that source of keys off", d.Keyword)
			case strings.EqualFold(value, "none"):
				return fmt.Errorf("points %q at %q, which turns that source of keys off", d.Keyword, value)
			case sshIsNullDevice(value):
				return fmt.Errorf("points %q at %q, which turns that source of keys off", d.Keyword, value)
			}
		}
	}
	return nil
}

// sshIsNullDevice reports whether a path names the null device. ssh
// opens the path as it is written, so the spellings of /dev/null all
// name the same file.
func sshIsNullDevice(value string) bool {
	return path.Clean(value) == "/dev/null"
}
