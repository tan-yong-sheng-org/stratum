# What is implemented: the web surface

The local web surface: the picture of a browser session, where the state on
a screen comes from, the token's lifecycle, and the one write path it has -
the fleet config edit. The decision behind it is in
[ADR-021](../../adr/ADR-021-web-surface-and-operator-sessions.md).

## The picture of a screen

The browser kind's screen is served as image bytes. The page fetches
`GET /api/sessions/{id}/picture` and draws the bytes into an image element;
the response is `image/png` and the page's JavaScript never holds a path to
the machine. Three things follow from that shape.

- **The picture never reaches the page's script.** The Go layer takes the
  picture on the machine and returns the bytes. The page's own JavaScript
  never reads them, and the file the machine wrote is a path on that
  machine, not a URL the page could fetch. The account's API key never
  leaves the Go layer either: it is read from the origin's `auth.json` and
  used by the plugin script, so no secret is ever in a response body.
- **The response is pinned to this origin.** Every response the listener
  sends carries the same Content-Security-Policy - `default-src 'none'`,
  `script-src 'self'`, `img-src 'self' data:` - and `X-Frame-Options: DENY`,
  so nothing but this surface may load or frame the picture.
- **The token gets there the ordinary way.** The picture is same-origin, so
  the browser sends the `stratum_token` cookie with it and the listener's
  guard accepts it.

The picture comes from the `agent-device` component on the machine: the
listener runs `agent-device --platform web screenshot` there, reads the file
back, and serves it as a PNG. The component is the one that drives the
browser, so the screen and the clicks belong to the same thing. A machine
with no `agent-device` component has no browser session to open, and the
surface says so on the kind's own row.

Who holds the screen is the session's own answer, not the surface's guess.
The holder is the session's `holder` token in `internal/session`, and it
follows the same rule as the terminal and agent kinds: exactly one client
drives a session at a time, and the surface shows who that is.

## Where the state comes from (#130)

A list is computed from disk; a single machine is probed when it is opened.

- The list pages read the config and the origins' `list` verb. This is one
  vendor round trip per origin, not per machine.
- Opening a machine probes that machine: `status.Live(d, "<machine>")`.
- A machine row carries an `observed` field, with these values:
  - `not_probed` - the machine is declared; nobody asked the origin yet;
  - `observed` - the origin answered and the machine is there;
  - `unreachable` - the origin did not answer;
  - `probe_failed` - the origin answered and the machine is there, but a
    component on it failed its probe.
- `missing` stays a `state`, as issue #130 requires: the machine is
  declared but the origin says it is not there.

`unreachable` and `missing` are the two answers the surface must never
confuse. "The origin did not answer" is a question about the origin, and
the operator should retry. "The machine is gone" is a fact about the
machine, and the operator should remove it. The row says which.

History: the surface keeps no history of its own. The last known state of
an unreachable machine is whatever the CLI's own report says, and a
machine that is gone says so.

## The token's lifecycle (#131)

The token is a local convenience lock. It is not an identity system.

1. **Generated** with `crypto/rand`, 32 bytes, hex. It is minted once per
   run of the listener.
2. **Handed over** by printing the URL on the terminal that started the
   listener: `http://127.0.0.1:8790/?token=<token>`. The token is printed
   once and never again.
3. **Stored** nowhere on disk. A token that outlives its process would be
   a secret at rest with no benefit: one operator, one laptop, one
   listener. The first load with the token sets a cookie, so the operator
   can bookmark the plain URL from then on.
4. **Expires** with the process. A restart mints a new token and a new
   first-load URL; the old one stops working. The cookie from the old
   process fails the new listener, and the listener answers with the
   first-load instruction.
5. **Refuses** everything without the token: 401, with no body that names
   a machine, a component or a secret. The token is accepted in the
   `Authorization: Bearer` header, in the `stratum_token` cookie, or in
   the query string of the first load only.

The listener also refuses a foreign `Origin` header on every request, and
refuses to serve any path other than the four screens, their assets and the
API. A request from another site cannot read the fleet, because a browser
will not add the token to a cross-site request and the listener would
refuse the `Origin` anyway.

## Fleet admin: the config edit only

The surface edits the fleet config, and nothing else changes state outside
a session that is already running.

The config edit is a write with three rules:

1. The operator edits the file's own text, so its comments survive.
2. Nothing is written until the text has been checked. A text that does not
   load never reaches the file.
3. The check is against the file the operator was shown. If the file has
   changed since, the save is refused. The operator never silently
   overwrites somebody else's edit.

The file is written atomically, in the same directory, with its mode kept.

Two screens carry a form that produces that text, and neither adds a write
path. The Machines screen composes it for a new machine - its name, the
origin it lives on, and its default agent - and the Apps screen composes it
for an app on a machine. Proposing writes nothing at all: the server
returns the text it would write, its diff and the hash it checked against,
and the page shows the diff and the CLI command. Saving is the same check,
diff and atomic write described above, so a form cannot land a text the
file's own rules refuse. A form that cannot compose a valid answer says
what is wrong in plain words and writes nothing.

Everything else in fleet admin stays out: no apply, no create, no delete
and no lifecycle, ever. Those are the CLI's job, because a human checks
what a change does to a remote machine there. The surface shows the diff
and the CLI command for each of them, instead of a button that does
nothing.
