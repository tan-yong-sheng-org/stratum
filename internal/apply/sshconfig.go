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
	"os"
	"os/user"
	"path"
	"regexp"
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

// sshParseValues reads the values of an ssh_config directive.
//
// ssh splits the rest of a line into values at whitespace, strips the
// quotes anywhere in a value - so "/dev/"null"" is the null device - and
// lets a backslash escape the character after it. A value that starts
// with '#' is a comment, and the rest of the line is not read.
func sshParseValues(s string) []string {
	var values []string
	var value strings.Builder
	started := false
	for i := 0; i < len(s); {
		switch c := s[i]; {
		case c == ' ' || c == '\t':
			if started {
				values = append(values, value.String())
				value.Reset()
				started = false
			}
			i++
		case c == '#' && !started:
			// A '#' that starts a value begins a comment.
			return values
		case c == '\\':
			i++
			if i < len(s) {
				started = true
				value.WriteByte(s[i])
				i++
			}
		case c == '"' || c == '\'':
			started = true
			i++
			for i < len(s) && s[i] != c {
				if c == '"' && s[i] == '\\' && i+1 < len(s) {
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
		default:
			started = true
			value.WriteByte(c)
			i++
		}
	}
	if started {
		values = append(values, value.String())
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

// sshHostKeyChecking are the StrictHostKeyChecking values that keep the
// host key checked. ssh reads "yes" and "true" as yes, "ask" as ask, and
// "accept-new" as accept-new; every other value turns the check off, or
// is a value ssh itself rejects.
var sshHostKeyChecking = map[string]bool{
	"yes": true, "ask": true, "accept-new": true,
}

// sshKnownHostsDirectives are the directives that name a source of known
// host keys.
var sshKnownHostsDirectives = []string{"userknownhostsfile", "globalknownhostsfile"}

// sshHostAlias is the shape of a Host alias stratum connects to. ssh
// reads an alias that starts with a dash as an option rather than as a
// host, so "Host -oStrictHostKeyChecking=no" would turn into an option
// that turns the host key check off.
var sshHostAlias = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// sshHostAliasVerified refuses a block whose Host alias is not a plain
// name.
//
// Both paths that hand a block to ssh apply this rule. The ssh path
// connects to the alias itself, and the client link passes it on the ssh
// command line, where a leading dash is read as an option.
func sshHostAliasVerified(block string) error {
	alias := sshConfigHost(block)
	if alias == "" {
		return fmt.Errorf("printed no Host block")
	}
	if !sshHostAlias.MatchString(alias) {
		return fmt.Errorf("named a Host alias %q that stratum will not connect to", alias)
	}
	return nil
}

// sshConfigHost returns the Host alias inside an ssh_config block. The
// alias is the first pattern of the first Host line, read the way ssh
// reads it. It is not always the machine name: the altare origin prints
// "altare-<name>", so the block is the source of truth rather than the
// name that was asked for.
func sshConfigHost(block string) string {
	for _, line := range strings.Split(block, "\n") {
		d, ok := sshParseLine(line)
		if !ok || d.Keyword != "host" {
			continue
		}
		if len(d.Values) == 0 {
			return ""
		}
		return d.Values[0]
	}
	return ""
}

// sshHostKeysVerified refuses a block that leaves the host key
// unverified: a StrictHostKeyChecking that accepts whatever host
// answers, or a known hosts file that is the null device.
//
// ssh reads the first occurrence of a directive and ignores the later
// ones, so the check reads the first one.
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
			if err := sshKnownHostsPathVerified(d.Keyword, value); err != nil {
				return err
			}
		}
	}
	return nil
}

// sshKnownHostsPathVerified refuses a known hosts path that turns that
// source of keys off, and a path the kit cannot check.
//
// The path is the one ssh opens, so a path that resolves to the null
// device leaves the host key unverified.
func sshKnownHostsPathVerified(keyword, value string) error {
	switch {
	case value == "":
		return fmt.Errorf("points %q at an empty path, which turns that source of keys off", keyword)
	case strings.EqualFold(value, "none"):
		return fmt.Errorf("points %q at %q, which turns that source of keys off", keyword, value)
	}
	resolved, err := sshResolveKnownHostsPath(value)
	if err != nil {
		return fmt.Errorf("points %q at %q, which the kit cannot check: %w", keyword, value, err)
	}
	if sshIsNullDevice(resolved) {
		return fmt.Errorf("points %q at %q, which turns that source of keys off", keyword, value)
	}
	return nil
}

// sshResolveKnownHostsPath returns the path ssh opens for a known hosts
// file, or an error when the kit cannot tell what the path is.
//
// ssh expands "~" and the "%d" token to the local home directory. The
// other tokens name the remote host or the local user, which the kit
// does not know here, so a path that uses one is refused rather than
// trusted. A path that walks up with ".." is refused for the same
// reason: it reaches the null device from any directory.
func sshResolveKnownHostsPath(value string) (string, error) {
	for _, part := range strings.Split(value, "/") {
		if part == ".." {
			return "", fmt.Errorf("the path walks up out of the directory it names")
		}
	}
	home := sshLocalHome()
	if home == "" {
		return "", fmt.Errorf("the local home directory is not known")
	}
	if strings.HasPrefix(value, "~") {
		if value != "~" && !strings.HasPrefix(value, "~/") {
			return "", fmt.Errorf("the path names a home directory the kit does not know")
		}
		value = home + value[1:]
	}
	return sshExpandKnownHostsTokens(value, home)
}

// sshExpandKnownHostsTokens expands the tokens ssh expands in a known
// hosts path. Only "%d" (the local home directory) and "%%" (a literal
// '%') name something the kit knows; the rest name the remote side.
func sshExpandKnownHostsTokens(value, home string) (string, error) {
	if !strings.Contains(value, "%") {
		return value, nil
	}
	var expanded strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] != '%' {
			expanded.WriteByte(value[i])
			continue
		}
		if i+1 >= len(value) {
			return "", fmt.Errorf("the path ends with an unfinished token")
		}
		switch value[i+1] {
		case 'd':
			expanded.WriteString(home)
		case '%':
			expanded.WriteByte('%')
		default:
			return "", fmt.Errorf("the path uses the token %%%c, which the kit cannot resolve", value[i+1])
		}
		i++
	}
	return expanded.String(), nil
}

// sshLocalHome is the directory ssh expands "~" and "%d" to. ssh reads it
// from the password database, so the kit does too, and falls back to
// $HOME when the password database has no entry.
func sshLocalHome() string {
	if u, err := user.Current(); err == nil && u.HomeDir != "" {
		return u.HomeDir
	}
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return ""
}

// sshIsNullDevice reports whether a path is the null device, which turns
// a source of known host keys off.
func sshIsNullDevice(value string) bool {
	return path.Clean(value) == "/dev/null"
}
