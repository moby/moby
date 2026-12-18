"""List the generated Markdown files that a builder check of some items needs.

  builder_files.py [--conf CONF_PY] [--linked] [--check DIR] [--opened FILE]
                   NEEDS_JSON ID...

NEEDS_JSON is the needs.json of a build with the needs builder ("make needs" writes
_build/needs/needs.json). The script serves the review loop of the behavior-specs skill
(.agents/skills/behavior-specs/references/review-loop.md), whose builder checkers read
only a copy of the generated Markdown (references/builder-check.md).

To decide an item, a builder checker reads these files in full: README.md,
principles.md, the document of the item, each document that the item's document mirrors
or that mirrors it (README.rst, Mirrors), and the READMEs of the expectations of each of
those documents, the READMEs that the carry-over rule adds included (README.rst,
Subsystems; subsystems.readmes_of). The script prints them, by their paths under
docs/spec, one to a line.

The checker also reads the other items that the item relies on: each item that it links
to or names in its text, each item that limits its scope, such as a defect that narrows
it, and each expectation other than a defect that refuses a request that it names
(README.rst, Refusals; needs_json.refusals). For such an item, the checker reads the
item and the introductions of the sections above it, and, in full, the READMEs of its
document, each document that mirrors its document or that its document mirrors, and the
READMEs of each of those. --linked prints those items, as PATH#ID, one to a line, in
place of the files.

--check DIR reports each file of either list that DIR, the copy, does not have.
--opened FILE, with --check, reports each file of either list that FILE, the list of
the files of DIR that the builder checker opened, one to a line, does not name: a
builder checker that did not open them decided without them. Either report makes the
exit status 1.
"""

import argparse
import json
import os
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src" / "ext"))
import derived_fields
import needs_json
from subsystems import mirror_of, readmes_of

#: The documents that every builder check reads.
ALWAYS = ("README", "principles")


def linked(need, needs, links, refusals):
    """The IDs of the other items that the item relies on (needs_json.relies_on)."""
    return {o for o, _, _ in needs_json.relies_on(need, needs, links, refusals)}


def documents(need, subsystems, shared, docnames):
    """The document of the item, the documents of docnames that it mirrors or that
    mirror it, and the READMEs that govern each of them, as docnames."""
    doc = need["docname"]
    mirrors = {mirror_of(doc, subsystems, docnames)} | {
        d for d in docnames if mirror_of(d, subsystems, docnames) == doc
    }
    out = []
    for d in [doc, *sorted(mirrors - {doc})]:
        out += [d, *readmes_of(d, subsystems, shared)]
    return out


def needed(ids, needs, schema, subsystems, shared, docnames=()):
    """The Markdown files that a builder check of the items ids needs, as (the paths of
    the files to read in full, the other items to read, as PATH#ID). docnames are the
    documents of the build, also those without items. A KeyError for an ID that needs
    does not have."""
    links = needs_json.link_fields(schema)
    docnames = sorted({*docnames, *(n["docname"] for n in needs.values())})
    refusals = needs_json.refusals(needs)
    docs = set(ALWAYS)
    others = set()
    for i in ids:
        need = needs[i]
        docs.update(documents(need, subsystems, shared, docnames))
        others.update(o for o in linked(need, needs, links, refusals) if o in needs)
    # the prose of the documents that mirror a linked item's document, and of the
    # READMEs that govern them, narrows the item too; its own document is read by the
    # item's anchor
    for o in others:
        own = needs[o]["docname"]
        docs.update(
            d for d in documents(needs[o], subsystems, shared, docnames) if d != own
        )
    items = sorted(
        f"{needs[o]['docname']}.md#{o}"
        for o in others - set(ids)
        if needs[o]["docname"] not in docs
    )
    return sorted(f"{d}.md" for d in docs), items


def main():
    ap = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    ap.add_argument("needs_json")
    ap.add_argument("ids", nargs="+", metavar="ID")
    ap.add_argument("--conf", default=needs_json.CONF)
    ap.add_argument(
        "--linked",
        action="store_true",
        help="print the other items to read, as PATH#ID",
    )
    ap.add_argument("--check", metavar="DIR", help="the copy that the builder reads")
    ap.add_argument(
        "--opened", metavar="FILE", help="the files that the builder read, one a line"
    )
    a = ap.parse_args()
    try:
        subsystems = needs_json.conf_value("SUBSYSTEMS", a.conf)
        shared = needs_json.conf_value("SHARED", a.conf)
    except needs_json.ConfError as e:
        sys.exit(str(e))
    if a.opened and not a.check:
        ap.error("--opened needs --check, the copy whose files the builder read")
    with open(a.needs_json, encoding="utf-8") as f:
        doc = json.load(f)
    needs, schema = needs_json.needs_and_schema(doc)
    if derived_fields.SECTION_PROSE not in doc:
        sys.exit(
            f"{a.needs_json} has no {derived_fields.SECTION_PROSE}, which lists the "
            "documents without items: build it with make needs"
        )
    # the documents of the build, also those without items
    docnames = {e["docname"] for e in doc[derived_fields.SECTION_PROSE]}
    unknown = [i for i in a.ids if i not in needs]
    if unknown:
        sys.exit(f"{a.needs_json} has no item {', '.join(unknown)}")
    full, items = needed(a.ids, needs, schema, subsystems, shared, docnames)
    files = sorted({*full, *(i.split("#")[0] for i in items)})
    failed = False
    if a.check:
        missing = [f for f in files if not (Path(a.check) / f).is_file()]
        for f in missing:
            print(f"not in {a.check}: {f}")
        failed |= bool(missing)
    if a.opened:
        root = os.path.realpath(a.check)
        opened = set()
        for line in Path(a.opened).read_text(encoding="utf-8").splitlines():
            if line.strip():
                o = os.path.realpath(os.path.join(root, line.strip()))
                if o.startswith(root + os.sep):
                    opened.add(Path(os.path.relpath(o, root)).as_posix())
        unread = [f for f in files if f not in opened]
        for f in unread:
            print(f"not read: {f}")
        failed |= bool(unread)
    if not a.check:
        print("\n".join(items if a.linked else full))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
