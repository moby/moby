"""Check the mechanical rules of the specs' prose.

A sentence of a spec contains no semicolon: the build warns about each semicolon in
prose, in an item's title, its body or the text between items. Code is not prose: a
literal, a code block and the code that a semantic role holds are not checked. The text
of a link is prose.

No prose names a position of other text, such as "the previous sentence" or "the table
below": the build warns about each such phrase in an item's title or body, and in the
text between items. A phrase in double quotes is an example and is not checked. The
build reads the text of each paragraph, title and table cell as a reader does, so markup
inside a phrase does not hide it.

The introduction of a section says what the section covers: an introduction whose every
sentence starts with a reference, such as ":ref:`a` in :doc:`b` gives the ceilings.",
only points elsewhere, and the build warns about it. The introduction of a section is
the text before its first subsection or item. An introduction that holds anything other
than paragraphs, such as a list or a table, is not checked, and neither is a section
without an introduction.

An expectation without an *Applies to* paragraph does not open its statement with
"While": a state that holds through the observation goes in *Applies to*.

A link to a document reads the same in every output: the text of a ``:doc:`` link never
names a generated Markdown file, and in a document for readers, any document that
conf.py's spec_author_documents does not list, a ``:doc:`` link has no text of its own,
so it shows the document's title. A document for spec authors can give a link text, such
as the source file that its reader edits, as in ``:doc:`authoring.rst <authoring>```.
"""

import re

from docutils import nodes
from labels import node_line
from sphinx import addnodes
from sphinx.util import logging
from sphinx_needs.data import SphinxNeedsData
from sphinx_needs.nodes import Need
from sphinx_needs.roles.need_ref import NeedRef

LOGGER = logging.getLogger(__name__)

#: The nodes whose text is not prose.
NOT_PROSE = (
    nodes.literal,
    nodes.literal_block,
    nodes.raw,
    nodes.comment,
    nodes.target,
    nodes.substitution_definition,
    nodes.math,
    nodes.math_block,
    nodes.doctest_block,
)

_NOUNS = r"(?:sentences?|paragraphs?|items?|expectations?|bullets?|lists?|tables?|rows?|sections?|subsections?|examples?)"
#: A phrase that names a position of other text.
POSITIONAL = re.compile(
    r"\b(?:the (?:former|latter)\b"
    rf"|(?:previous|preceding|following|next) (?:two |three )?{_NOUNS}\b"
    rf"|{_NOUNS} (?:above|below)\b)",
    re.IGNORECASE,
)

#: A phrase in double quotes, such as an example of a phrase that a rule forbids.
QUOTED = re.compile(r'"[^"]*"|“[^”]*”')

#: The nodes that an introduction can hold besides its paragraphs without stating
#: anything. The Invisible nodes are comments, targets and the node of the limit
#: directive.
SILENT = (nodes.Invisible, nodes.system_message, nodes.title)

#: The end of a sentence: white space after a full stop, question mark or exclamation
#: mark.
SENTENCE_END = re.compile(r"(?<=[.!?])\s+")

#: The place of a reference in the text of a sentence, for the check of introductions.
REF_MARK = "\x00"

#: A statement that opens with a state that holds through the observation.
OPENS_WITH_STATE = re.compile(r"While\b")


def _ancestors(node):
    node = node.parent
    while node is not None:
        yield node
        node = node.parent


def prose(node):
    """The text of node as a reader reads it, without the text of NOT_PROSE nodes, on
    one line."""
    copy = node.deepcopy()
    for child in list(copy.findall(lambda n: isinstance(n, NOT_PROSE))):
        if child.parent is not None:
            child.parent.remove(child)
    return " ".join(copy.astext().split())


def check_doctree(app, doctree):
    """Check each paragraph, title and other text block that is not inside another
    one."""
    docname = app.env.docname
    for block in doctree.findall(nodes.TextElement):
        ancestors = list(_ancestors(block))
        if isinstance(block, NOT_PROSE) or any(
            isinstance(p, (nodes.TextElement, *NOT_PROSE)) for p in ancestors
        ):
            continue
        text = prose(block)
        location = (docname, node_line(block))
        need = next((p for p in ancestors if isinstance(p, Need)), None)
        prefix = f"{need['ids'][0]}: " if need is not None and need["ids"] else ""
        if ";" in text:
            LOGGER.warning(
                f"{prefix}semicolon in prose: {text[:80]!r}",
                location=location,
                type="spec",
                subtype="prose",
            )
        # a quoted phrase is an example, not a reference
        for match in POSITIONAL.finditer(QUOTED.sub("", text)):
            LOGGER.warning(
                f"{prefix}names a position of other text: {match.group(0)!r}",
                location=location,
                type="spec",
                subtype="prose",
            )
    check_opening(app, doctree)
    check_doc_links(app, doctree)
    check_introductions(app, doctree)


def is_reference(node):
    """Whether node is a reference to another document, section or item: a
    cross-reference that a role such as :ref: or :doc: makes, a resolved link, or a
    :need: reference."""
    return isinstance(node, (addnodes.pending_xref, nodes.reference, NeedRef))


def _marked_text(node):
    """The text of node, with REF_MARK in place of each reference, on one line."""
    if is_reference(node):
        return REF_MARK
    if isinstance(node, nodes.Text):
        return str(node)
    if isinstance(node, NOT_PROSE) and not isinstance(node, nodes.literal):
        return ""
    return "".join(_marked_text(c) for c in node.children)


def references_only(paragraphs):
    """Whether every sentence of the paragraphs starts with a reference."""
    sentences = [
        t
        for p in paragraphs
        for t in SENTENCE_END.split(" ".join(_marked_text(p).split()))
        if t
    ]
    return bool(sentences) and all(t.startswith(REF_MARK) for t in sentences)


def check_introductions(app, doctree):
    """Warn about a section whose introduction only points to other text."""
    docname = app.env.docname
    for section in doctree.findall(nodes.section):
        intro = []
        for child in section.children:
            if isinstance(child, (nodes.section, Need)):
                break
            intro.append(child)
        paragraphs = [c for c in intro if isinstance(c, nodes.paragraph)]
        if not paragraphs or any(
            not isinstance(c, (nodes.paragraph, *SILENT)) for c in intro
        ):
            continue
        if references_only(paragraphs):
            title = (
                section[0].astext()
                if section.children and isinstance(section[0], nodes.title)
                else ""
            )
            LOGGER.warning(
                f"the introduction of {title!r} only refers to other text: say first what the section covers",
                location=(docname, node_line(paragraphs[0])),
                type="spec",
                subtype="prose",
            )


def check_doc_links(app, doctree):
    """The text of a :doc: link names no generated Markdown file, and a :doc: link in a
    document for readers has no text of its own."""
    docname = app.env.docname
    for ref in doctree.findall(addnodes.pending_xref):
        if ref.get("reftype") != "doc" or not ref.get("refexplicit"):
            continue
        text = ref.astext()
        if text.endswith(".md"):
            problem = "names a generated Markdown file: leave the text out, or name the source file"
        elif docname not in app.config.spec_author_documents:
            problem = "is text of its own in a document for readers: leave the text out, to show the document's title"
        else:
            continue
        LOGGER.warning(
            f"the text of :doc:`{text} <{ref['reftarget']}>` {problem}",
            location=(docname, node_line(ref)),
            type="spec",
            subtype="link",
        )


def check_opening(app, doctree):
    """The first paragraph of an expectation does not open with "While"."""
    needs = SphinxNeedsData(app.env).get_needs_mutable()
    for node in doctree.findall(Need):
        need = needs.get(node["ids"][0]) if node["ids"] else None
        if need is None or need["type"] != "expectation":
            continue
        first = next((c for c in node.children if isinstance(c, nodes.paragraph)), None)
        if first is None:
            continue
        # an *Applies to* paragraph opens with "Applies to", so the check passes it
        if OPENS_WITH_STATE.match(prose(first)):
            LOGGER.warning(
                f"{need['id']}: the statement opens with a starting state: it goes in an Applies to paragraph",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="prose",
            )


def check_titles(app, needs):
    """The rules for an item's title, which the doctree does not hold as text of its
    own."""
    for need in needs.values():
        title = need.get("title") or ""
        location = (need["docname"], need["lineno"])
        if ";" in title:
            LOGGER.warning(
                f"{need['id']}: semicolon in the title",
                location=location,
                type="spec",
                subtype="prose",
            )
        for match in POSITIONAL.finditer(QUOTED.sub("", title)):
            LOGGER.warning(
                f"{need['id']}: names a position of other text: {match.group(0)!r}",
                location=location,
                type="spec",
                subtype="prose",
            )


def setup(app):
    app.add_config_value("spec_author_documents", [], "env")
    app.connect("doctree-read", check_doctree)
    app.connect("needs-before-sealing", check_titles)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
