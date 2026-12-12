"""Build the fixture project with the specs' configuration and extensions, and check
what the Markdown builder renders: what GitHub would otherwise misread.
"""

import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

SPEC = Path(__file__).resolve().parents[1]
FIXTURE = Path(__file__).resolve().parent / "fixture"
#: The golden Markdown files of the fixture, which make golden writes, and their
#: documents: markdown.rst, and the document that its links reach.
GOLDEN = Path(__file__).resolve().parent / "golden"
GOLDEN_DOCS = ("network/markdown", "network/companion")

MARKDOWN = ""
#: The built Markdown of GOLDEN_DOCS.
BUILT_GOLDEN = {}
#: The other generated Markdown files, by docname.
GENERATED = {}
#: The warnings of the Markdown build.
MARKDOWN_WARNINGS = []


def _build(tmp, builder):
    src = tmp / "src"
    if not src.exists():
        shutil.copytree(
            SPEC / "src" / "ext",
            src / "ext",
            ignore=shutil.ignore_patterns("__pycache__"),
        )
        shutil.copy(SPEC / "src" / "conf.py", src)
        shutil.copytree(FIXTURE, src, dirs_exist_ok=True)
    out = tmp / builder
    r = subprocess.run(
        [
            sys.executable,
            "-m",
            "sphinx",
            "-E",
            "-q",
            "--keep-going",
            "-b",
            builder,
            # the fixture's own root document, whatever the configuration names
            "-D",
            "root_doc=README",
            # the paths and the command of the golden files
            "-D",
            "spec_md_source=docs/spec/tests/fixture",
            "-D",
            "spec_md_output=docs/spec/tests/golden",
            "-D",
            "spec_md_command=make golden",
            str(src),
            str(out),
        ],
        capture_output=True,
        text=True,
        check=False,
    )
    if r.returncode != 0:
        raise RuntimeError(f"sphinx-build -b {builder} failed:\n{r.stderr[-3000:]}")
    return out, r.stderr


def setUpModule():
    global MARKDOWN
    with tempfile.TemporaryDirectory() as d:
        out, stderr = _build(Path(d), "markdown")
        MARKDOWN_WARNINGS.extend(
            re.split(r"\n(?=\S)", stderr.strip()) if stderr.strip() else []
        )
        MARKDOWN = (out / "network" / "markdown.md").read_text(encoding="utf-8")
        for docname in GOLDEN_DOCS:
            BUILT_GOLDEN[docname] = (out / f"{docname}.md").read_text(encoding="utf-8")
        GENERATED["README"] = (out / "README.md").read_text(encoding="utf-8")


class Markdown(unittest.TestCase):
    def test_no_warnings(self):
        self.assertEqual(MARKDOWN_WARNINGS, [])

    def test_angle_brackets_are_escaped(self):
        self.assertIn("named eth\\<N> in text", MARKDOWN)
        self.assertIn("## The interface eth\\<N> in a title", MARKDOWN)
        self.assertIn(
            "**Requirement TEST_OUTER**: An interface is named eth\\<N>", MARKDOWN
        )

    def test_angle_brackets_in_code_are_not_escaped(self):
        self.assertIn("`eth<N>` in code", MARKDOWN)
        self.assertIn("ip link set eth<N> up", MARKDOWN)

    def test_comments_are_left_out(self):
        # as in the HTML: a comment that holds "-->" would end early
        self.assertNotIn("This comment holds", MARKDOWN)
        self.assertNotIn("ended", MARKDOWN)

    def test_code_that_holds_a_backquote(self):
        self.assertIn("A role in code: ``:ref:`x` and y``, and", MARKDOWN)
        self.assertIn("`` `x` and y ``.", MARKDOWN)

    def test_links_to_the_repository(self):
        # the Markdown file is one directory above its source
        self.assertIn("](../../../../../api/openapi.yaml)", MARKDOWN)

    def test_lines_do_not_start_blocks(self):
        self.assertIn("\n\\>=1280 bytes", MARKDOWN)
        self.assertIn("`echo 1 > /proc/x`", MARKDOWN)
        self.assertIn("\n\\- y + z.", MARKDOWN)
        self.assertIn("\n403. A count is:\n1\\. Not a list", MARKDOWN)
        self.assertIn(
            "\n\\+ that starts with a plus, or\n1\\) with a number.", MARKDOWN
        )
        # a setext underline, a fence and a list that starts at 01
        self.assertIn(
            "\n\\-\nhere, and\n\\==\nthere, and\n\\~~~\ncode, and\n01\\. Not a list.",
            MARKDOWN,
        )
        # the first line of a paragraph
        for start in (
            "\\>=1280 bytes",
            "\\# of retries",
            "2\\) A second",
            "- 4789\\. A list item",
        ):
            with self.subTest(start=start):
                self.assertIn("\n\n" + start, MARKDOWN)

    def test_table_cells_keep_their_text(self):
        self.assertIn("29.10", MARKDOWN)
        self.assertIn("29.0", MARKDOWN)

    def test_links_to_other_documents(self):
        self.assertIn("[Markdown links](companion.md)", MARKDOWN)

    def test_table_cells_are_one_line(self):
        self.assertIn("Either one or the other", MARKDOWN)

    def test_contents_link_the_label(self):
        # the title's id, markdown-cells-and-anchors, starts like a label of the
        # document
        self.assertIn("(network/markdown.md#markdown-cells)", GENERATED["README"])

    def test_item_lines(self):
        # the heading names the type by its title, and the fields follow
        self.assertIn(
            "**Requirement TEST_OUTER**: An interface is named eth\\<N>\n\n*Tags:* fixture\n",
            MARKDOWN,
        )
        self.assertIn("*End of requirement TEST_OUTER*", MARKDOWN)

    def test_html_is_kept(self):
        # the header follows Go's convention for generated files: "Code generated ... DO
        # NOT EDIT."
        first = MARKDOWN.split("\n", 1)[0]
        self.assertEqual(
            first,
            '<!-- Code generated from tests/fixture/network/markdown.rst by "make golden". DO NOT EDIT. -->',
        )
        self.assertIn('<a id="TEST_OUTER"></a>', MARKDOWN)

    def test_table_cell_pipes_are_escaped(self):
        row = next(line for line in MARKDOWN.splitlines() if "Either" in line)
        self.assertEqual(row.count("|") - row.count("\\|"), 3, row)

    def test_item_ends_before_the_prose_that_follows(self):
        # the closing line of each item comes after its body and before the section's
        # next paragraph
        outer = MARKDOWN.index("**Requirement TEST_OUTER**")
        inner_end = MARKDOWN.index("*End of requirement TEST_INNER*")
        outer_end = MARKDOWN.index("*End of requirement TEST_OUTER*")
        prose = MARKDOWN.index("A role in code:")
        self.assertLess(outer, MARKDOWN.index("The outer requirement holds another."))
        self.assertLess(MARKDOWN.index("The inner requirement."), inner_end)
        self.assertLess(inner_end, outer_end)
        self.assertLess(outer_end, prose)

    def test_nested_need_is_rendered(self):
        self.assertIn("**Requirement TEST_INNER**", MARKDOWN)
        self.assertNotIn("<svg", MARKDOWN)
        self.assertNotIn("<table", MARKDOWN)


class Golden(unittest.TestCase):
    """The Markdown of GOLDEN_DOCS matches the files in tests/golden, which make golden
    writes, so that a reviewer can read them as GitHub renders them."""

    def test_matches(self):
        for docname in GOLDEN_DOCS:
            with self.subTest(docname=docname):
                path = GOLDEN / f"{docname}.md"
                self.assertEqual(
                    BUILT_GOLDEN[docname],
                    path.read_text(encoding="utf-8"),
                    f"{path}: run make golden",
                )

    def test_links_resolve(self):
        # Where GitHub shows a golden file, each relative link reaches a file of the
        # repository, and a link to a golden file reaches an anchor of it.
        link = re.compile(r"\]\(([^)\s]+)\)")
        for docname in GOLDEN_DOCS:
            path = GOLDEN / f"{docname}.md"
            for target in link.findall(path.read_text(encoding="utf-8")):
                if re.match(r"[A-Za-z][A-Za-z0-9+.-]*:", target):
                    continue
                with self.subTest(docname=docname, target=target):
                    file, _, anchor = target.partition("#")
                    resolved = (path.parent / file).resolve() if file else path
                    self.assertTrue(resolved.is_file(), f"{target} reaches no file")
                    if anchor and resolved.is_relative_to(GOLDEN):
                        self.assertIn(
                            f'id="{anchor}"', resolved.read_text(encoding="utf-8")
                        )


def write_golden():
    """Write the Markdown of GOLDEN_DOCS into tests/golden."""
    with tempfile.TemporaryDirectory() as d:
        out, _ = _build(Path(d), "markdown")
        for docname in GOLDEN_DOCS:
            path = GOLDEN / f"{docname}.md"
            path.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(out / f"{docname}.md", path)


if __name__ == "__main__":
    if sys.argv[1:] == ["--golden"]:
        write_golden()
    else:
        unittest.main()
