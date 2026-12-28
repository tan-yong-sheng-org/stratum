# ADR-022: the browser component drives a browser the machine already has

## Status

Accepted - 2026-12-25. The change lands with it: the browser download in
`config/components/agent-browser/install.sh` runs only when the machine has
no browser to drive.

## Context

The `agent-browser` component installs the npm package and then runs
`agent-browser install`, which downloads the Chrome for Testing binaries.
Those binaries come from hosts an origin's egress allowlist often does not
carry. On a free plan whose allowlist holds the npm preset, the download
failed:

```
Failed to fetch version info: error sending request for url
(https://googlechromelabs.github.io/chrome-for-testing/last-known-good-versions-with-downloads.json):
client error (Connect): tunnel error: unsuccessful
```

The npm install itself worked, because the npm registry was allowed. The
download failure then failed the whole component install, so a machine that
could have had a browser ended with no browser and no component.

The machine did have a browser. The image behind the `builtin:browser`
template ships Chromium 156, and agent-browser drives a Chrome, Chromium,
Brave, Playwright or Puppeteer install that it finds on the machine, so the
download is only needed when there is none. Measured on that machine:
`agent-browser open` on a `data:` URL opened the page, `agent-browser read`
returned its heading, and `agent-browser screenshot` wrote a 9002-byte PNG.

So the download was not what made the browser work; it was only one way to
get a browser.

## Decision

The component downloads the browser binaries only when the machine has no
browser that agent-browser can drive. The install script looks on PATH for
`chromium`, `chromium-browser`, `google-chrome`, `google-chrome-stable`,
`google-chrome-unstable` and `brave-browser`. When it finds one it says
which one it will drive and skips the download; when it finds none it runs
`agent-browser install` as before.

The npm package stays pinned to the configured version. The browser binary
does not: it is whatever the machine carries.

## Consequences

- A browser component install succeeds on an origin whose egress allows the
  npm registry and not the Chrome download host. The free-plan browser
  capability does not need an allowlist change.
- A machine with no browser at all still fails the install the same way, so
  the download is not hidden: it is only skipped when it is not needed.
- The browser a component drives is the machine's browser, so its version
  is the image's version, not a version the kit pins. A kit that needs a
  specific browser pins it in the image, not in the install script.
- The component install no longer proves that the download host is
  reachable. That check now belongs to the origin's egress policy, and the
  kit does not make it.

## Alternatives considered

- **Add the Chrome download host to the origin's egress allowlist.**
  Rejected: the allowlist belongs to the account, not to the kit, and a
  component install should not need a policy change to succeed. The
  capability works without it.
- **Ship the browser binary with the kit.** Rejected: the kit carries no
  vendor code, and a pinned browser binary is an image decision.
- **Treat the download failure as a warning and carry on.** Rejected: the
  component would install with no browser to drive, which is the same
  placeholder a broken install is.

## Open questions

- The device surface still has no origin behind it on a free plan; the
  session kinds are published so the surfaces agree on the names.
- Whether a machine image should pin a browser version is an image
  decision, and this ADR does not make it.
