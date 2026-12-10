# Accounts and origins

How a machine resolves to the origin instance that owns it.

## 6. Accounts: already an axis, but two defects

Raised as: "one person manages multiple accounts at one origin, one origin
has multiple accounts, each account creates a few machines - is that
another axis?"

**No new axis.** The three levels already exist:

| Concept | Where it lives |
|---|---|
| origin (the service: Instabox, Altare) | `origins/<plugin>/` |
| account (one login on one origin) | `[origins.<instance>]` |
| machines | `[machines.<name>]` with `origin = "<instance>"` |

Verified: adding `[origins.work-eu] type = "instabox"` beside
`[origins.work] type = "instabox"` validates and plans correctly, and
machines split across the two accounts. The instance *is* the account.

The word "origin" is doing double duty (plugin directory vs. account
instance), which is what makes it feel like a level is missing. A rename
to `[accounts.<name>]` would say it better, but that is vocabulary, not a
new axis.

### Defect: structure duplicated into auth.json

`auth.json` is documented as "secret values only", but it also carries
`type` for each origin, and `team` for altare - structure, not secrets.
The validator never reads `auth.json`, so the two copies drift silently.

```
# config.toml says instabox
[origins.work]
type = "instabox"

# auth.json says altare - validator: ok
"work": { "type": "altare", "api_key": "REPLACE_ME" }
```

The account's plugin belongs in one place: `config.toml`. `auth.json`
should hold only the credential fields, keyed by instance name.

### Defect: instance settings are a closed list in the schema

`config.schema.json` hardcodes `region`, `template`, `team`, `location`
for every origin instance, while each plugin declares its own
`[settings]` defaults in `origin.toml`. The validator never reads those
declarations, so:

- A setting a plugin does not have is **accepted**: `team = "nonsense-team"`
  and `location = "mars"` on instabox validate clean.
- A setting a plugin gains is **rejected**: `plan = "pro"` needs an edit to
  `config.schema.json` before it works.

The fix is to make the plugin self-describing: take instance settings from
`origin.toml [settings]` keys, allow any scalar in `[origins.<i>]`, and
have the validator reject an unknown key with the plugin's real key list.
That removes the per-plugin schema edit and turns the silent acceptance
into an error.

### Deferred: machine names are fleet-global

`[machines.<name>]` is one flat TOML namespace, so two accounts cannot
each own a machine called `dev-box` - the second is a parse error, and
the workaround is `dev-box-work`, `dev-box-personal`.

That is the one place where "many accounts" does bite. If it becomes
noise, nest it: `[machines.<instance>.<name>]`, giving
`machines.work.dev-box`. Do not do this until a real collision happens;
a rename now touches every config and every plan test.

---
