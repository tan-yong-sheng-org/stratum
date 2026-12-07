package apply

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

func TestShouldSkip(t *testing.T) {
	const (
		hash    = "hash-current"
		other   = "hash-other"
		install = config.KindInstall
		agent   = config.KindAgent
		pkg     = config.KindPackage
		configd = config.KindConfigure
		sync    = config.KindSync
	)

	tests := []struct {
		name     string
		kind     string
		rec      *lockfile.Record
		hash     string
		explicit bool
		force    bool
		want     bool
	}{
		{
			name: "matching hash skips an install",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: hash},
			hash: hash,
			want: true,
		},
		{
			name: "matching hash skips an agent",
			kind: agent,
			rec:  &lockfile.Record{Kind: agent, ConfigHash: hash},
			hash: hash,
			want: true,
		},
		{
			name: "matching hash skips a package",
			kind: pkg,
			rec:  &lockfile.Record{Kind: pkg, ConfigHash: hash},
			hash: hash,
			want: true,
		},
		{
			name: "changed hash runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: other},
			hash: hash,
			want: false,
		},
		{
			name: "no record runs",
			kind: install,
			rec:  nil,
			hash: hash,
			want: false,
		},
		{
			name: "empty recorded hash runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: ""},
			hash: hash,
			want: false,
		},
		{
			name: "empty current hash runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: hash},
			hash: "",
			want: false,
		},
		{
			name: "both hashes empty runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: ""},
			hash: "",
			want: false,
		},
		{
			name: "changed kind runs",
			kind: agent,
			rec:  &lockfile.Record{Kind: install, ConfigHash: hash},
			hash: hash,
			want: false,
		},
		{
			name: "configure always runs",
			kind: configd,
			rec:  &lockfile.Record{Kind: configd, ConfigHash: hash},
			hash: hash,
			want: false,
		},
		{
			name: "sync always runs",
			kind: sync,
			rec:  &lockfile.Record{Kind: sync, ConfigHash: hash},
			hash: hash,
			want: false,
		},
		{
			name:     "explicit component runs",
			kind:     install,
			rec:      &lockfile.Record{Kind: install, ConfigHash: hash},
			hash:     hash,
			explicit: true,
			want:     false,
		},
		{
			name:  "force runs",
			kind:  install,
			rec:   &lockfile.Record{Kind: install, ConfigHash: hash},
			hash:  hash,
			force: true,
			want:  false,
		},
		{
			name:     "force beats a matching hash even when explicit",
			kind:     install,
			rec:      &lockfile.Record{Kind: install, ConfigHash: hash},
			hash:     hash,
			explicit: true,
			force:    true,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &config.Component{Name: "x", Kind: tt.kind}
			got := shouldSkip(c, tt.rec, tt.hash, tt.explicit, tt.force)
			if got != tt.want {
				t.Fatalf("shouldSkip = %v, want %v", got, tt.want)
			}
		})
	}
}

// A component that was applied, then had its kind changed, must re-run:
// the script that ran before was a different kind of script.
func TestShouldSkipAfterKindChange(t *testing.T) {
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h"}
	c := &config.Component{Name: "x", Kind: config.KindAgent}
	if shouldSkip(c, rec, "h", false, false) {
		t.Fatal("a component whose kind changed must not be skipped")
	}
}
