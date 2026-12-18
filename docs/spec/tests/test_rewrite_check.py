"""Tests of tools/rewrite_check.py: how it splits the sources into blocks and sentences,
and which blocks and sentences it lists for a change, against a commit and against the
working tree."""

import contextlib
import io
import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
import rewrite_check as rc

BASE = """\
==========
 Thing
==========

Intro text. It has two sentences.

.. expectation:: A thing is created
   :id: X-CREATE
   :category: contract

   A request creates the thing. The thing is listed.

.. expectation:: A thing is deleted
   :id: X-DELETE
   :category: contract

   - A request deletes the thing.
   - The thing is not listed.
"""


class Blocks(unittest.TestCase):
    def test_keys(self):
        keys = [k for k, _, _ in rc.blocks(BASE)]
        # the overline starts the section's block: no block is left before it
        self.assertEqual(keys, ["text:Thing", "X-CREATE", "X-DELETE"])

    def test_section_named_by_label(self):
        text = (
            "Intro.\n\n.. _x-first:\n\n*******\n First\n*******\n\nOne.\n\n"
            ".. _x-old:\n.. _x-second:\n\nSecond\n======\n\n.. note::\n\n   A note.\n"
        )
        b = rc.blocks(text)
        self.assertEqual(
            [k for k, _, _ in b],
            ["text:top", "text:x-first", "text:x-second", "directive:note:x-second"],
        )
        # the label and the overline are in the block of their section
        self.assertEqual(b[0][2], ["Intro.", ""])
        self.assertEqual(b[1][2][:3], [".. _x-first:", "", "*******"])

    def test_directive_without_id(self):
        keys = [k for k, _, _ in rc.blocks("Head\n====\n\n.. note::\n\n   A note.\n")]
        self.assertEqual(keys, ["text:Head", "directive:note:Head"])

    def test_empty_table_cells_are_not_a_heading(self):
        text = (
            ".. expectation:: A table\n   :id: X-TABLE\n\n   .. list-table::\n\n"
            "      - - a\n        -\n      - - b\n        -\n        -\n      - - c\n        - d\n\nAfter.\n"
        )
        self.assertEqual([k for k, _, _ in rc.blocks(text)], ["X-TABLE", "text:top"])

    def test_sentences(self):
        b = {k: (t, lines) for k, t, lines in rc.blocks(BASE)}
        self.assertEqual(
            rc.sentences(b["X-CREATE"][1], b["X-CREATE"][0]),
            [
                "A thing is created",
                "A request creates the thing.",
                "The thing is listed.",
            ],
        )
        self.assertEqual(
            rc.sentences(b["X-DELETE"][1], b["X-DELETE"][0]),
            [
                "A thing is deleted",
                "A request deletes the thing.",
                "The thing is not listed.",
            ],
        )

    def test_list_table_options_and_cells(self):
        text = (
            "Head\n====\n\n.. list-table:: Documents\n   :header-rows: 1\n\n"
            "   - - Document\n     - Scope\n   - - :doc:`principles`\n     - The principles.\n"
        )
        b = {k: (t, lines) for k, t, lines in rc.blocks(text)}
        key = "directive:list-table:Head"
        self.assertEqual(
            rc.sentences(b[key][1], b[key][0]),
            ["Documents", "Document", "Scope", ":doc:`principles`", "The principles."],
        )

    def test_wrapped_option_value(self):
        text = (
            ".. expectation:: An observed_from that wraps\n   :id: X-WRAPPED\n"
            "   :observed_from: underlay → task or\n      ctr\n   :depends_on: none\n\n   The text.\n"
        )
        b = {k: (t, lines) for k, t, lines in rc.blocks(text)}
        self.assertEqual(
            rc.sentences(b["X-WRAPPED"][1], b["X-WRAPPED"][0]),
            ["An observed_from that wraps", "The text."],
        )

    def test_words_counts_a_role_once(self):
        self.assertEqual(rc.words("A :api-op:`GET /networks` request responds."), 4)


X = "docs/spec/src/x.rst"
Y = "docs/spec/src/y.rst"


class NestedItems(unittest.TestCase):
    TEXT = (
        ".. rationale:: An outer title\n    :id: RAT-OUTER\n\n    The outer text.\n\n"
        "    .. rationale:: {}\n        :id: RAT-INNER\n\n        The inner text.\n"
    )

    def test_the_title_of_a_nested_item(self):
        base = {"a.rst": self.TEXT.format("An inner title")}
        head = {"a.rst": self.TEXT.format("A new inner title")}
        [edited] = rc.edited_sentences(base, head)
        self.assertEqual(edited["sentences"], ["A new inner title"])
        [block] = rc.blocks(head["a.rst"])
        self.assertIn("A new inner title", rc.sentences(block[2], block[1]))


class Changes(unittest.TestCase):
    """The tool on a repository of its own, run from a directory outside it: it finds
    the sources from where the specs are, not from the current directory."""

    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.repo = os.path.join(self.tmp.name, "repo")
        os.makedirs(os.path.join(self.repo, "docs/spec/src"))
        spec, rc.SPEC = rc.SPEC, os.path.join(self.repo, "docs/spec")
        self.addCleanup(setattr, rc, "SPEC", spec)
        self.cwd = os.getcwd()
        self.addCleanup(os.chdir, self.cwd)
        os.chdir(self.tmp.name)
        self.git("init", "-q")
        self.git("config", "user.name", "t")
        self.git("config", "user.email", "t@example.com")
        self.git("config", "commit.gpgsign", "false")
        self.write(BASE)
        self.git("add", ".")
        self.git("commit", "-q", "-m", "base")

    def git(self, *args):
        subprocess.run(["git", "-C", self.repo, *args], check=True, capture_output=True)

    def write(self, text, path=X):
        Path(self.repo, path).write_text(text, encoding="utf-8")

    def run_tool(self, *args, status=0):
        out = os.path.join(self.tmp.name, "out.json")
        with (
            contextlib.redirect_stdout(io.StringIO()),
            contextlib.redirect_stderr(io.StringIO()),
        ):
            self.assertEqual(rc.main([*args, out]), status)
        return (
            json.loads(Path(out).read_text(encoding="utf-8")) if status == 0 else None
        )

    def test_unchanged(self):
        self.assertEqual(self.run_tool("clauses", "HEAD"), [])
        self.assertEqual(self.run_tool("sentences", "HEAD"), [])

    def test_from_a_subdirectory(self):
        os.chdir(os.path.join(self.repo, "docs/spec"))
        self.write(BASE.replace("The thing is listed.", "GET lists the thing."))
        self.assertEqual(
            [r["key"] for r in self.run_tool("clauses", "HEAD")], ["X-CREATE"]
        )
        self.assertEqual(
            [r["key"] for r in self.run_tool("sentences", "HEAD")], ["X-CREATE"]
        )

    def test_no_sources(self):
        self.git("rm", "-q", X)
        self.git("commit", "-q", "-m", "none")
        self.run_tool("clauses", "HEAD", status=1)
        self.run_tool("sentences", "--head", "HEAD", "HEAD~1", status=1)

    def test_working_tree(self):
        self.write(BASE.replace("The thing is listed.", "GET lists the thing."))
        res = self.run_tool("clauses", "HEAD")
        self.assertEqual([(r["file"], r["key"]) for r in res], [(X, "X-CREATE")])
        self.assertIn("The thing is listed.", res[0]["before"])
        self.assertIn("GET lists the thing.", res[0]["after"])
        self.assertEqual(res[0]["intent"], "wording only")
        res = self.run_tool("sentences", "HEAD")
        # every sentence of the edited paragraph, the unchanged one too
        self.assertEqual(
            [(r["file"], r["key"], r["sentences"]) for r in res],
            [(X, "X-CREATE", ["A request creates the thing.", "GET lists the thing."])],
        )
        self.assertIn("A request creates the thing.", res[0]["text"])

    def test_head_commit_and_intents(self):
        self.write(BASE.replace("   - The thing is not listed.\n", ""))
        self.git("commit", "-q", "-a", "-m", "drop")
        self.write(BASE)  # the working tree is ignored with --head
        intents = os.path.join(self.tmp.name, "intents.json")
        Path(intents).write_text(
            json.dumps({"X-DELETE": "drop the listing claim"}), encoding="utf-8"
        )
        res = self.run_tool("clauses", "--head", "HEAD", "--intents", intents, "HEAD~1")
        self.assertEqual(
            [(r["key"], r["intent"]) for r in res],
            [("X-DELETE", "drop the listing claim")],
        )
        self.assertEqual(self.run_tool("sentences", "--head", "HEAD", "HEAD~1"), [])

    def test_reordered_sentences_are_an_edit(self):
        self.write(
            BASE.replace(
                "Intro text. It has two sentences.", "It has two sentences. Intro text."
            )
        )
        res = self.run_tool("sentences", "HEAD")
        self.assertEqual(
            [(r["key"], r["sentences"]) for r in res],
            [("text:Thing", ["It has two sentences.", "Intro text."])],
        )
        self.assertEqual(
            [r["key"] for r in self.run_tool("clauses", "HEAD")], ["text:Thing"]
        )

    def test_moved_paragraph_is_not_an_edit(self):
        self.write(
            BASE.replace(
                "Intro text. It has two sentences.\n",
                "Intro text. It has two sentences.\n\nMore.\n",
            )
        )
        self.git("commit", "-q", "-a", "-m", "two")
        self.write(
            BASE.replace(
                "Intro text. It has two sentences.\n",
                "More.\n\nIntro text. It has two sentences.\n",
            )
        )
        self.assertEqual(self.run_tool("sentences", "HEAD"), [])

    def test_added_item(self):
        self.write(
            BASE
            + "\n.. expectation:: A thing is renamed\n   :id: X-RENAME\n\n   A request renames it.\n"
        )
        res = self.run_tool("clauses", "HEAD")
        self.assertEqual([(r["key"], r["before"]) for r in res], [("X-RENAME", "")])

    def test_item_moved_to_another_file(self):
        """An item that moves to another file is the same block: a change only if its
        text changes."""
        other = "Other\n=====\n\nOther text.\n"
        self.write(other, Y)
        self.git("add", ".")
        self.git("commit", "-q", "-m", "two files")
        delete = BASE[BASE.index(".. expectation:: A thing is deleted") :]
        self.write(BASE.replace("\n" + delete, ""))
        self.write(other + "\n" + delete, Y)
        self.assertEqual(self.run_tool("clauses", "HEAD"), [])
        self.write(other + "\n" + delete.replace("is not listed", "is gone"), Y)
        res = self.run_tool("clauses", "HEAD")
        self.assertEqual([(r["file"], r["key"]) for r in res], [(Y, "X-DELETE")])
        self.assertIn("The thing is not listed.", res[0]["before"])

    def test_same_section_in_two_files(self):
        """Text that moves between same-named sections of two files is a change of
        both."""
        doc = "Rules\n=====\n\n{}\n"
        self.write(doc.format("First rule."), X)
        self.write(doc.format("Second rule."), Y)
        self.git("add", ".")
        self.git("commit", "-q", "-m", "two files")
        self.write(doc.format("First rule.\n\nSecond rule."), X)
        self.write(doc.format(""), Y)
        intents = os.path.join(self.tmp.name, "intents.json")
        Path(intents).write_text(
            json.dumps(
                {f"{X}#text:Rules": "take the second rule", "text:Rules": "other"}
            ),
            encoding="utf-8",
        )
        res = self.run_tool("clauses", "--intents", intents, "HEAD")
        self.assertEqual(
            [(r["file"], r["key"], r["intent"]) for r in res],
            [(X, "text:Rules", "take the second rule"), (Y, "text:Rules", "other")],
        )
        self.assertEqual(res[0]["before"], "Rules\n=====\n\nFirst rule.")
        res = self.run_tool("sentences", "HEAD")
        self.assertEqual(
            [(r["file"], r["key"], r["sentences"]) for r in res],
            [(X, "text:Rules", ["Second rule."])],
        )

    def test_retitled_section(self):
        """A labelled section whose title changes is one block, with its text before and
        after; the block before it does not change when the length of the overline
        does."""
        doc = "Intro.\n\n.. _x-rules:\n\n{over}\n {title}\n{over}\n\n{text}\n"
        self.write(doc.format(over="*******", title="Rules", text="Each rule holds."))
        self.git("commit", "-q", "-a", "-m", "rules")
        self.write(
            doc.format(
                over="**********",
                title="The rules",
                text="Each rule holds, unless noted.",
            )
        )
        res = self.run_tool("clauses", "HEAD")
        self.assertEqual([r["key"] for r in res], ["text:x-rules"])
        self.assertIn("Each rule holds.", res[0]["before"])
        self.assertIn("Each rule holds, unless noted.", res[0]["after"])

    def test_all(self):
        self.write("Other\n=====\n\nOne. Two.\n", Y)
        res = self.run_tool("sentences", "--all", Y, X)
        self.assertEqual(
            [(r["file"], r["key"]) for r in res],
            [(Y, "text:Other"), (X, "text:Thing"), (X, "X-CREATE"), (X, "X-DELETE")],
        )
        self.assertEqual(res[0]["sentences"], ["Other", "One.", "Two."])
        self.assertEqual(
            res[3]["sentences"],
            [
                "A thing is deleted",
                "A request deletes the thing.",
                "The thing is not listed.",
            ],
        )
        self.assertEqual(
            [
                r["file"]
                for r in self.run_tool("sentences", "--head", "HEAD", "--all", X)
            ],
            [X] * 3,
        )
        self.run_tool("sentences", "--head", "HEAD", "--all", Y, status=1)


if __name__ == "__main__":
    unittest.main()
