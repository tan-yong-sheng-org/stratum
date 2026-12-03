// Small predicates shared by the rest of the package.

package apply

import (
	"strings"
)

func isSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

// safeRelPath reports whether p is a plain relative path (no traversal, no
// shell metacharacters) safe to interpolate into a remote command.
func safeRelPath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "..") {
		return false
	}
	for _, r := range p {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '.' || r == '/' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

// applyComponent runs one bare component's installer on the VM.
