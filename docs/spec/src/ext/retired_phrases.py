"""Check that no document uses a phrase that a defined term replaced.

conf.py's spec_retired_phrases lists each retired phrase, the term that replaces it, and
where it was retired. The build searches the text of every source document for each
phrase and warns once per document and phrase, at the line where the first match starts.
The search reads the source as one line: it joins the lines, folds the case, collapses
each run of white space to one space and reduces inline markup to its text, so that
``:doc:`README <x>``` reads as "README" and ``*a* b`` as "a b". It is a plain substring
match on that text.

The build also searches the text that conf.py renders into the specs, such as the
descriptions of settings that a vocabulary directive renders: it searches each string of
conf.py as it searches a document, other than the strings of a statement that names
spec_retired_phrases, and warns once per phrase, at the line where the string of the
first match starts.

An entry's ``allow`` lists the documents, as paths relative to src/, in which the build
does not warn about the phrase, and conf.py by that name. The build warns about each
document in ``allow`` that does not use the phrase.
"""

import ast
import os
import re

from sphinx.util import logging

LOGGER = logging.getLogger(__name__)

#: Inline markup, and the group that holds its text: a role, a literal, strong or
#: emphasized text, and a reference or interpreted text. As in reStructuredText, markup
#: does not start inside a word or a run of the characters that delimit it, such as a
#: title's underline, and its text neither starts nor ends with white space.
MARKUP = re.compile(
    r"(?<![\w`*:])(?:"
    r":[\w.+-]+(?::[\w.+-]+)*:`(?P<role>[^`\s](?:[^`]*[^`\s])?)`"
    r"|``(?P<literal>\S(?:[^`]*?\S)?)``"
    r"|\*\*(?P<strong>[^*\s](?:[^*]*[^*\s])?)\*\*"
    r"|\*(?P<emphasis>[^*\s](?:[^*]*[^*\s])?)\*"
    r"|`(?P<reference>[^`\s](?:[^`]*[^`\s])?)`_{0,2})",
)

#: The text of a role or reference that names its target after its text, as in ``text
#: <target>``.
EXPLICIT_TARGET = re.compile(r"\s*<[^<>]*>\s*$", re.DOTALL)

#: Characters that the search reads as another, so that a typographic apostrophe matches
#: a straight one.
SAME = str.maketrans({"’": "'", "‘": "'"})


def normalize(text):
    """The phrase as the search reads it."""
    return " ".join(text.translate(SAME).casefold().split())


def _markup_text(match):
    kind = match.lastgroup
    text = match.group(kind)
    if kind in ("role", "reference"):
        text = EXPLICIT_TARGET.sub("", text) or text
        text = text.lstrip("~!")
    return text


def _folded(source):
    """Each character of the text of source as the search reads it, with the offset in
    source of the character whose line it takes."""
    # each piece of text, the offset in source where it starts, and whether it replaces
    # markup, all of whose characters take the line where the markup starts
    pieces = []
    pos = 0
    for match in MARKUP.finditer(source):
        pieces.append((source[pos : match.start()], pos, False))
        pieces.append((_markup_text(match), match.start(), True))
        pos = match.end()
    pieces.append((source[pos:], pos, False))

    space = True
    for piece, offset, replaced in pieces:
        for i, char in enumerate(piece):
            at = offset if replaced else offset + i
            if char.isspace():
                if not space:
                    yield " ", at
                space = True
                continue
            space = False
            for folded in char.translate(SAME).casefold():
                yield folded, at


def searchable_text(source):
    """The text of source as the search reads it."""
    return "".join(char for char, _ in _folded(source))


def searchable(source):
    """The text of source as the search reads it, and the line of source of each of its
    characters."""
    lines = []
    line = 1
    for char in source:
        lines.append(line)
        line += char == "\n"
    folded = list(_folded(source))
    return "".join(char for char, _ in folded), [lines[at] for _, at in folded]


def conf_strings(source, name="spec_retired_phrases"):
    """Each string of source, the Python of conf.py, as searchable_text() reads it, with
    the line where the string starts, in the order of the strings. Each literal part of
    an f-string is a string of its own. The strings of a simple statement that names
    name, which hold the retired phrases themselves, are left out."""
    tree = ast.parse(source)
    skipped = set()
    # the line where each literal part of an f-string starts: the line of the outermost
    # f-string
    starts = {}
    for node in ast.walk(tree):
        # a compound statement, such as an if, has a body of statements
        if (
            isinstance(node, ast.stmt)
            and not hasattr(node, "body")
            and any(isinstance(n, ast.Name) and n.id == name for n in ast.walk(node))
        ):
            skipped.update(id(n) for n in ast.walk(node))
        elif isinstance(node, ast.JoinedStr):
            for part in ast.walk(node):
                starts.setdefault(id(part), (node.lineno, node.col_offset))
    found = []
    for node in ast.walk(tree):
        if (
            isinstance(node, ast.Constant)
            and isinstance(node.value, str)
            and id(node) not in skipped
        ):
            line, column = starts.get(id(node), (node.lineno, node.col_offset))
            found.append(((line, column), searchable_text(node.value), line))
    return [(text, line) for _, text, line in sorted(found, key=lambda f: f[0])]


def check(app, env):
    entries = app.config.spec_retired_phrases
    # each document's path relative to src/, the location of a line of it, and its
    # searchable pieces of text, each with a function that gives the line of an offset
    # in the piece
    documents = {}
    for docname in sorted(env.found_docs):
        path = env.doc2path(docname)
        with open(path, encoding="utf-8") as f:
            text, lines = searchable(f.read())
            documents[docname] = (
                os.path.relpath(path, app.srcdir),
                lambda line, d=docname: (d, line),
                [(text, lines.__getitem__)],
            )
    conf = os.path.join(app.confdir, "conf.py") if app.confdir else None
    if conf and os.path.exists(conf):
        with open(conf, encoding="utf-8") as f:
            documents[conf] = (
                os.path.relpath(conf, app.srcdir),
                lambda line: f"{conf}:{line}",
                [
                    (text, lambda _, line=line: line)
                    for text, line in conf_strings(f.read())
                ],
            )
    for entry in entries:
        phrase = normalize(entry["phrase"])
        allow = set(entry.get("allow", []))
        used = set()
        for relpath, location, pieces in documents.values():
            at = next(
                (
                    line_of(text.find(phrase))
                    for text, line_of in pieces
                    if phrase in text
                ),
                None,
            )
            if at is None:
                continue
            used.add(relpath)
            if relpath in allow:
                continue
            LOGGER.warning(
                f"retired phrase {entry['phrase']!r}: use {entry['use']!r} ({entry['since']})",
                location=location(at),
                type="spec",
                subtype="retired",
            )
        for relpath in sorted(allow - used):
            LOGGER.warning(
                f"conf.py: spec_retired_phrases allows {entry['phrase']!r} in {relpath}, which does not "
                "use it: remove it from allow",
                type="spec",
                subtype="retired",
            )


def setup(app):
    app.add_config_value("spec_retired_phrases", [], "env")
    app.connect("env-check-consistency", check)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
