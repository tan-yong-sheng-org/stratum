package docslint

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// adrStatusOpeners are the words a decision record's Status line may open
// with. A record that does not say where it stands is not usable: the
// reader cannot tell a decision in force from a proposal.
var adrStatusOpeners = []string{
	"Accepted",
	"Proposed",
	"Partially implemented",
	"Superseded",
	"Rejected",
}

// adrUnimplemented are the words an Accepted record may not carry in its
// Status block.
//
// "Accepted" says the decision is in force. If part of it is still to be
// built, the honest word is "Partially implemented". The two states are
// different promises to a reader, and the corpus already had one record
// claiming both at once.
var adrUnimplemented = []string{
	"pending",
	"not yet implemented",
	"not implemented",
	"deferred",
}

// adrRefRe matches a reference to a decision record, such as ADR-007.
//
// The optional group is the marker for a record that lives in another
// project. A bare ADR-NNN is a reference to a record in this repository,
// and it has to resolve. The id is bounded on both sides, so ADR-0012 is
// not read as a reference to ADR-001.
var adrRefRe = regexp.MustCompile(`\bADR-\d{3}\b(\s*\(external\))?`)

// adrMalformedRefRe matches a decision-record reference with more than
// three digits. It points at nothing.
var adrMalformedRefRe = regexp.MustCompile(`\bADR-\d{4,}\b`)

// adrOpenerRe matches a status opener at the start of a line. The opener
// has to end at a word boundary or an explicit separator, so a status of
// "Acceptedly" does not pass as "Accepted".
func adrOpenerRe(candidate string) *regexp.Regexp {
	return regexp.MustCompile(`^` + regexp.QuoteMeta(candidate) + `($|[\s:.-])`)
}

// adrWordRe matches a phrase on word boundaries. A raw substring check
// would fail a valid record because "pending" sits inside "depending".
func adrWordRe(word string) *regexp.Regexp {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(word) + `\b`)
}

// TestADRStatusLines checks that every decision record says where it
// stands.
//
// The corpus had a record whose Status read "Accepted" and then, three
// lines down, listed a part of the decision that was not built. Both
// halves were true of different things, and a reader who believed the
// first half was misled.
func TestADRStatusLines(t *testing.T) {
	for _, path := range adrFiles(t) {
		text := readRepoFile(t, path)
		block, ok := sectionAfter(text, "## Status")
		if !ok {
			t.Errorf("%s has no '## Status' section; a decision record must say where it stands", path)
			continue
		}
		first := firstLine(block)
		opener := ""
		for _, candidate := range adrStatusOpeners {
			if adrOpenerRe(candidate).MatchString(first) {
				opener = candidate
				break
			}
		}
		if opener == "" {
			t.Errorf("%s opens its Status with %q; it must open with one of %s",
				path, first, strings.Join(adrStatusOpeners, ", "))
			continue
		}
		if opener != "Accepted" {
			continue
		}
		lower := strings.ToLower(block)
		for _, word := range adrUnimplemented {
			if adrWordRe(word).MatchString(lower) {
				t.Errorf("%s is Accepted but its Status says %q; a decision that is not fully built is 'Partially implemented'",
					path, word)
			}
		}
	}
}

// TestADRReferencesResolve checks that every reference to a decision
// record in this repository points at a record that exists.
//
// A reference to a record that is not here is a dead end for the reader
// and a silent error for the writer. A reference to a record in another
// project is fine, and has to say so: `ADR-018 (external)`.
func TestADRReferencesResolve(t *testing.T) {
	known := map[string]bool{}
	for _, path := range adrFiles(t) {
		ref := adrRefRe.FindString(filepath.Base(path))
		if ref != "" {
			known[ref] = true
		}
	}
	if len(known) == 0 {
		t.Fatalf("no decision records found under docs/adr")
	}
	for _, path := range markdownFiles(t, ".") {
		text := readRepoFile(t, path)
		if m := adrMalformedRefRe.FindString(text); m != "" {
			t.Errorf("%s references %s, which is not a decision-record id; a reference is ADR-NNN", path, m)
		}
		for _, match := range adrRefRe.FindAllStringSubmatch(text, -1) {
			if match[1] != "" {
				continue // a record in another project
			}
			if !known[match[0]] {
				t.Errorf("%s references %s, which is not in docs/adr; a reference to another project's record must say %q",
					path, match[0], "ADR-NNN (external)")
			}
		}
	}
}

// adrFiles returns the decision records under docs/adr, as paths relative
// to the repository root.
func adrFiles(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join(repoRoot(t), "docs", "adr")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read docs/adr: %v", err)
	}
	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, "ADR-") || !strings.HasSuffix(name, ".md") {
			continue
		}
		out = append(out, "docs/adr/"+name)
	}
	return out
}

// sectionAfter returns the body of the markdown section that follows a
// heading line.
func sectionAfter(text, heading string) (string, bool) {
	lines := strings.Split(text, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return "", false
	}
	var body []string
	for _, line := range lines[start:] {
		if strings.HasPrefix(line, "## ") {
			break
		}
		body = append(body, line)
	}
	return strings.Join(body, "\n"), true
}

// firstLine returns the first line of a block that has text on it.
func firstLine(block string) string {
	for _, line := range strings.Split(block, "\n") {
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}
