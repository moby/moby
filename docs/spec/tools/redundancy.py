"""Find expectations that may state the same thing, for a reviewer to judge.

  redundancy.py [--known FILE] [--conf CONF_PY] NEEDS_JSON OUT [MIN_SCORE]

NEEDS_JSON is the needs.json of a build with the needs builder ("make needs" writes
_build/needs/needs.json). Two expectations are a candidate pair when they name a common
observable, such as an error text, a log message, an API operation or field, or a DNS
name, and their score is at least MIN_SCORE (by default, the MIN_SCORE constant of this
file). An observable that more than MAX_SHARING expectations name does not make a pair.
The score weighs the observables that the two share, and the words that their titles and
their statements share, and a shared STRONG observable raises it.

Pairs that the rules intend are left out: two expectations that a link of
INTENDED_PAIR_LINKS in conf.py joins (such as an exact form and its contract, or a
defect and what it narrows), and two expectations that a link of FORM_LINKS joins to the
same expectation (such as two exact forms of one expectation). A pair whose categories
differ, such as a contract and the detector that watches the same observable, is a
candidate only when the words of their statements are nearly the same. The pairs in
FILE, a JSON list of [ID, ID] pairs that an earlier judgement kept, are left out too.

The pairs are joined into clusters of items. OUT gets a JSON list of the clusters,
largest first, each with its items and its pairs. The script prints a count of each.
"""

import argparse
import collections
import itertools
import json
import re
import sys

import needs_json

ROLE = re.compile(r":([a-z-]+):`([^`]*)`")
# Observables that alone make two statements about one thing.
STRONG = {"api-error", "log", "dns-name"}
OBSERVABLE = STRONG | {
    "api-op",
    "api-field",
    "api-event",
    "api-query",
    "cli",
    "cli-flag",
    "daemon-json",
    "drvopt",
    "dockerd-flag",
    "driver",
    "file",
}
STOP = {
    "a",
    "an",
    "the",
    "of",
    "to",
    "in",
    "on",
    "and",
    "or",
    "is",
    "are",
    "its",
    "it",
    "that",
    "this",
    "for",
    "with",
    "by",
    "from",
    "at",
    "as",
    "be",
    "not",
    "no",
    "any",
    "each",
    "every",
    "when",
    "after",
    "before",
    "once",
    "while",
    "then",
    "than",
}
# The conf.py settings that list the links of the pairs that the rules intend.
INTENDED = "INTENDED_PAIR_LINKS"
FORMS = "FORM_LINKS"
# An observable that more expectations than this name says nothing about a pair.
MAX_SHARING = 40
# The lowest score of a candidate pair, unless MIN_SCORE is given.
MIN_SCORE = 0.55
# Two statements of different categories must share this part of their words.
CROSS_CATEGORY_BODY = 0.8


def observables(need):
    return {
        (role, re.sub(r"\s+", " ", value.strip()))
        for role, value in ROLE.findall(need.get("content") or "")
        if role in OBSERVABLE
    }


def words(s):
    return {w for w in re.findall(r"[a-z0-9]+", s.lower()) if w not in STOP}


def jaccard(a, b):
    return len(a & b) / len(a | b) if a and b else 0.0


def linked(na, nb, intended, forms):
    """Whether a link of intended joins na and nb, or links of forms join them to one
    item."""
    for f in intended:
        if nb["id"] in (na.get(f) or []) or na["id"] in (nb.get(f) or []):
            return True
    return any(set(na.get(f) or []) & set(nb.get(f) or []) for f in forms)


def candidates(needs, intended, forms, min_score=MIN_SCORE, known=()):
    """The candidate pairs among the expectations of needs, a dict of need ID to need,
    without the pairs that linked(intended, forms) leaves out and the pairs in known."""
    known = {tuple(sorted(p)) for p in known}
    items = {k: n for k, n in needs.items() if n["type"] == "expectation"}
    obs = {k: observables(n) for k, n in items.items()}
    title = {k: words(n["title"]) for k, n in items.items()}
    body = {k: words(ROLE.sub(" ", n.get("content") or "")) for k, n in items.items()}
    by_obs = collections.defaultdict(set)
    for k, ts in obs.items():
        for t in ts:
            by_obs[t].add(k)
    cand = set()
    for ks in by_obs.values():
        if len(ks) <= MAX_SHARING:
            cand |= {tuple(sorted(p)) for p in itertools.combinations(ks, 2)}
    pairs = []
    for a, b in sorted(cand):
        if (a, b) in known or linked(items[a], items[b], intended, forms):
            continue
        shared = obs[a] & obs[b]
        o, t, s = (
            jaccard(obs[a], obs[b]),
            jaccard(title[a], title[b]),
            jaccard(body[a], body[b]),
        )
        score = (
            0.4 * o
            + 0.25 * t
            + 0.35 * s
            + (0.1 if any(r in STRONG for r, _ in shared) else 0)
        )
        if (
            items[a].get("category") != items[b].get("category")
            and s < CROSS_CATEGORY_BODY
        ):
            continue
        if score >= min_score:
            pairs.append(
                {
                    "a": a,
                    "b": b,
                    "score": round(score, 2),
                    "obs": round(o, 2),
                    "title": round(t, 2),
                    "body": round(s, 2),
                    "shared": sorted(f"{r}:{v}" for r, v in shared)[:8],
                }
            )
    return items, pairs


def clusters(items, pairs):
    parent = {}

    def find(x):
        parent.setdefault(x, x)
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    for p in pairs:
        parent[find(p["a"])] = find(p["b"])
    groups = collections.defaultdict(set)
    for p in pairs:
        groups[find(p["a"])] |= {p["a"], p["b"]}
    return [
        {
            "items": [
                {
                    "id": k,
                    "title": items[k]["title"],
                    "category": items[k].get("category"),
                    "doc": items[k]["docname"],
                }
                for k in sorted(g)
            ],
            "pairs": sorted(
                (p for p in pairs if p["a"] in g), key=lambda p: -p["score"]
            ),
        }
        for g in sorted(groups.values(), key=lambda s: (-len(s), sorted(s)))
    ]


def main(argv=None):
    p = argparse.ArgumentParser(
        description=__doc__.split("\n\n")[0],
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    p.add_argument(
        "--known", metavar="FILE", help="JSON list of [ID, ID] pairs to leave out"
    )
    p.add_argument(
        "--conf",
        metavar="CONF_PY",
        default=needs_json.CONF,
        help=f"the conf.py that sets {INTENDED} and {FORMS} (default: the specs' own)",
    )
    p.add_argument("needs", metavar="NEEDS_JSON")
    p.add_argument("out", metavar="OUT")
    p.add_argument(
        "min_score",
        metavar="MIN_SCORE",
        nargs="?",
        type=float,
        default=MIN_SCORE,
        help=f"the lowest score of a candidate pair (default {MIN_SCORE})",
    )
    args = p.parse_args(argv)
    try:
        intended, forms = (
            needs_json.conf_links(INTENDED, args.conf),
            needs_json.conf_links(FORMS, args.conf),
        )
    except needs_json.ConfError as e:
        p.exit(1, f"{e}\n")
    known = []
    if args.known:
        with open(args.known, encoding="utf-8") as f:
            known = json.load(f)
    items, pairs = candidates(
        needs_json.load(args.needs), intended, forms, args.min_score, known
    )
    out = clusters(items, pairs)
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(out, f, indent=1, ensure_ascii=False)
    sizes = collections.Counter(len(c["items"]) for c in out)
    print(
        f"{len(items)} expectations, {len(pairs)} candidate pairs, {len(out)} clusters, "
        f"sizes {dict(sorted(sizes.items()))}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
