// Package buildinfo reports which build of stratum this binary is.
//
// A version command that always prints the same string is worse than
// none, because it looks authoritative. So this package reports two
// different things:
//
//   - A release build is stamped at link time:
//
//     go build -ldflags "-X github.com/tan-yong-sheng/stratum/internal/buildinfo.version=0.1.0" ./cmd/stratum
//
//     and reports the release version, for example "0.1.0".
//
//   - Any other build reports "dev", and says nothing more, because
//     nothing else can be trusted.
//
// The dev build does not name a commit. The Go toolchain stamps one
// (vcs.revision), but it finds the repository by looking for a .git
// directory, so inside a linked worktree it resolves the parent
// checkout and stamps that checkout's commit instead of the worktree's.
// A version line naming the wrong commit is worse than one naming
// none, so the commit is left out.
//
// A build that wants to be identified precisely stamps its own
// version, for example with git describe:
//
//	go build -ldflags "-X github.com/tan-yong-sheng/stratum/internal/buildinfo.version=$(git describe --tags --always --dirty)" ./cmd/stratum
//
// which yields "v0.1.0-3-gabc1234" for a build three commits past
// v0.1.0, and "v0.1.0-3-gabc1234-dirty" when the tree is dirty.
package buildinfo

// version is the release version of this build. It is empty in a build
// that was not stamped at link time, which is the default for a local
// "go build" or "go run".
var version string

// String returns the version of this build.
//
// A stamped version is reported as it was given. An unstamped build
// reports "dev", so an unstamped build never claims to be a release.
func String() string {
	if version != "" {
		return version
	}
	return "dev"
}
