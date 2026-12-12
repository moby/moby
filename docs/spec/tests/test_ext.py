"""Tests of the parts of the configuration and of the extensions in src/ext that need no
build."""

import re
import sys
import tomllib
import unittest
from pathlib import Path
from typing import ClassVar

SRC = Path(__file__).resolve().parents[1] / "src"
sys.path.insert(0, str(SRC / "ext"))

import md_needs
from docutils import nodes


class UnsafeNodes(unittest.TestCase):
    """The HTML output would carry raw content, and a link whose scheme is not https,
    as they are."""

    def problems(self, source):
        from docutils.core import publish_doctree

        doctree = publish_doctree(source, settings_overrides={"report_level": 5})
        return [problem for _, problem in md_needs.unsafe_nodes(doctree)]

    def test_raw(self):
        self.assertEqual(
            self.problems(".. raw:: html\n\n    <script>alert(1)</script>\n"),
            ["raw content is not allowed: the HTML output would carry it as it is"],
        )
        # a role based on the raw role
        self.assertEqual(
            len(
                self.problems(
                    ".. role:: html(raw)\n    :format: html\n\nA :html:`<b>x</b>`.\n"
                )
            ),
            1,
        )

    def test_schemes(self):
        source = (
            "`a <javascript:alert(1)>`__, `b <JavaScript:x>`__, `c <http://example.com>`__, "
            "`d <https://example.com>`__, `e <HTTPS://example.com>`__, `f <../x.rst>`__, "
            "`g <#anchor>`__ and h@example.com.\n"
        )
        self.assertEqual(
            self.problems(source),
            [
                f"only https links are allowed: the HTML output would carry the link to {uri!r} as it is"
                for uri in (
                    "javascript:alert(1)",
                    "JavaScript:x",
                    "http://example.com",
                    "mailto:h@example.com",
                )
            ],
        )


class ExternalLinks(unittest.TestCase):
    URIS: ClassVar[list] = [
        "../../../../api/openapi.yaml",
        "../conf.py",
        "x.rst",
        "https://example.com/a",
        "#anchor",
        "/abs",
    ]

    def rewrite(self, builder):
        from types import SimpleNamespace

        para = nodes.paragraph()
        for uri in self.URIS:
            para += nodes.reference("", "link", refuri=uri)
        para += nodes.reference("", "README", refuri="../README.html", internal=True)
        config = SimpleNamespace(
            spec_md_source="docs/spec/src", spec_md_output="docs/spec"
        )
        md_needs.rewrite_external_links(
            SimpleNamespace(builder=SimpleNamespace(name=builder), config=config),
            para,
            "network/x",
        )
        return [r["refuri"] for r in para.findall(nodes.reference)]

    def test_html_links_to_github(self):
        self.assertEqual(
            self.rewrite("html"),
            [
                md_needs.GITHUB + "api/openapi.yaml",
                md_needs.GITHUB + "docs/spec/src/conf.py",
                md_needs.GITHUB + "docs/spec/src/network/x.rst",
                "https://example.com/a",
                "#anchor",
                "/abs",
                "../README.html",
            ],
        )

    def test_markdown_links_from_the_generated_file(self):
        # network/x.md is docs/spec/network/x.md
        self.assertEqual(
            self.rewrite("markdown"),
            [
                "../../../api/openapi.yaml",
                "../src/conf.py",
                "../src/network/x.rst",
                "https://example.com/a",
                "#anchor",
                "/abs",
                "../README.html",
            ],
        )


class EscapeText(unittest.TestCase):
    def test_character_reference(self):
        escape = md_needs._escape_text(lambda text: text)
        self.assertEqual(escape("a &amp; b &#38; c & d"), "a \\&amp; b \\&#38; c & d")


class LiteralFence(unittest.TestCase):
    def test_fence(self):
        cases = {
            "x": ("`", ""),
            ":ref:`x` y": ("``", ""),
            "`x`": ("``", " "),
            "a``b": ("```", ""),
        }
        for text, want in cases.items():
            with self.subTest(text=text):
                self.assertEqual(
                    md_needs._literal_fence(nodes.literal(text=text)), want
                )


class GeneratedMarkdown(unittest.TestCase):
    def test_makefile_finds_the_header(self):
        """The Makefile's MD_HERE, which lists the Markdown files that make md
        generated, matches the first line that md_needs writes, and not the first line
        of a hand-written file."""
        makefile = (SRC.parent / "Makefile").read_text(encoding="utf-8")
        here = re.search(
            r"^MD_HERE := .*?awk \"FNR == 1 && /(.+?)/ \{",
            makefile,
            re.MULTILINE | re.DOTALL,
        )
        self.assertIsNotNone(here)
        pattern = here[1].replace("\\/", "/")
        self.assertRegex(
            md_needs.HEADER.format(source="src/network/x.rst", command="make md"),
            pattern,
        )
        self.assertNotRegex("# A hand-written file", pattern)


class Lint(unittest.TestCase):
    def test_target_version(self):
        """ruff lints for the Python of the toolchain image."""
        with open(SRC.parent / "pyproject.toml", "rb") as f:
            target = tomllib.load(f)["tool"]["ruff"]["target-version"]
        dockerfile = (SRC.parent / "Dockerfile").read_text(encoding="utf-8")
        version = re.search(
            r"^ARG PYTHON_VERSION=(\d+)\.(\d+)$", dockerfile, re.MULTILINE
        )
        self.assertIsNotNone(version)
        self.assertEqual(target, f"py{version[1]}{version[2]}")


if __name__ == "__main__":
    unittest.main()
