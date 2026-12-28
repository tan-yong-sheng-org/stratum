#!/usr/bin/env python3
"""Fail when a file in the commit is over the repository's token budget.

A file may not exceed 5000 estimated tokens; 4000 tokens is the warning
line. Tokens are estimated at 4 bytes each, the ratio internal/kit/budget.go
uses. The numbers live in .filesize.json.

A file already over the limit may shrink, but it may not grow: the gate stops
new oversized files and stops growth.

Usage:
    check-filesize.py staged              # the files in the index
    check-filesize.py range BASE HEAD     # the files changed between commits

Only committed content is measured: the staged blob, or the blob at HEAD in
range mode. An unstaged edit cannot fail a file that is not being committed.

Exit status: 0 passed, 1 over the limit, 2 the gate could not run.
"""

import argparse
import fnmatch
import json
import os
import re
import subprocess
import sys

# The split instructions the agent acts on.
SPLIT_STEPS = """How to split {path}:
  1. Split by responsibility along existing seams (types, pure logic, I/O, UI, config), not by line count. Each new file gets one clear purpose and a descriptive name.
  2. Do NOT create part1/part2, utils2 or misc-helpers files, and do NOT delete comments, minify or cram lines to get under the limit.
  3. Keep the public API stable: the original path stays the entry point and re-exports from the new files (or add an index file), so callers don't change. A module can span several files. Avoid circular imports between the new files.
  4. Update imports, then re-run the type checker and tests before committing again.
  5. If there is no natural seam, stop and ask the human to add a reasoned exception to the config instead of forcing a split."""

# A top-level declaration, whatever the language. Loose on purpose: the
# gate only needs a rough idea of where the weight in a file sits.
DECL_RE = re.compile(
    r"^(?:func\s|type\s|var\s|const\s)"
    r"|(?:async\s+)?def\s|class\s"
    r"|(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s"
    r"|(?:export\s+)?(?:const|let|var)\s"
    r"|(?:export\s+)?(?:interface|enum|namespace)\s"
    r"|(?:pub\s+)?(?:fn|struct|enum|trait|impl)\s"
    r"|(?:public|private|protected|internal|static|final|abstract|sealed)\b.*\b(?:class|interface|struct|enum|record)\b"
)


def fail(message):
    print(f"filesize: {message}", file=sys.stderr)
    raise SystemExit(2)


def git(*args, stdin=None, optional=False):
    """Run a git command and return its stdout, or None when optional."""
    proc = subprocess.run(
        ["git", *args], input=stdin, capture_output=True, text=True,
        errors="surrogateescape", check=False,
    )
    if proc.returncode != 0:
        if optional:
            return None
        fail(f"git {' '.join(args)} failed: {proc.stderr.strip()}")
    return proc.stdout


def glob_to_regex(pattern):
    """Translate a path glob into a regular expression."""
    out = []
    index = 0
    while index < len(pattern):
        char = pattern[index]
        if char == "*":
            if pattern[index:index + 2] == "**":
                index += 2
                if pattern[index:index + 1] == "/":
                    index += 1
                    out.append("(?:.*/)?")
                else:
                    out.append(".*")
            else:
                index += 1
                out.append("[^/]*")
        elif char == "?":
            index += 1
            out.append("[^/]")
        elif char == "[":
            close = pattern.find("]", index + 1)
            if close == -1:
                out.append(re.escape(char))
                index += 1
            else:
                out.append(pattern[index:close + 1])
                index = close + 1
        else:
            out.append(re.escape(char))
            index += 1
    return re.compile("^" + "".join(out) + "$")


def glob_matcher(pattern):
    """Build a matcher for a path pattern.

    A pattern without a slash matches a path component at any depth, the
    way a glob in .gitignore reads. A pattern with a slash matches the
    whole path from the repository root.
    """
    if "/" in pattern.rstrip("/"):
        regex = glob_to_regex(pattern)
        return lambda path: regex.match(path) is not None
    return lambda path: fnmatch.fnmatch(os.path.basename(path), pattern)


class Config:
    """The committed budget: .filesize.json."""

    def __init__(self, path):
        try:
            with open(path, encoding="utf-8") as handle:
                data = json.load(handle)
        except FileNotFoundError:
            fail(f"{path} is missing. The budget lives in that file, do not guess it.")
        except json.JSONDecodeError as err:
            fail(f"{path} is not valid JSON: {err}")
        for key in ("bytes_per_token", "warn_tokens", "block_tokens"):
            value = data.get(key)
            if not isinstance(value, int) or isinstance(value, bool) or value <= 0:
                fail(f"{key} must be a positive integer in .filesize.json")
            setattr(self, key, value)
        self.count_test_files = bool(data.get("count_test_files", True))
        self.ignore = [(p, glob_matcher(p)) for p in data.get("ignore", [])]
        self.tests = [(p, glob_matcher(p)) for p in data.get("test_file_globs", [])]
        self.exceptions = [
            (glob_matcher(e["path"]), e["path"], e["reason"]) for e in self._exceptions(data)
        ]

    def _exceptions(self, data):
        raw = data.get("exceptions", [])
        if not isinstance(raw, list):
            fail("exceptions must be a list in .filesize.json")
        out = []
        for item in raw:
            if not isinstance(item, dict):
                fail("each exception must be an object with a path and a reason")
            path, reason = item.get("path"), item.get("reason")
            if not isinstance(path, str) or not path.strip():
                fail("each exception needs a path in .filesize.json")
            if not isinstance(reason, str) or not reason.strip():
                fail(
                    f"the exception for {path} has no reason in .filesize.json. An "
                    "exception without a reason is not reviewable, so it is an error."
                )
            out.append({"path": path.strip(), "reason": reason.strip()})
        return out

    def tokens(self, size):
        """The token estimate for a byte count."""
        return -(-size // self.bytes_per_token)

    def ignored(self, path):
        """The pattern that keeps this path out of the measurement."""
        for pattern, matcher in self.ignore:
            if matcher(path):
                return pattern
        if not self.count_test_files:
            for pattern, matcher in self.tests:
                if matcher(path):
                    return pattern
        return None

    def exception_for(self, path):
        for matcher, pattern, reason in self.exceptions:
            if matcher(path):
                return pattern, reason
        return None


class Change:
    """One changed path, and the path it had in the base commit."""

    def __init__(self, path, old_path):
        self.path = path
        self.old_path = old_path or path
        self.size = 0
        self.base_size = 0


def parse_name_status(text):
    """Read a NUL delimited --name-status -z diff into changes."""
    fields = text.split("\0")
    changes = []
    index = 0
    while index < len(fields):
        status = fields[index]
        index += 1
        if not status:
            continue
        if status[0] in ("R", "C"):
            changes.append(Change(fields[index + 1], fields[index]))
            index += 2
        else:
            changes.append(Change(fields[index], None))
            index += 1
    return changes


def parse_numstat(text):
    """The paths git reports as binary ('-' for added or deleted)."""
    fields = text.split("\0")
    binaries = set()
    index = 0
    while index < len(fields):
        record = fields[index]
        index += 1
        if not record:
            continue
        parts = record.split("\t")
        if len(parts) < 2:
            continue
        added, deleted = parts[0], parts[1]
        if len(parts) > 2 and parts[2] == "":
            # A rename: the two paths follow as their own fields.
            path = fields[index + 1] if index + 1 < len(fields) else ""
            index += 2
        else:
            path = parts[2] if len(parts) > 2 else ""
        if added == "-" or deleted == "-":
            binaries.add(path)
    return binaries


def blobs(rev=None):
    """The blob sha of every path in a commit's tree, or in the index."""
    out = {}
    if rev:
        # A repository with no commit yet has no tree: everything is new.
        records = git("ls-tree", "-r", "-z", rev, optional=True) or ""
        pick = 2
    else:
        records, pick = git("ls-files", "-s", "-z"), 1
    for record in records.split("\0"):
        meta, _, path = record.partition("\t")
        parts = meta.split()
        if len(parts) > pick and path:
            out[path] = parts[pick]
    return out


def blob_sizes(shas):
    """The size of each blob, in one call."""
    if not shas:
        return {}
    sizes = {}
    for line in git("cat-file", "--batch-check", stdin="\n".join(shas) + "\n").splitlines():
        parts = line.split()
        if len(parts) == 3 and parts[1] == "blob":
            sizes[parts[0]] = int(parts[2])
    return sizes


def generated_paths(paths):
    """The paths .gitattributes marks as generated or vendored."""
    if not paths:
        return set()
    fields = git(
        "check-attr", "-z", "--stdin", "linguist-generated", "linguist-vendored",
        stdin="\0".join(paths) + "\0",
    ).split("\0")
    marked = set()
    index = 0
    while index + 2 < len(fields):
        path, attr, value = fields[index], fields[index + 1], fields[index + 2]
        index += 3
        if attr in ("linguist-generated", "linguist-vendored") and value.lower() in (
            "set", "true", "yes", "1",
        ):
            marked.add(path)
    return marked


def declarations(content, tokens):
    """The largest top-level declarations in a file, best effort."""
    lines = content.splitlines()
    starts = [(n, line) for n, line in enumerate(lines, start=1) if DECL_RE.match(line)]
    if not starts:
        return []
    spans = []
    for position, (number, line) in enumerate(starts):
        end = starts[position + 1][0] - 1 if position + 1 < len(starts) else len(lines)
        size = sum(len(text) + 1 for text in lines[number - 1:end])
        spans.append((tokens(size), number, line.strip()[:90]))
    spans.sort(reverse=True)
    return spans[:5]


def collect_changes(args):
    """The changed paths, the binary ones, and the head and base blobs."""
    if args.mode == "staged":
        scope, base_rev = ["--cached"], "HEAD"
        head_blobs = blobs()
    else:
        scope, base_rev = [args.base, args.head], args.base
        head_blobs = blobs(args.head)
    changes = parse_name_status(git("diff", "--diff-filter=ACMR", "--name-status", "-M", "-z", *scope))
    binaries = parse_numstat(git("diff", "--diff-filter=ACMR", "--numstat", "-z", *scope))
    return changes, binaries, head_blobs, blobs(base_rev)


def report_blocked(change, config, sha):
    """The error the agent acts on."""
    tokens = config.tokens(change.size)
    print(
        f"filesize: {change.path}: {tokens} estimated tokens ({change.size} bytes), "
        f"limit {config.block_tokens}.",
        file=sys.stderr,
    )
    if sha:
        spans = declarations(git("cat-file", "blob", sha), config.tokens)
        if spans:
            print(f"filesize: largest top-level declarations in {change.path}:", file=sys.stderr)
            for size, line, text in spans:
                print(f"filesize:   ~{size} tokens  line {line}  {text}", file=sys.stderr)
    print(SPLIT_STEPS.replace("{path}", change.path), file=sys.stderr)
    print("", file=sys.stderr)


def main(argv):
    parser = argparse.ArgumentParser(description="Check the token budget of changed files.")
    parser.add_argument("mode", choices=["staged", "range"])
    parser.add_argument("base", nargs="?", help="the base commit")
    parser.add_argument("head", nargs="?", help="the head commit")
    parser.add_argument("--config", help="the budget file (default: .filesize.json at the root)")
    parser.add_argument("--ci", action="store_true", help="run as CI: the local bypass is ignored")
    args = parser.parse_args(argv)
    if args.mode == "range" and not (args.base and args.head):
        fail("range mode needs a base and a head commit")

    in_ci = (
        args.ci
        or os.environ.get("CI", "").lower() in ("true", "1")
        or os.environ.get("GITHUB_ACTIONS", "").lower() == "true"
    )
    if os.environ.get("FILESIZE_SKIP", "").strip().lower() in ("1", "true", "yes"):
        if in_ci:
            print("filesize: FILESIZE_SKIP is set, but CI ignores it. The gate runs.", file=sys.stderr)
        else:
            print(
                "filesize: FILESIZE_SKIP is set. The file size gate is being skipped.\n"
                "filesize: This is a local-only bypass. CI runs the same gate and will "
                "still fail the commit.",
                file=sys.stderr,
            )
            return 0

    root = git("rev-parse", "--show-toplevel", optional=True)
    if not root:
        fail("not inside a git repository")
    config = Config(args.config or os.path.join(root.strip(), ".filesize.json"))
    changes, binaries, head_blobs, base_blobs = collect_changes(args)
    if not changes:
        print("filesize: no changed files to check.")
        return 0

    sizes = blob_sizes(sorted({
        sha
        for change in changes
        for sha in (head_blobs.get(change.path), base_blobs.get(change.old_path))
        if sha
    }))
    marked = generated_paths([change.path for change in changes])

    blocked = []
    warned = []
    checked = 0
    for change in changes:
        if change.path in binaries or change.path in marked:
            continue
        if config.ignored(change.path) or config.exception_for(change.path):
            continue
        head_sha = head_blobs.get(change.path)
        if head_sha is None:
            continue
        base_sha = base_blobs.get(change.old_path)
        change.size = sizes.get(head_sha, 0)
        change.base_size = sizes.get(base_sha, 0) if base_sha else 0
        checked += 1
        tokens = config.tokens(change.size)
        if tokens <= config.block_tokens:
            if tokens >= config.warn_tokens:
                warned.append(
                    f"{change.path}: {tokens} estimated tokens (warning line "
                    f"{config.warn_tokens}). Split it before it grows past the limit."
                )
            continue
        if change.base_size > 0 and change.size <= change.base_size:
            # A legacy file that did not grow keeps its place, with a
            # request to shrink it.
            warned.append(
                f"{change.path}: {tokens} estimated tokens (limit {config.block_tokens}), but "
                f"it did not grow (base {config.tokens(change.base_size)} tokens). Allowed by "
                "the ratchet. Split it when you next touch it."
            )
            continue
        blocked.append(change)

    for message in warned:
        print(f"filesize: {message}", file=sys.stderr)
    if not blocked:
        print(f"filesize: {checked} file(s) checked, none over the limit.")
        return 0

    for change in blocked:
        report_blocked(change, config, head_blobs.get(change.path))
    print(
        f"filesize: {len(blocked)} file(s) over the limit of {config.block_tokens} tokens. "
        "Split them, or ask a human to add a reasoned exception to .filesize.json.",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    try:
        raise SystemExit(main(sys.argv[1:]))
    except BrokenPipeError:
        raise SystemExit(0)
