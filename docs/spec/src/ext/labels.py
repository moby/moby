"""Check that the label of each section starts with the name of its document.

A label is the name of its document, then the words of the section's title, as in
``swarm-lifecycle-failure-reporting`` in ``swarm/network/swarm-lifecycle``. The name of
a document is its file name without the suffix, in lowercase. The name of a README, and
of a document whose file name is also that of a document with fewer directories in its
path, is its path with "-" for "/", in lowercase, so that the labels of the two
documents differ. Examples are ``network-readme`` for ``network/README``,
``network-authoring`` for ``network/authoring`` beside ``authoring``, and
``swarm-network-bridge-networking`` for ``swarm/network/bridge-networking`` beside
``network/bridge-networking``. The build warns about a label that does not start with
the name of its document and "-".

The words of the title are not checked: a label keeps its words when the title changes,
and the labels of two sections with the same title differ by words that the title does
not have.
"""

import posixpath

from docutils import nodes
from sphinx.util import logging

LOGGER = logging.getLogger(__name__)


def document_name(docname, docnames=()):
    """The name of the document docname, which its labels start with. docnames are the
    documents of the project: a document named like one with fewer directories in its
    path takes its path, as a README always does."""
    base = posixpath.basename(docname).lower()
    depth = docname.count("/")
    shallower = {
        posixpath.basename(d).lower() for d in docnames if d.count("/") < depth
    }
    return (
        docname.lower().replace("/", "-")
        if base == "readme" or base in shallower
        else base
    )


def node_line(node):
    """The line of node, or of its nearest ancestor that has one; None if none has
    one."""
    while node is not None:
        if getattr(node, "line", None):
            return node.line
        node = node.parent
    return None


def check_labels(app, doctree):
    docname = app.env.docname
    prefix = document_name(docname, app.env.found_docs) + "-"
    # docutils moves the names of a label to the section that it labels, and marks them
    # explicit
    for name, explicit in doctree.nametypes.items():
        node = doctree.ids.get(doctree.nameids.get(name))
        if not explicit or node is None or node.get("refuri"):
            continue
        if not name.startswith(prefix):
            line = next(
                (
                    t.line
                    for t in doctree.findall(nodes.target)
                    if t.get("refid") in node["ids"]
                ),
                None,
            )
            LOGGER.warning(
                f"the label {name!r} does not start with {prefix!r}, the name of its document",
                location=(docname, line or node_line(node)),
                type="spec",
                subtype="label",
            )


def setup(app):
    app.connect("doctree-read", check_labels)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
