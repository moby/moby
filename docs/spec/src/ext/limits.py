"""Mark the sections that state a limit, and list them in the section of limits of a
README.

``.. limit::`` in a section marks that section as one that states a limit on
expectations (README.rst, Scope of an expectation). In the introduction of a document,
before its first section, it marks the introduction. With the flag ``introduction``, it
marks only the introduction of its section, the text before the section's first
subsection or item. It renders nothing. A marked section has a label.

``.. limits::`` in the section of limits of a README renders a paragraph that refers to
each marked section of the documents that the README governs, other than the section
that holds the directive: "<references> give further limits.". A README governs the
documents of its own subsystem (ext/subsystems.py), at every level:
``swarm/network/README`` governs the documents of ``swarm/network``, ``network/README``
those of ``network``, and README.rst, the shared README, those at the top of src/. A
section of the README itself comes first, in the order of the README; the sections of
another document follow, as ":ref:`<label>` in :doc:`<document>`", by the order of the
README's toctree and then of the document. A marked introduction of a document shows as
"the introduction of :doc:`<document>`", and a marked introduction of a section as "the
introduction of :ref:`<label>`". A marked section of the README that holds the section
of limits shows as "the rest of :ref:`<label>`": its introduction and its subsections
other than the section of limits.

The paragraph then refers to the section that holds the ``limits`` directive of the
README of each subsystem that the README's subsystem extends, directly or not (conf.py's
SUBSYSTEMS, ``extends``), the README of a subsystem before the README of a subsystem
that extends it: "The limits of <references> also hold.". Last, it refers to that
section of the README of each subsystem that extends the README's subsystem: "The limits
of <references> also hold where the conventions of that README hold.".

A person places each marker. To catch a marker that is missing, the build warns about a
paragraph outside an item, in a document that the README of a subsystem with a
``limits`` directive governs, whose text has the wording of a limit (WORDING) and that
no ``limit`` or ``limits`` directive covers. The documents for authors, which conf.py's
spec_author_documents lists, state rules for authors in wording that a limit shares, so
the build does not check them. A marker in a section covers its subsections, a marker
with the flag ``introduction`` covers only the introduction of its section, and a marker
in the introduction of a document covers only the introduction. The introduction of a
section or a document is its text before its first subsection or item
(terms.in_introduction). So a second marker does not cover a paragraph after such an
introduction: the warning says to remove the flag, or to move the paragraph into the
introduction or into a marked section, as UNMARKED_ADVICE gives. A paragraph that states
no limit, such as one that only widens, defines or gives a timing rule, takes a comment
before it that starts with "not a limit", such as ``.. not a limit: defines a term``. A
comment before a list covers the paragraphs of the list's items, those of its nested
lists included. The build warns about such a comment before a paragraph or a list
without that wording, and about one outside an item before anything else or before
nothing.

The build warns about a marker whose document no README with a ``limits`` directive
governs, about a marker in a section without a label, about a ``limits`` directive
outside a README, about a second ``limits`` directive in one README, and about a README
with a ``limits`` directive whose subsystem extends a subsystem whose README has no
``limits`` directive in a section with a label. The references are pending
cross-references that the build resolves as it resolves those that the sources write, so
every builder renders them.
"""

import re
from typing import ClassVar

from docutils import nodes
from docutils.parsers.rst import directives
from labels import node_line
from prose_style import NOT_PROSE, QUOTED, prose
from sphinx import addnodes
from sphinx.transforms.post_transforms import SphinxPostTransform
from sphinx.util import logging
from sphinx.util.docutils import SphinxDirective
from sphinx_needs.nodes import Need
from subsystems import extension_order, is_readme, lineage, readme_of, subsystem_of
from terms import in_introduction

LOGGER = logging.getLogger(__name__)

#: The words after the references.
FURTHER = " further limits."
#: The words after the references to the sections of limits of the READMEs that a
#: README's subsystem extends.
ALSO = " also hold."
#: The words after the references to the section of limits of the README, or of each
#: README, of a subsystem that extends a README's subsystem.
ALSO_WHERE = " also hold where the conventions of that README hold."
ALSO_WHERE_EACH = " also hold, each where the conventions of its README hold."


#: The wording of a limit: a sentence that holds or covers only some cases, or that
#: states nothing in a case.
WORDING = re.compile(
    r"\b(?:holds? only|covers? only|appl(?:y|ies) only|do(?:es)? not cover|states? nothing"
    r"|in this (?:sub)?section\b[^.]*\bholds? for"
    r"|expectations?\b[^.]*\b(?:holds?|appl(?:y|ies)) (?:only|on|at|in|for|under|where|when|while|until)"
    r"|in an expectation about)\b|(?:^|(?<=[.:] ))in this (?:sub)?section,",
    re.IGNORECASE,
)

#: What to do about a paragraph that has the wording of a limit and that no marker
#: covers, by where it is (unmarked's "after").
UNMARKED_ADVICE = {
    None: "mark its section",
    # a marker in the section of the document's title covers only the introduction of
    # the document
    "document": "move it into the introduction of the document or into a marked section, because a "
    "limit directive covers no text of the document after its introduction outside a section",
    # a second marker with the flag covers nothing more
    "introduction": "remove the flag introduction from the limit directive of its section, or move it "
    "into the introduction of that section or into a marked subsection",
}

#: The start of the text of a comment that says that the next paragraph states no limit.
NOT_A_LIMIT = "not a limit"


class limit_node(nodes.Invisible, nodes.Element):
    """The marker of the section that holds it; removed once the build reads the
    document."""


class limits_node(nodes.General, nodes.Element):
    """The place of the list of limiting sections; replaced when the README is
    written."""


class Limit(SphinxDirective):
    has_content = False
    option_spec: ClassVar[dict] = {"introduction": directives.flag}

    def run(self):
        node = limit_node(
            lineno=self.lineno, introduction="introduction" in self.options
        )
        self.set_source_info(node)
        return [node]


class Limits(SphinxDirective):
    has_content = False

    def run(self):
        node = limits_node(lineno=self.lineno)
        self.set_source_info(node)
        return [node]


def section_label(doctree, section):
    """The first label that the sources give the section, or None."""
    for name in section["names"]:
        if doctree.nametypes.get(name):
            return name
    return None


def _enclosing(node):
    """The section that holds node, and whether it is the section of the document's
    title."""
    parent = node.parent
    while parent is not None and not isinstance(parent, nodes.section):
        parent = parent.parent
    return parent, parent is not None and isinstance(parent.parent, nodes.document)


def _after_comment(node):
    """Whether the comment that precedes node says that node states no limit."""
    parent = node.parent
    i = parent.index(node)
    return (
        i > 0
        and isinstance(parent[i - 1], nodes.comment)
        and parent[i - 1].astext().lower().startswith(NOT_A_LIMIT)
    )


def _opted_out(paragraph):
    """The node after a "not a limit" comment that covers paragraph: paragraph, or a
    list whose item holds paragraph, directly or in a nested list. None when no such
    comment covers paragraph."""
    if _after_comment(paragraph):
        return paragraph
    item = paragraph.parent
    while isinstance(item, nodes.list_item):
        if _after_comment(item.parent):
            return item.parent
        item = item.parent.parent
    return None


def unmarked(doctree, docname):
    """The paragraphs of the document, outside an item, whose text has the wording of a
    limit and that no limit or limits directive covers, as {"line", "phrase", "text",
    "after"} each. A marker in a section other than that of the document's title covers
    its subsections, unless it has the flag introduction. A marker with that flag, or in
    the introduction of the document, covers only the introduction: the text before the
    first subsection or item (in_introduction). "after" is "document" for a paragraph
    after the introduction of the document, outside its sections, which no marker can
    cover; "introduction" for a paragraph after the introduction of a section whose
    marker has the flag introduction; and None for a paragraph that a marker in its
    section would cover. Warns about a "not a limit" comment before a paragraph without
    that wording, before a list whose items hold no paragraph with that wording, and
    outside an item before any other node or before nothing."""
    markers = list(doctree.findall(lambda n: isinstance(n, (limit_node, limits_node))))
    marked = {_enclosing(n)[0] for n in markers if not n.get("introduction")}
    introductions = {_enclosing(n)[0] for n in markers if n.get("introduction")}
    found = []
    # each node after a "not a limit" comment: whether a paragraph that it covers has
    # the wording, and the line of its first paragraph
    opted = {}
    for para in doctree.findall(nodes.paragraph):
        ancestors = []
        p = para.parent
        while p is not None:
            ancestors.append(p)
            p = p.parent
        if any(isinstance(a, (Need, nodes.TextElement, *NOT_PROSE)) for a in ancestors):
            continue
        match = WORDING.search(QUOTED.sub("", prose(para)))
        node = _opted_out(para)
        if node is not None:
            worded, line = opted.get(node, (False, node_line(para)))
            opted[node] = (worded or match is not None, line)
            continue
        if match is None:
            continue
        section, top = _enclosing(para)
        after = None
        if section is None or top:
            covered = (
                section in marked or section in introductions
            ) and in_introduction(para)
            if not in_introduction(para):
                after = "document"
        else:
            covered = (section in introductions and in_introduction(para)) or any(
                a in marked
                for a in ancestors
                if isinstance(a, nodes.section)
                and not isinstance(a.parent, nodes.document)
            )
            if section in introductions and not in_introduction(para):
                after = "introduction"
        if not covered:
            found.append(
                {
                    "line": node_line(para),
                    "phrase": match.group(0),
                    "text": prose(para),
                    "after": after,
                }
            )
    for comment in doctree.findall(nodes.comment):
        if not comment.astext().lower().startswith(NOT_A_LIMIT):
            continue
        ancestors = []
        p = comment.parent
        while p is not None:
            ancestors.append(p)
            p = p.parent
        if any(isinstance(a, (Need, nodes.TextElement, *NOT_PROSE)) for a in ancestors):
            continue
        following = comment.next_node(descend=False, siblings=True)
        if not isinstance(
            following, (nodes.paragraph, nodes.bullet_list, nodes.enumerated_list)
        ):
            # the line of the node after the comment, as for the warnings below:
            # docutils can give a comment the line after it
            line = (
                next((n.line for n in following.findall() if n.line), None)
                if following
                else None
            )
            LOGGER.warning(
                f"a {NOT_A_LIMIT!r} comment precedes neither a paragraph nor a bulleted or numbered list: "
                "put it right before the paragraph or list that it means, after any label, or remove it",
                location=(docname, line or node_line(comment)),
                type="spec",
                subtype="unmarked-limit",
            )
    for node, (worded, line) in opted.items():
        if not worded:
            what = "paragraph" if isinstance(node, nodes.paragraph) else "list"
            LOGGER.warning(
                f"a {NOT_A_LIMIT!r} comment precedes a {what} without the wording of a limit",
                location=(docname, line),
                type="spec",
                subtype="unmarked-limit",
            )
    return found


def read_markers(app, doctree):
    """Record the marked sections and the limits directive of the document, and the
    paragraphs that unmarked gives, and drop the markers."""
    env = app.env
    docname = env.docname
    found_unmarked = unmarked(doctree, docname)
    if found_unmarked:
        env.spec_limit_unmarked = getattr(env, "spec_limit_unmarked", {})
        env.spec_limit_unmarked[docname] = found_unmarked
    marks = []
    for node in list(doctree.findall(limit_node)):
        section, top = _enclosing(node)
        if section is None or top:
            marks.append({"label": None, "line": node["lineno"], "introduction": False})
        else:
            label = section_label(doctree, section)
            if label is None:
                LOGGER.warning(
                    "a section that holds a limit directive has a label",
                    location=(docname, node["lineno"]),
                    type="spec",
                    subtype="limits",
                )
            else:
                marks.append(
                    {
                        "label": label,
                        "line": node["lineno"],
                        "introduction": node["introduction"],
                    }
                )
        node.parent.remove(node)
    found = {}
    for m in marks:
        # a marker of the whole section covers a marker of its introduction
        if m["label"] in found:
            found[m["label"]]["introduction"] &= m["introduction"]
        else:
            found[m["label"]] = m
    if found:
        env.spec_limit_marks = getattr(env, "spec_limit_marks", {})
        env.spec_limit_marks[docname] = list(found.values())
    for node in list(doctree.findall(limits_node)):
        section, top = _enclosing(node)
        node["section"] = (
            None if section is None or top else section_label(doctree, section)
        )
        holders = []
        while section is not None and not top:
            section, top = _enclosing(section)
            if section is not None and not top:
                holders.append(section_label(doctree, section))
        if not is_readme(docname):
            LOGGER.warning(
                "a limits directive is in a README",
                location=(docname, node["lineno"]),
                type="spec",
                subtype="limits",
            )
            node.parent.remove(node)
            continue
        env.spec_limit_lists = getattr(env, "spec_limit_lists", {})
        if docname in env.spec_limit_lists:
            LOGGER.warning(
                "a README has one limits directive",
                location=(docname, node["lineno"]),
                type="spec",
                subtype="limits",
            )
        env.spec_limit_lists[docname] = {
            "line": node["lineno"],
            "section": node["section"],
            "holders": [h for h in holders if h is not None],
        }


def governed(readme, docnames, subsystems):
    """The documents of docnames that readme governs, in the order of its list."""
    subsystem = subsystem_of(readme, subsystems)
    return [d for d in docnames if subsystem_of(d, subsystems) == subsystem]


def ordered_marks(readme, marks, toctree, subsystems, exclude=None, holders=()):
    """(docname, label, part) of each marked section that readme governs, by marks,
    docname to marks, in the order of the list: readme's own first, then by toctree, the
    documents that readme's toctrees name, then by docname; within a document by line.
    exclude is the label of readme's section of limits, and holders the labels of the
    sections of readme that hold that section. part is "introduction" for a marked
    introduction of a section, "rest" for a section of holders, and None otherwise."""

    def key(docname):
        return (
            docname != readme,
            toctree.index(docname) if docname in toctree else len(toctree),
            docname,
        )

    found = []
    for docname in sorted(governed(readme, marks, subsystems), key=key):
        for m in sorted(marks[docname], key=lambda m: m["line"]):
            if docname == readme and m["label"] is not None and m["label"] == exclude:
                continue
            if m.get("introduction"):
                part = "introduction"
            elif docname == readme and m["label"] is not None and m["label"] in holders:
                part = "rest"
            else:
                part = None
            found.append((docname, m["label"], part))
    return found


def _xref(readme, reftype, target, text):
    return addnodes.pending_xref(
        "",
        nodes.inline("", text),
        refdomain="std",
        reftype=reftype,
        reftarget=target,
        refexplicit=False,
        refwarn=True,
        refdoc=readme,
    )


#: The words before the reference to a section, by the part of the section that a
#: reference names.
PARTS = {"introduction": "the introduction of ", "rest": "the rest of "}


def _reference(readme, docname, label, part=None):
    """The nodes that refer to the marked section label of docname, from readme, or to
    its part (PARTS)."""
    doc = _xref(readme, "doc", "/" + docname, docname)
    if label is None:
        return [nodes.Text(PARTS["introduction"]), doc]
    ref = _xref(readme, "ref", label, label)
    found = [ref] if docname == readme else [ref, nodes.Text(" in "), doc]
    return [nodes.Text(PARTS[part]), *found] if part else found


def _join(readme, refs, of=""):
    """The nodes that refer to the sections refs, (docname, label) or (docname, label,
    part) each, from readme, as a list: "a, b and c", each after the first preceded by
    of."""
    out = []
    for i, ref in enumerate(refs):
        if i:
            out.append(nodes.Text((" and " if i == len(refs) - 1 else ", ") + of))
        out.extend(_reference(readme, *ref))
    return out


def paragraph(readme, refs, extended=(), extending=()):
    """The paragraph that says that the sections refs, as _join takes them, give further
    limits, that the limits of the sections extended of the READMEs that readme's
    subsystem extends also hold, and that those of the sections extending of the READMEs
    whose subsystems extend readme's also hold where the conventions of their READMEs
    hold. None when all three are empty."""
    para = nodes.paragraph()
    if refs:
        part = _join(readme, refs)
        if isinstance(part[0], nodes.Text):
            part[0] = nodes.Text(str(part[0])[:1].upper() + str(part[0])[1:])
        para.extend(part)
        para += nodes.Text((" gives" if len(refs) == 1 else " give") + FURTHER)
    if extended:
        if len(para):
            para += nodes.Text(" ")
        para += nodes.Text("The limits of ")
        para.extend(_join(readme, extended, "of "))
        para += nodes.Text(ALSO)
    if extending:
        if len(para):
            para += nodes.Text(" ")
        para += nodes.Text("The limits of ")
        para.extend(_join(readme, extending, "of "))
        para += nodes.Text(ALSO_WHERE if len(extending) == 1 else ALSO_WHERE_EACH)
    return para if len(para) else None


def related(readme, subsystems):
    """The subsystems that readme's subsystem extends, directly or not, and those that
    extend it, each in extension_order: the README of a subsystem before the README of a
    subsystem that extends it."""
    subsystem = subsystem_of(readme, subsystems)
    if subsystem not in subsystems or readme != readme_of(subsystem):
        return [], []
    order = [s for s in extension_order(subsystems) if s != subsystem]
    return (
        [s for s in order if s in lineage(subsystems, subsystem)],
        [s for s in order if subsystem in lineage(subsystems, s)],
    )


def related_sections(readme, lists, subsystems):
    """(docname, label) of the section of limits of each README that related gives, by
    lists, README to its limits directive, for each README that has a limits directive
    in a section with a label."""
    return tuple(
        [
            (readme_of(s), lists[readme_of(s)]["section"])
            for s in found
            if lists.get(readme_of(s), {}).get("section")
        ]
        for found in related(readme, subsystems)
    )


class FillLimits(SphinxPostTransform):
    """Replace the limits directive with the references to the marked sections, before
    the references are resolved."""

    default_priority = 5

    def run(self, **kwargs):
        subsystems = getattr(self.config, "spec_subsystems", {})
        lists = getattr(self.env, "spec_limit_lists", {})
        for node in list(self.document.findall(limits_node)):
            readme = self.env.docname
            refs = ordered_marks(
                readme,
                getattr(self.env, "spec_limit_marks", {}),
                self.env.toctree_includes.get(readme, []),
                subsystems,
                node.get("section"),
                lists.get(readme, {}).get("holders", ()),
            )
            para = paragraph(readme, refs, *related_sections(readme, lists, subsystems))
            if para is not None:
                node.replace_self(para)
            else:
                node.parent.remove(node)


def check_marks(app, env):
    """Warn about each marker that no README with a limits directive governs, and about
    each README of a subsystem that a README with a limits directive extends, when that
    README has no limits directive in a section with a label."""
    subsystems = getattr(app.config, "spec_subsystems", {})
    lists = getattr(env, "spec_limit_lists", {})
    reached = {subsystem_of(readme, subsystems) for readme in lists}
    for docname, marks in sorted(getattr(env, "spec_limit_marks", {}).items()):
        subsystem = subsystem_of(docname, subsystems)
        if subsystem in reached:
            continue
        readme = readme_of(subsystem)
        for m in marks:
            LOGGER.warning(
                f"a limit directive marks a section of the subsystem {subsystem!r}, whose README, {readme}, "
                f"has no limits directive that lists it",
                location=(docname, m["line"]),
                type="spec",
                subtype="limits",
            )
    for docname, found in sorted(getattr(env, "spec_limit_unmarked", {}).items()):
        subsystem = subsystem_of(docname, subsystems)
        # the documents for authors state rules for authors, which share the wording of
        # a limit
        if subsystem not in reached or docname in app.config.spec_author_documents:
            continue
        for f in found:
            LOGGER.warning(
                f"a paragraph with the wording of a limit, {f['phrase']!r}, is outside the text that a limit "
                f"directive covers: {UNMARKED_ADVICE[f.get('after')]}, or put a {NOT_A_LIMIT!r} comment "
                f"before a paragraph that states no limit: {f['text'][:100]!r}",
                location=(docname, f["line"]),
                type="spec",
                subtype="unmarked-limit",
            )
    for readme, found in sorted(lists.items()):
        subsystem = subsystem_of(readme, subsystems)
        for s in related(readme, subsystems)[0]:
            other = lists.get(readme_of(s))
            if other is None:
                problem = "has no limits directive"
            elif other["section"] is None:
                problem = "has its limits directive in a section without a label"
            else:
                continue
            LOGGER.warning(
                f"the subsystem {subsystem!r} extends {s!r}, whose README, {readme_of(s)}, {problem}: this "
                f"limits directive refers to the section that holds that one",
                location=(readme, found["line"]),
                type="spec",
                subtype="limits",
            )


def outdated(app, env, added, changed, removed):
    """Each README with a limits directive, when a document changed: a marker can come
    or go."""
    if added or changed or removed:
        return list(getattr(env, "spec_limit_lists", {}))
    return []


def purge(app, env, docname):
    for attr in ("spec_limit_marks", "spec_limit_lists", "spec_limit_unmarked"):
        getattr(env, attr, {}).pop(docname, None)


def merge(app, env, docnames, other):
    for attr in ("spec_limit_marks", "spec_limit_lists", "spec_limit_unmarked"):
        mine = getattr(env, attr, {})
        mine.update(
            {d: v for d, v in getattr(other, attr, {}).items() if d in docnames}
        )
        setattr(env, attr, mine)


def _visit(self, node):
    pass


def _depart(self, node):
    pass


def setup(app):
    for node in (limit_node, limits_node):
        app.add_node(
            node, **{b: (_visit, _depart) for b in ("html", "markdown", "text")}
        )
    app.add_directive("limit", Limit)
    app.add_directive("limits", Limits)
    app.connect("doctree-read", read_markers)
    app.add_post_transform(FillLimits)
    app.connect("env-get-outdated", outdated)
    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    app.connect("env-check-consistency", check_marks)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
