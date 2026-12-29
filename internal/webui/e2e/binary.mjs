// The binary under test: built from the repo into the work
// directory, on a port the check picks.

import { spawnSync } from "node:child_process";
import net from "node:net";
import path from "node:path";

import { repoRoot, work } from "./state.mjs";

// ------------------------------------------------------------- the binary

export function buildBinary() {
  const bin = path.join(work, "stratum");
  const env = { ...process.env, GOCACHE: process.env.GOCACHE || path.join(work, "gocache") };
  const r = spawnSync("go", ["build", "-o", bin, "./cmd/stratum"], { cwd: repoRoot, env, encoding: "utf8" });
  if (r.status !== 0) {
    console.error(r.stderr || "");
    throw new Error("go build failed");
  }
  return bin;
}

export function freePort() {
  return new Promise((resolve) => {
    const srv = net.createServer();
    srv.listen(0, "127.0.0.1", () => {
      const p = srv.address().port;
      srv.close(() => resolve(p));
    });
  });
}
