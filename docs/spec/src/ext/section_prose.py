"""Record the prose of each section outside its items, and the items that the prose
narrows, in needs.json, for make diff.

The prose of a document or a section, such as its introduction, a limit, a definition or
a timing rule, narrows each item under it (README.rst, Scope of an expectation). An item
whose own fields stay the same still changes when that prose changes. make diff
(tools/needs_diff.py) compares the prose of each section between two revisions and
lists the items that the prose of a changed section narrows.

The prose of a section is the text of its children other than its subsections, its items
and the nodes that say nothing, such as a comment, a target or a needextend; the prose
beside an item in a list or a container is prose of the section too. The text keeps what
the structure of the prose says: each item of a list is on a line of its own, after its
marker and indented by the depth of its list, each row of a table is on a line of its
own, with each of its cells, an empty one included, and the columns and rows that a cell
spans, a literal block is as it is written, an inline literal keeps its runs of spaces,
and a reference whose text is not its target is followed by its target. Only the line
breaks and runs of spaces of the rest of the text are not kept. The prose of a section
narrows the items in it and in its subsections, and those of the section with the same
path of titles in each document that mirrors its document or that its document mirrors
(README.rst, Mirrors; ext/subsystems.py). The prose of a README governs each document
whose READMEs it is among (README.rst, Subsystems; subsystems.readmes_of). Such prose is
a rule, so the entry names the documents with items that it governs, in place of their
items.

A section is known by its document and its path of titles (README.rst, Mirrors), so the
build reports an error on a section with the path of titles of another section of its
document, and on a document with a second top-level section, since the path of titles
leaves out the title of the document and every other section is read as under the
first. The build fails once it has reported each (fail).

The needs builder writes needs.json, then this extension adds to it the key
derived_fields.SECTION_PROSE: a list of {"docname", "sections" (the titles from the
outermost in), "text", "form", "labels", "items", "governs"}. text is the prose for a
reader, and form its canonical form: each element with the attributes that the prose
says, so that two forms differ wherever two blocks of prose say different things; make
diff compares the forms. labels are the labels of the section, by which a :ref: names
it. The build warns when it finds no needs.json to add the key to.
"""

import json
import os
import re

from derived_fields import SECTION_PROSE
from docutils import nodes
from limits import limits_node
from scope import scope_node
from sphinx import addnodes
from sphinx.util import logging
from sphinx_needs.nodes import Need
from subsystems import is_readme, mirror_of, readmes_of

LOGGER = logging.getLogger(__name__)

#: The key of the environment that holds the number of errors of each document, by
#: docname: the errors that fail the build (fail).
ERRORS = "spec_section_errors"


def _unsaid(node):
    """Whether node says nothing that the prose of its section says: a node of sphinx-
    needs other than a role such as :need:, such as an item, which is compared on its
    own, a needextend, whose effect is in the fields of the items that it extends, or a
    needtable, whose rows are items; a list that the build generates from other sections
    or documents, such as a limits directive, a toctree, or a node that a directive
    marks spec_generated, such as the list of documents-mirroring-none; a system
    message; the scope paragraph of a document and its note that the document is not yet
    complete, which do not limit the scope of an expectation (README.rst, Limits); and
    an invisible node such as a comment or a target, except an inline target, whose text
    is read."""
    if isinstance(node, nodes.target) and node.children:
        return False
    if isinstance(node, nodes.Element) and node.get("spec_generated"):
        return True
    return isinstance(
        node,
        (
            limits_node,
            scope_node,
            addnodes.toctree,
            nodes.Invisible,
            nodes.system_message,
        ),
    ) or (
        type(node).__module__.startswith("sphinx_needs.")
        # a role of sphinx-needs, such as :need:, is prose
        and not isinstance(node, nodes.Inline)
    )


def _empty(node):
    """Whether node says nothing (_unsaid), or wraps only nodes that say nothing, such
    as the list that holds an item."""
    return _unsaid(node) or (
        isinstance(node, nodes.Element)
        and not isinstance(node, nodes.TextElement)
        and bool(node.children)
        and all(map(_empty, node.children))
    )


def _literal(text):
    """The text of an inline literal: a line break in it, with the indentation after
    it, is a space, as it renders, but a run of spaces stays."""
    return re.sub(r"[ \t]*\n\s*", " ", text)


#: The attributes that name the target of a reference: of a link, of a reference
#: within the document, and of a role that Sphinx resolves after reading, such as
#: :ref: or :need:.
TARGETS = ("refuri", "refid", "reftarget")


def _inline(node):
    """The text of the inline content of node: whitespace collapsed, but not in a
    literal, and each reference whose text is not its target followed by its target."""
    parts = []  # (text, verbatim)

    def walk(n):
        for c in n.children:
            if _unsaid(c):
                continue
            if isinstance(c, nodes.Text):
                parts.append((str(c), False))
            elif isinstance(c, nodes.literal):
                parts.append((_literal(c.astext()), True))
            elif isinstance(c, nodes.Element) and any(c.get(a) for a in TARGETS):
                text = " ".join(c.astext().split())
                target = next(c.get(a) for a in TARGETS if c.get(a))
                parts.append((text if target == text else f"{text} <{target}>", True))
            elif isinstance(c, nodes.Element):
                walk(c)

    walk(node)
    out, run = [], []
    for text, verbatim in parts:
        if verbatim:
            out.append(re.sub(r"\s+", " ", "".join(run)))
            out.append(text)
            run = []
        else:
            run.append(text)
    out.append(re.sub(r"\s+", " ", "".join(run)))
    return "".join(out).strip()


def _block(node):
    """The text of a block of prose, which keeps the structure of its lists and its
    literal blocks."""
    if isinstance(node, (nodes.literal_block, nodes.doctest_block)):
        return node.astext()
    if isinstance(node, (nodes.bullet_list, nodes.enumerated_list)):
        start = node.get("start", 1)
        lines = []
        for i, item in enumerate(node.children):
            if _empty(item):
                continue
            marker = "-" if isinstance(node, nodes.bullet_list) else f"{start + i}."
            body = "\n".join(b for b in map(_block, item.children) if b).split("\n")
            lines.append(f"{marker} {body[0]}")
            lines.extend(f"  {line}" if line else line for line in body[1:])
        return "\n".join(lines)
    if isinstance(node, nodes.table):
        return _table(node)
    if _unsaid(node):
        return ""
    if isinstance(node, nodes.TextElement):
        return _inline(node)
    # another element of blocks, such as a container or a definition list
    return "\n".join(b for b in map(_block, node.children) if b)


def _cell(entry):
    """The text of a cell of a table on one line, and the columns and rows past its own
    that it spans."""
    text = " ".join(
        line for b in map(_block, entry.children) for line in b.split("\n") if line
    )
    for attr, what in (("morecols", "columns"), ("morerows", "rows")):
        if entry.get(attr):
            text += f" [{entry[attr]} more {what}]"
    return text


def _table(table):
    """The text of a table: its title, then a line for each row with each of its cells,
    empty ones included, and a rule under the header rows."""
    lines = [_inline(c) for c in table.children if isinstance(c, nodes.title)]
    for group in table.children:
        if not isinstance(group, nodes.tgroup):
            continue
        for part in group.children:
            if not isinstance(part, (nodes.thead, nodes.tbody)):
                continue
            for row in part.children:
                lines.append("| " + " | ".join(map(_cell, row.children)) + " |")
            if isinstance(part, nodes.thead):
                lines.append("|---|")
    return "\n".join(lines)


def _prose_children(section):
    """The children of section that hold its prose: not a subsection, nor its title,
    nor a node that says nothing (_unsaid). A child that holds an item, such as a list
    or a container, holds prose beside it, which narrows the item too."""
    return [
        c
        for c in section.children
        if not isinstance(c, (nodes.section, nodes.title)) and not _empty(c)
    ]


def _prose(section):
    return "\n\n".join(t for t in map(_block, _prose_children(section)) if t)


#: The attributes that a build sets on its own, that only tie nodes together, or that
#: give the markup a choice that renders the same, and that the prose does not say.
UNSAID = frozenset(
    {
        "ids",
        "names",
        "dupnames",
        "backrefs",
        "source",
        "line",
        "lineno",
        "bullet",
        "colwidth",
        # the ID of the item that a :need: names, which its reftarget gives
        "need_link",
    }
)


def _canon(node, verbatim=False):
    """The canonical form of node: each element with its name and the attributes that
    the prose says, and each text with its runs of whitespace as one space, but not in
    a literal block, and in an inline literal only its line breaks (_literal). Two
    blocks of prose say the same where their forms are the same. verbatim is "block" in
    a literal block and "inline" in an inline literal."""
    if isinstance(node, nodes.Text):
        text = str(node)
        if verbatim != "block":
            text = _literal(text) if verbatim else re.sub(r"\s+", " ", text)
        return json.dumps(text)
    if _unsaid(node):
        return ""
    if isinstance(node, nodes.FixedTextElement):
        verbatim = "block"
    elif isinstance(node, nodes.literal):
        verbatim = verbatim or "inline"
    attrs = {
        k: v
        for k, v in node.attributes.items()
        if k not in UNSAID and v not in ([], "")
    }
    head = node.tagname + (
        " " + json.dumps(attrs, sort_keys=True, default=str) if attrs else ""
    )
    if _empty(node):
        return ""
    if node.get("reftarget") and not node.get("refexplicit"):
        # the text of a reference without its own, such as :ref:`x` or :need:`X`, is
        # what Sphinx makes of its target later, and says only what the target does
        return f"<{head}></>"
    return f"<{head}>{''.join(_canon(c, verbatim) for c in node.children)}</>"


def _form(section):
    """The canonical form of the prose of section (_canon), a block to a line."""
    return "\n".join(f for f in map(_canon, _prose_children(section)) if f)


def read(app, doctree):
    env = app.env
    found = []
    seen = set()
    errors = []

    def walk(node, titles):
        for child in node.children:
            if not isinstance(child, nodes.section):
                continue
            title = next(iter(child.findall(nodes.title)), None)
            path = [*titles, " ".join(title.astext().split()) if title else ""]
            if tuple(path) in seen:
                errors.append(child)
                LOGGER.error(
                    f"another section of {env.docname} has the path of titles "
                    f"{' › '.join(path)}: make diff and the mirror rule tell sections "
                    "apart by it",
                    location=child,
                    type="spec",
                    subtype="prose",
                )
            seen.add(tuple(path))
            found.append(
                {
                    "docname": env.docname,
                    "sections": path,
                    "text": _prose(child),
                    "form": _form(child),
                    # the labels of the section, which a :ref: names
                    "labels": sorted(
                        n for n in child["names"] if doctree.nametypes.get(n)
                    ),
                    "items": sorted(
                        n["ids"][0] for n in child.findall(Need) if n["ids"]
                    ),
                }
            )
            walk(child, path)

    walk(doctree, [])
    # a document has one title, and its sections hold the rest: the path of titles of a
    # section leaves out the title of its document (README.rst, Mirrors)
    extras = [c for c in doctree.children if isinstance(c, nodes.section)][1:]
    for extra in extras:
        LOGGER.error(
            f"{env.docname} has a second top-level section: a document has one title, "
            "and make diff and the mirror rule read every other section as under it",
            location=extra,
            type="spec",
            subtype="prose",
        )
    store = getattr(env, SECTION_PROSE, {})
    setattr(env, SECTION_PROSE, store)
    store[env.docname] = found
    # each error, for fail at the end of the build
    counts = getattr(env, ERRORS, {})
    setattr(env, ERRORS, counts)
    counts[env.docname] = len(errors) + len(extras)


def purge(app, env, docname):
    for key in (SECTION_PROSE, ERRORS):
        getattr(env, key, {}).pop(docname, None)


def merge(app, env, docnames, other):
    for key in (SECTION_PROSE, ERRORS):
        mine = getattr(env, key, {})
        setattr(env, key, mine)
        mine.update({d: v for d, v in getattr(other, key, {}).items() if d in docnames})


def fail(app, exception):
    """Fail the build, once it has reported every error, on a document with a second
    top-level section or two sections with one path of titles: the build reports each
    as an error, and exits 1 without -W too."""
    docs = sorted(d for d, n in getattr(app.env, ERRORS, {}).items() if n)
    if docs:
        app.statuscode = 1
        # an incremental build reports an error only when it reads its document
        LOGGER.warning(
            f"the build fails on the errors of {', '.join(docs)}: a second top-level "
            "section, or a section with the path of titles of another",
            type="spec",
            subtype="prose",
        )


def entries(store, subsystems, shared):
    """The entries of store, the sections by docname, with the items of the mirrored
    sections and the documents that a README governs."""
    docnames = sorted(store)
    # the items of each section, by its document and its path of titles below the
    # document title
    by_path = {
        (e["docname"], tuple(e["sections"][1:])): e["items"]
        for d in docnames
        for e in store[d]
    }
    mirrors = {}
    for d in docnames:
        m = mirror_of(d, subsystems, docnames)
        if m != d:
            mirrors.setdefault(d, set()).add(m)
            mirrors.setdefault(m, set()).add(d)
    governed = {}
    for x in docnames:
        if any(e["items"] for e in store[x]):
            for r in readmes_of(x, subsystems, shared):
                if r != x:
                    governed.setdefault(r, []).append(x)
    out = []
    for d in docnames:
        governs = governed.get(d, []) if is_readme(d) else []
        for e in store[d]:
            items = set(e["items"])
            for m in sorted(mirrors.get(d, ())):
                items.update(by_path.get((m, tuple(e["sections"][1:])), ()))
            out.append({**e, "items": sorted(items), "governs": governs})
    return out


def write(app, exception):
    if exception is not None or app.builder.name != "needs":
        return
    path = os.path.join(app.outdir, "needs.json")
    if not os.path.exists(path):
        LOGGER.warning(
            f"{path} does not exist: make diff cannot compare the prose of sections",
            type="spec",
            subtype="prose",
        )
        return
    with open(path, encoding="utf-8") as f:
        doc = json.load(f)
    doc[SECTION_PROSE] = entries(
        getattr(app.env, SECTION_PROSE, {}),
        getattr(app.config, "spec_subsystems", {}),
        getattr(app.config, "spec_shared_subsystem", None),
    )
    with open(path, "w", encoding="utf-8") as f:
        json.dump(doc, f, indent=4, sort_keys=True)


def setup(app):
    app.connect("doctree-read", read)
    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    app.connect("build-finished", write)
    app.connect("build-finished", fail)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
