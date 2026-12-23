# Accounts and origins

How a machine resolves to the origin instance that owns it.

## Accounts are not a new axis

Raised as: "one person manages multiple accounts at one origin, one origin
has multiple accounts, each account creates a few machines - is that
another axis?"

No new axis. The three levels already exist:

- origin - the service (Instabox, Altare), one adapter, one set of credentials
- account - one login on that origin, declared as `[origins.<name>]` in config.toml
- machines - `[machines.<name>]` with `origin = "<name>"`

The config collapses account and instance: an `[origins.<name>]` entry names
the account and the instance it creates together, because a stratum fleet
uses one instance per account. Verified: adding a second `[origins.work-eu]
type = "instabox"` beside `[origins.work] type = "instabox"` validates and
plans correctly, and the machines split across the two accounts. The
instance *is* the account.

The word "origin" is doing double duty (plugin directory vs. account
instance), which is what makes it feel like a level is missing. A rename to
`[accounts.<name>]` would say it better, but that is vocabulary, not a new
axis, and it renames a key every existing config already carries.

Each origin plugin declares in its own `[auth] keys` list which `auth.json`
fields it reads, so an account's credential fields have one declared home
and `config.toml` keeps the structure.

## Deferred: machine names are fleet-global

`[machines.<name>]` is one flat TOML namespace, so two accounts cannot each
own a machine called `dev-box` - the second is a parse error, and the
workaround is `dev-box-work`, `dev-box-personal`.

That is the one place where "many accounts" does bite. If it becomes noise,
nest it: `[machines.<instance>.<name>]`, giving `machines.work.dev-box`. Do
not do this until a real collision happens; a rename now touches every
config and every plan test.
