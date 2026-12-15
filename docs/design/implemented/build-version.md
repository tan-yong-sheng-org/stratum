# The build reports its version

`stratum version` printed only "stratum (config format 1)". The config
format is not a version of the kit, so the line could not answer the
one question a bug report asks: which build is this?

The version now comes from its own small package, `internal/buildinfo`,
not from `cmd/stratum`, so a link-time `-ldflags -X` can stamp it and
other binaries can read it. A stamped build reports the version it was
stamped with; a build nobody stamped reports "dev" and nothing more.

The dev build deliberately does NOT name a commit. The Go toolchain
stamps one (`vcs.revision`), but it finds the repository by looking for
a `.git` directory, so inside a linked worktree it resolves the PARENT
checkout and stamps that checkout's commit, not the worktree's. A
version line naming the wrong commit is worse than one naming none, so
the commit is left out. A build that wants to be identified precisely
stamps its own version from `git describe`:

```
go build -ldflags "-X github.com/tan-yong-sheng/stratum/internal/buildinfo.version=$(git describe --tags --always --dirty)" ./cmd/stratum
```

- `internal/buildinfo/buildinfo.go`: the stamp, and the "dev" default.
- `cmd/stratum/main.go`: `stratum version` prints
  "stratum <version> (config format N)". Nothing in the repo parses
  this output, so the format changed freely.
- `README.md`: how to stamp a build.

Verified: `stratum version` prints "stratum dev (config format 1)" for
an unstamped build, "stratum 0.1.0 (config format 1)" for a build
stamped with a release version, and "stratum v0.1.0-89-g0c3de9a-dirty
(config format 1)" for a build stamped from `git describe`. Each new
test fails against the pre-change code.
