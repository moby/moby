"""Read the needs.json that the needs builder writes, and the settings of conf.py that
the tools use."""

import ast
import json
import re
from pathlib import Path

#: An item ID, as in the text of an item.
ID_TOKEN = re.compile(r"[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+")

#: The conf.py of the specs.
CONF = Path(__file__).resolve().parents[1] / "src" / "conf.py"


def current(doc):
    """The current version of the parsed needs.json doc: a dict with "needs", the items
    by ID, and "needs_schema"."""
    return doc["versions"][doc["current_version"]]


def needs_and_schema(doc):
    """The items of the current version of the parsed needs.json doc, by ID, and the
    properties of its schema, by field."""
    v = current(doc)
    return v["needs"], v.get("needs_schema", {}).get("properties", {})


def link_fields(schema):
    """The fields of the properties schema that hold outgoing links. A derived link
    type, which is read-only, repeats its members, and is left out."""
    return [
        name
        for name, p in schema.items()
        if p.get("field_type") == "links" and not p.get("readOnly")
    ]


#: An Engine API operation, as the api-op role writes it (ext/spec_roles.py).
API_OP = re.compile(r":api-op:`\s*([A-Z]+)\s+([^`]+?)\s*`")


def requests(need):
    """The Engine API operations that the item names, as "METHOD /path"."""
    return {
        f"{m} {' '.join(path.split())}"
        for m, path in API_OP.findall(need.get("content") or "")
    }


def named(need, needs):
    """The IDs of the other items of needs that the text of need names."""
    return {
        i
        for i in ID_TOKEN.findall(need.get("content") or "")
        if i in needs and i != need.get("id")
    }


#: A refusal, as an expectation says it: the word, or a 4xx or 5xx status or status
#: class that a request responds or has, or a 4xx or 5xx response that it names, such
#: as "the 409 response adds no network" (README.rst, Terms and outcomes).
REFUSAL = re.compile(
    r"\brefuse"
    r"|\brespond(?:s|ed)?\s+"
    r"(?:with\s+(?:(?:a|an|the)\s+)?(?:status\s+)?)?[45](?:\d\d|xx)\b"
    r"|\bstatus\s+(?:code\s+)?[45](?:\d\d|xx)\b"
    r"|\b[45](?:\d\d|xx)\s+response",
    re.IGNORECASE,
)

#: A negation of the refusal that follows it, with at most an auxiliary or an adverb
#: between them: "is not refused", "is never refused", "does not then respond 409". In
#: "a network that does not exist is refused" the negation is of another verb.
NEGATED = re.compile(
    r"\b(?:not|never)\s+(?:(?:be|been|being|get|got|then|also|ever|yet)\s+)*$",
    re.IGNORECASE,
)

#: A reference to an item, which names it and says nothing: an ID such as
#: NET-X-REFUSED does not say that a request is refused.
ITEM_REF = re.compile(r":need:`[^`]*`")


def refusal_in(text):
    """Whether text says that a request is refused: a match of REFUSAL that no negation
    comes just before and that is not inside an item ID."""
    for m in REFUSAL.finditer(text):
        if NEGATED.search(text, 0, m.start()):
            continue
        if any(i.start() <= m.start() < i.end() for i in ID_TOKEN.finditer(text)):
            continue
        return True
    return False


def refusals(needs):
    """The expectations that may narrow each expectation by refusing its request, by the
    ID of the narrowed expectation: {ID: set of IDs}.

    An expectation about a request does not cover a request that an expectation other
    than a defect refuses (README.rst, Refusals). The specs say that a request is
    refused, which is to respond with a 4xx or 5xx status (README.rst, Terms and
    outcomes), so an expectation whose title or text says either (refusal_in), and that
    is not a defect, may refuse each request that it is about. Which one it refuses, and
    which it names only to observe an outcome, such as a GET after a refused create, is
    not in its text, so each counts. It may narrow each other expectation about one of
    those requests.

    An expectation is about each request that it names, each request of its cli_for,
    since its command makes the request (authoring.rst, Links), and each request of an
    expectation that its text names, which can define the requests that it is about,
    such as "each request of a MAC attempt, as X defines it".
    """

    def expectation(n):
        return n.get("type") == "expectation"

    def about(n):
        out = requests(n)
        for t in [*(n.get("cli_for") or []), *sorted(named(n, needs))]:
            if t in needs and expectation(needs[t]):
                out |= requests(needs[t])
        return out

    by_request = {}
    for i, n in needs.items():
        if expectation(n):
            for r in about(n):
                by_request.setdefault(r, set()).add(i)
    out = {}
    for i, n in needs.items():
        text = ITEM_REF.sub(" ", f"{n.get('title') or ''}. {n.get('content') or ''}")
        if not expectation(n) or n.get("category") == "defect" or not refusal_in(text):
            continue
        for r in about(n):
            for o in by_request.get(r, set()) - {i}:
                out.setdefault(o, set()).add(i)
    return out


def load(path):
    """The items of the needs.json at path, by ID."""
    with open(path, encoding="utf-8") as f:
        return current(json.load(f))["needs"]


class ConfError(Exception):
    pass


def conf_value(name, path=CONF):
    """The value that conf.py at path assigns to name at its top level.

    conf.py is parsed, not run, so that a tool runs without Sphinx: the value must be a
    literal."""
    path = Path(path)
    tree = ast.parse(path.read_text(encoding="utf-8"), str(path))
    # the last assignment is the one that holds
    found = None
    for node in tree.body:
        if isinstance(node, ast.Assign):
            targets = node.targets
        elif isinstance(node, ast.AnnAssign) and node.value is not None:
            targets = [node.target]
        else:
            continue
        if any(isinstance(t, ast.Name) and t.id == name for t in targets):
            found = node
    if found is None:
        raise ConfError(f"{path} does not set {name}")
    try:
        return ast.literal_eval(found.value)
    except ValueError:
        raise ConfError(f"{path}:{found.lineno}: {name} must be a literal") from None


def conf_links(name, path=CONF):
    """The link types that conf.py at path lists in name, a list of strings."""
    value = conf_value(name, path)
    if not (
        isinstance(value, (list, tuple)) and all(isinstance(v, str) for v in value)
    ):
        raise ConfError(f"{path}: {name} must be a list of link type names")
    return tuple(value)


#: The back links by which an item that limits the scope of another, such as a defect
#: that narrows it, links to it (README.rst).
SCOPE_BACK = ("narrows_back", "concerns_back")

#: The reason that an item relies on an item that its text names.
NAMES = "names"

#: The reason that an expectation relies on an expectation that refuses a request that
#: it names (README.rst, Refusals; refusals).
REFUSES = "refuses"


def relies_on(need, needs, links, refusals):
    """The other items that the item relies on, as (ID, reason, direction) triples. The
    reason is a link type, NAMES or REFUSES, and the direction says which item holds the
    link or the text: "out" the item, "in" the other item. links are the outgoing link
    types (link_fields) and refusals those of the items (refusals).

    An item relies on each item that it links to, each item that limits its scope by a
    link to it (SCOPE_BACK), each item that its text names (named), and each expectation
    other than a defect that refuses a request that it names. make diff lists an item to
    re-check after a change of an item that it relies on or that relies on it
    (tools/needs_diff.py)."""
    nid = need.get("id")
    out = set()
    for f in links:
        v = need.get(f) or []
        out.update((o, f, "out") for o in (v if isinstance(v, list) else [v]))
    for b in SCOPE_BACK:
        out.update((o, b[: -len("_back")], "in") for o in need.get(b) or [])
    out.update((o, NAMES, "out") for o in named(need, needs))
    out.update((o, REFUSES, "in") for o in refusals.get(nid, ()))
    return {t for t in out if t[0] != nid}


def around(needs, links, refusals):
    """The items related to each item, by ID: those that it relies on (relies_on), and
    those that rely on it, with the direction of their reason turned round."""
    turn = {"out": "in", "in": "out"}
    out = {}
    for i, n in needs.items():
        for o, reason, direction in relies_on(n, needs, links, refusals):
            out.setdefault(i, set()).add((o, reason, direction))
            out.setdefault(o, set()).add((i, reason, turn[direction]))
    return out
