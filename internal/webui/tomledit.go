package webui

// The TOML text primitives the config edits are built from.
//
// They read and write a config file's lines: they find a table, they find a
// key inside one, they put a line in, and they read an array that is written
// on one line or over many.
//
// They are shared. The fleet edit uses them to add a machine and an app, and
// the gateway form uses them to write a secret.

import "strings"

// sectionInsertAt returns the line a new table goes on.
//
// The table goes at the end of its section: after the last table of that
// kind and its own sub-tables, and before the next table of another kind.
// A file with no such section yet has no such place, so the table goes at
// the end of the file.
func sectionInsertAt(lines []string, isHeader func(string) bool) int {
	last := -1
	for i, line := range lines {
		if isHeader(line) {
			last = i
		}
	}
	if last < 0 {
		return len(lines)
	}

	// The section ends at the next table of another kind.
	at := len(lines)
	for i := last + 1; i < len(lines); i++ {
		if tableName(lines[i]) != "" {
			at = i
			break
		}
	}
	// Blank lines and comments at the end of the section stay where they
	// are, so the new table goes before them.
	for at > last+1 {
		t := strings.TrimSpace(lines[at-1])
		if t == "" || strings.HasPrefix(t, "#") {
			at--
			continue
		}
		break
	}
	return at
}

// insertTable puts a table into the file's lines.
//
// The table is separated from what is around it by a blank line, and the
// file keeps the trailing newline it had.
func insertTable(lines []string, at int, block []string) []string {
	// A file that ends with a newline splits into a last empty line. It is
	// put back at the end, so the file does not change shape.
	trailing := len(lines) > 0 && lines[len(lines)-1] == ""
	if trailing {
		lines = lines[:len(lines)-1]
	}
	if at > len(lines) {
		at = len(lines)
	}

	out := make([]string, 0, len(lines)+len(block)+2)
	out = append(out, lines[:at]...)
	if len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
		out = append(out, "")
	}
	out = append(out, block...)

	rest := lines[at:]
	for len(rest) > 0 && strings.TrimSpace(rest[0]) == "" {
		rest = rest[1:]
	}
	if len(rest) > 0 {
		out = append(out, "")
		out = append(out, rest...)
	}
	if trailing {
		out = append(out, "")
	}
	return out
}

// tableName returns the table header a line holds, with any comment after
// it removed. It is empty for a line that is not a table header.
func tableName(line string) string {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "[") {
		return ""
	}
	if i := strings.Index(t, " #"); i >= 0 {
		t = strings.TrimSpace(t[:i])
	}
	if !strings.HasSuffix(t, "]") {
		return ""
	}
	return t
}

// findKey finds a key inside a table's lines. It returns the index of the
// line that holds it, or -1 when the table does not hold it.
func findKey(lines []string, from, to int, key string) int {
	for i := from; i < to && i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, key) {
			continue
		}
		if !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(t, key)), "=") {
			continue
		}
		return i
	}
	return -1
}

// insertLine puts a line into a list of lines at an index.
func insertLine(lines []string, at int, line string) []string {
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = line
	return lines
}

// splitItems splits the inside of an array into its items. A comma inside a
// quoted string does not end an item.
func splitItems(inner string) []string {
	var items []string
	var cur strings.Builder
	quoted := false
	for _, r := range inner {
		switch {
		case r == '"':
			quoted = !quoted
			cur.WriteRune(r)
		case r == ',' && !quoted:
			items = append(items, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		items = append(items, s)
	}
	return items
}

// multiLineItems reads the items of an array that runs over more than one
// line.
func multiLineItems(lines []string) []string {
	var items []string
	for _, line := range lines {
		t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ","))
		if t == "" || t == "]" {
			continue
		}
		items = append(items, t)
	}
	return items
}

// hasItem says whether an array already holds an item.
func hasItem(items []string, item string) bool {
	for _, it := range items {
		if strings.Trim(strings.TrimSpace(it), "\"") == item {
			return true
		}
	}
	return false
}

// indentOf returns the leading spaces of a line.
func indentOf(line string) string {
	return line[:len(line)-len(strings.TrimLeft(line, " \t"))]
}
