"""Parse each expectation's ``observed_from`` into the vantage points that it names.

``observed_from`` is written for a reader, under this grammar, in which "or" binds
tighter than "→", and "→" tighter than ",":

    observed_from = part { "," part }
    part          = side [ "→" side ]
                    ; traffic sent from the first side is observed at the second
    side          = code { " or " code } [ " " narrowing ]
    narrowing     = "(" text ")" | preposition words
                    ; narrows every vantage point of the side

A code is a vantage point of the subsystem of the expectation's document, of a subsystem
that it extends, or of the entry that conf.py's SHARED names (ext/subsystems.py). A
narrowing is in parentheses or starts with a preposition of conf.py's
spec_observed_from_prepositions, such as "on two nodes": anything else after a code,
such as a second code, "or" without a code after it, or "->" for "→", is an error, not a
narrowing. A narrowing names no vantage point that has a ":", such as ``api:wkr``, and
no vantage point after "or": each would be left out of ``vantage``.

The build sets the field ``vantage`` from it, every vantage point that it names, which
filters can select by, and checks after the needextend directives that none of them set
the field or changed observed_from.

A value that does not parse is a warning.

An expectation whose *Applies to* paragraph says that it applies to each node also has a
vantage point that observes each node: the build warns about an expectation whose
*Applies to* paragraph holds a phrase of conf.py's spec_every_node_phrases, such as "any
node", whose every vantage point is one of spec_some_nodes_vantage_points, such as
``api:active``, which observes only the nodes of one availability, and whose vantage
points together miss a class of node that that setting names. The *Applies to* paragraph
is the paragraph of the item's source that opens with ``*Applies to:*``. The phrases
match as words, in any case, after the lines of the paragraph are joined: the check
parses no other text. Such an item narrows its *Applies to* paragraph, or names vantage
points that together observe each node. conf.py's spec_every_node_allowed lists the
expectations that break the rule today, which the build does not warn about. Item fixes
empty that list: the build warns about an item of it that no longer breaks the rule, and
about an ID of it that no item has.
"""

import re

from derived_fields import DERIVED
from sphinx.util import logging
from subsystems import inherited, subsystem_of

LOGGER = logging.getLogger(__name__)

#: The text that opens an *Applies to* paragraph in the source of an item.
APPLIES_TO = "*Applies to:*"


def parser(codes, prepositions):
    """A function that parses a value of observed_from into (parts, errors), for the
    vantage points codes and the words that a narrowing without parentheses starts with,
    prepositions.

    Each part is a dict with the codes that send what is observed, "sent_from" (empty
    without a "→"), and the codes at which it is observed, "at".
    """
    alt = "|".join(re.escape(c) for c in sorted(codes, key=len, reverse=True))
    side = re.compile(
        rf"(?P<codes>(?:{alt})(?: or (?:{alt}))*)(?![\w:-])(?: (?P<narrowing>.+))?"
    )
    code_start = re.compile(rf"(?:{alt})(?![\w:-])")
    # a vantage point in a narrowing: one with a ":", which no word of prose has, or one
    # after "or"
    colon = "|".join(
        re.escape(c) for c in sorted(codes, key=len, reverse=True) if ":" in c
    )
    in_narrowing = re.compile(
        "|".join(
            ([rf"(?<![\w:-])(?P<colon>{colon})(?![\w:-])"] if colon else [])
            + [rf"\bor (?P<after_or>{alt})(?![\w:-])"]
        )
    )

    def parse(value):
        parts, errors = [], []
        if not _balanced(value):
            return parts, [f"{value!r} has unbalanced parentheses"]
        for raw in _split(value, ","):
            raw = raw.strip()
            sides = [s.strip() for s in _split(raw, "→")]
            if not all(sides):
                errors.append(f"{value!r} has an empty vantage point")
                continue
            if len(sides) > 2:
                errors.append(f"{raw!r} has more than one '→'")
                continue
            parsed = []
            for s in sides:
                m = side.fullmatch(s)
                start = code_start.match(s)
                if not m and start and s[start.end()] == "(":
                    errors.append(
                        f"{s!r}: a space separates a vantage point from the words after it"
                    )
                    break
                if not m and start:
                    errors.append(
                        f"{s!r}: {s[start.end()]!r} follows a vantage point, where a space, ',' or '→' goes"
                    )
                    break
                if not m:
                    errors.append(f"{s!r} does not start with a vantage point")
                    break
                narrowing = m.group("narrowing")
                if narrowing and code_start.match(narrowing):
                    errors.append(
                        f"{s!r} names two vantage points: separate them with ',' or ' or '"
                    )
                    break
                # a preposition starts words: a preposition alone, or parentheses with
                # no words, narrows nothing
                words = (narrowing or "").split(" ")
                if narrowing and not (
                    _in_parentheses(narrowing)
                    or (len(words) > 1 and words[0] in prepositions)
                ):
                    errors.append(
                        f"{s!r}: words after a vantage point are in parentheses or start with a "
                        f"preposition, such as 'on', that more words follow"
                    )
                    break
                inner = narrowing and in_narrowing.search(narrowing)
                if inner:
                    code = inner.groupdict().get("colon") or inner.group("after_or")
                    errors.append(
                        f"{s!r}: {code!r} in a narrowing is a vantage point: list it with ',' or ' or '"
                    )
                    break
                parsed.append(m.group("codes").split(" or "))
            else:
                sent, at = parsed if len(parsed) == 2 else ([], parsed[0])
                parts.append({"sent_from": sent, "at": at})
        return parts, errors

    return parse


def _in_parentheses(text):
    """text is one pair of parentheses that encloses all of it and holds a word. The
    parentheses can hold other balanced parentheses."""
    inner = text[1:-1]
    return (
        text[:1] == "("
        and text[-1:] == ")"
        and _balanced(inner)
        and re.search(r"[^()\s]", inner) is not None
    )


def _balanced(text):
    depth = 0
    for c in text:
        depth += {"(": 1, ")": -1}.get(c, 0)
        if depth < 0:
            return False
    return depth == 0


def _split(text, sep):
    """text split at each sep outside parentheses."""
    out, depth, begin = [], 0, 0
    for i, c in enumerate(text):
        depth += {"(": 1, ")": -1}.get(c, 0)
        if c == sep and depth == 0:
            out.append(text[begin:i])
            begin = i + 1
    out.append(text[begin:])
    return out


def _derived(parse, value):
    parts, errors = parse(value)
    at, sent = [], []
    for p in parts:
        at += [c for c in p["at"] if c not in at]
        sent += [c for c in p["sent_from"] if c not in sent]
    return {"vantage": sent + [c for c in at if c not in sent]}, errors


def _parse_for(app, need, parsers, warn=True):
    """The parser of the subsystem of need's document, or None after a warning if
    warn."""
    subsystem = subsystem_of(need.get("docname") or "", app.config.spec_subsystems)
    codes = inherited(
        app.config.spec_subsystems,
        subsystem,
        "observed_from",
        app.config.spec_shared_subsystem,
    )
    if codes is None:
        if warn:
            LOGGER.warning(
                f"{need['id']}: no vantage points are listed for the subsystem {subsystem!r}",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="observed_from",
            )
        return None
    if subsystem not in parsers:
        parsers[subsystem] = parser(codes, app.config.spec_observed_from_prepositions)
    return parsers[subsystem]


def derive(app, needs):
    parsers = {}
    app.env.spec_observed_from = seen = {}
    app.env.spec_observed_written = written = set()
    for need in needs.values():
        loc = (need["docname"], need["lineno"])
        for field in DERIVED:
            if need.get(field):
                written.add((need["id"], field))
                LOGGER.warning(
                    f"{need['id']}: {field} is computed from observed_from, never written",
                    location=loc,
                    type="spec",
                    subtype="observed_from",
                )
        value = need.get("observed_from")
        if need["type"] != "expectation":
            continue
        seen[need["id"]] = value
        if not value:
            continue
        parse = _parse_for(app, need, parsers)
        if parse is None:
            continue
        # an option value that wraps keeps its line break
        fields, errors = _derived(parse, " ".join(value.split()))
        for e in errors:
            LOGGER.warning(
                f"{need['id']}: observed_from: {e}",
                location=loc,
                type="spec",
                subtype="observed_from",
            )
        for field, derived in fields.items():
            need[field] = derived


def check(app, needs):
    """After the needextend directives: they neither set a derived field nor change
    observed_from, which the fields were derived from before the directives' filters
    ran."""
    parsers = {}
    seen = getattr(app.env, "spec_observed_from", {})
    for need in needs.values():
        loc = (need["docname"], need["lineno"])
        if need["type"] != "expectation":
            for field in DERIVED:
                if need.get(field) and (need["id"], field) not in getattr(
                    app.env, "spec_observed_written", ()
                ):
                    LOGGER.warning(
                        f"{need['id']}: {field} is computed from observed_from, never written",
                        location=loc,
                        type="spec",
                        subtype="observed_from",
                    )
            continue
        if need.get("observed_from") != seen.get(need["id"]):
            LOGGER.warning(
                f"{need['id']}: a needextend changes observed_from, which the build parses before "
                f"the needextend directives",
                location=loc,
                type="spec",
                subtype="observed_from",
            )
            continue
        if not need.get("observed_from"):
            continue
        parse = _parse_for(app, need, parsers, warn=False)
        if parse is None:
            continue
        fields, _ = _derived(parse, " ".join(need["observed_from"].split()))
        for field in DERIVED:
            if (need.get(field) or []) != fields[field]:
                LOGGER.warning(
                    f"{need['id']}: {field} is computed from observed_from, never written",
                    location=loc,
                    type="spec",
                    subtype="observed_from",
                )


def applies_to(content):
    """The text after APPLIES_TO of the first paragraph of content, an item's source,
    that opens with it, on one line. "" when no paragraph opens with it."""
    for paragraph in re.split(r"\n[ \t]*\n", content or ""):
        text = " ".join(paragraph.split())
        if text.startswith(APPLIES_TO):
            return text[len(APPLIES_TO) :].strip()
    return ""


def every_node_problems(needs, phrases, some_nodes, allowed=frozenset()):
    """(need, message) for each expectation of needs whose *Applies to* paragraph holds
    one of phrases, whose every vantage point is a key of some_nodes, and whose vantage
    points together miss a class of node of the values of some_nodes, other than those
    that allowed names, and for each expectation that allowed names and that does not
    break the rule."""
    if not phrases or not some_nodes:
        return []
    pattern = re.compile(
        r"\b(?:" + "|".join(re.escape(p) for p in phrases) + r")\b", re.IGNORECASE
    )
    classes = list(
        dict.fromkeys(c for observed in some_nodes.values() for c in observed)
    )
    found = []
    for need in needs.values():
        if need["type"] != "expectation":
            continue
        vantage = need.get("vantage") or []
        m = pattern.search(applies_to(need.get("content")))
        missed = []
        if m and vantage and all(v in some_nodes for v in vantage):
            observed = {c for v in vantage for c in some_nodes[v]}
            missed = [c for c in classes if c not in observed]
        if missed and need["id"] not in allowed:
            names = (
                missed[0]
                if len(missed) == 1
                else f"{', '.join(missed[:-1])} or {missed[-1]}"
            )
            found.append(
                (
                    need,
                    f"its Applies to paragraph says {m.group(0)!r}, and the vantage points of its observed_from, {', '.join(vantage)}, together observe no {names}: narrow the Applies to paragraph, or name vantage points that together observe each node",
                )
            )
        elif not missed and need["id"] in allowed:
            found.append(
                (
                    need,
                    "it no longer breaks the rule of an Applies to paragraph that names each node: remove it from spec_every_node_allowed in conf.py",
                )
            )
    return found


def unknown_allowed(needs, allowed):
    """The IDs of allowed that no expectation of needs has, sorted: an ID that no item
    has, or that names an item of another type."""
    return sorted({i for i in allowed if needs.get(i, {}).get("type") != "expectation"})


def check_every_node(app, needs):
    allowed = app.config.spec_every_node_allowed
    for need, message in every_node_problems(
        needs,
        app.config.spec_every_node_phrases,
        app.config.spec_some_nodes_vantage_points,
        allowed,
    ):
        LOGGER.warning(
            f"{need['id']}: {message}",
            location=(need["docname"], need["lineno"]),
            type="spec",
            subtype="observed_from",
        )
    for i in unknown_allowed(needs, allowed):
        LOGGER.warning(
            f"conf.py: spec_every_node_allowed names {i!r}, which no expectation has: remove it",
            type="spec",
            subtype="observed_from",
        )


def setup(app):
    app.add_config_value("spec_observed_from_prepositions", [], "env")
    app.add_config_value("spec_every_node_phrases", [], "env")
    app.add_config_value("spec_some_nodes_vantage_points", {}, "env")
    app.add_config_value("spec_every_node_allowed", [], "env")
    # before the needextend directives, whose filters can select by the derived fields
    app.connect("needs-before-post-processing", derive)
    app.connect("needs-before-sealing", check)
    app.connect("needs-before-sealing", check_every_node)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
