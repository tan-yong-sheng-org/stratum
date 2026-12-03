#!/usr/bin/env bash
# Remove the hub provider registration from magpie on the target.
#
# `magpie provider rm` also drops any customisation made to that provider,
# which is correct here: the kit owns this registration and re-adds it on
# the next converge, so nothing operator-authored is lost.
#
# STRATUM_PURGE=true goes further. The provider registration is only half
# of what this component creates; the other half is the state magpie took
# IN from the hub when the provider was added:
#
#   - the borrowed Library: the hub's skills and instruction sets, kept
#     under ~/.config/magpie/library and recorded in library.json
#   - the MCP bridge server that points the agents at the hub's router
#     (an entry in library.json, and the matching entry in each agent's
#     own MCP config)
#
# Removing the provider does NOT remove those: they are separate objects
# in magpie, and the library keeps them until told otherwise. A purge
# takes them out.
#
# magpie has no CLI verb for turning the borrow or bridge switches off
# (they live in the Library page's editor), so the purge edits
# library.json directly and then asks magpie to write the agents again.
# The edit is the same shape magpie's own SetBorrow(id, false) and
# SetRemoteMCP(id, false) produce: the switches off, the borrowed entries
# gone, and the items themselves removed from the library.
set -euo pipefail
export PATH="$HOME/.local/bin:$HOME/.magpie/bin:$PATH"

purge="${STRATUM_PURGE:-false}"

if ! command -v magpie >/dev/null 2>&1; then
  echo "magpie-hub-provider: magpie not on PATH, nothing to remove" >&2
  exit 0
fi

# purge_library removes the borrowed Library and the MCP bridge that the
# hub provider caused magpie to take in. It is a no-op when there is
# nothing borrowed, and it never touches the user's own skills, servers
# or instructions.
purge_library() {
  local lib="$HOME/.config/magpie/library.json"
  [ -f "$lib" ] || return 0

  # The bridge server(s) first: magpie library mcp rm takes the server
  # out of the library AND out of every agent's own MCP config, which a
  # hand edit of library.json would not do.
  local bridges
  bridges="$(python3 - "$lib" <<'PY' 2>/dev/null || true
import json,sys
try:
    d=json.load(open(sys.argv[1]))
except Exception:
    sys.exit(0)
for s in d.get("mcp") or []:
    if s.get("bridge"):
        print(s.get("name",""))
PY
)"
  local name
  for name in $bridges; do
    [ -n "$name" ] || continue
    magpie library mcp rm "$name" >/dev/null 2>&1 \
      && echo "magpie-hub-provider: removed MCP bridge $name" \
      || echo "magpie-hub-provider: could not remove MCP bridge $name" >&2
  done

  # Then library.json: the switches off, the borrowed bookkeeping gone,
  # and the borrowed skills and instruction sets out of the library.
  python3 - "$lib" <<'PY'
import json, os, sys, shutil, time

path = sys.argv[1]
try:
    with open(path) as f:
        d = json.load(f)
except Exception:
    sys.exit(0)

hub = "hub"
changed = False

# Switches off.
for key in ("borrowOn", "bridgesOn", "bridgesOffered"):
    if isinstance(d.get(key), list) and hub in d[key]:
        d[key] = [x for x in d[key] if x != hub]
        changed = True

# What was borrowed from the hub.
borrowed = (d.get("borrowed") or {}).get(hub) or {}
skill_names = set((borrowed.get("skills") or {}).keys())
set_ids = set((borrowed.get("sets") or {}).keys())

# The borrowed skills out of the library's own list.
if skill_names and isinstance(d.get("skills"), list):
    before = len(d["skills"])
    d["skills"] = [s for s in d["skills"] if s.get("name") not in skill_names]
    if len(d["skills"]) != before:
        changed = True

# The borrowed instruction sets out of the list, and their files.
if set_ids and isinstance(d.get("instructions"), dict):
    ins = d["instructions"]
    sets = ins.get("sets") or []
    before = len(sets)
    ins["sets"] = [s for s in sets if s.get("id") not in set_ids]
    if len(ins["sets"]) != before:
        changed = True
    # The set the agents were reading, if it was a borrowed one.
    if ins.get("active") in set_ids:
        ins["active"] = ""
        changed = True

# The bookkeeping itself.
if hub in (d.get("borrowed") or {}):
    del d["borrowed"][hub]
    changed = True

if not changed:
    sys.exit(0)

# Backup, then write.
stamp = time.strftime("%Y-%m-%d_%H-%M-%S")
shutil.copy2(path, path + ".bak-" + stamp)
with open(path, "w") as f:
    json.dump(d, f, indent=2)
    f.write("\n")

# The borrowed instruction-set files.
libdir = os.path.join(os.path.dirname(path), "library", "instruction-sets")
for sid in set_ids:
    p = os.path.join(libdir, sid + ".md")
    try:
        os.remove(p)
    except OSError:
        pass
print("magpie-hub-provider: borrowed library purged")
PY

  # Write the agents again so the library's removals reach them.
  magpie library sync >/dev/null 2>&1 || true
}

# A provider that is not registered is already in the desired state.
if ! magpie provider ls 2>/dev/null | grep -q '^hub'; then
  echo "magpie-hub-provider: no hub provider registered"
  if [ "$purge" = "true" ]; then
    purge_library
  fi
  exit 0
fi

magpie provider rm hub
rm -f ~/.config/magpie/providers/hub.json

if [ "$purge" = "true" ]; then
  purge_library
fi

echo "magpie-hub-provider: removed"
