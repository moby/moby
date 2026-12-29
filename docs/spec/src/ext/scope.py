"""State a spec document's scope once, and list the documents of a subsystem with their
scopes.

``.. scope::`` in a spec document holds the summary of what the document covers, one
paragraph that reads on after "Scope:", such as "the bridge network driver.". It renders
as that paragraph, after "Scope:". With the flag ``:incomplete:``, a second paragraph
says that the document is not yet complete.

``.. spec-documents::`` in a subsystem's README renders a table of the documents that
the README's toctrees name and that have a scope directive, in the order of the
toctrees: a link to each, with its title, and its scope summary, from the document's
scope directive, with "Not yet complete." after the summary of an incomplete document.
The toctrees are the only list of the documents: the directive has no content.

With the flag ``:no-scope:``, the directive renders a list of links to every document
that the toctrees name, such as the READMEs and the rule documents, whose own
introduction says what each covers. The build warns about such a document that has a
scope directive.

A document's scope directive is the only place that its scope is written: the build
warns about a paragraph of another document that repeats a run of 8 words of the
summary, whatever their case, punctuation and the paths of their links. A paragraph of
the document itself, such as the introduction of a section that covers a part of the
scope, can use the summary's words. A summary of fewer words is not checked: a copy of
it is not told apart from naming what it names.

A spec document is a document that conf.py's spec_subsystems names under its subsystem.
The build warns about a spec document without a scope directive, and about one that does
not exist.

The table is built when the README is written, from the scope directives that the build
read, so every builder renders it, and a change of a document's scope changes the
README.
"""

import re
from typing import ClassVar

from docutils import nodes
from docutils.parsers.rst import directives
from labels import node_line as labels_line
from sphinx import addnodes
from sphinx.transforms.post_transforms import SphinxPostTransform
from sphinx.util import logging
from sphinx.util.docutils import SphinxDirective

LOGGER = logging.getLogger(__name__)

#: The text that the scope directive puts before the summary.
SCOPE = "Scope: "
#: The sentence that follows the summary of an incomplete document, in the document.
INCOMPLETE = "This document is not yet complete."
#: The sentence that follows the summary of an incomplete document, in the table of
#: documents.
INCOMPLETE_SHORT = "Not yet complete."
#: The number of words in a row of a scope's summary that no other paragraph repeats.
SHINGLE = 8
#: A word, for the comparison of a summary with other paragraphs: the parts of a path
#: are words.
WORD = re.compile(r"[a-z0-9]+(?:['\u2019-][a-z0-9]+)*")


class scope_node(nodes.General, nodes.Element):
    """A document's scope: its children are the summary paragraph and, if incomplete,
    the sentence that says so. The attribute ``incomplete`` is set for an incomplete
    document."""


class spec_documents_node(nodes.General, nodes.Element):
    """The place of the table of documents; the attribute ``no_scope`` is set for a list
    without scopes."""


def _visit_container(self, node):
    pass


def _depart_container(self, node):
    pass


class Scope(SphinxDirective):
    has_content = True
    option_spec: ClassVar[dict] = {"incomplete": directives.flag}

    def run(self):
        content = self.parse_content_to_nodes()
        if len(content) != 1 or not isinstance(content[0], nodes.paragraph):
            LOGGER.warning(
                "a scope holds one paragraph: the summary of what the document covers",
                location=self.get_location(),
                type="spec",
                subtype="scope",
            )
            return []
        scopes = self.env.spec_scopes = getattr(self.env, "spec_scopes", {})
        if self.env.docname in scopes:
            LOGGER.warning(
                "a document has one scope",
                location=self.get_location(),
                type="spec",
                subtype="scope",
            )
        scopes[self.env.docname] = self.lineno
        summary = content[0]
        texts = self.env.spec_scope_texts = getattr(self.env, "spec_scope_texts", {})
        texts[self.env.docname] = summary.astext()
        summary.insert(0, nodes.Text(SCOPE))
        node = scope_node(incomplete="incomplete" in self.options)
        node += summary
        if "incomplete" in self.options:
            node += nodes.paragraph("", INCOMPLETE)
        return [node]


class SpecDocuments(SphinxDirective):
    has_content = False
    option_spec: ClassVar[dict] = {"no-scope": directives.flag}

    def run(self):
        return [
            spec_documents_node(lineno=self.lineno, no_scope="no-scope" in self.options)
        ]


def _table(header, rows):
    table = nodes.table()
    group = nodes.tgroup(cols=len(header))
    table += group
    for _ in header:
        group += nodes.colspec(colwidth=1)
    head = nodes.thead()
    group += head
    body = nodes.tbody()
    group += body
    for parent, cells in [(head, [[nodes.paragraph("", h)] for h in header])] + [
        (body, r) for r in rows
    ]:
        row = nodes.row()
        for cell in cells:
            entry = nodes.entry()
            entry.extend(cell)
            row += entry
        parent += row
    return table


def _summary(scope):
    """The summary of a scope node, without "Scope: ", starting with a capital
    letter."""
    para = scope[0].deepcopy()
    assert str(para[0]) == SCOPE
    para.remove(para[0])
    first = para[0] if para.children else None
    if isinstance(first, nodes.Text):
        para.replace(first, nodes.Text(str(first)[:1].upper() + str(first)[1:]))
    if scope.get("incomplete"):
        para += nodes.Text(" " + INCOMPLETE_SHORT)
    return para


def spec_documents(subsystems, subsystem):
    """The docnames of the spec documents of subsystem, by conf.py's spec_subsystems,
    subsystems."""
    return [
        f"{subsystem}/{doc}"
        for docs in subsystems.get(subsystem, {}).get("specs", {}).values()
        for doc in docs
    ]


def listed_documents(toctree, scoped, no_scope=False):
    """The documents of toctree, the documents that a README's toctrees name in order,
    that its spec-documents directive lists: those that have a scope directive, scoped,
    or with no_scope, all."""
    return list(dict.fromkeys(d for d in toctree if no_scope or d in scoped))


class FillSpecDocuments(SphinxPostTransform):
    """Replace each table of documents with the documents and their scopes, before the
    references in the scopes are resolved."""

    default_priority = 5

    def run(self, **kwargs):
        for node in list(self.document.findall(spec_documents_node)):
            if node.get("no_scope"):
                self.fill_without_scopes(node)
                continue
            toctree = self.env.toctree_includes.get(self.env.docname, [])
            rows = []
            for docname in listed_documents(
                toctree, getattr(self.env, "spec_scopes", {})
            ):
                scope = next(iter(self.env.get_doctree(docname).findall(scope_node)))
                link = _doc_link(self.env.docname, docname)
                rows.append([[nodes.paragraph("", "", link)], [_summary(scope)]])
            node.replace_self(_table(["Document", "Scope"], rows))

    def fill_without_scopes(self, node):
        """Replace a list of documents without scopes with a list of links to them."""
        location = (self.env.docname, node["lineno"])
        toctree = self.env.toctree_includes.get(self.env.docname, [])
        items = nodes.bullet_list()
        for docname in listed_documents(toctree, (), no_scope=True):
            if docname in getattr(self.env, "spec_scopes", {}):
                LOGGER.warning(
                    f"spec-documents with no-scope lists {docname!r}, which has a scope directive: its "
                    f"scope belongs in a table of documents with scopes",
                    location=location,
                    type="spec",
                    subtype="scope",
                )
            items += nodes.list_item(
                "", nodes.paragraph("", "", _doc_link(self.env.docname, docname))
            )
        node.replace_self(items)


def _doc_link(fromdoc, docname):
    return addnodes.pending_xref(
        "",
        nodes.inline("", docname),
        refdomain="std",
        reftype="doc",
        reftarget="/" + docname,
        refexplicit=False,
        refwarn=True,
        refdoc=fromdoc,
    )


def words(text):
    """The words of text, for the comparison of a summary with other paragraphs."""
    return WORD.findall(text.lower())


def shingles(text, n=SHINGLE):
    """Each run of n words of text."""
    w = words(text)
    return {tuple(w[i : i + n]) for i in range(len(w) - n + 1)}


def repeated(summary, text, n=SHINGLE):
    """A run of n words of summary that text repeats, or None."""
    found = shingles(summary, n) & shingles(text, n)
    if not found:
        return None
    w = words(summary)
    return next(
        " ".join(w[i : i + n])
        for i in range(len(w) - n + 1)
        if tuple(w[i : i + n]) in found
    )


def check_scope_copies(app, env):
    """Warn about each paragraph of a document that repeats words of the scope of
    another."""
    texts = getattr(env, "spec_scope_texts", {})
    if not texts:
        return
    for docname in sorted(env.found_docs):
        doctree = env.get_doctree(docname)
        for para in doctree.findall(nodes.paragraph):
            text = para.astext()
            for scoped, summary in sorted(texts.items()):
                if scoped == docname:
                    continue
                run = repeated(summary, text)
                if run:
                    LOGGER.warning(
                        f"the scope of {scoped!r} is written once, in its scope directive: this paragraph "
                        f"repeats {run!r}",
                        location=(docname, labels_line(para)),
                        type="spec",
                        subtype="scope",
                    )


def check_spec_scopes(app, env):
    """Warn about each spec document that does not exist, and each that has no scope
    directive."""
    scoped = getattr(env, "spec_scopes", {})
    subsystems = getattr(app.config, "spec_subsystems", {})
    for subsystem in subsystems:
        for docname in spec_documents(subsystems, subsystem):
            if docname not in env.found_docs:
                LOGGER.warning(
                    f"SUBSYSTEMS names {docname!r} as a spec document of the subsystem {subsystem!r}, "
                    f"and it is no document",
                    type="spec",
                    subtype="scope",
                )
            elif docname not in scoped:
                LOGGER.warning(
                    f"{docname!r} is a spec document of the subsystem {subsystem!r}, and has no scope directive",
                    location=(docname, None),
                    type="spec",
                    subtype="scope",
                )


def purge(app, env, docname):
    for attr in ("spec_scopes", "spec_scope_texts"):
        getattr(env, attr, {}).pop(docname, None)


def merge(app, env, docnames, other):
    for attr in ("spec_scopes", "spec_scope_texts"):
        mine = getattr(env, attr, {})
        mine.update(
            {d: v for d, v in getattr(other, attr, {}).items() if d in docnames}
        )
        setattr(env, attr, mine)


def setup(app):
    for node in (scope_node, spec_documents_node):
        app.add_node(
            node,
            **{
                b: (_visit_container, _depart_container)
                for b in ("html", "markdown", "text")
            },
        )
    app.add_directive("scope", Scope)
    app.add_directive("spec-documents", SpecDocuments)
    app.add_post_transform(FillSpecDocuments)
    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    app.connect("env-check-consistency", check_spec_scopes)
    app.connect("env-check-consistency", check_scope_copies)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
