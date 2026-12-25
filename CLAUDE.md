# Stratum

## Agent skills

### Issue tracker

Issues live as GitHub issues in tan-yong-sheng-org/stratum, worked with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical roles map to `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the root, decisions in `docs/adr/`. See `docs/agents/domain.md`.

## Repository facts

- Remote is `github.com/tan-yong-sheng-org/stratum`; the Go module is `github.com/tan-yong-sheng/stratum`; the repository is public.
- `main` and `develop` are protected by GitHub rulesets (`require-test-on-main`, `require-test-on-develop`); both require the `test` status check to pass. Do not push directly to either branch; open a pull request.
- Secret values live in `auth.json` in the resolved config directory (default `~/.config/stratum/`, mode 0600), never in the repo; the repo tracks only the `config/auth.example.json` template with `REPLACE_ME` placeholders. Never print or copy a secret value. `config/config.toml` and the other manifests carry no secret values.
- `config/origins/` defines the real hosts this tool applies changes to (altare, instabox, local, ssh). Editing an origin definition or applying a config change mutates real machines, so it needs an explicit request.
