# Plugin ownership and kit status

Every built-in plugin (origin, component, client) can be ejected into
the user's own home, compared against the built-in, and put back. The
kit itself is a separate directory that can be compared with its source.

## Sub-features

- `plugin-list-empty` with no user plugins, the list says so.
- `plugin-eject` eject copies the built-in into the user home and says
  where it went.
- `plugin-list` the ejected plugin is listed.
- `plugin-diff-same` an untouched copy matches the built-in.
- `plugin-diff-edited` an edited copy differs from the built-in.
- `plugin-reset` reset removes the user copy; the built-in takes over.
- `kit-status` the installed kit is compared with its source.

## How to get to it (user POV)

- `stratum plugin list <dir>`
- `stratum plugin eject <dir> origins/local`
- `stratum plugin diff <dir> origins/local`
- `stratum plugin reset <dir> origins/local`
- `stratum kit status <dir>`

## Driving it with stratum

Preconditions:

- `scripts/harness.sh` has run. The operator's own `~/.stratum/plugins`
  is untouched.

  The harness points `STRATUM_USER_HOME` at the fixture's plugin
  directory, which is where `plugin eject` writes and `plugin reset`
  deletes. Those two verbs are therefore safe to drive by hand even
  without a `HOME=` prefix. The harness leaves `HOME` alone when it is
  sourced by hand, so the other commands want `HOME="$FIXTURE_HOME"` in
  front of them: the CLI then reads the fixture instead of the
  operator's real dotfiles.

Recipe (`scripts/verify-plugins-kit.sh`):

- **Empty.** Run `stratum plugin list "$FIXTURE"`. Exit code `0`; stdout
  contains `no user plugins`.
- **Eject.** Run `stratum plugin eject "$FIXTURE" origins/local`. Exit
  code `0`; stdout contains `ejected  origins/local -> user/local`. The
  file `$FIXTURE_HOME/.stratum/plugins/origins/local/origin.sh` exists.
- **List.** Run `stratum plugin list "$FIXTURE"`. Exit code `0`; stdout
  contains `origins/local`.
- **Diff, unmodified.** Run `stratum plugin diff "$FIXTURE"
  origins/local`. Exit code `0`; stdout contains `matches the built-in`.
- **Diff, modified.** Append a line to the ejected `origin.sh` and run the
  diff again. Exit code `0`; stdout names `origin.sh`.
- **Reset.** Run `stratum plugin reset "$FIXTURE" origins/local`. Exit
  code `0`; the ejected directory is gone.
- **Kit status.** Run `stratum kit status "$FIXTURE"`. Exit code `0`;
  stdout contains `in sync`.

## Gotchas

- `plugin list` prints the path `origins/local`, not the reference form
  `user/local`. The `user/...` name is what a config uses to point at the
  ejected copy.
- `kit sync` refuses to sync a kit whose source and installed kit are the
  same directory, and exits `1`. That is the fixture's normal state: the
  fixture config directory carries the plugins.
