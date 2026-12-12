"""Check that each section of a mirror mirrors a section of the document that it
mirrors.

A document of a subsystem that extends others mirrors the document with the same path in
the first of those subsystems that has one (README.rst, Subsystems; ext/subsystems.py).
A section of a mirror mirrors the section of the mirrored document with the same path of
titles: the titles of the sections that hold it, other than the title of its document,
then its own title. An item about the subject of a section sits in the mirror's section
with the same path of titles, and an item about another subject sits in a document of
its own (authoring.rst, Placement), so every section of a mirror has such a path. The
build warns about a section of a mirror whose path of titles is no path of the mirrored
document. A README is not checked: its sections give the conventions of its own
subsystem.

``.. documents-mirroring-none::`` in a subsystem's README renders a list of links to the
spec documents of its subsystem that mirror no document, in the order of conf.py's
SUBSYSTEMS: the documents that SUBSYSTEMS names under the subsystem and that exist,
whose ``mirror_of`` is themselves. A rule of the README can refer to that list by a
label before the directive, so that the rule covers a new such document without an edit.
The build warns about the directive where the list is empty.
"""

from docutils import nodes
from labels import node_line
from scope import spec_documents
from sphinx import addnodes
from sphinx.util import logging
from sphinx.util.docutils import SphinxDirective
from subsystems import is_readme, mirror_of, subsystem_of

LOGGER = logging.getLogger(__name__)


def title_paths(doctree):
    """(path of titles, section) for each section of doctree below the document
    title."""
    found = []
    for section in doctree.findall(nodes.section):
        path = []
        node = section
        while isinstance(node, nodes.section) and not isinstance(
            node.parent, nodes.document
        ):
            path.insert(0, node[0].astext())
            node = node.parent
        if path:
            found.append((tuple(path), section))
    return found


def check_mirrors(app, env):
    subsystems = getattr(app.config, "spec_subsystems", {})
    docnames = set(env.found_docs)
    for docname in sorted(docnames):
        if is_readme(docname):
            continue
        mirrored = mirror_of(docname, subsystems, docnames)
        if mirrored == docname:
            continue
        have = {p for p, _ in title_paths(env.get_doctree(mirrored))}
        for path, section in title_paths(env.get_doctree(docname)):
            if path not in have:
                LOGGER.warning(
                    f"the section {' > '.join(path)!r} of a mirror has no section with the same path of "
                    f"titles in {mirrored!r}, which it mirrors: an item about another subject sits in a "
                    f"document of its own",
                    location=(docname, node_line(section[0])),
                    type="spec",
                    subtype="mirror",
                )


def mirroring_none(subsystems, subsystem, docnames):
    """The spec documents of subsystem, by SUBSYSTEMS, subsystems, that are among
    docnames and mirror no document of docnames, in the order of SUBSYSTEMS."""
    return [
        d
        for d in spec_documents(subsystems, subsystem)
        if d in docnames and mirror_of(d, subsystems, docnames) == d
    ]


class DocumentsMirroringNone(SphinxDirective):
    has_content = False

    def run(self):
        subsystems = getattr(self.config, "spec_subsystems", {})
        docname = self.env.docname
        found = mirroring_none(
            subsystems, subsystem_of(docname, subsystems), set(self.env.found_docs)
        )
        if not found:
            LOGGER.warning(
                "documents-mirroring-none lists no document: every spec document of this subsystem mirrors a document",
                location=self.get_location(),
                type="spec",
                subtype="mirror",
            )
            return []
        # generated from the documents, not written: not prose (ext/section_prose.py)
        items = nodes.bullet_list(spec_generated=True)
        for d in found:
            link = addnodes.pending_xref(
                "",
                nodes.inline("", d),
                refdomain="std",
                reftype="doc",
                reftarget="/" + d,
                refexplicit=False,
                refwarn=True,
                refdoc=docname,
            )
            items += nodes.list_item("", nodes.paragraph("", "", link))
        return [items]


def setup(app):
    app.add_directive("documents-mirroring-none", DocumentsMirroringNone)
    app.connect("env-check-consistency", check_mirrors)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
