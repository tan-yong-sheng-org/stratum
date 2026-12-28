package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/status"
)

// TestPrintGraphShowsAppsPackagesAndDependencies pins the printed shape of
// the component listing: an agent is an app, a package sits under the app
// that installs it, and every row says what it needs.
func TestPrintGraphShowsTheListingOfAppsPackagesAndDependencies(t *testing.T) {
	row := status.GraphRow{
		Machine: "box",
		Steps: []status.GraphStep{
			{Index: 1, Name: "pi", Detail: "agent/bare", Kind: "agent", App: true, Packages: []string{"pi-packages"}},
			{Index: 2, Name: "pi-packages", Detail: "package/bare", Kind: "package", Depends: []string{"pi"}, Targets: "pi", Owner: "pi"},
			{Index: 3, Name: "tool", Detail: "install/bare", Kind: "install", Depends: []string{"pi"}, Optional: []string{"codex"}, Invalidates: []string{"t3"}},
			{Index: 4, Name: "t3", Detail: "client", Kind: "client"},
		},
	}
	var buf bytes.Buffer
	printGraph(&buf, row)
	want := strings.Join([]string{
		"box",
		"   1  app pi" + strings.Repeat(" ", 13) + "agent/bare",
		"   2  pkg   pi-packages  package/bare  needs pi; targets pi",
		"   3  cmp tool" + strings.Repeat(" ", 11) + "install/bare  needs pi; optional codex; invalidates t3",
		"   4  cli t3" + strings.Repeat(" ", 13) + "client",
		"",
		"",
	}, "\n")
	if got := buf.String(); got != want {
		t.Fatalf("printGraph wrote:\n%q\nwant:\n%q", got, want)
	}
}

// A package that claims an owner but that no installed app lists must not
// disappear: there is no app to print it under, so it is printed on its own.
func TestPrintGraphKeepsAnOwnedPackageThatNoAppLists(t *testing.T) {
	row := status.GraphRow{
		Machine: "box",
		Steps: []status.GraphStep{
			{Index: 1, Name: "pi", Detail: "agent/bare", Kind: "agent", App: true},
			{Index: 2, Name: "pi-packages", Detail: "package/bare", Kind: "package", Depends: []string{"pi"}, Targets: "pi", Owner: "pi"},
		},
	}
	var buf bytes.Buffer
	printGraph(&buf, row)
	out := buf.String()
	if n := strings.Count(out, "pi-packages"); n != 1 {
		t.Fatalf("printGraph printed the package %d times, want 1:\n%q", n, out)
	}
	if !strings.Contains(out, "  2  pkg pi-packages") {
		t.Fatalf("printGraph did not print the package on its own:\n%q", out)
	}
}

// A component and a client can share a name - dev-box has both a t3
// component and a t3 client. The package lookup must not mix the two up.
func TestPrintGraphKeepsAClientThatSharesANameWithAComponent(t *testing.T) {
	row := status.GraphRow{
		Machine: "box",
		Steps: []status.GraphStep{
			{Index: 1, Name: "pi", Detail: "agent/bare", Kind: "agent", App: true, Packages: []string{"t3"}},
			{Index: 2, Name: "t3", Detail: "package/bare", Kind: "package", Owner: "pi"},
			{Index: 3, Name: "t3", Detail: "client", Kind: "client"},
		},
	}
	var buf bytes.Buffer
	printGraph(&buf, row)
	want := strings.Join([]string{
		"box",
		"   1  app pi" + strings.Repeat(" ", 4) + "agent/bare",
		"   2  pkg   t3  package/bare",
		"   3  cli t3" + strings.Repeat(" ", 4) + "client",
		"",
		"",
	}, "\n")
	if got := buf.String(); got != want {
		t.Fatalf("printGraph wrote:\n%q\nwant:\n%q", got, want)
	}
}

// A package with no installed owner stays in the list: it is listed on its
// own rather than dropped.
func TestPrintGraphKeepsThePackageInTheListing(t *testing.T) {
	row := status.GraphRow{
		Machine: "box",
		Steps: []status.GraphStep{
			{Index: 1, Name: "pi-packages", Detail: "package/bare", Kind: "package", Depends: []string{"pi"}, Targets: "pi"},
		},
	}
	var buf bytes.Buffer
	printGraph(&buf, row)
	out := buf.String()
	if !strings.Contains(out, "pkg") || !strings.Contains(out, "pi-packages") {
		t.Fatalf("the package is missing from the listing:\n%s", out)
	}
}
