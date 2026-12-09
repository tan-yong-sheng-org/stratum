package apply

import (
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/lockfile"
)

func TestShouldSkip(t *testing.T) {
	const (
		hash      = "hash-current"
		other     = "hash-other"
		code      = "code-current"
		codeOther = "code-other"
		install   = config.KindInstall
		agent     = config.KindAgent
		pkg       = config.KindPackage
		configd   = config.KindConfigure
		sync      = config.KindSync
	)

	tests := []struct {
		name     string
		kind     string
		rec      *lockfile.Record
		hash     string
		code     string
		explicit bool
		force    bool
		want     bool
	}{
		{
			name: "matching hash skips an install",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: hash, InstallCodeHash: code},
			hash: hash,
			code: code,
			want: true,
		},
		{
			name: "matching hash skips an agent",
			kind: agent,
			rec:  &lockfile.Record{Kind: agent, ConfigHash: hash, InstallCodeHash: code},
			hash: hash,
			code: code,
			want: true,
		},
		{
			name: "matching hash skips a package",
			kind: pkg,
			rec:  &lockfile.Record{Kind: pkg, ConfigHash: hash, InstallCodeHash: code},
			hash: hash,
			code: code,
			want: true,
		},
		{
			name: "changed hash runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: other, InstallCodeHash: code},
			hash: hash,
			code: code,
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
			rec:  &lockfile.Record{Kind: install, ConfigHash: "", InstallCodeHash: code},
			hash: hash,
			code: code,
			want: false,
		},
		{
			name: "empty current hash runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: hash, InstallCodeHash: code},
			hash: "",
			code: code,
			want: false,
		},
		{
			name: "both hashes empty runs",
			kind: install,
			rec:  &lockfile.Record{Kind: install, ConfigHash: "", InstallCodeHash: code},
			hash: "",
			code: code,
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
			rec:      &lockfile.Record{Kind: install, ConfigHash: hash, InstallCodeHash: code},
			hash:     hash,
			code:     code,
			explicit: true,
			want:     false,
		},
		{
			name:  "force runs",
			kind:  install,
			rec:   &lockfile.Record{Kind: install, ConfigHash: hash, InstallCodeHash: code},
			hash:  hash,
			code:  code,
			force: true,
			want:  false,
		},
		{
			name:     "force beats a matching hash even when explicit",
			kind:     install,
			rec:      &lockfile.Record{Kind: install, ConfigHash: hash, InstallCodeHash: code},
			hash:     hash,
			code:     code,
			explicit: true,
			force:    true,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &config.Component{Name: "x", Kind: tt.kind}
			got := shouldSkip(c, tt.rec, tt.hash, tt.code, tt.explicit, tt.force)
			if got != tt.want {
				t.Fatalf("shouldSkip = %v, want %v", got, tt.want)
			}
		})
	}
}

// A component that was applied, then had its kind changed, must re-run:
// the script that ran before was a different kind of script.
func TestShouldSkipAfterKindChange(t *testing.T) {
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: "c"}
	c := &config.Component{Name: "x", Kind: config.KindAgent}
	if shouldSkip(c, rec, "h", "c", false, false) {
		t.Fatal("a component whose kind changed must not be skipped")
	}
}

// A kit release that changes a component's install script changes no
// config, so the config hash still matches. The component must still run,
// or the fix never reaches the host.
func TestShouldSkipAfterTheCodeChanged(t *testing.T) {
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: "old-code"}
	c := &config.Component{Name: "x", Kind: config.KindInstall}
	if shouldSkip(c, rec, "h", "new-code", false, false) {
		t.Fatal("a component whose kit code changed must not be skipped")
	}
}

// A record written before the code digest existed, or one written when the
// digest could not be computed, must not read as "the host is up to date".
func TestShouldSkipWithAnUnknownCodeDigest(t *testing.T) {
	c := &config.Component{Name: "x", Kind: config.KindInstall}

	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: ""}
	if shouldSkip(c, rec, "h", "code", false, false) {
		t.Fatal("a record with no code digest must not be skipped")
	}

	rec = &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: "code"}
	if shouldSkip(c, rec, "h", "", false, false) {
		t.Fatal("an unknown current code digest must not be skipped")
	}
}

// The same rule applies to a code digest that cannot be computed on either
// side: two unknowns are not a match.
func TestShouldSkipWithBothCodeDigestsEmpty(t *testing.T) {
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: ""}
	c := &config.Component{Name: "x", Kind: config.KindInstall}
	if shouldSkip(c, rec, "h", "", false, false) {
		t.Fatal("two unknown code digests must not be skipped")
	}
}

// A component whose code did not change is still skipped: the digest must
// not make every apply re-run everything.
func TestShouldSkipWithMatchingCode(t *testing.T) {
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: "code"}
	c := &config.Component{Name: "x", Kind: config.KindInstall}
	if !shouldSkip(c, rec, "h", "code", false, false) {
		t.Fatal("a component with matching config and code must be skipped")
	}
}

// A change to a component's UPDATE code does not make apply re-run the
// install. The two are carried by different commands: re-running the
// install would install the component again rather than upgrade it, and
// the fix lives in the update script.
func TestShouldSkipIgnoresTheUpdateCode(t *testing.T) {
	rec := &lockfile.Record{
		Kind:            config.KindInstall,
		ConfigHash:      "h",
		InstallCodeHash: "install-code",
		UpdateCodeHash:  "old-update-code",
	}
	c := &config.Component{Name: "x", Kind: config.KindInstall}
	if !shouldSkip(c, rec, "h", "install-code", false, false) {
		t.Fatal("a changed update code must not make apply re-run the install")
	}
}

// The digest is expensive: it reads the component's scripts, and for a sync
// component with a local archive its whole tree. The skip decision must not
// ask for it until the record's config hash already matches, or a no-op
// apply hashes every component it then skips.
func TestSkipComponentDoesNotReadTheDigestUntilTheConfigMatches(t *testing.T) {
	calls := 0
	digest := func() string {
		calls++
		return "code"
	}
	c := &config.Component{Name: "x", Kind: config.KindInstall}

	// The config changed: the component runs, and the digest is not the
	// skip decision's business.
	rec := &lockfile.Record{Kind: config.KindInstall, ConfigHash: "old", InstallCodeHash: "code"}
	if skipComponent(c, rec, "new", digest, false, false) {
		t.Fatal("a component whose config changed must not be skipped")
	}
	if calls != 0 {
		t.Fatalf("the digest was read %d times for a config mismatch", calls)
	}

	// The config matches: now the digest decides.
	rec = &lockfile.Record{Kind: config.KindInstall, ConfigHash: "h", InstallCodeHash: "code"}
	if !skipComponent(c, rec, "h", digest, false, false) {
		t.Fatal("a component with matching config and code must be skipped")
	}
	if calls != 1 {
		t.Fatalf("the digest was read %d times, want exactly 1", calls)
	}

	// A configure step always runs, so the digest is never read.
	calls = 0
	configure := &config.Component{Name: "y", Kind: config.KindConfigure}
	rec = &lockfile.Record{Kind: config.KindConfigure, ConfigHash: "h", InstallCodeHash: "code"}
	if skipComponent(configure, rec, "h", digest, false, false) {
		t.Fatal("a configure step must never be skipped")
	}
	if calls != 0 {
		t.Fatalf("the digest was read %d times for a configure step", calls)
	}
}
