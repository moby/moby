"""Render the specs for the Markdown builder, and fix up links for every builder.

For the Markdown builder, each Sphinx-Needs item becomes an anchor at its ID, a bold
heading line, a line of its fields and a line of its links, its body, and a closing line
that names the item. The heading names the item's type by its title in conf.py's
needs_types. The fields are those of conf.py's needs_fields, in that order, which the
build does not compute, and the tags. The links are those that needs_types declares and
the build does not derive, in the order of their first declaration, each labeled with
its outgoing or incoming name. Table cells are joined onto one line, and each section's
label becomes its anchor.

The sources link to files of the repository outside the spec directory by relative
paths, which work where GitHub shows the sources. Each Markdown file is one directory up
from its source (src/network/x.rst gives network/x.md), so each relative link is
rewritten to reach the same file from there. The HTML output links them to GitHub: it is
built into _build/html, where a relative path no longer reaches the repository, and its
pages can be read with no checkout beside them. The configuration values spec_md_source
and spec_md_output name the directories of the sources and of the Markdown files in the
repository. The test of the fixture sets them to the fixture and to its golden files.

The build warns about raw content (the raw directive, and a role based on it) and about
a link whose scheme is not https, such as javascript: or mailto:. The HTML output would
carry either as it is, and a page of the HTML could then run a script.

Each generated Markdown file starts with a comment that names its source and says that
the file is generated, in the form of Go's convention for generated files: "Code
generated ... DO NOT EDIT.". The comments of the sources are left out, as Sphinx's HTML
builder leaves them out: they are notes for the authors, and a comment that holds "-->"
would end there and leave the rest of its text as HTML.

Text escapes "<", which the Markdown builder leaves as it is: GitHub would read "eth<N>"
as an HTML tag and drop it. A "|" in a table cell is escaped, as GitHub requires even in
a code span. Inline code that holds a backquote is delimited by a longer run of
backquotes than any it holds, and is written on one line. A line of text that would
start a block, such as a quote, a list item, a fence or the underline of a heading, is
escaped, the first line of a paragraph too, and so is an "&" that would start a
character reference. A table cell keeps its text: tabulate would read "29.10" as a
number and write "29.1".

Each escape is a backslash, and only where the character would otherwise change what
GitHub shows. html.escape would write every "<", "&" and quote as a character reference
instead: GitHub would show the same text, but the committed files would no longer read
as the text that they show, and a diff of a change would be harder to read. GitHub
sanitizes the HTML that it renders, so a character that this module fails to escape can
change how the text looks, but not run a script.
"""

import functools
import os
import posixpath
import re

from docutils import nodes
from sphinx.util import logging
from sphinx_markdown_builder import contexts as md_contexts
from sphinx_markdown_builder import translator as md_translator
from sphinx_needs.data import SphinxNeedsData
from sphinx_needs.nodes import Need

LOGGER = logging.getLogger(__name__)

#: The fields of Sphinx-Needs itself that items use.
CORE_FIELDS = ("tags",)
#: The fields shown as code.
CODE_FIELDS = {"kernel_options", "key"}

GITHUB = "https://github.com/moby/moby/blob/master/"
#: The directory of the Makefile in the repository; a generated file names its source
#: relative to it.
SPEC_PATH = "docs/spec"
#: The first line of a generated Markdown file, which names its source and command.
HEADER = '<!-- Code generated from {source} by "{command}". DO NOT EDIT. -->'
#: The scheme that a link of the sources can have; the HTML output would carry the link
#: of another scheme, such as javascript:, as it is.
SAFE_SCHEME = "https"
SCHEME = re.compile(r"([A-Za-z][A-Za-z0-9+.-]*):")


#: Links shown with the target's title as well as its ID.
TITLED = {"narrows_back", "rationale"}


def _need_ref(app, fromdocname, needs, need_id, titled=False):
    target = needs.get(need_id)
    if target is None:
        return nodes.literal(text=need_id)
    if titled:
        ref = _need_ref(app, fromdocname, needs, need_id)
        return [nodes.Text(target["title"] + " ("), ref, nodes.Text(")")]
    if target["docname"] == fromdocname:
        uri = "#" + need_id
    else:
        uri = (
            app.builder.get_relative_uri(fromdocname, target["docname"]) + "#" + need_id
        )
    return nodes.reference("", need_id, refuri=uri, internal=True)


def _label(text):
    return text[:1].upper() + text[1:]


def item_fields(config):
    """(field, label) for each field that an item's fields line shows."""
    # the fields that the build computes: an expectation's heading names its category
    names = [
        f for f in config.needs_fields if f not in config.spec_computed_fields
    ] + list(CORE_FIELDS)
    return [(f, _label(f.replace("_", " "))) for f in names]


def item_links(config):
    """(field, outgoing label, incoming label) for each link type that an item's links
    line shows."""
    links = {}
    for t in config.needs_types:
        for name, spec in (t.get("links") or {}).items():
            if "derive" not in spec and name not in links:
                links[name] = (name, _label(spec["outgoing"]), _label(spec["incoming"]))
    return list(links.values())


def type_titles(config):
    return {t["directive"]: t["title"] for t in config.needs_types}


def unwrap_table_cells(doctree):
    """Join the source's line wrapping inside table cells: a Markdown table cell is one
    line."""
    for entry in doctree.findall(nodes.entry):
        for text in list(entry.findall(nodes.Text)):
            if "\n" in text:
                text.parent.replace(text, nodes.Text(str(text).replace("\n", " ")))


#: The start of a URI that is not a relative path: a scheme, a fragment or an absolute
#: path.
NOT_RELATIVE = re.compile(r"[A-Za-z][A-Za-z0-9+.-]*:|#|/")


def rewrite_external_links(app, doctree, fromdocname):
    """Point the relative links to files of the repository at the right place: from the
    Markdown file, or on GitHub."""
    for ref in doctree.findall(nodes.reference):
        uri = ref.get("refuri", "")
        if ref.get("spec_repo_path"):
            # a :repo-path: link, from the repository's root
            target = posixpath.normpath(uri)
        elif not uri or NOT_RELATIVE.match(uri) or ref.get("internal"):
            continue
        else:
            target = posixpath.normpath(
                posixpath.join(
                    app.config.spec_md_source, posixpath.dirname(fromdocname), uri
                )
            )
        if app.builder.name == "markdown":
            out_dir = posixpath.join(
                app.config.spec_md_output, posixpath.dirname(fromdocname)
            )
            ref["refuri"] = posixpath.relpath(target, out_dir)
        else:
            ref["refuri"] = GITHUB + target


def unsafe_nodes(doctree):
    """(node, problem) for each node of doctree that the HTML output would carry as it
    is: raw content, and a link whose scheme is not https."""
    for node in doctree.findall(nodes.raw):
        yield (
            node,
            "raw content is not allowed: the HTML output would carry it as it is",
        )
    for ref in doctree.findall(nodes.reference):
        uri = ref.get("refuri", "")
        m = SCHEME.match(uri)
        if m and m.group(1).lower() != SAFE_SCHEME:
            yield (
                ref,
                (
                    f"only {SAFE_SCHEME} links are allowed: the HTML output would carry the link "
                    f"to {uri!r} as it is"
                ),
            )


def check_unsafe_nodes(app, doctree):
    for node, problem in unsafe_nodes(doctree):
        LOGGER.warning(problem, location=node, type="spec", subtype="html")


def render(app, doctree, fromdocname):
    rewrite_external_links(app, doctree, fromdocname)
    if app.builder.name != "markdown":
        return
    unwrap_table_cells(doctree)
    needs = SphinxNeedsData(app.env).get_needs_view()
    fields, links, titles = (
        item_fields(app.config),
        item_links(app.config),
        type_titles(app.config),
    )
    # Innermost first: a need is replaced by a copy of its body, so a nested need is
    # rendered before the need that holds it is copied.
    for node in reversed(list(doctree.findall(Need))):
        need_id = node.attributes["ids"][0]
        need = needs[need_id]
        new = nodes.container(classes=["need"])
        new += nodes.target("", "", ids=[need_id])
        head = nodes.paragraph()
        kind = titles[need["type"]]
        if need["type"] == "expectation":
            kind = f"{kind} ({need.get('category')})"
        head += nodes.strong(text=f"{kind} {need_id}")
        head += nodes.Text(": " + need["title"])
        new += head

        # Fields and links on one line each, to keep the generated files small.
        parts = []
        for key, label in fields:
            value = need.get(key)
            if value in (None, "", []):
                continue
            if isinstance(value, (list, tuple)):
                children = []
                for i, v in enumerate(value):
                    if i:
                        children.append(nodes.Text(", " if key != "source" else "; "))
                    children.append(
                        nodes.literal(text=str(v))
                        if key in CODE_FIELDS
                        else nodes.Text(str(v))
                    )
            else:
                children = [nodes.Text(str(value))]
            parts.append((label, children))
        link_parts = []
        for key, out_label, in_label in links:
            for field, label in ((key, out_label), (key + "_back", in_label)):
                ids = need.get(field) or []
                if not ids:
                    continue
                children = []
                for i, target in enumerate(sorted(ids)):
                    if i:
                        children.append(nodes.Text(", "))
                    ref = _need_ref(
                        app, fromdocname, needs, target, titled=field in TITLED
                    )
                    children.extend(ref if isinstance(ref, list) else [ref])
                link_parts.append((label, children))
        for group in (parts, link_parts):
            if not group:
                continue
            para = nodes.paragraph()
            for n, (label, children) in enumerate(group):
                if n:
                    para += nodes.Text(" · ")
                para += nodes.emphasis(text=label + ":")
                para += nodes.Text(" ")
                para.extend(children)
            new += para

        # The body: the directive's content, which sphinx-needs keeps as the
        # Need node's children.
        for child in node.children:
            new += child.deepcopy()
        # A closing line, so that the prose of the section that follows the last item of
        # a group does not read as part of that item's body.
        tail = nodes.paragraph()
        tail += nodes.emphasis(text=f"End of {titles[need['type']].lower()} {need_id}")
        new += tail
        node.replace_self(new)


def label_ids_first(app, doctree):
    """Put a section's explicit label first among its ids.

    The table of contents links each section by its first id. Docutils makes
    that an id derived from the title, which no anchor in the output carries;
    the explicit label is written as an anchor.
    """
    if app.builder.name != "markdown":
        return
    labels = {
        doctree.nameids[n]
        for n, explicit in doctree.nametypes.items()
        if explicit and n in doctree.nameids
    }
    for section in doctree.findall(nodes.section):
        ids = section["ids"]
        labelled = [i for i in ids if i in labels]
        if labelled and ids[0] not in labelled:
            section["ids"] = labelled + [i for i in ids if i not in labelled]


def plain_needextend_ids(app, doctree, fromdocname):
    """Sphinx-Needs names the anchor of a needextend after its docname, which has a "/"
    in a subdirectory: make it "-", as the anchors of the other items have no "/"."""
    if app.builder.name != "markdown":
        return

    def plain(i):
        return i.replace("/", "-") if i.startswith("needextend-") else i

    for node in doctree.findall(nodes.Element):
        if node.get("ids"):
            node["ids"] = [plain(i) for i in node["ids"]]
        if node.get("refid"):
            node["refid"] = plain(node["refid"])


def add_headers(app, exception):
    """Start each generated Markdown file with the comment that says it is generated."""
    if exception is not None or app.builder.name != "markdown":
        return
    for docname in app.env.found_docs:
        path = os.path.join(app.outdir, docname + ".md")
        if not os.path.exists(path):
            continue
        with open(path, encoding="utf-8") as f:
            text = f.read()
        source = posixpath.relpath(
            posixpath.join(app.config.spec_md_source, docname + ".rst"), SPEC_PATH
        )
        header = HEADER.format(source=source, command=app.config.spec_md_command)
        if not text.startswith(header + "\n"):
            with open(path, "w", encoding="utf-8") as f:
                f.write(header + "\n\n" + text)


#: The start of a line that Markdown would read as the start of a block: a quote, a
#: heading, a list item, a fence, or a line of only "-", "=", "*" or "_", which
#: underlines the lines before it as a heading or is a thematic break. Only a numbered
#: list that starts at 1 can start in the middle of a paragraph, and one that starts at
#: any number can start a paragraph.
_BLOCK = r"(?P<mark>[>#]|[-+*](?=[ \t])|~(?=~~)|`(?=``)|[-=*_](?=[-=*_ \t]*(?:\n|$)))"
BLOCK_START = re.compile(
    rf"(?P<lead>\n[ \t]*)(?:{_BLOCK}|(?P<number>0*1)(?P<punct>[.)])(?=[ \t]))"
)
PARAGRAPH_START = re.compile(
    rf"(?P<lead>\n[ \t]*)(?:{_BLOCK}|(?P<number>\d{{1,9}})(?P<punct>[.)])(?=[ \t]))"
)
#: An "&" that starts a character reference, such as "&amp;" or "&#38;".
REFERENCE = re.compile(r"&(?=#?[A-Za-z0-9]+;)")


def _escape_block_start(m):
    if m.group("number") is None:
        return m.group("lead") + "\\" + m.group("mark")
    return m.group("lead") + m.group("number") + "\\" + m.group("punct")


def _escape_text(escape):
    def escape_text(txt):
        return BLOCK_START.sub(
            _escape_block_start, REFERENCE.sub(r"\\&", escape(txt)).replace("<", "\\<")
        )

    return escape_text


def _visit_text(self, node):
    """The builder's visit_Text, which also escapes the start of the first line of a
    paragraph: escape_markdown_chars sees only a line break before a block start."""
    text = node.astext().replace("\r", "")
    if self.config.markdown_flavor == "github" and not self.status.preserve_line_breaks:
        text = text.replace("\n", " ")
    if self.status.escape_text:
        text = md_translator.escape_markdown_chars(text)
        parent = node.parent
        if (
            isinstance(parent, nodes.paragraph)
            and parent.children
            and parent[0] is node
        ):
            m = PARAGRAPH_START.match("\n" + text)
            if m:
                text = (_escape_block_start(m) + ("\n" + text)[m.end() :])[1:]
    self.add(text)


def _escape_cells(make_row):
    def escape_cells(row):
        return [cell.replace("|", "\\|") for cell in make_row(row)]

    return staticmethod(escape_cells)


def _literal_fence(node):
    """The backquotes that delimit inline code, and the space between them and code that
    starts or ends with a backquote."""
    text = node.astext()
    run = max((len(m) for m in re.findall(r"`+", text)), default=0)
    return "`" * (run + 1), " " if run and (
        text.startswith("`") or text.endswith("`")
    ) else ""


def _visit_literal(self, node):
    # a line break in inline code is a space in Markdown too, but at the start of a line
    # its text could start a block
    for text in list(node.findall(nodes.Text)):
        if "\n" in text:
            text.parent.replace(text, nodes.Text(str(text).replace("\n", " ")))
    self._push_status(escape_text=False)
    fence, pad = _literal_fence(node)
    self.add(fence + pad)


def _depart_literal(self, node):
    fence, pad = _literal_fence(node)
    self.add(pad + fence)
    self._pop_status()


#: Whether setup has patched the Markdown builder, which a second Sphinx application in
#: the same process must not patch again.
_patched = False


def _skip_comment(self, node):
    raise nodes.SkipNode


@md_translator.pushing_context
def visit_rubric(self, _node):
    # a rubric heads what follows it in its section: one level below the section's title
    self._push_context(md_contexts.TitleContext(self.status.section_level + 1))


def _patch_builder():
    global _patched
    if _patched:
        return
    _patched = True
    md_translator.escape_markdown_chars = _escape_text(
        md_translator.escape_markdown_chars
    )
    md_contexts.tabulate = functools.partial(
        md_contexts.tabulate, disable_numparse=True
    )
    md_contexts.TableContext.make_row = _escape_cells(md_contexts.TableContext.make_row)
    md_translator.MarkdownTranslator.visit_Text = _visit_text
    md_translator.MarkdownTranslator.visit_literal = _visit_literal
    md_translator.MarkdownTranslator.depart_literal = _depart_literal
    md_translator.MarkdownTranslator.visit_comment = _skip_comment
    md_translator.MarkdownTranslator.visit_rubric = visit_rubric


def setup(app):
    _patch_builder()
    app.add_config_value("spec_computed_fields", [], "env")
    # the directories, in the repository, of the sources, which relative links start
    # from, and of the Markdown files; and the command that writes the Markdown files
    app.add_config_value("spec_md_source", "docs/spec/src", "env")
    app.add_config_value("spec_md_output", "docs/spec", "env")
    app.add_config_value("spec_md_command", "make md", "env")
    app.connect("doctree-read", check_unsafe_nodes)
    app.connect("doctree-read", label_ids_first, priority=400)
    app.connect("doctree-resolved", render, priority=400)
    # after Sphinx-Needs has rendered the needextend directives
    app.connect("doctree-resolved", plain_needextend_ids, priority=900)
    app.connect("build-finished", add_headers)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
