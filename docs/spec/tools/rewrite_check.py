"""List what a change to the spec sources rewrote, for the review checks of a rewrite.

  rewrite_check.py clauses [--head REV] [--intents FILE] BASE OUT
  rewrite_check.py sentences [--head REV] BASE OUT
  rewrite_check.py sentences [--head REV] --all FILE... OUT

It compares the reStructuredText sources of the specs (the src directory beside this
script's directory) at the commit BASE with the working tree, or with the commit REV
when --head is given. It runs git in the repository that holds this script, whatever the
current directory. The sources are split into blocks. Each block has a key:

- an item is a block, keyed by its ID;
- a directive without an ID, such as a note, is a block keyed
  "directive:<name>:<section>";
- the text between items is a block keyed by its section, "text:<section>", or
  "text:top" before the first heading.

A section is named by its label, the ".. _label:" line above its title, so that a
section keeps its blocks when its title changes. A section without a label is named by
its title. The block of a section's text starts at its label, or at its overline when it
has no label.

A block other than an item belongs to its file: blocks with the same key in different
files are different blocks. Each entry of the output names the file that holds the
block, as a path from the top of the repository.

"clauses" writes to OUT a JSON list of the blocks that the change altered, each with its
file, its key, its text before and after, and its intent. INTENTS is a JSON object that
maps "FILE#KEY" or a bare KEY (for that key in every file) to what the change meant to
do to that block; a block that it does not name gets the intent "wording only". A
reviewer compares each pair clause by clause.

"sentences" writes to OUT a JSON list of the blocks that hold a paragraph that the
change edited: a paragraph, list entry or item title that the same file at BASE does not
have. Each entry has the file, the key, every sentence of each edited paragraph, and the
whole text of the block. A reviewer checks the sentences against the writing rules. With
--all, it lists every sentence of each named file instead, for a check of whole
documents. A FILE is a path from the top of the repository; INTENTS and OUT are paths
from the current directory.

Each command prints one line for each block or sentence that it lists.
"""

import argparse
import json
import os
import re
import subprocess
import sys

#: The directory of the specs, which holds the sources in src.
SPEC = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

DIRECTIVE = re.compile(r"^\.\. ([a-z-]+):: ?(.*)$")
ID_OPTION = re.compile(r"\s+:id:\s*(\S+)")
LIST_MARK = re.compile(r"^(?:[-*+]|#\.|\d+\.) ")
FIELD = re.compile(r":[a-z_-]+:(\s|$)")
SENTENCE_END = re.compile(r"(?<=[.?!])\s+(?=[A-Z:`*(])")
ROLE = re.compile(r":[a-z-]+:`[^`]*`")
LABEL = re.compile(r"^\.\. _([^:`]+):\s*$")
UNDERLINE = set("=-~^*#")


class Error(Exception):
    pass


def git(*args):
    r = subprocess.run(["git", *args], capture_output=True, text=True, check=False)
    if r.returncode != 0:
        raise Error(f"git {' '.join(args)}: {r.stderr.strip()}")
    return r.stdout


def repo_paths():
    """The top of the repository, and the path of the spec sources from there."""
    top = git("-C", SPEC, "rev-parse", "--show-toplevel").strip()
    src = os.path.relpath(
        os.path.realpath(os.path.join(SPEC, "src")), os.path.realpath(top)
    )
    return top, src.replace(os.sep, "/")


def read(top, rev, paths):
    """The texts of paths, from the top of the repository, at rev or in the working tree
    for None."""
    out = {}
    for path in paths:
        if rev is None:
            try:
                with open(os.path.join(top, path), encoding="utf-8") as f:
                    out[path] = f.read()
            except OSError as e:
                raise Error(f"{path}: {e.strerror}") from None
        else:
            out[path] = git("-C", top, "show", f"{rev}:{path}")
    return out


def sources(top, src, rev):
    """The paths and texts of the .rst files under src at rev, or in the working tree
    for None."""
    if rev is None:
        names = []
        for root, _, files in os.walk(os.path.join(top, src)):
            names += [
                os.path.relpath(os.path.join(root, n), top).replace(os.sep, "/")
                for n in files
                if n.endswith(".rst")
            ]
    else:
        names = [
            n
            for n in git(
                "-C",
                top,
                "ls-tree",
                "-r",
                "-z",
                "--full-name",
                "--name-only",
                rev,
                "--",
                src,
            ).split("\0")
            if n.endswith(".rst")
        ]
    if not names:
        raise Error(f"no .rst files in {src} at {rev or 'the working tree'}")
    return read(top, rev, sorted(names))


def is_heading(lines, i):
    """Whether lines[i] is a section title: an underline starts in the first column
    below it. A title is in the first column too, or has an overline. A title cannot be
    inside a directive, where two cells of a list table, "-" over "-", would read as
    one."""
    line = lines[i].strip()
    if not line or i + 1 >= len(lines) or lines[i + 1][:1] in ("", " ", "\t"):
        return False
    under = lines[i + 1].strip()
    if not (set(under) <= UNDERLINE and len(under) >= len(line)):
        return False
    return lines[i][:1] not in (" ", "\t") or (
        i > 0 and lines[i - 1].strip() == under and lines[i - 1][:1] != " "
    )


def section_starts(lines):
    """The first line of each section's header, mapped to the section's name: its label,
    or its title when it has none. The header is the section's labels, overline and
    title."""
    out = {}
    for i in range(len(lines)):
        if not is_heading(lines, i):
            continue
        start, name = i, lines[i].strip()
        if (
            i > 0
            and lines[i - 1].strip()
            and lines[i - 1].strip() == lines[i + 1].strip()
        ):
            start = i - 1
        label = None
        j = start - 1
        while j >= 0 and (not lines[j].strip() or LABEL.match(lines[j])):
            m = LABEL.match(lines[j])
            if m:
                # the label closest to the title names the section
                label, start = label or m.group(1), j
            j -= 1
        name = label or name
        out[start] = name
    return out


def blocks(text):
    """The blocks of text, in order: (key, title, lines). An item's block runs from its
    directive to the next unindented line. Its key is its ID and its title the
    directive's argument."""
    out, key, title, buf, section = [], None, "", [], "top"
    lines = text.split("\n")
    starts = section_starts(lines)

    def flush():
        if buf:
            out.append((key or f"text:{section}", title, buf[:]))

    for i, line in enumerate(lines):
        m = DIRECTIVE.match(line)
        heading = i in starts
        if m or heading or (key and line[:1] not in ("", " ", "\t")):
            flush()
            buf = []
            if m:
                key, title = None, m.group(2)
                for option in lines[i + 1 : i + 30]:
                    mm = ID_OPTION.match(option)
                    if mm:
                        key = mm.group(1)
                        break
                    if not option.strip():
                        break
                if key is None:
                    key = f"directive:{m.group(1)}:{section}"
            elif heading:
                section, key, title = starts[i], None, ""
            else:
                key, title = None, ""
        buf.append(line)
    flush()
    return out


def is_item(key):
    return not key.startswith(("text:", "directive:"))


def paragraphs(lines, title):
    """The paragraphs of a block: its title, then each paragraph, list entry, section
    title and title of a nested item, on one line each. Directive options, with the
    lines of a value that wraps, and other directives are left out. A line of
    punctuation only, such as a title's underline or an empty table cell, ends a
    paragraph."""
    paras, cur = [], []
    # the indent of the option whose value may go on, on the lines indented deeper
    option = None
    lines = [*lines, ""]
    for i, line in enumerate(lines):
        s = line.strip()
        indent = len(line) - len(line.lstrip())
        if option is not None and s and indent > option:
            continue
        option = None
        # the title of an item nested in the block, such as a rationale in a rationale
        m = DIRECTIVE.match(s)
        if m and indent and m.group(2) and ID_OPTION.match(lines[i + 1]):
            if cur:
                paras.append(" ".join(cur))
                cur = []
            paras.append(m.group(2))
            continue
        if s and set(s) <= UNDERLINE:
            if cur:
                paras.append(" ".join(cur))
                cur = []
        elif not s or LIST_MARK.match(s):
            if cur:
                paras.append(" ".join(cur))
                cur = []
            # the markers of a nested list, such as the cells of a list-table row
            while LIST_MARK.match(s):
                s = LIST_MARK.sub("", s, count=1)
            if s:
                cur.append(s)
        elif FIELD.match(s):
            option = indent
        elif s.startswith(".. "):
            continue
        else:
            cur.append(s)
    out = [norm(title)] if title else []
    return out + [norm(p) for p in paras]


def split_sentences(paragraph):
    return [x for x in SENTENCE_END.split(paragraph) if x]


def sentences(lines, title):
    """The sentences of a block: its title, then the sentences of each paragraph and
    list entry."""
    return [s for p in paragraphs(lines, title) for s in split_sentences(p)]


def norm(s):
    return re.sub(r"\s+", " ", s).strip()


def words(s):
    """The number of words of s, counting each role such as :api-op:`GET /networks` as
    one."""
    return len(ROLE.sub("X", s).split())


def block_index(files):
    """The text of each block, by (file, key). An item is listed under its ID alone,
    with the file that holds it: an item that moves to another file is the same
    block."""
    out, where = {}, {}
    for path, text in files.items():
        for key, _, lines in blocks(text):
            k = (None, key) if is_item(key) else (path, key)
            out.setdefault(k, []).append("\n".join(lines).strip())
            where.setdefault(k, path)
    return {k: "\n\n".join(v) for k, v in out.items()}, where


def changed_blocks(base, head, intents):
    (old, old_where), (new, new_where) = block_index(base), block_index(head)
    res = []
    for k in sorted(set(old) | set(new), key=lambda k: (k[0] or "", k[1])):
        if old.get(k) == new.get(k):
            continue
        path = new_where.get(k) or old_where.get(k)
        res.append(
            {
                "file": path,
                "key": k[1],
                "before": old.get(k, ""),
                "after": new.get(k, ""),
                "intent": intents.get(
                    f"{path}#{k[1]}", intents.get(k[1], "wording only")
                ),
            }
        )
    return res


def edited_sentences(base, head):
    """The blocks of head that hold a paragraph that the same file in base does not
    have, with every sentence of those paragraphs."""
    out = []
    for path, text in sorted(head.items()):
        old = {
            p
            for _, title, lines in blocks(base.get(path, ""))
            for p in paragraphs(lines, title)
        }
        for key, title, lines in blocks(text):
            edited = [
                s
                for p in paragraphs(lines, title)
                if p not in old
                for s in split_sentences(p)
            ]
            if edited:
                out.append(
                    {
                        "file": path,
                        "key": key,
                        "sentences": edited,
                        "text": "\n".join(lines).strip(),
                    }
                )
    return out


def all_sentences(files):
    """Every block of files, with all of its sentences."""
    return [
        {"file": path, "key": key, "sentences": s, "text": "\n".join(lines).strip()}
        for path, text in files.items()
        for key, title, lines in blocks(text)
        for s in [sentences(lines, title)]
        if s
    ]


def repo_path(top, path):
    """path, a path from the top of the repository or an absolute path, from the top."""
    full = os.path.realpath(os.path.join(top, path))
    rel = os.path.relpath(full, os.path.realpath(top))
    if rel.startswith(".."):
        raise Error(f"{path}: not in the repository")
    return rel.replace(os.sep, "/")


def main(argv=None):
    p = argparse.ArgumentParser(
        description=__doc__.split("\n\n")[0],
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    sub = p.add_subparsers(dest="command", required=True)
    for name in ("clauses", "sentences"):
        s = sub.add_parser(name)
        s.add_argument(
            "--head", help="the commit to compare with BASE (default: the working tree)"
        )
        if name == "clauses":
            s.add_argument(
                "--intents", help="JSON object: block key -> what the change meant"
            )
            s.add_argument("base", metavar="BASE")
            s.add_argument("out", metavar="OUT")
        else:
            s.add_argument(
                "--all",
                action="store_true",
                help="list every sentence of the files named before OUT, instead of comparing with BASE",
            )
            s.add_argument("args", nargs="+", metavar="BASE | FILE...")
            s.add_argument("out", metavar="OUT")
    args = p.parse_args(argv)
    try:
        top, src = repo_paths()
        if args.command == "clauses":
            intents = {}
            if args.intents:
                with open(args.intents, encoding="utf-8") as f:
                    intents = json.load(f)
            res = changed_blocks(
                sources(top, src, args.base), sources(top, src, args.head), intents
            )
            for r in res:
                print(r["file"], r["key"], len(r["before"]), len(r["after"]))
        else:
            if args.all:
                res = all_sentences(
                    read(top, args.head, [repo_path(top, f) for f in args.args])
                )
            elif len(args.args) == 1:
                res = edited_sentences(
                    sources(top, src, args.args[0]), sources(top, src, args.head)
                )
            else:
                p.error("sentences takes one BASE, or --all and one or more FILEs")
            for r in res:
                for s in r["sentences"]:
                    print(f"{words(s):3d} {r['file']} {r['key']}: {s[:120]}")
    except Error as e:
        print(f"rewrite_check.py: {e}", file=sys.stderr)
        return 1
    with open(args.out, "w", encoding="utf-8") as f:
        json.dump(res, f, indent=1, ensure_ascii=False)
    return 0


if __name__ == "__main__":
    sys.exit(main())
