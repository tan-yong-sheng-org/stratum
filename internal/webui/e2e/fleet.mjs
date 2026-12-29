// The fleet the checks run against: a config directory whose only
// origin is a shell script, so nothing real is touched.

import { spawnSync } from "node:child_process";
import { cpSync, existsSync, mkdirSync, writeFileSync } from "node:fs";
import path from "node:path";

import { fleetDir, repoRoot, work } from "./state.mjs";

// ---------------------------------------------------------------- the fleet

const ORIGIN_SH = `#!/usr/bin/env bash
set -euo pipefail
verb="\${1:-}"; shift || true
here="$(cd "$(dirname "\${BASH_SOURCE[0]}")" && pwd)"
case "$verb" in
  list) echo "laptop" ;;
  exists) exit 0 ;;
  info) echo "name: laptop"; echo "type: local" ;;
  exec)
    shift || true
    [ "\${1:-}" = "--" ] && shift || true
    # A terminal session runs a shell with --norc. It prints one line
    # first, so the transcript a check reads is text the machine said.
    case " $* " in
      *--norc*) echo "FAKE-ORIGIN-READY" ;;
    esac
    exec "$@"
    ;;
  desktop)
    action="\${1:-}"; shift || true
    case "$action" in
      ensure|status)
        cat "$here/screen.state"
        ;;
      takeover)
        printf '%s\\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"human"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      handback)
        printf '%s\\n' '{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}' > "$here/screen.state"
        cat "$here/screen.state"
        ;;
      stream)
        printf 'stream %s\\n' "\${3:-}" >> "$here/screen.log"
        printf '%s\\n' '{"url":"https://viewer.example/desktop/laptop","expires_at":"2030-01-01T00:00:00Z"}'
        ;;
      revoke)
        printf 'revoke\\n' >> "$here/screen.log"
        ;;
      *) exit 2 ;;
    esac
    ;;
  *) exit 2 ;;
esac
`;

function writeFile(p, body) {
  mkdirSync(path.dirname(p), { recursive: true });
  writeFileSync(p, body);
}

export function writeFleet() {
  mkdirSync(fleetDir, { recursive: true });
  // The kit components come from the repo so the Apps screen has real entries.
  cpSync(path.join(repoRoot, "config", "components"), path.join(fleetDir, "components"), { recursive: true });
  if (existsSync(path.join(repoRoot, "config", "schema"))) {
    cpSync(path.join(repoRoot, "config", "schema"), path.join(fleetDir, "schema"), { recursive: true });
  }
  // The fleet starts with nothing in it: no machine, no app, no session. The
  // first run is part of the check, not a thing the check starts from.
  writeFile(path.join(fleetDir, "config.toml"), `[kit]
version = 1

[origins.here]
type = "local"
lifecycle = "adopted"

[machines]

[secrets.gateway-key]
source = "auth.json://secrets.gateway-key"

[secrets.hub-key]
source = "auth.json://secrets.hub-key"

[secrets.tailscale-auth-key]
source = "auth.json://secrets.tailscale-auth-key"
`);
  writeFile(path.join(fleetDir, "auth.json"), `{"origins":{}}`);
  writeFile(path.join(fleetDir, "origins", "local", "origin.toml"), `name = "local"
description = "A fake origin for the checks."
version = "1.0.0"
min_kit_version = 1
cli = "none"
verbs = ["exists", "list", "exec", "info", "desktop"]
`);
  const originSh = path.join(fleetDir, "origins", "local", "origin.sh");
  writeFile(originSh, ORIGIN_SH);
  spawnSync("chmod", ["+x", originSh]);
  writeFile(
    path.join(fleetDir, "origins", "local", "screen.state"),
    `{"installed":true,"installing":false,"running":true,"failed":false,"controller":"agent"}`,
  );
}

// cliEnv is the environment the CLI and the surface run in.
//
// The config directory is the one the checks use, so both read the same
// fleet, the same credentials and the same session store. The surface
// takes no directory argument (ADR-017): the environment picks it.
export function cliEnv() {
  return {
    ...process.env,
    STRATUM_CONFIG_DIR: fleetDir,
    STRATUM_KIT_DIR: "",
    STRATUM_USER_HOME: path.join(work, "home"),
  };
}
