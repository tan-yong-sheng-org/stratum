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

// secretSchemes returns the URI schemes the given function tests a
// secret source against.
//
// Only the prefix checks in that one function count: a scheme the
// code supports has to be recognised by a strings.HasPrefix call
// there, and nothing else in the file decides what a source may be.
func secretSchemes(t *testing.T, rel, funcName string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoRoot(t), rel), nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	fn := findFunc(f, funcName)
	if fn == nil {
		t.Fatalf("%s has no function %s", rel, funcName)
	}
	var out []string
	ast.Inspect(fn, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "HasPrefix" {
			return true
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "strings" {
			return true
		}
		lit, ok := call.Args[1].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		s, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		scheme, _, ok := strings.Cut(s, "://")
		if !ok {
			return true
		}
		out = append(out, scheme)
		return true
	})
	return out
}

// findFunc returns the function with the given name, or nil.
func findFunc(f *ast.File, name string) *ast.FuncDecl {
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Name.Name == name {
			return fn
		}
	}
	return nil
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
	for _, scheme := range secretSchemes(t, "internal/apply/origin.go", "resolveSecret") {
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
			"closed": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
			},
			"open": map[string]any{
				"type":                 "object",
				"additionalProperties": true,
			},
			"union": map[string]any{
				"type": "object",
				"additionalProperties": map[string]any{
					"type": []any{"string", "object"},
				},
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
		{name: "a closed object takes no placeholder", schema: fixture, path: "closed.<k>", want: false},
		{name: "a closed object takes no named key", schema: fixture, path: "closed.k", want: false},
		{name: "an open object takes any placeholder", schema: fixture, path: "open.<k>", want: true},
		{name: "a typed map rejects a key past its value", schema: fixture, path: "map.<k>.source", want: false},
		{name: "a free-form object keeps a literal descendant", schema: fixture, path: "free.<k>.deep", want: true},
		{name: "a repo key", schema: repo, path: "kit.version", want: true},
		{name: "a repo key with a placeholder", schema: repo, path: "machines.<m>.secret_env", want: true},
		{name: "a repo setting under one open property", schema: repo, path: "origins.<i>.<setting>", want: true},
		{name: "a repo key the schema does not have", schema: repo, path: "kit.redact_env", want: false},
		{name: "a repo key under a typed map value", schema: repo, path: "machines.<m>.secret_env.<var>", want: true},
		{name: "a repo key past a typed map value", schema: repo, path: "machines.<m>.secret_env.<var>.source", want: false},
		{name: "a key under a union that allows objects", schema: fixture, path: "union.<k>.deep", want: true},
		{name: "a repo key past a scalar union value", schema: repo, path: "machines.<m>.origin_settings.region.typo", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveKey(tc.schema, tc.path); got != tc.want {
				t.Fatalf("resolveKey(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
	}
}

// TestReadmeNamesEveryVerb checks the README's verb list against the
// verbs the CLI dispatches.
//
// The README is the first thing a reader sees, and a verb it leaves out
// is a verb nobody tries. The list is read from the dispatch switch
// rather than a list of its own, so it cannot fall behind the code.
func TestReadmeNamesEveryVerb(t *testing.T) {
	readme := readRepoFile(t, "README.md")
	block := fencedBlock(t, readme, "## Verbs")
	for _, verb := range dispatchedVerbs(t) {
		if !mentionsVerb(block, verb) {
			t.Errorf("the README's verb list does not name %q, which the CLI dispatches", verb)
		}
	}
}

// TestDispatchedVerbsKeepTheirParent checks that the dispatch walk
// reports a sub-verb under its parent.
//
// Two dispatchers switch on "list". Deduplicating on the bare verb
// would leave one "list" and the README check would then be satisfied
// by any README that names a "list" somewhere, so a README that dropped
// "plugin list" would still pass.
func TestDispatchedVerbsKeepTheirParent(t *testing.T) {
	verbs := dispatchedVerbs(t)
	for _, verb := range verbs {
		if verb == "list" {
			t.Errorf("the dispatch walk returned the bare verb %q; a sub-verb must keep its parent", verb)
		}
	}
	found := map[string]bool{}
	for _, verb := range verbs {
		found[verb] = true
	}
	for _, want := range []string{"plugin list", "snapshot list", "config validate"} {
		if !found[want] {
			t.Errorf("the dispatch walk did not find %q", want)
		}
	}
}

// TestMentionsVerbNeedsTheWholePath checks that a sub-verb is only
// counted under its own parent.
func TestMentionsVerbNeedsTheWholePath(t *testing.T) {
	block := "stratum plugin list|eject   work on the ejected plugins\n" +
		"stratum snapshot save|list   capture and list snapshots\n" +
		"stratum plan|apply|update   plan, execute or upgrade\n"

	cases := []struct {
		verb string
		want bool
	}{
		{"plugin list", true},
		{"plugin eject", true},
		{"snapshot list", true},
		{"snapshot save", true},
		{"apply", true},
		{"plan", true},
		{"plugin", true},
		{"snapshot", true},
		{"list", true},
		{"config validate", false},
		{"kit status", false},
		{"plugin diff", false},
		{"delete", false},
	}
	for _, tc := range cases {
		if got := mentionsVerb(block, tc.verb); got != tc.want {
			t.Errorf("mentionsVerb(block, %q) = %v, want %v", tc.verb, got, tc.want)
		}
	}
}

// cliDispatchers are the functions that switch on a command word.
//
// The README has to name every verb the CLI dispatches, not just the
// top-level ones: "stratum config validate" is two verbs, and the
// sub-verb is the one a reader is most likely to type.
//
// The parent is the word the sub-verb hangs off, empty for the
// top-level switch. It is part of the verb: "plugin list" and
// "snapshot list" are two different commands, and a README that names
// one of them has not named the other.
var cliDispatchers = []struct {
	file   string
	fn     string
	parent string
}{
	{"cmd/stratum/main.go", "run", ""},
	{"cmd/stratum/main.go", "runConfig", "config"},
	{"cmd/stratum/kit.go", "runKit", "kit"},
	{"cmd/stratum/plugin.go", "runPlugin", "plugin"},
	{"cmd/stratum/snapshot.go", "runSnapshot", "snapshot"},
}

// dispatchedVerbs returns the command words the CLI dispatches on.
//
// A sub-verb keeps its parent: the walk returns "plugin list", not
// "list", because the two parents that dispatch a "list" are two
// different commands and the README has to name both.
func dispatchedVerbs(t *testing.T) []string {
	t.Helper()
	parsed := map[string]*ast.File{}
	seen := map[string]bool{}
	var out []string
	for _, dispatcher := range cliDispatchers {
		f, ok := parsed[dispatcher.file]
		if !ok {
			fset := token.NewFileSet()
			parsedFile, err := parser.ParseFile(fset, filepath.Join(repoRoot(t), dispatcher.file), nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", dispatcher.file, err)
			}
			f = parsedFile
			parsed[dispatcher.file] = f
		}
		fn := findFunc(f, dispatcher.fn)
		if fn == nil {
			t.Fatalf("%s has no function %s", dispatcher.file, dispatcher.fn)
		}
		ast.Inspect(fn, func(n ast.Node) bool {
			sw, ok := n.(*ast.SwitchStmt)
			if !ok {
				return true
			}
			for _, stmt := range sw.Body.List {
				cc, ok := stmt.(*ast.CaseClause)
				if !ok {
					continue
				}
				for _, expr := range cc.List {
					lit, ok := expr.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					s, err := strconv.Unquote(lit.Value)
					if err != nil {
						continue
					}
					path := s
					if dispatcher.parent != "" {
						path = dispatcher.parent + " " + s
					}
					if seen[path] {
						continue
					}
					seen[path] = true
					out = append(out, path)
				}
			}
			return true
		})
	}
	if len(out) == 0 {
		t.Fatal("the dispatch walk found no verb; the check would pass on nothing")
	}
	return out
}

// fencedBlock returns the code block under the given heading.
func fencedBlock(t *testing.T, text, heading string) string {
	t.Helper()
	lines := strings.Split(text, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			start = i + 1
			break
		}
	}
	if start < 0 {
		t.Fatalf("the document has no %q heading", heading)
	}
	var body []string
	inside := false
	for _, line := range lines[start:] {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			if inside {
				break
			}
			inside = true
			continue
		}
		if inside {
			body = append(body, line)
		}
	}
	if len(body) == 0 {
		t.Fatalf("the %q heading has no code block", heading)
	}
	return strings.Join(body, "\n")
}

// mentionsVerb reports whether the command column names the verb.
//
// The README's verb block is a table: the commands sit in the first
// column and the description in the second. Only the first column
// counts. A description that happens to contain a verb name is not a
// command.
//
// A sub-verb has to be named under its own parent: "plugin list" is
// satisfied by "stratum plugin list" and by nothing else. A README that
// names "snapshot list" has not named "plugin list", even though both
// are the same word.
func mentionsVerb(text, verb string) bool {
	parent, sub, nested := strings.Cut(verb, " ")
	for _, line := range strings.Split(text, "\n") {
		tokens := strings.Fields(commandColumn(line))
		for i, token := range tokens {
			if token == "stratum" {
				continue
			}
			if !nested {
				if namesVerb(token, verb) {
					return true
				}
				continue
			}
			// The parent and its verb sit next to each other: the
			// command column is read left to right, so "plugin list"
			// is one command and "list" under another parent is
			// another.
			if token != parent || i+1 >= len(tokens) {
				continue
			}
			if namesVerb(tokens[i+1], sub) {
				return true
			}
		}
	}
	return false
}

// namesVerb reports whether the token names the verb, directly or
// through a "|" alternative: "list|eject" names "list".
func namesVerb(token, verb string) bool {
	for _, command := range strings.Split(token, "|") {
		if command == verb {
			return true
		}
	}
	return false
}

// commandColumn returns the part of a verb-block line that holds the
// commands. The columns are aligned, so the description starts at the
// first run of two or more spaces.
func commandColumn(line string) string {
	if i := strings.Index(line, "  "); i >= 0 {
		return line[:i]
	}
	return line
}
