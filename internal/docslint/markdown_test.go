package docslint

import (
	"regexp"
	"strings"
	"testing"
)

// delimiterCellRe matches one cell of a table separator row.
var delimiterCellRe = regexp.MustCompile(`^:?-+:?$`)

// table is a markdown table: a header row and the rows under it.
type table struct {
	header []string
	rows   [][]string
}

// findTable returns the table whose header row names the given cells.
// The comparison ignores case and the backticks around a cell.
//
// A table inside a fenced code block is not a table, and a header row
// is only a header when the row under it is a separator row.
func findTable(t *testing.T, text string, header ...string) table {
	t.Helper()
	lines := strings.Split(text, "\n")
	fence := ""
	for i := 0; i < len(lines); i++ {
		if fence != "" {
			if closesFence(lines[i], fence) {
				fence = ""
			}
			continue
		}
		if marker := opensFence(lines[i]); marker != "" {
			fence = marker
			continue
		}
		if !isTableRow(lines[i]) || i+1 >= len(lines) || !isTableRow(lines[i+1]) {
			continue
		}
		head := splitRow(lines[i])
		sep := splitRow(lines[i+1])
		if len(sep) != len(head) || !isDelimiterRow(sep) {
			continue
		}
		if !sameCells(head, header) {
			continue
		}
		var rows [][]string
		for j := i + 2; j < len(lines) && isTableRow(lines[j]); j++ {
			rows = append(rows, splitRow(lines[j]))
		}
		return table{header: head, rows: rows}
	}
	t.Fatalf("no table with the header %q", strings.Join(header, " | "))
	return table{}
}

// opensFence returns the code fence a line opens, or "" when the line
// opens none.
//
// The whole run of fence characters is kept: a fence of four backticks
// is not closed by a line of three.
func opensFence(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return ""
	}
	for _, marker := range []byte{'`', '~'} {
		if run := markerRun(trimmed, marker); len(run) >= 3 {
			return run
		}
	}
	return ""
}

// markerRun returns the run of the given marker at the start of a line.
func markerRun(line string, marker byte) string {
	n := 0
	for n < len(line) && line[n] == marker {
		n++
	}
	return line[:n]
}

// closesFence reports whether a line ends the given code fence.
//
// The closing line uses the same character as the fence, has at least
// as many of them, and carries nothing but trailing whitespace.
func closesFence(line, fence string) bool {
	if fence == "" {
		return false
	}
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return false
	}
	run := markerRun(trimmed, fence[0])
	if len(run) < len(fence) {
		return false
	}
	return strings.TrimRight(trimmed[len(run):], " \t") == ""
}

// isDelimiterRow reports whether a row separates the header of a table
// from its body.
func isDelimiterRow(row []string) bool {
	if len(row) == 0 {
		return false
	}
	for _, c := range row {
		if !delimiterCellRe.MatchString(strings.TrimSpace(c)) {
			return false
		}
	}
	return true
}

// isTableRow reports whether a line is a row of a markdown table.
func isTableRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// splitRow splits a markdown table row into its cells. A pipe that is
// escaped with a backslash stays inside the cell.
func splitRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	var cells []string
	var cur strings.Builder
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			if r != '|' {
				cur.WriteRune('\\')
			}
			cur.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == '|':
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

// sameCells reports whether two rows name the same cells.
func sameCells(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(stripCode(a[i]), stripCode(b[i])) {
			return false
		}
	}
	return true
}

// cell returns the cell at the given column, or "" when the row is
// shorter than that.
func cell(row []string, i int) string {
	if i >= len(row) {
		return ""
	}
	return row[i]
}

// stripCode removes the backticks around a cell.
func stripCode(s string) string {
	s = strings.TrimSpace(s)
	return strings.Trim(s, "`")
}

// docKeys expands the key cell of a field reference row into the key
// paths it names. A cell may name several keys, separated by " / ",
// and a later key may leave out the prefix it shares with the first.
func docKeys(s string) []string {
	var out []string
	prefix := ""
	for i, part := range strings.Split(s, " / ") {
		part = stripCode(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, ".") && prefix != "" {
			part = prefix + part
		}
		if i == 0 {
			if idx := strings.Index(part, "."); idx >= 0 {
				prefix = part[:idx+1]
			}
		}
		out = append(out, part)
	}
	return out
}

// TestFindTableSkipsFencedTables checks that a table inside a code
// fence is not read as a table.
func TestFindTableSkipsFencedTables(t *testing.T) {
	doc := "```\n" +
		"| fenced | table |\n" +
		"|--------|-------|\n" +
		"| 1 | 2 |\n" +
		"| 3 | 4 |\n" +
		"```\n" +
		"\n" +
		"| real | table |\n" +
		"|------|-------|\n" +
		"| x | y |\n"
	got := findTable(t, doc, "real", "table")
	if len(got.rows) != 1 {
		t.Fatalf("found %d rows, want 1", len(got.rows))
	}
}

// TestFindTableWithLongFence checks that a fence of four backticks is
// not closed by a line of three: the block holds a table, and only the
// table after it is a table.
func TestFindTableWithLongFence(t *testing.T) {
	doc := "````\n" +
		"```\n" +
		"| fenced | table |\n" +
		"|--------|-------|\n" +
		"| 1 | 2 |\n" +
		"````\n" +
		"\n" +
		"| real | table |\n" +
		"|------|-------|\n" +
		"| x | y |\n"
	got := findTable(t, doc, "real", "table")
	if len(got.rows) != 1 {
		t.Fatalf("found %d rows, want 1", len(got.rows))
	}
}

func TestDocKeys(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "one key",
			in:   "`kit.version`",
			want: []string{"kit.version"},
		},
		{
			name: "several keys with a shared prefix",
			in:   "`kit.origin_sources` / `component_sources` / `client_sources`",
			want: []string{"kit.origin_sources", "kit.component_sources", "kit.client_sources"},
		},
		{
			name: "several keys with their own prefixes",
			in:   "`kit.version` / `deploy.create_interval`",
			want: []string{"kit.version", "deploy.create_interval"},
		},
		{
			name: "a key without a prefix",
			in:   "`version`",
			want: []string{"version"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := docKeys(stripCode(tc.in))
			if len(got) != len(tc.want) {
				t.Fatalf("docKeys(%q) = %v, want %v", tc.in, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("docKeys(%q) = %v, want %v", tc.in, got, tc.want)
				}
			}
		})
	}
}
