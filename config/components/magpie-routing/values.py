# values.py - value comparison helpers for converge.py.
#
# Split out so converge.py stays under the kit's shipped-file token
# budget. Import as a sibling module: python3 adds the script's
# directory to sys.path, so `import values` resolves here.

# --- value helpers ---------------------------------------------------------


def as_str(value):
    if isinstance(value, bool):
        return "yes" if value else "no"
    return str(value).strip()


def as_list(value):
    if isinstance(value, list):
        return [as_str(item) for item in value if as_str(item)]
    if isinstance(value, str):
        return [part.strip() for part in value.split(",") if part.strip()]
    return []


def pair_text(value):
    if isinstance(value, list):
        return ",".join(as_list(value))
    return as_str(value)


# magpie stores the canonical form of an alias, not the word the user
# typed: `routing=smart` is stored as an empty routing, `stays=auto` as an
# empty affinity, `effort=agent` as an empty effort. Comparing the typed
# word with the stored one would re-send the field on every apply, so the
# comparison canonicalises first. The value sent to magpie stays the one
# the user wrote.
#
# The tables mirror magpie's own alias lists (internal/cli's routingNames,
# staysNames and the group effort/context cases).

ROUTING_ALIASES = {
    "": "", "smart": "", "default": "", "auto": "",
    "order": "order", "ordered": "order", "in-order": "order",
    "rotate": "rotate", "in-turn": "rotate", "round-robin": "rotate",
    "usage": "usage", "least-used": "usage",
    "pace": "pace", "weekly-pace": "pace",
    "weight": "weight", "weighted": "weight", "by-weight": "weight",
    "weighted-round-robin": "weight", "wrr": "weight",
    "free": "free", "free-first": "free", "freest": "free", "no-cost": "free",
    "fast": "fast", "fastest": "fast", "speed": "fast", "speed-first": "fast",
    "cheap": "cheap", "cheapest": "cheap", "cheapest-first": "cheap",
    "price": "cheap", "cost": "cheap",
    "drain": "drain", "until-used-up": "drain", "use-up": "drain",
    "sticky": "drain",
    "pace-drain": "pace-drain", "pace-then-drain": "pace-drain",
    "expiry-one-by-one": "pace-drain",
    "expiring": "expiring", "free-expiring": "expiring",
    "free-expiry": "expiring", "free-soonest": "expiring",
    "soonest-free": "expiring",
    "free-cheap": "free-cheap", "free-cheapest": "free-cheapest",
    "free-then-cheapest": "free-cheapest", "free-then-cheap": "free-cheapest",
    "fit": "fit", "small-first": "fit", "smallest-first": "fit",
    "small-context-first": "fit", "context": "fit",
    "manual": "manual", "pick": "manual", "picked": "manual",
    "pinned": "manual",
}

STAYS_ALIASES = {
    "": "", "auto": "", "default": "",
    "session": "session",
    "turn": "turn",
    "off": "off", "none": "off", "never": "off",
    "strict": "strict", "strict-session": "strict", "never-move": "strict",
}

EFFORT_ALIASES = {
    "auto": "auto", "jev": "auto",
    "": "", "agent": "", "off": "",
}


def canon_routing(value):
    text = as_str(value).lower()
    return ROUTING_ALIASES.get(text, text)


def canon_stays(value):
    text = as_str(value).lower()
    return STAYS_ALIASES.get(text, text)


def canon_effort(value):
    text = as_str(value).lower()
    return EFFORT_ALIASES.get(text, text)


def parse_tokens(value):
    """magpie's token length: 200000, 200k or 1m. An unparseable value stays
    text, so the comparison never matches and magpie reports it itself."""
    text = as_str(value).lower().replace("_", "")
    multiplier = 1.0
    if text.endswith("k"):
        multiplier, text = 1e3, text[:-1]
    elif text.endswith("m"):
        multiplier, text = 1e6, text[:-1]
    try:
        number = float(text) * multiplier
    except ValueError:
        return text
    if number < 0:
        return text
    try:
        return int(number)
    except (ValueError, OverflowError):
        # nan and inf parse as floats but have no integer form; hand the
        # text back so magpie reports the invalid value itself.
        return text


def canon_context(value):
    text = as_str(value).lower()
    if text in ("", "default", "off", "largest", "max"):
        return 0
    if text in ("smallest", "min"):
        return -1
    return parse_tokens(text)


def canon_tokens(value):
    text = as_str(value).lower()
    if text in ("", "default", "off"):
        return 0
    return parse_tokens(text)


# Field map tag -> canonicaliser. Resolved here rather than in the maps
# above, which are built before these functions exist.
CANONICALS = {
    "routing": canon_routing,
    "stays": canon_stays,
    "effort": canon_effort,
    "context": canon_context,
    "tokens": canon_tokens,
}


def same_value(kind, current, want, canon=None):
    if canon is not None:
        want = canon(want)
    if kind == "list":
        have = [str(item) for item in (current or [])]
        return have == as_list(want)
    if kind == "int":
        try:
            return int(str(want).strip()) == int(current or 0)
        except (TypeError, ValueError):
            return False
    if kind == "float":
        try:
            return float(str(want).strip()) == float(current)
        except (TypeError, ValueError):
            return False
    return str(current or "") == as_str(want)


