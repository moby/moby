"""Check where each defined term of the specs is defined, and where it is used.

A definition marks its term with the ``:dfn:`` role, once, where it defines the term
(authoring.rst, Prose between items). A term can end in a name that a semantic role
writes: a ``:dfn:`` that only whitespace, such as one space or a line break, separates
from a literal after it, as in ``:dfn:`valid` :resolv-opt:`ndots```, defines the term of
both. The build collects each marked term with its document, the path of titles of its
section and the subsystem of its document (conf.py's SUBSYSTEMS, ext/subsystems.py). A
document at the top of src/, such as README.rst or authoring.rst, belongs to no
subsystem. The build warns about a term that a second ``:dfn:`` marks.

A use of a term is a match of the term's words in the text of a document, other than the
``:dfn:`` that defines the term. The build reads the text of each paragraph, title, list
item and table cell that no other one holds, and the title of each item, which is a text
block too, as one line. It does not read code, a comment, the text of a ``:need:``
reference, the text of a reference that shows its target's title, or the table of a
vocabulary that holds only names (ext/vocabulary.py). It reads the text of
a reference that has text of its own, such as ``:ref:`network <label>```, apart from the
text around it. A literal, such as the name that a semantic role writes, is a word that
matches only the same literal. A match starts and ends at a word, and does not cross a
code block, a reference or a ``:dfn:``. A phrase in double quotes names a term or an
example of text and does not use it, so a match does not cross it either. The quotes of
a text block pair in order. A word matches another when both are the same after the case
and a plural "s", "es" or "ies" are folded. The article "a" or "an" of a term matches
"a", "an" and "the", so that "names a network" is used in "names the network". The
article "the" of a term matches only "the". A possessive "'s" is not part of a word, so
that "the node's addresses" uses "node's address". Words joined by hyphens are one word:
"non-empty" does not use "empty".

The build warns about each of these:

- A text block that holds an odd number of double quotes: pair them, or write an inch
  mark another way, such as "in.".
- Reach: a use in a document whose subsystem neither is the subsystem of the term's
  document nor extends it. A document of no subsystem can use only the terms that a
  document of no subsystem defines.
- Placement, for a term that a document for readers defines: a README, a spec document,
  or another document of no subsystem, such as principles.rst. The places of a
  definition are, from the widest: README.rst, the README of a subsystem, the
  introduction of a document other than a README, and the introduction of a section of
  one. The introduction of a document or a section is its text before its first
  subsection or item. The scope of a README is the documents of its subsystem and of
  each subsystem that extends it, and that of README.rst every document. The scope of an
  introduction is its document or section, and the same in each mirror (README.rst,
  Mirrors). The build warns about a definition in an item or after the introduction,
  about a definition that no document uses, about each use outside the scope of the
  definition's place, and about a definition that is not in the narrowest place whose
  scope covers every use of the term. Only a README covers a use in a README or in a
  document for authors. A README of a subsystem whose README is narrower covers the same
  documents less narrowly. A term of the model of a subsystem that conf.py's
  spec_model_terms lists for that subsystem's README can be defined in that README
  instead.
- A use in an item of a term that a document for authors defines: a document that
  conf.py's spec_author_documents lists. Placement does not check where such a document
  defines a term.

conf.py's spec_term_allowed lists the uses of a term in an example that names its
definition, in a document that the term does not reach: each entry names a document, as
its path under src/ without ``.rst``, a term and the reason. The build does not count
the uses of the term in that document. It warns about an entry whose document does not
use the term, about an entry for a term that no ``:dfn:`` marks, and about an entry
without a reason.

conf.py's spec_model_terms lists, for each README, the terms of the model of its
subsystem that it defines, each with the reason. The build warns about an entry for a
term that the README does not define, and about an entry without a reason. conf.py's
spec_term_wider lists the terms that a wider place defines than the uses in this tree
need, each with the reason, such as the uses that a later change in the series adds. The
build warns about an entry for a term that no ``:dfn:`` marks, about an entry without a
reason, and about an entry whose term is defined in the narrowest place that covers its
uses. It does not warn about a term of spec_model_terms or spec_term_wider that no
document uses: a term of the model can be used with a name in place of a word of the
term, as "reports a field" is in "reports :api-field:`Driver`", which the build does not
match.
"""

import re

from docutils import nodes
from labels import node_line
from prose_style import NOT_PROSE, is_reference
from sphinx import addnodes
from sphinx.util import logging
from sphinx_needs.data import SphinxNeedsData
from sphinx_needs.nodes import Need
from sphinx_needs.roles.need_ref import NeedRef
from subsystems import is_readme, lineage, mirror_of, subsystem_of
from vocabulary import NAMES

LOGGER = logging.getLogger(__name__)

#: The class of the node that the :dfn: role makes.
DFN = "dfn"
#: A word of the text, and the possessive "'s" that is not part of a word.
WORD = re.compile(r"[^\W_]+(?:-[^\W_]+)*")
POSSESSIVE = re.compile(r"(?<=\w)['’]s\b")
#: The document of no subsystem whose scope is every document.
ROOT = "README"


#: The indefinite articles, which match each other in a term and in the text.
INDEFINITE = frozenset({"a", "an"})
#: The articles that the indefinite article of a term matches: "names a network" is used
#: in "names the network". The definite article of a term matches only itself: "the
#: ingress network" is not used in "an ingress network".
ARTICLES = INDEFINITE | {"the"}


def forms(word, term=False):
    """The forms of word, folded: a word of a term matches a word of the text when their
    forms meet. term says whether word is a word of a term."""
    word = word.casefold()
    if word in INDEFINITE:
        return ARTICLES if term else INDEFINITE
    found = {word}
    if word.endswith("ies") and len(word) > 4:
        found.add(word[:-3] + "y")
    if word.endswith("es") and len(word) > 3:
        found.add(word[:-2])
    if word.endswith("s") and len(word) > 2:
        found.add(word[:-1])
    return frozenset(found)


def literal_word(text):
    """The word of a literal: it matches only the same literal."""
    return frozenset({f"`{' '.join(text.split())}`"})


QUOTE = re.compile(r'["“”]')


def text_words(text, term=False):
    """The words of plain text, each as its forms. term says whether the text is a
    term."""
    return [forms(w, term) for w in WORD.findall(POSSESSIVE.sub("", text))]


def term_words(text):
    """The words of a term, each as its forms."""
    return text_words(text, term=True)


def matches(term, words):
    """The number of uses of term, a list of words as term_words() gives them, in words,
    a list of words as text_words() gives them, where None is a break."""
    n = len(term)
    return sum(
        1
        for i in range(len(words) - n + 1)
        if all(words[i + j] is not None and term[j] & words[i + j] for j in range(n))
    )


def same_term(a, b):
    """Whether the terms a and b, lists of words as term_words() gives them, are one
    term: they match word for word."""
    return len(a) == len(b) and all(x & y for x, y in zip(a, b, strict=True))


def is_dfn(node):
    return isinstance(node, nodes.emphasis) and DFN in node.get("classes", [])


def _skipped(node):
    """Whether node gives no words: code, a comment, a :need: reference, a reference
    that shows its target's title, and the table of a vocabulary of names
    (ext/vocabulary.py). A literal gives a word of its own."""
    if isinstance(node, nodes.literal):
        return False
    if NAMES in node.get("classes", []):
        return True
    if isinstance(node, (*NOT_PROSE, NeedRef)):
        return True
    return isinstance(node, addnodes.pending_xref) and not node.get("refexplicit")


def _pieces(node):
    """The text of node in pieces: a string of text, a literal's word, or None for a
    break. A reference with text of its own gives its text between two breaks."""
    if isinstance(node, nodes.Text):
        yield str(node)
    elif isinstance(node, nodes.literal):
        yield literal_word(node.astext())
    elif _skipped(node) or is_dfn(node):
        yield None
    else:
        reference = is_reference(node)
        if reference:
            yield None
        for child in node.children:
            yield from _pieces(child)
        if reference:
            yield None


def quote_count(node):
    """The number of double quotes in the text of node, as words_of() reads it."""
    return sum(len(QUOTE.findall(p)) for p in _pieces(node) if isinstance(p, str))


def words_of(node):
    """The words of node as the build reads them, with None at each break. A phrase in
    double quotes names an example of text, such as a term or an *Applies to* paragraph,
    and does not use it: it is a break. The quotes pair in order. The build warns about
    a node with an odd number of them."""
    found = []
    quoted = False
    for piece in _pieces(node):
        if not isinstance(piece, str):
            found.append(None if quoted else piece)
            continue
        for i, part in enumerate(QUOTE.split(piece)):
            if i:
                quoted = not quoted
                found.append(None)
            if not quoted:
                found.extend(text_words(part))
    return found


def dfn_term(dfn):
    """The term that dfn marks, as a list of words, and as its text: its own words, and
    the literal that whitespace alone, such as one space or a line break, separates from
    it."""
    term = term_words(dfn.astext())
    text = " ".join(dfn.astext().split())
    parent = dfn.parent
    i = parent.index(dfn)
    if (
        i + 2 < len(parent)
        and isinstance(parent[i + 1], nodes.Text)
        and str(parent[i + 1]).isspace()
        and isinstance(parent[i + 2], nodes.literal)
    ):
        term.append(literal_word(parent[i + 2].astext()))
        text += " " + parent[i + 2].astext()
    return term, text


def section_path(node):
    """The path of titles of the section that holds node, without the document's
    title."""
    path = []
    node = node.parent
    while node is not None:
        if isinstance(node, nodes.section) and not isinstance(
            node.parent, nodes.document
        ):
            path.insert(0, node[0].astext())
        node = node.parent
    return tuple(path)


def in_introduction(node):
    """Whether node is in the introduction of its section, or of its document: before
    the first subsection or item of that section or document."""
    child = node
    while child.parent is not None and not isinstance(
        child.parent, (nodes.section, nodes.document)
    ):
        child = child.parent
    for sibling in child.parent.children:
        if sibling is child:
            return True
        if (
            isinstance(sibling, (nodes.section, Need))
            or next(sibling.findall(Need), None) is not None
        ):
            return False


def need_of(node):
    """The ID of the item that holds node, or None."""
    while node is not None:
        if isinstance(node, Need):
            return node["ids"][0] if node["ids"] else None
        node = node.parent
    return None


def blocks(doctree):
    """Each text block of doctree that no other text block holds, and that is not
    skipped."""
    for block in doctree.findall(nodes.TextElement):
        if _skipped(block) or isinstance(block, nodes.literal) or is_dfn(block):
            continue
        parent = block.parent
        while parent is not None and not (
            isinstance(parent, nodes.TextElement) or _skipped(parent)
        ):
            parent = parent.parent
        if parent is None:
            yield block


class Place:
    """Where a term is defined: a README, or the introduction of a document or of a
    section of one."""

    def __init__(self, docname, path=(), readme=False):
        self.docname = docname
        self.path = tuple(path)
        self.readme = readme

    def __eq__(self, other):
        return isinstance(other, Place) and (self.docname, self.path, self.readme) == (
            other.docname,
            other.path,
            other.readme,
        )

    def __repr__(self):
        return f"Place({self.docname!r}, {self.path!r}, {self.readme!r})"

    def __str__(self):
        if self.readme:
            return f"{self.docname}.rst"
        if self.path:
            return (
                f"the introduction of {' > '.join(self.path)!r} in {self.docname}.rst"
            )
        return f"the introduction of {self.docname}.rst"


class Definition:
    def __init__(self, term, text, docname, line, place, outside=None):
        self.term = term
        self.text = text
        self.docname = docname
        self.line = line
        #: the Place of the definition, or None for a definition outside every place
        self.place = place
        #: where a definition outside every place is, in words
        self.outside = outside
        #: each use: (docname, path, item ID or None, line)
        self.uses = []


class Terms:
    """The defined terms of the documents of a build, and their uses."""

    def __init__(self, subsystems, docnames, author_docs=()):
        self.subsystems = subsystems
        self.docnames = set(docnames)
        self.author_docs = set(author_docs)
        self.definitions = []
        #: each term that a second :dfn: marks: (text, docname, line, the first
        #: definition)
        self.again = []
        #: each text block and item title: (docname, words, path, item ID or None, line)
        self.texts = []

    def subsystem(self, docname):
        """The subsystem of docname, "" for a document of no subsystem."""
        return subsystem_of(docname, self.subsystems) if "/" in docname else ""

    def lineage(self, docname):
        """The subsystem of docname and each subsystem that it extends, then "" for no
        subsystem."""
        subsystem = self.subsystem(docname)
        if not subsystem:
            return [""]
        try:
            return [*lineage(self.subsystems, subsystem), ""]
        except ValueError:
            return [subsystem, ""]

    def family(self, docname):
        """docname, the document that it mirrors and the documents that mirror
        either."""
        root = mirror_of(docname, self.subsystems, self.docnames)
        return {
            d
            for d in self.docnames
            if d == root or mirror_of(d, self.subsystems, self.docnames) == root
        }

    def reaches(self, term_doc, use_doc):
        """Whether a term that term_doc defines can be used in use_doc."""
        return self.subsystem(term_doc) in self.lineage(use_doc)

    def lookup(self, term):
        """The definition of term, a list of words, or None."""
        return next((d for d in self.definitions if same_term(d.term, term)), None)

    def lookup_text(self, text):
        """The definition of the term that conf.py names by text, or None. A term that
        ends in a literal, such as "valid ndots", is named by its text."""
        text = " ".join(text.split())
        return self.lookup(term_words(text)) or next(
            (d for d in self.definitions if d.text == text), None
        )

    def add_doctree(self, docname, doctree, titles):
        """Read the definitions and the text of docname. titles holds the title of each
        item by ID."""
        for node in doctree.findall(Need):
            if node["ids"] and node["ids"][0] in titles:
                need_id = node["ids"][0]
                title = nodes.paragraph("", "", nodes.Text(titles[need_id]))
                self._check_quotes(title, need_id, docname, node_line(node))
                self.texts.append(
                    (
                        docname,
                        words_of(title),
                        section_path(node),
                        need_id,
                        node_line(node),
                    )
                )
        for block in blocks(doctree):
            need_id = need_of(block)
            path = section_path(block)
            for dfn in block.findall(is_dfn):
                term, text = dfn_term(dfn)
                line = node_line(dfn)
                first = self.lookup(term)
                if first is not None:
                    self.again.append((text, docname, line, first))
                    continue
                place, outside = None, None
                if need_id:
                    outside = "in an item"
                elif is_readme(docname):
                    place = Place(docname, readme=True)
                elif in_introduction(block):
                    place = Place(docname, path)
                else:
                    outside = "after a subsection or an item of its section"
                self.definitions.append(
                    Definition(term, text, docname, line, place, outside)
                )
            self._check_quotes(block, need_id, docname, node_line(block))
            self.texts.append(
                (docname, words_of(block), path, need_id, node_line(block))
            )

    @staticmethod
    def _check_quotes(block, need_id, docname, line):
        """Warn about block, a text block or an item's title, if it holds an odd number
        of double quotes."""
        if quote_count(block) % 2:
            LOGGER.warning(
                f"{need_id + ': ' if need_id else ''}a text block holds an odd number of double quotes: "
                'pair them, or write an inch mark another way, such as "in."',
                location=(docname, line),
                type="spec",
                subtype="term",
            )

    def find_uses(self, allowed=()):
        """Record the uses of each term. allowed holds (docname, definition) for the
        uses that are plain English, which are not recorded. Returns the pairs of
        allowed that a document uses."""
        found = set()
        for docname, words, path, need_id, line in self.texts:
            for definition in self.definitions:
                if not matches(definition.term, words):
                    continue
                if (docname, definition) in allowed:
                    found.add((docname, definition))
                else:
                    definition.uses.append((docname, path, need_id, line))
        return found

    def covers(self, place, docname, path):
        """Whether the scope of place covers a use in docname, in the section with the
        path of titles path."""
        if place.readme:
            return self.reaches(place.docname, docname)
        return (
            docname in self.family(place.docname)
            and path[: len(place.path)] == place.path
        )

    def narrowest(self, uses, home):
        """The narrowest place whose scope covers every use of uses. home is the
        document of the definition, where a place in a family of mirrors goes."""
        docs = {u[0] for u in uses}
        families = {frozenset(self.family(d)) for d in docs}
        # only a README covers a README, and a document for authors, which defines no
        # term for readers
        if (
            not any(is_readme(d) or d in self.author_docs for d in docs)
            and len(families) == 1
        ):
            family = next(iter(families))
            common = uses[0][1]
            for _, path, _, _ in uses[1:]:
                n = 0
                while n < min(len(common), len(path)) and common[n] == path[n]:
                    n += 1
                common = common[:n]
            doc = (
                home if home in family else min(family, key=lambda d: (d.count("/"), d))
            )
            return Place(doc, common)
        lineages = [self.lineage(d) for d in sorted(docs)]
        subsystem = next(s for s in lineages[0] if all(s in o for o in lineages))
        return Place(f"{subsystem}/README" if subsystem else ROOT, readme=True)


def check_reach(terms):
    for definition in terms.definitions:
        for docname, _, need_id, line in definition.uses:
            prefix = f"{need_id}: " if need_id else ""
            if not terms.reaches(definition.docname, docname):
                LOGGER.warning(
                    f"{prefix}uses the term {definition.text!r}, which {definition.docname}.rst defines, "
                    f"in a document whose subsystem is not {terms.subsystem(definition.docname)!r} and "
                    "does not extend it: define the term in a document that both reach, reword, or list "
                    "the use in spec_term_allowed",
                    location=(docname, line),
                    type="spec",
                    subtype="term",
                )
            elif need_id and definition.docname in terms.author_docs:
                LOGGER.warning(
                    f"{prefix}uses the term {definition.text!r}, which {definition.docname}.rst, a document "
                    "for authors, defines: define it in a README or an introduction",
                    location=(docname, line),
                    type="spec",
                    subtype="term",
                )


def check_placement(terms, model_terms, wider=None):
    """wider maps each definition that conf.py's spec_term_wider lists to its entry."""
    wider = wider or {}
    for definition in terms.definitions:
        if definition.docname in terms.author_docs:
            continue
        location = (definition.docname, definition.line)
        place = definition.place
        if place is None:
            LOGGER.warning(
                f"the term {definition.text!r} is defined {definition.outside}: define it in a README or an "
                "introduction (authoring.rst, Prose between items)",
                location=location,
                type="spec",
                subtype="term",
            )
            continue
        if not definition.uses:
            if definition not in wider and definition not in model_terms:
                LOGGER.warning(
                    f"the term {definition.text!r} is defined, but no document uses it: delete the definition, "
                    "word its uses as the term, or list it in spec_model_terms or spec_term_wider",
                    location=location,
                    type="spec",
                    subtype="term",
                )
            continue
        uses = [u for u in definition.uses if terms.reaches(definition.docname, u[0])]
        outside = [u for u in uses if not terms.covers(place, u[0], u[1])]
        for docname, _, need_id, line in outside:
            LOGGER.warning(
                f"{need_id + ': ' if need_id else ''}uses the term {definition.text!r} outside the scope "
                f"of {place}, which defines it",
                location=(docname, line),
                type="spec",
                subtype="term",
            )
        if outside or not uses or definition in model_terms:
            continue
        best = terms.narrowest(uses, definition.docname)
        if definition in wider:
            if best == place:
                LOGGER.warning(
                    f"conf.py: spec_term_wider lists {definition.text!r}, which {place} defines, the "
                    "narrowest place whose scope covers every use of the term: remove the entry",
                    type="spec",
                    subtype="term",
                )
        elif best != place:
            LOGGER.warning(
                f"the term {definition.text!r} is defined in {place}, but the narrowest place whose scope "
                f"covers every use of the term is {best} (authoring.rst, Prose between items)",
                location=location,
                type="spec",
                subtype="term",
            )


def read_allowed(terms, entries):
    """The pairs (docname, definition) of conf.py's spec_term_allowed, after a warning
    about each entry that is not one."""
    allowed = {}
    for entry in entries:
        definition = terms.lookup_text(entry.get("term", ""))
        if definition is None:
            LOGGER.warning(
                f"conf.py: spec_term_allowed lists {entry.get('term')!r}, which no :dfn: marks",
                type="spec",
                subtype="term",
            )
        elif not entry.get("reason"):
            LOGGER.warning(
                f"conf.py: spec_term_allowed allows {entry.get('term')!r} in {entry.get('doc')} without a reason",
                type="spec",
                subtype="term",
            )
        else:
            allowed[(entry.get("doc"), definition)] = entry
    return allowed


def read_model_terms(terms, entries):
    """The definitions of conf.py's spec_model_terms, after a warning about each entry
    that is not one."""
    found = set()
    for readme, listed in entries.items():
        for term, reason in listed.items():
            definition = terms.lookup_text(term)
            if definition is None or definition.docname != readme:
                LOGGER.warning(
                    f"conf.py: spec_model_terms lists {term!r} for {readme}, which does not define it",
                    type="spec",
                    subtype="term",
                )
            elif not reason:
                LOGGER.warning(
                    f"conf.py: spec_model_terms lists {term!r} for {readme} without a reason",
                    type="spec",
                    subtype="term",
                )
            else:
                found.add(definition)
    return found


def read_wider(terms, entries):
    """The definitions of conf.py's spec_term_wider, each with its reason, after a
    warning about each entry that is not one."""
    found = {}
    for term, reason in entries.items():
        definition = terms.lookup_text(term)
        if definition is None:
            LOGGER.warning(
                f"conf.py: spec_term_wider lists {term!r}, which no :dfn: marks",
                type="spec",
                subtype="term",
            )
        elif not reason:
            LOGGER.warning(
                f"conf.py: spec_term_wider lists {term!r} without a reason",
                type="spec",
                subtype="term",
            )
        else:
            found[definition] = reason
    return found


def check(app, env):
    terms = Terms(
        getattr(app.config, "spec_subsystems", {}),
        env.found_docs,
        app.config.spec_author_documents,
    )
    titles = {
        i: n.get("title") or ""
        for i, n in SphinxNeedsData(env).get_needs_view().items()
    }
    for docname in sorted(env.found_docs):
        terms.add_doctree(docname, env.get_doctree(docname), titles)
    for text, docname, line, first in terms.again:
        LOGGER.warning(
            f"the term {text!r} is defined again: {first.docname}.rst defines it",
            location=(docname, line),
            type="spec",
            subtype="term",
        )
    allowed = read_allowed(terms, app.config.spec_term_allowed)
    used = terms.find_uses(set(allowed))
    for key, entry in allowed.items():
        if key not in used:
            LOGGER.warning(
                f"conf.py: spec_term_allowed allows {entry['term']!r} in {key[0]}, which does not use it: "
                "remove the entry",
                type="spec",
                subtype="term",
            )
    model_terms = read_model_terms(terms, app.config.spec_model_terms)
    check_reach(terms)
    check_placement(terms, model_terms, read_wider(terms, app.config.spec_term_wider))


def setup(app):
    app.add_config_value("spec_term_allowed", [], "env")
    app.add_config_value("spec_model_terms", {}, "env")
    app.add_config_value("spec_term_wider", {}, "env")
    app.connect("env-check-consistency", check)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
