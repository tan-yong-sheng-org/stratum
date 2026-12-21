package docslint

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// numberWords maps the small numbers a document may spell out.
var numberWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5,
	"six": 6, "seven": 7, "eight": 8, "nine": 9, "ten": 10,
}

// setOf turns a list into a set.
func setOf(list []string) map[string]bool {
	out := make(map[string]bool, len(list))
	for _, s := range list {
		out[s] = true
	}
	return out
}

// reportDiff reports the names the two sides do not share.
func reportDiff(t *testing.T, leftLabel string, left map[string]bool, rightLabel string, right map[string]bool) {
	t.Helper()
	for _, name := range missingFrom(left, right) {
		t.Errorf("%s names %q, which %s does not have", leftLabel, name, rightLabel)
	}
	for _, name := range missingFrom(right, left) {
		t.Errorf("%s is missing %q, which %s has", leftLabel, name, rightLabel)
	}
}

// missingFrom returns the names in a that b does not have.
func missingFrom(a, b map[string]bool) []string {
	var out []string
	for name := range a {
		if !b[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// statedCount reads the number a document states before a phrase, for
// example the "Four" in "Four component kinds".
func statedCount(t *testing.T, text, phrase string) int {
	t.Helper()
	for _, line := range strings.Split(text, "\n") {
		idx := strings.Index(line, phrase)
		if idx < 0 {
			continue
		}
		head := strings.TrimSpace(line[:idx])
		if head == "" {
			continue
		}
		words := strings.Fields(head)
		last := strings.Trim(words[len(words)-1], ".,:*")
		if n, ok := numberWords[strings.ToLower(last)]; ok {
			return n
		}
		if n, err := strconv.Atoi(last); err == nil {
			return n
		}
	}
	t.Fatalf("no number is stated before %q", phrase)
	return 0
}

// backtickGroups returns the backticked spans of a cell.
func backtickGroups(s string) []string {
	var out []string
	rest := s
	for {
		start := strings.Index(rest, "`")
		if start < 0 {
			return out
		}
		rest = rest[start+1:]
		end := strings.Index(rest, "`")
		if end < 0 {
			return out
		}
		out = append(out, rest[:end])
		rest = rest[end+1:]
	}
}

// leadingVerbs returns the verbs a table cell names: the leading word
// of every backticked group in the cell.
func leadingVerbs(s string) []string {
	var out []string
	for _, group := range backtickGroups(s) {
		fields := strings.Fields(group)
		if len(fields) == 0 {
			continue
		}
		out = append(out, fields[0])
	}
	return out
}

// stringLiterals returns the string literals in a source file.
func stringLiterals(t *testing.T, rel string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoRoot(t), rel), nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	var out []string
	ast.Inspect(f, func(n ast.Node) bool {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		out = append(out, s)
		return true
	})
	return out
}

// TestComponentKindsMatchTheCode checks the component kinds in the
// README against the schema and against the code.
func TestComponentKindsMatchTheCode(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	kinds := findTable(t, readme, "Kind", "Meaning", "Example")

	docKinds := map[string]bool{}
	for _, row := range kinds.rows {
		name := stripCode(cell(row, 0))
		if name == "" {
			continue
		}
		docKinds[name] = true
	}

	schemaKinds := enumValues(loadSchema(t, "config/schema/component.schema.json"), "kind")
	codeKinds := kindConstants(t, "internal/config/config.go")

	reportDiff(t, "the README component kind table", docKinds, "the component schema", setOf(schemaKinds))
	reportDiff(t, "the component schema", setOf(schemaKinds), "the code", setOf(codeKinds))

	want := len(schemaKinds)
	if got := statedCount(t, readme, "component kinds"); got != want {
		t.Errorf("the README states %d component kinds, the schema has %d", got, want)
	}
}

// TestOriginVerbsMatchTheSchema checks the canonical verb table against
// the origin schema.
func TestOriginVerbsMatchTheSchema(t *testing.T) {
	readme := readRepoFile(t, "config/origins/README.md")
	verbs := findTable(t, readme, "Verb", "Meaning")

	docVerbs := map[string]bool{}
	for _, row := range verbs.rows {
		for _, verb := range leadingVerbs(cell(row, 0)) {
			docVerbs[verb] = true
		}
	}

	schemaVerbs := enumValues(loadSchema(t, "config/schema/origin.schema.json"), "verbs")
	reportDiff(t, "the canonical verb table", docVerbs, "the origin schema", setOf(schemaVerbs))
}

// TestConfigKeysMatchTheSchema checks the field reference against the
// config schema, and the schema against the loader.
func TestConfigKeysMatchTheSchema(t *testing.T) {
	readme := readRepoFile(t, "config/README.md")
	schema := loadSchema(t, "config/schema/config.schema.json")

	fields := findTable(t, readme, "Key", "File", "Meaning")
	checked := 0
	for _, row := range fields.rows {
		if stripCode(cell(row, 1)) != "config.toml" {
			continue
		}
		for _, key := range docKeys(stripCode(cell(row, 0))) {
			checked++
			if !resolveKey(schema, key) {
				t.Errorf("the field reference names %q, which config/schema/config.schema.json does not accept", key)
			}
		}
	}
	if checked == 0 {
		t.Fatal("the field reference has no config.toml rows to check")
	}

	reportDiff(t, "the config schema", setOf(schemaLeaves(schema)), "the config loader", setOf(loaderPaths()))
}

// TestSecretSourcesMatchTheCode checks the documented secret sources
// against the schemes the code resolves.
func TestSecretSourcesMatchTheCode(t *testing.T) {
	readme := readRepoFile(t, "config/README.md")
	sources := findTable(t, readme, "Source", "Meaning")

	docSchemes := map[string]bool{}
	for _, row := range sources.rows {
		text := stripCode(cell(row, 0))
		scheme, _, ok := strings.Cut(text, "://")
		if !ok {
			t.Errorf("the value source %q names no scheme", text)
			continue
		}
		docSchemes[scheme] = true
	}

	codeSchemes := map[string]bool{}
	for _, lit := range stringLiterals(t, "internal/apply/origin.go") {
		scheme, _, ok := strings.Cut(lit, "://")
		if !ok {
			continue
		}
		codeSchemes[scheme] = true
	}
	if len(codeSchemes) == 0 {
		t.Fatal("no secret source was found in internal/apply/origin.go")
	}

	reportDiff(t, "the value source table", docSchemes, "the code", codeSchemes)
}

// TestResolveKey checks the key resolver on known schemas.
func TestResolveKey(t *testing.T) {
	fixture := jsonObject{
		"type": "object",
		"properties": map[string]any{
			"named": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"a": map[string]any{"type": "string"},
					"b": map[string]any{"type": "string"},
				},
			},
			"oneOpen": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"a":    map[string]any{"type": "string"},
					"open": map[string]any{"type": "object"},
				},
			},
			"twoOpen": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"a":    map[string]any{"type": "string"},
					"open": map[string]any{"type": "object"},
					"also": map[string]any{"type": "object"},
				},
			},
			"free": map[string]any{"type": "object"},
			"map": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "string"},
			},
		},
	}
	repo := loadSchema(t, "config/schema/config.schema.json")

	tests := []struct {
		name   string
		schema jsonObject
		path   string
		want   bool
	}{
		{name: "a named key", schema: fixture, path: "named.a", want: true},
		{name: "a key that is not there", schema: fixture, path: "named.missing", want: false},
		{name: "a placeholder into a map", schema: fixture, path: "map.<k>", want: true},
		{name: "a placeholder into a free-form object", schema: fixture, path: "free.<k>", want: true},
		{name: "one open property accepts the placeholder", schema: fixture, path: "oneOpen.<k>", want: true},
		{name: "two open properties are ambiguous", schema: fixture, path: "twoOpen.<k>", want: false},
		{name: "no open property leaves the placeholder unplaced", schema: fixture, path: "named.<k>", want: false},
		{name: "a repo key", schema: repo, path: "kit.version", want: true},
		{name: "a repo key with a placeholder", schema: repo, path: "machines.<m>.secret_env", want: true},
		{name: "a repo setting under one open property", schema: repo, path: "origins.<i>.<setting>", want: true},
		{name: "a repo key the schema does not have", schema: repo, path: "kit.redact_env", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveKey(tc.schema, tc.path); got != tc.want {
				t.Fatalf("resolveKey(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}
