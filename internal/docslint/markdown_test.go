package docslint

import (
	"strings"
	"testing"
)

// table is a markdown table: a header row and the rows under it.
type table struct {
	header []string
	rows   [][]string
}

// findTable returns the table whose header row names the given cells.
// The comparison ignores case and the backticks around a cell.
func findTable(t *testing.T, text string, header ...string) table {
	t.Helper()
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		if !isTableRow(lines[i]) {
			continue
		}
		var block [][]string
		j := i
		for ; j < len(lines) && isTableRow(lines[j]); j++ {
			block = append(block, splitRow(lines[j]))
		}
		if len(block) < 2 || !sameCells(block[0], header) {
			continue
		}
		out := table{header: block[0]}
		// The row under the header is the separator.
		out.rows = append(out.rows, block[2:]...)
		return out
	}
	t.Fatalf("no table with the header %q", strings.Join(header, " | "))
	return table{}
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
