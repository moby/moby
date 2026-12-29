"""Tests of tools/builder_files.py: the files that a builder check of some items needs,
and the reports of a copy and of a builder's reading that lack one."""

import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
import builder_files as bf

SCRIPT = TOOLS / "builder_files.py"

SUBSYSTEMS = {
    "shared": {},
    "network": {},
    "swarm": {"carries_over": True},
    "swarm/network": {"extends": ["network", "swarm"]},
}
SCHEMA = {
    "refines": {"field_type": "links"},
    "refines_back": {"field_type": "backlinks"},
    # a derived link type repeats its members
    "derived": {"field_type": "links", "readOnly": True},
}
NEEDS = {
    "SWARM-X": {
        "id": "SWARM-X",
        "docname": "swarm/network/a",
        "refines": ["NET-Y"],
        "derived": ["NET-D"],
        "content": "Read with NET-Z, and SWARM-X itself; NOT-AN-ITEM is no item.",
    },
    "NET-Y": {"id": "NET-Y", "docname": "network/b", "refines_back": ["SWARM-X"]},
    "NET-Z": {"id": "NET-Z", "docname": "network/c"},
    "NET-D": {"id": "NET-D", "docname": "network/d"},
    "NET-W": {"id": "NET-W", "docname": "network/b"},
}


class Needed(unittest.TestCase):
    def test_links_and_named_items_are_read_by_their_anchors(self):
        self.assertEqual(
            bf.needed(["SWARM-X"], NEEDS, SCHEMA, SUBSYSTEMS, "shared"),
            (
                [
                    "README.md",
                    "network/README.md",
                    "principles.md",
                    "swarm/README.md",
                    "swarm/network/README.md",
                    "swarm/network/a.md",
                ],
                # a derived link type is not followed, nor a word that is no item
                ["network/b.md#NET-Y", "network/c.md#NET-Z"],
            ),
        )

    def test_mirrors_and_defects(self):
        needs = {
            "NET-M": {
                "id": "NET-M",
                "docname": "network/m",
                "narrows_back": ["NET-DEF"],
            },
            "NET-DEF": {"id": "NET-DEF", "docname": "network/defects"},
        }
        self.assertEqual(
            bf.needed(
                ["NET-M"],
                needs,
                {"narrows": {"field_type": "links"}},
                SUBSYSTEMS,
                "shared",
                # the mirror has no items
                ["swarm/network/m"],
            ),
            (
                [
                    "README.md",
                    "network/README.md",
                    "network/m.md",
                    "principles.md",
                    # the mirror, and the READMEs that govern it
                    "swarm/README.md",
                    "swarm/network/README.md",
                    "swarm/network/m.md",
                ],
                ["network/defects.md#NET-DEF"],
            ),
        )

    def test_an_unmirrored_document_gets_the_carry_over_readmes(self):
        self.assertEqual(
            bf.needed(["NET-W"], NEEDS, SCHEMA, SUBSYSTEMS, "shared"),
            (
                [
                    "README.md",
                    "network/README.md",
                    "network/b.md",
                    "principles.md",
                    # the carry-over rule holds on a node in a Swarm
                    "swarm/README.md",
                    "swarm/network/README.md",
                ],
                [],
            ),
        )

    def test_a_linked_item_of_a_document_read_in_full(self):
        needs = {
            "NET-A": {"id": "NET-A", "docname": "network/b", "refines": ["NET-W"]},
            "NET-W": {"id": "NET-W", "docname": "network/b"},
        }
        self.assertEqual(
            bf.needed(["NET-A"], needs, SCHEMA, SUBSYSTEMS, "shared")[1], []
        )

    def test_a_linked_item_brings_its_mirror(self):
        needs = {
            "NET-A": {"id": "NET-A", "docname": "network/a", "refines": ["NET-Y"]},
            "NET-Y": {"id": "NET-Y", "docname": "network/b"},
        }
        self.assertEqual(
            bf.needed(
                ["NET-A"], needs, SCHEMA, SUBSYSTEMS, "shared", ["swarm/network/b"]
            ),
            (
                [
                    "README.md",
                    "network/README.md",
                    "network/a.md",
                    "principles.md",
                    "swarm/README.md",
                    "swarm/network/README.md",
                    # the prose of the linked item's mirror narrows it on a Swarm node
                    "swarm/network/b.md",
                ],
                ["network/b.md#NET-Y"],
            ),
        )

    def test_an_expectation_that_refuses_the_request(self):
        def exp(i, doc, content, title=""):
            return {
                "id": i,
                "type": "expectation",
                "docname": doc,
                "title": title,
                "content": content,
            }

        connect = ":api-op:`POST /networks/{id}/connect`"
        needs = {
            "NET-A": exp("NET-A", "network/b", f"A {connect} connects."),
            "NET-R": exp("NET-R", "network/c", f"A {connect} is refused."),
            "NET-G": exp(
                "NET-G", "network/d", "Refused, :api-op:`GET /networks/{id}`."
            ),
        }
        self.assertEqual(
            bf.needed(["NET-A"], needs, SCHEMA, SUBSYSTEMS, "shared")[1],
            ["network/c.md#NET-R"],
        )


class Main(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        d = Path(cls.tmp.name)
        cls.conf = d / "conf.py"
        cls.conf.write_text(
            f"SHARED = 'shared'\nSUBSYSTEMS = {SUBSYSTEMS!r}\n", encoding="utf-8"
        )
        cls.needs = cls.write_needs(
            "needs.json",
            # a mirror without items
            [{"docname": "swarm/network/b"}],
        )
        cls.copy = d / "copy"
        full, items = bf.needed(["NET-W"], NEEDS, SCHEMA, SUBSYSTEMS, "shared")
        for f in [*full, *(i.split("#")[0] for i in items)]:
            (cls.copy / f).parent.mkdir(parents=True, exist_ok=True)
            (cls.copy / f).write_text("", encoding="utf-8")

    @classmethod
    def write_needs(cls, name, prose):
        path = Path(cls.tmp.name) / name
        doc = {
            "current_version": "",
            "versions": {"": {"needs": NEEDS, "needs_schema": {"properties": SCHEMA}}},
        }
        if prose is not None:
            doc[bf.derived_fields.SECTION_PROSE] = prose
        path.write_text(json.dumps(doc), encoding="utf-8")
        return path

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def run_tool(self, *args):
        return subprocess.run(
            [sys.executable, str(SCRIPT), "--conf", str(self.conf), *args],
            capture_output=True,
            text=True,
            check=False,
        )

    def test_list(self):
        r = self.run_tool(str(self.needs), "NET-W")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertEqual(
            r.stdout.split(),
            [
                "README.md",
                "network/README.md",
                "network/b.md",
                "principles.md",
                "swarm/README.md",
                "swarm/network/README.md",
                # the mirror without items, from the prose of its sections
                "swarm/network/b.md",
            ],
        )
        r = self.run_tool("--linked", str(self.needs), "SWARM-X")
        self.assertEqual(r.stdout.split(), ["network/b.md#NET-Y", "network/c.md#NET-Z"])

    def test_without_the_prose_of_sections(self):
        needs = self.write_needs("old.json", None)
        r = self.run_tool(str(needs), "NET-W")
        self.assertEqual(r.returncode, 1)
        self.assertIn("build it with make needs", r.stderr)

    def test_check(self):
        r = self.run_tool("--check", str(self.copy), str(self.needs), "NET-W")
        self.assertEqual(
            (r.returncode, r.stdout), (1, f"not in {self.copy}: swarm/network/b.md\n")
        )
        r = self.run_tool("--check", str(self.copy), str(self.needs), "SWARM-X")
        self.assertEqual(r.returncode, 1)
        self.assertIn(f"not in {self.copy}: swarm/network/a.md", r.stdout)
        # the file of a linked item
        self.assertIn(f"not in {self.copy}: network/c.md", r.stdout)
        # the mirror of a linked item's document, but not that document
        self.assertIn(f"not in {self.copy}: swarm/network/b.md\n", r.stdout)
        self.assertNotIn(f"not in {self.copy}: network/b.md\n", r.stdout)

    def test_opened(self):
        opened = Path(self.tmp.name) / "opened"
        # a subsystem's README is not the README of the specs
        opened.write_text(
            f"{self.copy}/network/README.md\n{self.copy}/principles.md\nnetwork/b.md\n"
            "swarm/README.md\nswarm/network/README.md\n/elsewhere/README.md\n",
            encoding="utf-8",
        )
        r = self.run_tool(
            "--check", str(self.copy), "--opened", str(opened), str(self.needs), "NET-W"
        )
        self.assertEqual(r.returncode, 1)
        self.assertIn("not read: README.md\n", r.stdout)
        r = self.run_tool("--opened", str(opened), str(self.needs), "NET-W")
        self.assertEqual(r.returncode, 2)
        self.assertIn("--opened needs --check", r.stderr)

    def test_unknown_item(self):
        r = self.run_tool(str(self.needs), "NET-NONE")
        self.assertEqual(r.returncode, 1)
        self.assertIn("no item NET-NONE", r.stderr)


if __name__ == "__main__":
    unittest.main()
