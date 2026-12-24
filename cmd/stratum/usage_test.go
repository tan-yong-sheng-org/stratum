package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The usage text is the only description of the command line that ships
// with the binary, so it has to be checked against the code that parses
// the command line. Two kinds of drift matter:
//
//   - the parser accepts a flag the usage text never mentions, so the
//     user has to guess that it exists;
//   - the usage text names a flag the parser rejects, so the user is
//     told to run a command that fails.
//
// The check is a lint and not a snapshot: it reads the parsers and
// compares them with the usage text, so it keeps working when a flag
// is renamed.

var (
	// flagTokenRe matches a flag as it is written on the command line.
	flagTokenRe = regexp.MustCompile(`^--?[A-Za-z][A-Za-z0-9-]*$`)
	// pathTokenRe matches one word of a command path.
	pathTokenRe = regexp.MustCompile(`^[a-z][a-z0-9|]*$`)
)

// usageEntry is one command line in the usage text.
type usageEntry struct {
	signature string
	paths     []string
	flags     []string
}

// command is one command path the code implements.
type command struct {
	path    string
	handler string // empty when the case has no handler of its own
}

func TestUsageDocumentsEveryCommand(t *testing.T) {
	text := usageText()
	entries := parseUsage(text)
	funcs := parseMainPackage(t)
	commands := dispatchCommands(funcs)
	if len(commands) == 0 {
		t.Fatal("the dispatch walk found no command; the check would pass on nothing")
	}

	documented := map[string]bool{}
	for _, e := range entries {
		for _, p := range e.paths {
			documented[p] = true
		}
	}
	implemented := map[string]bool{}
	for _, c := range commands {
		implemented[c.path] = true
	}
	for _, p := range sortedKeys(documented) {
		if !implemented[p] {
			t.Errorf("the usage text documents %q but no command implements it", p)
		}
	}
	for _, c := range commands {
		if !documented[c.path] {
			t.Errorf("%q is implemented but the usage text does not document it", c.path)
		}
	}
}

func TestUsageFlagsMatchTheParser(t *testing.T) {
	text := usageText()
	entries := parseUsage(text)
	funcs := parseMainPackage(t)
	commands := dispatchCommands(funcs)
	if len(commands) == 0 {
		t.Fatal("the dispatch walk found no command; the check would pass on nothing")
	}

	documented := map[string][]string{}
	for _, e := range entries {
		for _, p := range e.paths {
			documented[p] = e.flags
		}
	}

	accepted := map[string]bool{}
	handlers := 0
	groupCount := 0
	for _, c := range commands {
		flags, groups := acceptedFlags(c.handler, funcs)
		if c.handler != "" {
			handlers++
		}
		groupCount += len(groups)
		for f := range flags {
			accepted[f] = true
		}
		t.Logf("%-16s accepts %v", c.path, groups)

		doc := documented[c.path]
		// Every flag the usage text names must be one the parser accepts.
		for _, f := range doc {
			if !flags[f] {
				t.Errorf("%s: the usage text names %s but the command does not accept it", c.path, f)
			}
		}
		// Every group of spellings the parser accepts must have at least
		// one spelling in the usage text. A group is one place in the
		// code that lists the spellings of one flag, so "--quiet" and
		// "-q" in one case clause are one group and one of the two is
		// enough to be documented.
		for _, g := range groups {
			if !mentionsAny(g, doc) {
				t.Errorf("%s: the command accepts %s but the usage text never mentions it",
					c.path, strings.Join(g, " or "))
			}
		}
	}
	if handlers == 0 {
		t.Fatal("the walk found no command handler; the check would pass on nothing")
	}
	if groupCount == 0 {
		t.Fatal("the walk found no flag group; the check would pass on nothing")
	}

	// Every flag named anywhere in the usage text must be accepted by
	// some command. This catches a flag documented in the prose, where
	// no command owns it.
	for _, line := range strings.Split(text, "\n") {
		for _, f := range documentedFlags([]string{line}) {
			if !accepted[f] {
				t.Errorf("the usage text names %s but no command accepts it", f)
			}
		}
	}
}

// TestTrimFlagToken checks the tokenizer that turns a word of the usage
// text into a flag name.
func TestTrimFlagToken(t *testing.T) {
	cases := []struct {
		token string
		want  string
	}{
		{"--host", "--host"},
		{"-y", "-y"},
		{"--host=box", "--host"},
		{"--host=", "--host"},
		{"[--host=box]", "--host"},
		{"--host:", "--host"},
		{"host", ""},
		{"--", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := trimFlagToken(c.token); got != c.want {
			t.Errorf("trimFlagToken(%q) = %q, want %q", c.token, got, c.want)
		}
	}
}

// usageText returns the text the binary prints for --help.
func usageText() string {
	var buf bytes.Buffer
	usage(&buf)
	return buf.String()
}

// parseUsage reads the usage text. An entry starts with a line that
// names a command and continues with the indented lines that describe
// it; a line at the left margin ends the entries.
func parseUsage(text string) []usageEntry {
	var entries []usageEntry
	var lines []string
	flush := func() {
		if len(lines) == 0 {
			return
		}
		sig := signatureOf(lines[0])
		entries = append(entries, usageEntry{
			signature: sig,
			paths:     pathsOf(sig),
			flags:     documentedFlags(lines),
		})
		lines = nil
	}
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "  stratum "):
			flush()
			lines = []string{line}
		case len(lines) > 0 && strings.TrimSpace(line) != "" && line[0] == ' ':
			lines = append(lines, line)
		default:
			flush()
		}
	}
	flush()
	return entries
}

// signatureOf returns the command line itself, without the description
// that follows it.
func signatureOf(line string) string {
	s := strings.TrimLeft(line, " ")
	if i := strings.Index(s, "  "); i >= 0 {
		return s[:i]
	}
	return s
}

// pathsOf returns the command paths an entry names. An entry that names
// two verbs at once ("snapshot save|list") names two paths.
func pathsOf(sig string) []string {
	fields := strings.Fields(sig)
	if len(fields) < 2 || fields[0] != "stratum" {
		return nil
	}
	var words []string
	for _, f := range fields[1:] {
		if !pathTokenRe.MatchString(f) {
			break
		}
		words = append(words, f)
	}
	if len(words) == 0 {
		return nil
	}
	head := strings.Join(words[:len(words)-1], " ")
	var out []string
	for _, verb := range strings.Split(words[len(words)-1], "|") {
		out = append(out, strings.TrimSpace(head+" "+verb))
	}
	return out
}

// documentedFlags returns the flags a piece of the usage text names.
func documentedFlags(lines []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, line := range lines {
		for _, token := range strings.Fields(line) {
			name := trimFlagToken(token)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	return out
}

// trimFlagToken turns a token of the usage text into a flag name, or
// returns "" when the token is not a flag.
//
// A flag written with its value names the flag: --host=box is --host.
func trimFlagToken(token string) string {
	t := strings.TrimPrefix(token, "[")
	t = strings.TrimSuffix(t, "]")
	t = strings.TrimSuffix(t, ":")
	if name, _, ok := strings.Cut(t, "="); ok {
		t = name
	}
	if !flagTokenRe.MatchString(t) {
		return ""
	}
	return t
}

// mentionsAny reports whether doc names one of the given flags.
func mentionsAny(flags []string, doc []string) bool {
	for _, f := range flags {
		for _, d := range doc {
			if f == d {
				return true
			}
		}
	}
	return false
}

// parseMainPackage parses the package the binary is built from. Test
// files are left out: their strings are not flags the binary accepts.
func parseMainPackage(t *testing.T) map[string]*ast.FuncDecl {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse the package: %v", err)
	}
	pkg, ok := pkgs["main"]
	if !ok {
		t.Fatal("package main not found")
	}
	funcs := map[string]*ast.FuncDecl{}
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv != nil {
				continue
			}
			funcs[fd.Name.Name] = fd
		}
	}
	return funcs
}

// dispatchCommands returns every command path the code implements. It
// starts at the function main calls and follows the switches that
// dispatch on the first argument.
func dispatchCommands(funcs map[string]*ast.FuncDecl) []command {
	root := rootDispatcher(funcs)
	if root == "" {
		return nil
	}
	var out []command
	seen := map[string]bool{}
	var walk func(dispatcher, prefix string)
	walk = func(dispatcher, prefix string) {
		switches := firstArgSwitches(funcs[dispatcher])
		if len(switches) == 0 {
			return
		}
		for _, clause := range switches[0].Body.List {
			cc, ok := clause.(*ast.CaseClause)
			if !ok {
				continue
			}
			for _, expr := range cc.List {
				lit, ok := expr.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				path := strings.TrimSpace(prefix + " " + strings.Trim(lit.Value, `"`))
				if seen[path] {
					continue
				}
				seen[path] = true
				handler := ""
				for _, name := range calledFuncsIn(cc.Body, funcs) {
					handler = name
					break
				}
				switch {
				case handler != "" && len(firstArgSwitches(funcs[handler])) > 0:
					// The handler dispatches again: its own verbs
					// extend the path.
					walk(handler, path)
				case handler != "":
					out = append(out, command{path: path, handler: handler})
				case len(switches) > 1:
					// The verb is implemented further down in the
					// same function.
					out = append(out, command{path: path, handler: dispatcher})
				default:
					out = append(out, command{path: path})
				}
			}
		}
	}
	walk(root, "")
	sort.Slice(out, func(i, j int) bool { return out[i].path < out[j].path })
	return out
}

// rootDispatcher returns the function main hands the arguments to.
func rootDispatcher(funcs map[string]*ast.FuncDecl) string {
	mainFn := funcs["main"]
	if mainFn == nil {
		return ""
	}
	for _, name := range calledFuncs(mainFn, funcs) {
		if len(firstArgSwitches(funcs[name])) > 0 {
			return name
		}
	}
	return ""
}

// firstArgSwitches returns the switches in a function that dispatch on
// the first argument, either directly (args[0]) or through a variable
// that holds it.
func firstArgSwitches(fd *ast.FuncDecl) []*ast.SwitchStmt {
	if fd == nil {
		return nil
	}
	fromFirstArg := map[string]bool{}
	ast.Inspect(fd, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, lhs := range as.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || i >= len(as.Rhs) {
				continue
			}
			if isFirstArg(as.Rhs[i]) {
				fromFirstArg[id.Name] = true
			}
		}
		return true
	})

	var out []*ast.SwitchStmt
	ast.Inspect(fd, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		if isFirstArg(sw.Tag) {
			out = append(out, sw)
			return false
		}
		if id, ok := sw.Tag.(*ast.Ident); ok && fromFirstArg[id.Name] {
			out = append(out, sw)
			return false
		}
		return true
	})
	return out
}

// isFirstArg reports whether an expression is args[0].
func isFirstArg(expr ast.Expr) bool {
	ix, ok := expr.(*ast.IndexExpr)
	if !ok {
		return false
	}
	id, ok := ix.X.(*ast.Ident)
	if !ok || id.Name != "args" {
		return false
	}
	lit, ok := ix.Index.(*ast.BasicLit)
	return ok && lit.Kind == token.INT && lit.Value == "0"
}

// calledFuncs returns the package level functions a function calls.
func calledFuncs(fn *ast.FuncDecl, funcs map[string]*ast.FuncDecl) []string {
	if fn == nil {
		return nil
	}
	return calledFuncsIn(fn.Body.List, funcs)
}

// calledFuncsIn returns the package level functions a list of
// statements calls.
func calledFuncsIn(body []ast.Stmt, funcs map[string]*ast.FuncDecl) []string {
	var out []string
	seen := map[string]bool{}
	for _, stmt := range body {
		ast.Inspect(stmt, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			if _, ok := funcs[id.Name]; !ok {
				return true
			}
			if !seen[id.Name] {
				seen[id.Name] = true
				out = append(out, id.Name)
			}
			return true
		})
	}
	return out
}

// acceptedFlags returns the flags a command accepts and the groups of
// spellings it accepts them in. The handler and everything it calls are
// searched, so a flag parsed by a shared helper counts for every
// command that uses the helper.
func acceptedFlags(handler string, funcs map[string]*ast.FuncDecl) (map[string]bool, [][]string) {
	accepted := map[string]bool{}
	var groups [][]string
	visited := map[string]bool{}
	var walk func(name string)
	walk = func(name string) {
		if name == "" || visited[name] {
			return
		}
		visited[name] = true
		fd := funcs[name]
		if fd == nil {
			return
		}
		for _, g := range flagGroups(fd) {
			if len(g) == 0 {
				continue
			}
			groups = append(groups, g)
			for _, f := range g {
				accepted[f] = true
			}
		}
		bound := boundNames(fd)
		for _, callee := range calledFuncs(fd, funcs) {
			if bound[callee] {
				// A local variable or a parameter that happens to
				// share the name of a function.
				continue
			}
			walk(callee)
		}
	}
	walk(handler)
	return accepted, groups
}

// boundNames returns the names a function binds: its parameters and
// its locals.
func boundNames(fd *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	if fd.Type.Params != nil {
		for _, field := range fd.Type.Params.List {
			for _, name := range field.Names {
				out[name.Name] = true
			}
		}
	}
	ast.Inspect(fd, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			if node.Tok != token.DEFINE {
				return true
			}
			for _, lhs := range node.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					out[id.Name] = true
				}
			}
		case *ast.ValueSpec:
			for _, name := range node.Names {
				out[name.Name] = true
			}
		case *ast.RangeStmt:
			if id, ok := node.Key.(*ast.Ident); ok {
				out[id.Name] = true
			}
			if id, ok := node.Value.(*ast.Ident); ok {
				out[id.Name] = true
			}
		}
		return true
	})
	return out
}

// flagGroups returns the groups of flag spellings a function accepts.
// One group is one place in the code that lists the spellings of one
// flag: the case clauses of an untagged switch, the conditions of an
// if, and the case clauses of a tagged switch that parse a flag.
//
// Only two places name a flag: a comparison against a string, and a
// strings.HasPrefix or strings.TrimPrefix call. A flag that only
// appears in an error message is not a flag the parser accepts.
func flagGroups(fd *ast.FuncDecl) [][]string {
	if fd == nil {
		return nil
	}
	var out [][]string
	ast.Inspect(fd, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.SwitchStmt:
			for _, clause := range node.Body.List {
				cc, ok := clause.(*ast.CaseClause)
				if !ok {
					continue
				}
				group := flagLiterals(cc.List)
				if node.Tag != nil {
					// A tagged switch names the flag in the case value
					// itself ("switch name { case "--host": }"), so the
					// values are read as flags as well.
					group = append(group, flagNames(cc.List)...)
					for _, stmt := range cc.Body {
						group = append(group, flagLiteralsIn(stmt)...)
					}
				}
				out = append(out, group)
			}
			return true
		case *ast.IfStmt:
			out = append(out, flagLiterals([]ast.Expr{node.Cond}))
			return true
		}
		return true
	})
	return out
}

// flagLiterals returns the flags a list of expressions names.
func flagLiterals(exprs []ast.Expr) []string {
	var out []string
	for _, e := range exprs {
		out = append(out, flagLiteralsIn(e)...)
	}
	return out
}

// flagNames returns the flags a list of plain string values names.
func flagNames(exprs []ast.Expr) []string {
	var out []string
	for _, e := range exprs {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		if name, ok := flagName(lit.Value); ok {
			out = append(out, name)
		}
	}
	return out
}

// flagLiteralsIn returns the flags a statement or expression names.
func flagLiteralsIn(node ast.Node) []string {
	var out []string
	ast.Inspect(node, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.BinaryExpr:
			bin := n.(*ast.BinaryExpr)
			if bin.Op != token.EQL {
				return true
			}
			for _, side := range []ast.Expr{bin.X, bin.Y} {
				lit, ok := side.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if name, ok := flagName(lit.Value); ok {
					out = append(out, name)
				}
			}
		case *ast.CallExpr:
			call := n.(*ast.CallExpr)
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "strings" {
				return true
			}
			if sel.Sel.Name != "HasPrefix" && sel.Sel.Name != "TrimPrefix" {
				return true
			}
			for _, arg := range call.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				if name, ok := flagName(lit.Value); ok {
					out = append(out, name)
				}
			}
		}
		return true
	})
	return out
}

// flagName turns a string literal into a flag name, or reports that it
// is not one.
func flagName(literal string) (string, bool) {
	name := strings.TrimSuffix(strings.Trim(literal, `"`), "=")
	if !flagTokenRe.MatchString(name) {
		return "", false
	}
	return name, true
}
