#!/usr/bin/env python3
"""JSON helpers for the Orca client scripts.

The Orca client scripts parse JSON envelopes from the orca-ide CLI. That
parsing used to live as inline `python3 -c` blocks inside link.sh, which
pushed link.sh over the 5000-token file gate. The helpers live here so
link.sh stays under the gate and each one is testable on its own.

Every subcommand reads JSON from stdin (an envelope or an environment
list) or from a file argument, and prints one value. None of them raise:
a parse failure prints the empty string (or "unknown") and exits 0, so
the caller decides what an unreadable answer means. `list-ok` is the one
exception: it exits 1 when the answer is not a usable environment list,
because the caller treats that as a hard failure.
"""
import json
import os
import sys
import tempfile


def _stdin():
    try:
        return json.load(sys.stdin)
    except Exception:
        return {}


def _file(path):
    try:
        with open(path) as fh:
            return json.load(fh)
    except Exception:
        return {}


def _envs(doc):
    if not isinstance(doc, dict):
        return []
    result = doc.get("result") or {}
    raw = result.get("environments") or []
    return [e for e in raw if isinstance(e, dict)]


def _record_field(argv):
    # record-field <file> <machine> <field>
    path, machine, field = argv[0], argv[1], argv[2]
    doc = _file(path)
    if not isinstance(doc, dict):
        print("")
        return
    owner = doc.get("machine")
    if owner and owner != machine:
        print("")
        return
    print(doc.get(field) or "")


def _list_ok(_argv):
    # list-ok: stdin must be an envelope whose result.environments is a list.
    doc = _stdin()
    if not isinstance(doc, dict):
        raise SystemExit(1)
    if doc.get("ok") is not True:
        raise SystemExit(1)
    result = doc.get("result") or {}
    if not isinstance(result.get("environments"), list):
        raise SystemExit(1)


def _env_endpoints(env):
    # Every URL this environment answers on. A scalar "endpoint" is
    # accepted too, for an older envelope. With neither, the
    # environment has no endpoint to corroborate a record.
    ep = env.get("endpoint")
    if isinstance(ep, str) and ep:
        return [ep]
    urls = []
    for e in env.get("endpoints") or []:
        if not isinstance(e, dict):
            continue
        url = e.get("endpoint") or ""
        if url:
            urls.append(url)
    return urls

def _env_endpoint(env):
    # An environment's endpoints are a list of {id, kind, label,
    # endpoint}; the one Orca prefers is named by preferredEndpointId.
    # A scalar "endpoint" is accepted too, for an older envelope. With
    # neither, the environment has no endpoint to corroborate a record.
    urls = _env_endpoints(env)
    if not urls:
        return ""
    pref = env.get("preferredEndpointId")
    if pref:
        for e in env.get("endpoints") or []:
            if not isinstance(e, dict):
                continue
            if e.get("id") == pref:
                url = e.get("endpoint") or ""
                if url:
                    return url
    return urls[0]

def _decide(argv):
    # decide <list-file>; LABEL, RECORDED_ID, RECORDED_NAME,
    # RECORDED_ENDPOINT in the env.
    # Prints "<action>\x1f<existing-id>\x1f<existing-name>".
    label = os.environ.get("LABEL", "")
    recorded_id = os.environ.get("RECORDED_ID", "")
    recorded_name = os.environ.get("RECORDED_NAME", "")
    recorded_endpoint = os.environ.get("RECORDED_ENDPOINT", "")
    # A tab is an IFS whitespace character, so bash would collapse a run
    # of tabs and drop the leading and trailing ones, and a decision with
    # an empty id would read as id=<the name>. Use a unit separator.
    sep = "\x1f"

    doc = _file(argv[0])
    envs = _envs(doc)

    by_id = {}
    by_name = {}
    for e in envs:
        if e.get("id"):
            by_id[e["id"]] = e
        if e.get("name"):
            by_name.setdefault(e["name"], e)

    # The entry this run is about: the one the record points at.
    mine = by_id.get(recorded_id) if recorded_id else None
    if mine is None and not recorded_id and recorded_name:
        # No id recorded, but we know the name we used last time. A name
        # alone is not proof this is our entry: another host may have
        # taken the label since, and adopting that entry would report the
        # machine as linked when it is not, and leave a later unlink
        # pointed at the other host's environment. The endpoint in the
        # record corroborates an environment with that name, so only that
        # match is adopted. With no endpoint to compare against, nothing
        # is adopted and the label's holder is reported as a conflict.
        matches = [e for e in envs
                   if e.get("id") and e.get("name") == recorded_name
                   and recorded_endpoint
                   and recorded_endpoint in _env_endpoints(e)]
        if len(matches) == 1:
            mine = matches[0]

    holder = by_name.get(label)

    if mine is not None:
        # The label is ours if it is the entry we are about, or if nothing
        # holds it. If another host holds it, the two would collide in Orca.
        if holder is not None and holder.get("id") != mine.get("id"):
            print("conflict" + sep + (holder.get("id") or "") + sep + (holder.get("name") or ""))
        else:
            print("already" + sep + (mine.get("id") or "") + sep + (mine.get("name") or ""))
    elif holder is not None:
        # The label is taken. It could be an entry for this same host that
        # was registered outside stratum (or whose record was lost), or an
        # entry for a different host. Refuse either way: replacing it
        # silently would point the wrong host at this pairing. The two
        # cases have different remedies, so the message tells them apart.
        print("conflict-self" + sep + (holder.get("id") or "") + sep + (holder.get("name") or ""))
    else:
        print("add" + sep + sep)


def _env_id(_argv):
    doc = _stdin()
    env = (doc.get("result") or {}).get("environment") or {}
    print(env.get("id") or "")


def _env_ok(_argv):
    doc = _stdin()
    ok = doc.get("ok") if isinstance(doc, dict) else None
    if ok is True:
        print("yes")
    elif ok is False:
        print("no")
    else:
        print("unknown")


def _env_ids(_argv):
    doc = _stdin()
    print(" ".join(str(e.get("id")) for e in _envs(doc) if e.get("id")))


def _err_msg(_argv):
    doc = _stdin()
    print(((doc.get("error") or {}).get("message")) or "")


def _suspect(argv):
    # suspect <label> <before-ids>; stdin is the environment list.
    label = argv[0]
    before = set(argv[1].split())
    for e in _envs(_stdin()):
        if e.get("name") == label:
            eid = e.get("id") or ""
            if eid and eid not in before:
                print(eid)
                break


def _find_env_id(argv):
    # find-env-id <name>; stdin is the environment list. Only an
    # unambiguous name is accepted: with several environments carrying the
    # name, one of them may belong to another writer, and a later unlink
    # matches by id, so it would remove that one instead.
    name = argv[0]
    found = [e["id"] for e in _envs(_stdin())
             if e.get("name") == name and e.get("id")]
    if len(found) == 1:
        print(found[0])
    else:
        print("")


def _write_record(argv):
    # write-record <env-id> <label> <endpoint> <machine>; LINKS_DIR in env.
    # Creates the temp file itself on a held fd and prints its path, so
    # nothing can be swapped in between the create and the write.
    env_id, label, endpoint, machine = argv[0], argv[1], argv[2], argv[3]
    doc = {
        "environment_id": env_id,
        "name": label,
        "endpoint": endpoint,
        "machine": machine,
    }
    links_dir = os.environ.get("LINKS_DIR", "")
    fd, path = tempfile.mkstemp(dir=links_dir, prefix=".%s." % machine)
    try:
        with os.fdopen(fd, "w") as fh:
            json.dump(doc, fh, indent=2)
            fh.write("\n")
        os.chmod(path, 0o600)
    except Exception:
        os.unlink(path)
        raise SystemExit(1)
    print(path)


_COMMANDS = {
    "record-field": _record_field,
    "list-ok": _list_ok,
    "decide": _decide,
    "env-id": _env_id,
    "env-ok": _env_ok,
    "env-ids": _env_ids,
    "err-msg": _err_msg,
    "suspect": _suspect,
    "find-env-id": _find_env_id,
    "write-record": _write_record,
}


def main(argv):
    if len(argv) < 2 or argv[1] not in _COMMANDS:
        raise SystemExit(2)
    _COMMANDS[argv[1]](argv[2:])


if __name__ == "__main__":
    main(sys.argv)
