package main

import (
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/status"
)

// TestFactColorAgreesWithSettleLinks pins the report's colours to the
// same severities the row state uses: a missing link is drift (yellow),
// a live peer that cannot be reached is a failure (red), and an
// unverifiable link is neither (yellow, not red).
func TestFactColorAgreesWithSettleLinks(t *testing.T) {
	cases := []struct {
		label string
		want  string
	}{
		{"link-missing", "yellow"},
		{"link-expired", "yellow"},
		{"link-unreachable", "red"},
		{"link-unknown", "yellow"},
		{"client-link", ""},
	}
	for _, c := range cases {
		if got := factColor(c.label); got != c.want {
			t.Errorf("factColor(%q) = %q, want %q", c.label, got, c.want)
		}
	}
}

// TestLinkLabelMatchesSeverity pins which label a link gets: the label
// is what carries the colour, so a live unreachable link must not be
// filed under the unknown label.
func TestLinkLabelMatchesSeverity(t *testing.T) {
	// An expired link whose peer is also unreachable is the case that
	// must not slip: settleLinks fails the row, so the label - and the
	// colour it carries - has to say unreachable, not expired.
	links := []status.ClientLinkHealth{
		{Client: "t3", State: status.ClientLinkMissing},
		{Client: "t3", State: status.ClientLinkPresent, EnvironmentStatus: "unreachable"},
		{Client: "t3", State: status.ClientLinkUnknown},
		{Client: "t3", State: status.ClientLinkPresent},
		{Client: "t3", State: status.ClientLinkPresent, Expired: true},
		{Client: "t3", State: status.ClientLinkPresent, Expired: true, EnvironmentStatus: "unreachable"},
	}
	want := []string{
		"link-missing", "link-unreachable", "link-unknown", "client-link",
		"link-expired", "link-unreachable",
	}
	row := status.MachineRow{ClientLinks: links}
	facts := machineFacts(row, false)
	var got []string
	for _, f := range facts {
		if strings.HasPrefix(f.label, "link-") || f.label == "client-link" {
			got = append(got, f.label)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("link facts = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("link fact %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestClientLinkCellAgreesWithSeverity pins the table cell to the same
// precedence the detail facts use: a peer that cannot be reached is a
// failure and outranks an expired deadline, so the cell and the facts
// never give the same link two different severities.
func TestClientLinkCellAgreesWithSeverity(t *testing.T) {
	links := []status.ClientLinkHealth{
		{Client: "t3", State: status.ClientLinkNotLinked},
		{Client: "t3", State: status.ClientLinkMissing},
		{Client: "t3", State: status.ClientLinkPresent, EnvironmentStatus: "unreachable"},
		{Client: "t3", State: status.ClientLinkPresent, Expired: true},
		{Client: "t3", State: status.ClientLinkPresent, Expired: true, EnvironmentStatus: "unreachable"},
		{Client: "t3", State: status.ClientLinkPresent},
	}
	want := []string{
		"t3 not linked", "t3 missing", "t3 unreachable",
		"t3 expired", "t3 unreachable", "t3 linked",
	}
	got := strings.Split(clientLinkCell(links), ", ")
	if len(got) != len(want) {
		t.Fatalf("clientLinkCell = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("cell %d = %q, want %q", i, got[i], want[i])
		}
	}
}
