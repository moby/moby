"""Tests of tools/needs_diff.py: what counts as a change, rename matching, and the
escaping of the report."""

import json
import os
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
sys.path.insert(0, str(TOOLS.parent / "src" / "ext"))
import derived_fields
import needs_diff as nd
import needs_json

SCRIPT = TOOLS / "needs_diff.py"
READ_AGAINST = needs_json.conf_links(nd.READ_AGAINST)


def compare(base, head):
    return nd.compare(base, head, "a", "b", 0.8, READ_AGAINST)


def doc(needs, schema=None):
    return {
        "current_version": "",
        "versions": {
            "": {"needs": needs, "needs_schema": {"properties": schema or {}}}
        },
    }


def need(need_id, title="Title", content="", **fields):
    return {
        "id": need_id,
        "type": "expectation",
        "title": title,
        "content": content,
        **fields,
    }


def section(rep, name):
    return next(items for n, items in rep["sections"] if n == name)


class Unwrap(unittest.TestCase):
    def test_reformat_is_not_a_change(self):
        cases = [
            ("foo bar\nbaz", "foo\nbar baz"),
            ("- foo bar\n  baz\n- qux", "- foo\n  bar baz\n- qux"),
            ("#. one two\n   three", "#. one\n   two three"),
            ("text with :ref:`x`\nand more", "text with\n:ref:`x` and more"),
            (
                "Intro::\n\n    a  b\n    c\n\n    d\n\nAfter\npara",
                "Intro::\n\n    a  b\n    c\n\n    d\n\nAfter para",
            ),
            ("p\n\n\n\nq", "p\n\nq"),
            # a number at the start of a line of a paragraph is text, not an enumerated
            # item
            ("The request responds 403. Then x.", "The request responds\n403. Then x."),
            (
                "- a request responds 403. Then x.",
                "- a request responds\n  403. Then x.",
            ),
            ("- - a nested item\n    wraps", "- - a nested\n    item wraps"),
            # a paragraph of a list item after its literal block
            (
                "- Run::\n\n      cmd\n\n  Then the daemon\n  does a thing.",
                "- Run::\n\n      cmd\n\n  Then the daemon does\n  a thing.",
            ),
            # a directive that ends in "::" does not start a literal block
            (".. note::\n\n   foo bar\n   baz", ".. note::\n\n   foo\n   bar baz"),
            (
                ".. list-table::\n\n   - - foo bar\n       baz",
                ".. list-table::\n\n   - - foo\n       bar baz",
            ),
        ]
        for a, b in cases:
            with self.subTest(a=a):
                self.assertEqual(nd.unwrap(a), nd.unwrap(b))

    def test_structure_is_a_change(self):
        cases = [
            ("- bridge\n- overlay", "- bridge - overlay"),
            ("- a\n\n  - b", "- a\n\n- b"),
            ("- a\n  - b", "- a\n- b"),
            # an item that starts with a list of its own
            ("- - x\n  - y", "- - x - y"),
            ("1. - x\n   - y", "1. - x - y"),
            ("- a\n\n  para", "- a\n\npara"),
            ("invalid address", "invalid  address"),
            ("p\n\nq", "p q"),
            ("Intro::\n\n    a\n    b", "Intro::\n\n    a b"),
            ("1. x\n2. y", "1. x 2. y"),
            ("=== ===\na   b\nc   d\n=== ===", "=== ===\na   b c   d\n=== ==="),
            (":a: x\n:b: y", ":a: x :b: y"),
            # a definition list, and a line indented past the text of the line before
            ("term\n   definition", "term definition"),
            ("A paragraph\n    quoted?", "A paragraph quoted?"),
            ("| a\n| b", "| a | b"),
            (".. code-block:: sh\n\n    a\n    b", ".. code-block:: sh\n\n    a b"),
            # the blank lines within a literal block
            (
                "Example::\n\n    alpha\n\n    beta",
                "Example::\n\n    alpha\n\n\n    beta",
            ),
        ]
        for a, b in cases:
            with self.subTest(a=a):
                self.assertNotEqual(nd.unwrap(a), nd.unwrap(b))
        # the blank lines before a literal block are not its content
        self.assertEqual(
            nd.unwrap("Example::\n\n    alpha"), nd.unwrap("Example::\n\n\n    alpha")
        )


class Compare(unittest.TestCase):
    def test_renames_pair_the_most_similar_items(self):
        # A-V4 is similar enough to B-A6 to pair with it, but less than A-V6 is, and
        # (A-V4, B-A6) is the first pair in the order of the IDs: pairing in that order,
        # or the least similar pair first, crosses the twins.
        base = doc(
            {
                "A-V4": need(
                    "A-V4",
                    "IPv4 thing works",
                    "The IPv4 thing works well on a node with a default address.",
                ),
                "A-V6": need(
                    "A-V6",
                    "IPv6 thing works",
                    "The IPv6 thing works well on a node with a default address.",
                ),
            }
        )
        head = doc(
            {
                "B-V4": need(
                    "B-V4",
                    "IPv4 thing works",
                    "The IPv4 thing works well on any node with a default address, too.",
                ),
                "B-A6": need(
                    "B-A6",
                    "IPv6 thing works",
                    "The IPv6 thing works well on a node with the default address.",
                ),
            }
        )
        b, h = base["versions"][""]["needs"], head["versions"][""]["needs"]
        self.assertGreaterEqual(nd.similarity(b["A-V4"], h["B-A6"]), 0.8)
        self.assertGreater(
            nd.similarity(b["A-V6"], h["B-A6"]), nd.similarity(b["A-V4"], h["B-A6"])
        )
        rep = compare(base, head)
        self.assertEqual(
            [(e["old_id"], e["id"]) for e in section(rep, "Renamed")],
            # in the order of their head IDs, as added items are
            [("A-V6", "B-A6"), ("A-V4", "B-V4")],
        )
        self.assertEqual((section(rep, "Added"), section(rep, "Removed")), ([], []))

    def test_threshold_is_inclusive(self):
        words = [
            "one",
            "two",
            "three",
            "four",
            "five",
            "six",
            "seven",
            "eight",
            "nine",
            "ten",
        ]
        base = doc({"A": need("A", "", " ".join(words))})
        head = doc({"B": need("B", "", " ".join(words[:8] + ["eleven", "twelve"]))})
        self.assertEqual(
            nd.similarity(
                base["versions"][""]["needs"]["A"], head["versions"][""]["needs"]["B"]
            ),
            0.8,
        )
        self.assertEqual(len(section(compare(base, head), "Renamed")), 1)

    def test_recheck(self):
        schema = {
            "refines": {"field_type": "links"},
            "refines_back": {"field_type": "backlinks"},
            # a derived link type repeats its members, and is neither compared nor
            # followed
            "detects": {"field_type": "links", "readOnly": True},
            "detects_back": {"field_type": "backlinks"},
        }
        items = {i: need(i, f"Title {i}") for i in ("P", "Q", "R", "Z")}
        # a back link is the other end of a link of the other item
        items["Y"] = need("Y", "Title Y", refines=["X"])
        base = doc({**items, "X": need("X", refines=["P", "Q"], detects=["R"])}, schema)
        head = doc(
            {
                **items,
                "X": need("X", refines=["P"], refines_back=["Y"], detects_back=["Z"]),
            },
            schema,
        )
        [changed] = section(compare(base, head), "Changed")
        self.assertEqual(changed["rows"], [("refines", "−<code>Q</code>")])
        self.assertEqual(
            changed["recheck"],
            [
                ("P", "Title P", "refines", "out", False),
                ("Q", "Title Q", "refines", "out", True),
                ("Y", "Title Y", "refines", "in", False),
            ],
        )

    def test_recheck_the_expectations_that_a_refusal_narrows(self):
        connect = ":api-op:`POST /networks/{id}/connect`"
        items = {
            "A": need("A", "Connect", f"A {connect} connects."),
            "D": need("D", "Defect", f"A {connect} is refused.", category="defect"),
            "G": need("G", "Inspect", "Refused, :api-op:`GET /networks/{id}`."),
        }
        base = doc(items)
        head = doc(
            {**items, "R": need("R", "Refused", f"A {connect} is\nrefused here.")}
        )
        [added] = section(compare(base, head), "Added")
        # the refusal narrows each expectation about the request, a defect included;
        # a GET does not name the request
        narrowed = [
            ("A", "Connect", "refuses", "out"),
            ("D", "Defect", "refuses", "out"),
        ]
        self.assertEqual([r[:4] for r in added["recheck"]], narrowed)
        [removed] = section(compare(head, base), "Removed")
        self.assertEqual([r[:4] for r in removed["recheck"]], narrowed)
        # the refusal of a defect narrows nothing, nor does a refused GET
        self.assertEqual(needs_json.refusals(items), {})

    def test_a_get_counts_like_any_request(self):
        inspect = ":api-op:`GET /networks/{id}`"
        create = ":api-op:`POST /networks/create`"
        items = {
            "O": need("O", "Inspect", f"{inspect} reports the name."),
            "G": need("G", "Missing", f"{inspect} for a missing network responds 404."),
            # the GET observes the outcome of the refused create, and the text does not
            # say which: each request that a refusal names counts
            "C": need("C", "Taken", f"{create} is refused. Then {inspect} lists it."),
            "P": need("P", "Create", f"{create} adds a network."),
        }
        refused = needs_json.refusals(items)
        self.assertEqual(refused["O"], {"G", "C"})
        self.assertEqual(refused["P"], {"C"})
        self.assertEqual(refused["C"], {"G"})
        self.assertEqual(refused["G"], {"C"})

    def test_what_is_not_a_refusal(self):
        connect = ":api-op:`POST /networks/{id}/connect`"
        for text in (
            f"{connect} is not refused.",
            f"{connect} is never refused.",
            f"{connect} does not then respond 409.",
            f"{connect} never responds 500.",
            # an ID says nothing
            f"{connect} responds 200, which :need:`NET-X-REFUSED` applies to.",
            f"{connect} responds 200, which NET-X-REFUSED applies to.",
        ):
            with self.subTest(text=text):
                self.assertFalse(needs_json.refusal_in(text))
        for text in (
            f"{connect} has the status 409.",
            f"A {connect} that does not name a driver is refused.",
            # a negation of another verb
            f"{connect} to a network that does not exist is refused.",
            f"{connect} for a container that is not running responds 409.",
            f"{connect} with Attachable not set responds with a 4xx status.",
        ):
            with self.subTest(text=text):
                self.assertTrue(needs_json.refusal_in(text))

    def test_a_command_is_about_the_request_that_it_makes(self):
        connect = ":api-op:`POST /networks/{id}/connect`"
        items = {
            "A": need("A", "Connect", f"{connect} connects."),
            "A-CLI": need("A-CLI", "docker network connect", "Exits 0.", cli_for=["A"]),
            "R": need("R", "Refused", f"{connect} is refused."),
        }
        self.assertEqual(needs_json.refusals(items)["A-CLI"], {"R"})

    def test_an_expectation_about_the_requests_that_another_defines(self):
        connect = ":api-op:`POST /networks/{id}/connect`"
        items = {
            "A-DEF": need("A-DEF", "Attempt", f"An attempt is {connect}. It succeeds."),
            "A-USE": need("A-USE", "Overlay", "Each attempt, as :need:`A-DEF` says."),
            "R-REF": need("R-REF", "Refused", f"{connect} is refused."),
        }
        self.assertEqual(needs_json.refusals(items)["A-USE"], {"R-REF"})
        # and a refusal of the requests that another defines
        items["R-USE"] = need(
            "R-USE", "Refused", "Each attempt, as :need:`A-DEF` says, is refused."
        )
        items["C-NEW"] = need(
            "C-NEW", "Connect", ":api-op:`POST /networks/{id}/connect` connects."
        )
        self.assertIn("R-USE", needs_json.refusals(items)["C-NEW"])

    def test_a_change_rechecks_each_item_that_relies_on_it(self):
        """For each kind of reliance, a change of an item that another item relies on
        lists that other item to re-check."""
        connect = ":api-op:`POST /networks/{id}/connect`"
        schema = {
            "content": {"field_type": "core"},
            "refines": {"field_type": "links"},
            "refines_back": {"field_type": "backlinks"},
            "narrows": {"field_type": "links"},
            "narrows_back": {"field_type": "backlinks"},
        }
        items = {
            "T-R": {**need("T-R", "Rule"), "type": "req", "refines_back": ["T-A"]},
            "T-A": need(
                "T-A",
                "About",
                f"A {connect} connects.",
                refines=["T-R"],
                narrows_back=["T-D"],
            ),
            "T-D": need("T-D", "Defect", "Wrong.", category="defect", narrows=["T-A"]),
            "T-N": need("T-N", "Names", "As :need:`T-A` says."),
            "T-F": need("T-F", "Refuses", f"A {connect} is refused."),
        }
        links = needs_json.link_fields(schema)
        refusals = needs_json.refusals(items)
        reads = {
            i: {o for o, _, _ in needs_json.relies_on(n, items, links, refusals)}
            for i, n in items.items()
        }
        # each kind of reliance is in the fixture
        self.assertEqual(reads["T-A"], {"T-R", "T-D", "T-F"})
        # T-N is about the request of T-A, which it names, and T-F refuses it
        self.assertEqual(reads["T-N"], {"T-A", "T-F"})
        for x, n in items.items():
            changed_x = {**n, "content": n["content"] + " Changed."}
            head = doc({**items, x: changed_x}, schema)
            [changed] = section(compare(doc(items, schema), head), "Changed")
            listed = {r[0] for r in changed["recheck"]}
            for y, read in reads.items():
                if x in read:
                    with self.subTest(changed=x, reader=y):
                        self.assertIn(y, listed)

    def test_recheck_the_items_that_text_names(self):
        items = {
            "T-P": need("T-P", "Prefix", "Two prefixes are equal when they match."),
            "T-U": need("T-U", "Uses", "Equal as :need:`T-P` says."),
            "T-O": need("T-O", "Other", "Nothing."),
        }
        schema = {"content": {"field_type": "core"}}
        base = doc(items, schema)
        head = doc(
            {**items, "T-P": need("T-P", "Prefix", "Equal prefixes match.")}, schema
        )
        [changed] = section(compare(base, head), "Changed")
        # an item whose text names the changed item, a link field or not
        self.assertEqual(
            [r[:4] for r in changed["recheck"]], [("T-U", "Uses", "names", "in")]
        )
        head = doc(
            {**items, "T-U": need("T-U", "Uses", "Equal as :need:`T-O` says.")}, schema
        )
        [changed] = section(compare(base, head), "Changed")
        # an item that the changed text names, and one that it named until this change
        self.assertEqual(
            [r[:5] for r in changed["recheck"]],
            [
                ("T-O", "Other", "names", "out", False),
                ("T-P", "Prefix", "names", "out", True),
            ],
        )

    def test_a_status_of_4xx_or_5xx_is_a_refusal(self):
        create = ":api-op:`POST /networks/create`"
        items = {
            "A": need("A", "Create", f"{create} adds a network."),
            "S": need("S", "Duplicate name responds 409", f"{create} responds 409."),
            "W": need("W", "With status", f"{create} responds with the status 400."),
            "R": need("R", "Response", f"{create}: the 500 response adds nothing."),
            "C": need("C", "Class", f"{create} responds with a 4xx or 5xx status."),
            "U": need(
                "U", "Responds 4xx for a taken name", f"{create} for a taken name."
            ),
            "N": need("N", "Always found", f"{create} does not respond 404."),
            "OK": need("OK", "Created", f"{create} responds 201."),
        }
        refused = needs_json.refusals(items)
        refusing = {"S", "W", "R", "C", "U"}
        self.assertEqual(refused["A"], refusing)
        # a refusal narrows each other expectation about the request, not itself
        self.assertEqual(refused["W"], refusing - {"W"})
        self.assertEqual(refused["N"], refusing)
        self.assertEqual(refused["OK"], refusing)

    def test_added_items_follow_what_they_are_read_against(self):
        schema = {
            f: {"field_type": "links"}
            for f in ("cli_for", "exact_form_of", "narrows", "refines")
        }
        base = doc({"OLD": need("OLD")}, schema)
        head = doc(
            {
                "OLD": need("OLD"),
                "B": need("B"),
                "A": need("A", refines=["R"]),
                "R": {**need("R"), "type": "req"},
                "A-HTTP400": need("A-HTTP400", exact_form_of=["A"]),
                "A-CLI": need("A-CLI", cli_for=["A"]),
                "A-DEF": need("A-DEF", narrows=["A", "OLD"]),
                "A-HTTP400-MSG": need("A-HTTP400-MSG", exact_form_of=["A-HTTP400"]),
                # read against an item that is not added: reviewed on its own
                "C": need("C", narrows=["OLD"]),
                # the first link type that links it to an added item decides
                "D": need("D", cli_for=["OLD"], exact_form_of=["A"]),
            },
            schema,
        )
        added = section(compare(base, head), "Added")
        self.assertEqual(
            [(e["id"], e["read_against"], e["effort"], e["depth"]) for e in added],
            [
                ("A", None, 2, 0),
                ("A-CLI", "A", 0.2, 1),
                ("A-DEF", "A", 1, 1),
                ("A-HTTP400", "A", 1, 1),
                ("A-HTTP400-MSG", "A-HTTP400", 1, 2),
                ("D", "A", 1, 1),
                ("B", None, 2, 0),
                ("C", None, 2, 0),
                ("R", None, 3, 0),
            ],
        )

    def test_effort(self):
        schema = {"cli_for": {"field_type": "links"}}
        head = doc(
            {
                "A": need("A"),
                "A-CLI": need("A-CLI", cli_for=["A"]),
                "R": {**need("R"), "type": "req"},
            },
            schema,
        )
        rep = compare(doc({}), head)
        self.assertEqual(
            nd.effort_text(rep).splitlines()[2:],
            [
                "    2  A",
                "  0.2    A-CLI (read against A)",
                "    3  R",
                "",
                "  5.2  total",
            ],
        )
        # the report reads against, but has no effort
        for out in (nd.markdown(rep), nd.summary(rep, "r"), nd.html_page(rep)):
            self.assertNotIn("ffort", out)
        self.assertIn("Read against <code>A</code>.", nd.markdown(rep))

    def test_a_loop_of_items_read_against_each_other(self):
        schema = {"pins": {"field_type": "links"}}
        head = doc({"X": need("X", pins=["Y"]), "Y": need("Y", pins=["X"])}, schema)
        added = section(compare(doc({}), head), "Added")
        self.assertEqual(
            [(e["id"], e["read_against"], e["effort"]) for e in added],
            [("X", None, 2), ("Y", "X", 1)],
        )

    def test_tests_that_cite_an_added_item(self):
        with tempfile.TemporaryDirectory() as repo:

            def git(*a):
                subprocess.run(["git", "-C", repo, *a], check=True, capture_output=True)

            git("init", "-q")
            Path(repo, "x_test.go").write_text(
                'const id = "NET-A"\n// NET-A-CLI (contract): ...\nspecs.T(t, "NET-A,NET-B")\n',
                encoding="utf-8",
            )
            Path(repo, "x.go").write_text(
                'const notATest = "NET-B"\n', encoding="utf-8"
            )
            git("add", ".")
            git(
                "-c",
                "user.name=t",
                "-c",
                "user.email=t@example.com",
                "-c",
                "commit.gpgsign=false",
                "commit",
                "-qm",
                "x",
            )
            found = nd.citing_tests(
                repo, "HEAD", ["NET-A", "NET-A-CLI", "NET-B", "NET-C"]
            )
            self.assertEqual(nd.citing_tests(repo, "HEAD", ["NET-C"]), {})
            with self.assertRaisesRegex(nd.GrepFailed, "no-such-rev"):
                nd.citing_tests(repo, "no-such-rev", ["NET-A"])
        self.assertEqual(
            found,
            {
                "NET-A": ["x_test.go:1", "x_test.go:3"],
                "NET-A-CLI": ["x_test.go:2"],
                "NET-B": ["x_test.go:3"],
            },
        )
        self.assertEqual(nd.tests_text(found["NET-A"]), ["x_test.go:1 (2 lines)"])

    def test_order_and_location_are_not_changes(self):
        schema = {"refines": {"field_type": "links"}, "lineno": {"field_type": "core"}}
        base = doc(
            {
                "P": need("P"),
                "Q": need("Q"),
                "X": need("X", refines=["P", "Q"], lineno=10),
            },
            schema,
        )
        head = doc(
            {
                "P": need("P"),
                "Q": need("Q"),
                "X": need("X", refines=["Q", "P"], lineno=12),
            },
            schema,
        )
        self.assertEqual(section(compare(base, head), "Changed"), [])

    def test_added_link_is_shown(self):
        schema = {"refines": {"field_type": "links"}}
        base = doc({"P": need("P"), "X": need("X")}, schema)
        head = doc({"P": need("P"), "X": need("X", refines=["P"])}, schema)
        [changed] = section(compare(base, head), "Changed")
        self.assertEqual(changed["rows"], [("refines", "+<code>P</code>")])

    def test_removed_items_that_link_each_other(self):
        schema = {
            "refines": {"field_type": "links"},
            "refines_back": {"field_type": "backlinks"},
        }
        base = doc(
            {
                "P": need("P", "First thing", "One.", refines_back=["X"]),
                "X": need(
                    "X", "Second", "Two entirely different words here.", refines=["P"]
                ),
            },
            schema,
        )
        rep = compare(base, doc({}, schema))
        self.assertEqual([e["id"] for e in section(rep, "Removed")], ["P", "X"])

    def test_unchanged_text_is_a_rename(self):
        rep = compare(
            doc({"A": need("A", "Same", "Same text.")}),
            doc({"B": need("B", "Same", "Same text.")}),
        )
        self.assertEqual(
            [(e["old_id"], e["id"]) for e in section(rep, "Renamed")], [("A", "B")]
        )

    def test_a_renamed_item_is_reviewed_as_a_new_item(self):
        rep = compare(
            doc({"A": need("A", "Same", "Same text.")}),
            doc({"B": need("B", "Same", "Same text.")}),
        )
        [e] = section(rep, "Renamed")
        self.assertIn("the old ID is retired", e["note"])
        nd.add_tests(rep, {"B": ["net.go:3"]})
        self.assertEqual(e["tests"], ["net.go:3"])
        self.assertIn("net.go:3", nd.markdown(rep))
        self.assertIn("net.go:3", nd.html_page(rep))
        self.assertIn("B (renamed from A)", nd.effort_text(rep))

    def test_renamed_items_follow_what_they_are_read_against(self):
        schema = {"narrows": {"field_type": "links"}}
        base = {
            "A-OLD": need("A-OLD", "Parent", "The parent text."),
            "Z-OLD": need("Z-OLD", "Child", "The child text.", narrows=["A-OLD"]),
        }
        head = {
            "Z-NEW": need("Z-NEW", "Parent", "The parent text."),
            "A-NEW": need("A-NEW", "Child", "The child text.", narrows=["Z-NEW"]),
        }
        rep = compare(doc(base, schema), doc(head, schema))
        self.assertEqual(
            [(e["id"], e["depth"]) for e in section(rep, "Renamed")],
            [("Z-NEW", 0), ("A-NEW", 1)],
        )

    def test_a_renamed_item_is_read_against_an_added_one(self):
        schema = {"cli_for": {"field_type": "links"}}
        rep = compare(
            doc({"API-OLD": need("API-OLD", "Same", "Same text.")}, schema),
            doc(
                {
                    "API-NEW": need("API-NEW", "Same", "Same text."),
                    "CLI-NEW": need("CLI-NEW", "CLI", "Exits 0.", cli_for=["API-NEW"]),
                },
                schema,
            ),
        )
        [cli] = section(rep, "Added")
        self.assertEqual(cli["read_against"], "API-NEW")
        self.assertLess(cli["effort"], nd.EFFORT["expectation"])
        # listed at the top of Added: its parent is under Renamed
        self.assertEqual(cli["depth"], 0)

    def test_a_section_keeps_its_label_through_a_new_title_and_prose(self):
        def rev(title, text, sub):
            def sec(titles, labels, t):
                return {
                    "docname": "d",
                    "sections": titles,
                    "text": t,
                    "labels": labels,
                    "items": [],
                }

            return {
                **doc({}),
                derived_fields.SECTION_PROSE: [
                    sec(["D", title], ["terms"], text),
                    sec(["D", title, "Sub"], ["sub"], sub),
                ],
            }

        rep = compare(
            rev("Terms and outcomes", "A term means.", "Sub."),
            rev("Terms and results", "A term denotes.", "Sub."),
        )
        [p] = section(rep, "Prose")
        self.assertEqual(p["id"], "d › Terms and results")
        self.assertEqual([f for f, _ in p["rows"]], ["text"])

    def test_prose_that_stays_and_narrows_another_item(self):
        def rev(text, items):
            sec = {
                "docname": "d",
                "sections": ["D", "T"],
                "text": text,
                "form": "<paragraph>Rule.</>",
                "labels": [],
                "items": items,
            }
            return {**doc({"X": need("X")}), derived_fields.SECTION_PROSE: [sec]}

        # the text has a label, which changed, and the form, which names the section,
        # did not
        rep = compare(rev("Rule (old-label).", ["X"]), rev("Rule (new-label).", []))
        [p] = section(rep, "Prose")
        self.assertEqual([f for f, _ in p["rows"]], ["narrows"])

    def test_a_readme_that_governs_a_new_document(self):
        def rev(governs, extra):
            sec = {
                "docname": "net/README",
                "sections": ["R", "Rule"],
                "text": "A rule.",
                "form": "<paragraph>A rule.</>",
                "labels": [],
                "items": [],
                "governs": governs,
            }
            items = {"X": {**need("X"), "docname": "net/a"}, **extra}
            return {**doc(items), derived_fields.SECTION_PROSE: [sec]}

        new = {"Y-NEW": {**need("Y-NEW", "New", "Other."), "docname": "net/b"}}
        # the new document's item is added, and listed on its own
        rep = compare(rev(["net/a"], {}), rev(["net/a", "net/b"], new))
        self.assertEqual(section(rep, "Prose"), [])
        # a document with an item at both revisions: the rule now governs it
        old = {"Y-NEW": {**need("Y-NEW", "New", "Other."), "docname": "net/b"}}
        rep = compare(rev(["net/a"], old), rev(["net/a", "net/b"], new))
        [p] = section(rep, "Prose")
        self.assertEqual([f for f, _ in p["rows"]], ["governs"])

    def test_prose_made_of_the_fields_of_an_item(self):
        def rev(seconds, text="Ten.", explicit=True):
            ref = '"refexplicit": true, ' if explicit else ""
            cite = (
                f'<paragraph>"Until "<NeedRef {{{ref}'
                '"reftarget": "C-CEIL", "reftype": "need"}>'
                + ('"[[title|lower]] ceiling ([[seconds]] s)"' if explicit else "")
                + "</></>"
            )
            sec = {
                "docname": "d",
                "sections": ["D", "Timing"],
                "text": "Until the ceiling.",
                "form": cite,
                "labels": [],
                "items": ["X"],
            }
            items = {
                "C-CEIL": {**need("C-CEIL", "Rejoin", text), "seconds": seconds},
                "X": need("X"),
            }
            schema = {
                "content": {"field_type": "core"},
                "seconds": {"field_type": "extra"},
            }
            return {**doc(items, schema), derived_fields.SECTION_PROSE: [sec]}

        # a field that the text shows
        rep = compare(rev("120"), rev("90"))
        [p] = section(rep, "Prose")
        self.assertEqual([f for f, _ in p["rows"]], ["cites"])
        # the items that the prose narrows are listed to re-check
        self.assertIn("X", [e["id"] for e in section(rep, "Changed")])
        # a field that it does not show
        rep = compare(rev("120"), rev("120", "Nine."))
        self.assertEqual(section(rep, "Prose"), [])
        # beside a new reach of the same prose: each item is listed as changed
        mirrored = rev("90")
        mirrored["versions"][""]["needs"]["Y-M"] = need("Y-M", "Mirror", "Other.")
        mirrored[derived_fields.SECTION_PROSE][0]["items"] = ["X", "Y-M"]
        base = rev("120")
        base["versions"][""]["needs"]["Y-M"] = need("Y-M", "Mirror", "Other.")
        rep = compare(base, mirrored)
        [p] = section(rep, "Prose")
        self.assertEqual([f for f, _ in p["rows"]], ["cites"])
        [x] = [e for e in section(rep, "Changed") if e["id"] == "X"]
        self.assertIn("changed", dict(x["rows"])["prose"])
        # a :need: without its own text shows the ID only
        rep = compare(rev("120", explicit=False), rev("90", explicit=False))
        self.assertEqual(section(rep, "Prose"), [])

    def test_an_empty_base_has_new_prose(self):
        sec = {"docname": "net/a", "sections": ["A"], "text": "Rule.", "items": ["X"]}
        head = {**doc({"X": need("X")}), derived_fields.SECTION_PROSE: [sec]}
        rep = compare(nd.EMPTY, head)
        self.assertEqual([e["id"] for e in section(rep, "Prose")], ["net/a"])
        self.assertNotIn("not compared", nd.counts(rep))

    def test_a_label_that_names_another_section(self):
        def rev(a_labels, b_labels):
            def sec(title, labels, form=""):
                return {
                    "docname": "net/a",
                    "sections": ["Doc", title],
                    "text": "Prose.",
                    "form": form or "<paragraph>Prose.</>",
                    "labels": labels,
                    "items": [],
                }

            cite = '<pending_xref {"reftarget": "gw", "reftype": "ref"}></>'
            return {
                **doc({"X": need("X", "Cites", "See :ref:`the gateway <GW>`.")}),
                derived_fields.SECTION_PROSE: [
                    sec("A", a_labels),
                    sec("B", b_labels),
                    sec("C", [], cite),
                ],
            }

        rep = compare(rev(["gw"], ["ep"]), rev(["ep"], ["gw"]))
        self.assertEqual(
            nd.ref_rows(
                [
                    lab
                    for lab in nd.REF.findall(
                        nd.LITERAL.sub(" ", "Write ``:ref:`gw```.")
                    )
                ],
                {"gw": (("d", ("A",)), ("d", ("B",)))},
            ),
            [],
        )
        [x] = section(rep, "Changed")
        self.assertEqual([f for f, _ in x["rows"]], ["ref"])
        self.assertIn("net/a › A", x["rows"][0][1])
        [p] = section(rep, "Prose")
        self.assertEqual(p["id"], "net/a › C")
        # the :ref: names another section: its form changed
        self.assertEqual([f for f, _ in p["rows"]], ["structure", "ref"])
        # the same labels: no change
        rep = compare(rev(["gw"], ["ep"]), rev(["gw"], ["ep"]))
        self.assertEqual(section(rep, "Changed") + section(rep, "Prose"), [])
        # a new label of the same section, and the :ref: to it: no change
        new = rev(["gw2"], ["ep"])
        for e in new[derived_fields.SECTION_PROSE]:
            e["form"] = e["form"].replace('"gw"', '"gw2"')
        rep = compare(rev(["gw"], ["ep"]), new)
        self.assertEqual(section(rep, "Prose"), [])

    def test_dissimilar_items_are_not_renames(self):
        base = doc({"A": need("A", "One thing", "The daemon does one thing.")})
        head = doc(
            {"B": need("B", "Another", "A container sees something else entirely.")}
        )
        rep = compare(base, head)
        self.assertEqual(
            (
                section(rep, "Renamed"),
                [e["id"] for e in section(rep, "Added")],
                [e["id"] for e in section(rep, "Removed")],
            ),
            ([], ["B"], ["A"]),
        )

    def test_items_of_different_types_are_not_renames(self):
        base = doc({"A": need("A", "Same", "Same text.")})
        head = doc({"B": {**need("B", "Same", "Same text."), "type": "req"}})
        rep = compare(base, head)
        self.assertEqual(section(rep, "Renamed"), [])

    def test_reflow_is_not_a_change(self):
        schema = {"content": {"field_type": "core"}}
        base = doc({"X": need("X", content="The daemon does\na thing.")}, schema)
        head = doc({"X": need("X", content="The daemon\ndoes a thing.")}, schema)
        self.assertEqual(section(compare(base, head), "Changed"), [])
        head = doc({"X": need("X", content="The daemon does\n\na thing.")}, schema)
        self.assertEqual(len(section(compare(base, head), "Changed")), 1)

    def test_section_and_derived_fields_are_not_changes(self):
        schema = {
            f: {"field_type": "core" if f == "sections" else "extra"}
            for f in ("sections", "vantage", "covered_by", "observed_from")
        }
        base = doc(
            {
                "X": need(
                    "X",
                    sections=["Old heading"],
                    vantage=["api"],
                    covered_by=["A"],
                    observed_from="api",
                )
            },
            schema,
        )
        head = doc(
            {
                "X": need(
                    "X",
                    sections=["New heading"],
                    vantage=["node"],
                    covered_by=["B"],
                    observed_from="node",
                )
            },
            schema,
        )
        rep = compare(base, head)
        [changed] = section(rep, "Changed")
        self.assertEqual([f for f, _ in changed["rows"]], ["observed_from"])

    def test_a_move_to_another_place_is_a_change(self):
        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}

        def at(docname, *titles):
            # sections runs from the innermost title out
            return {"docname": docname, "sections": list(reversed(titles))}

        base = doc(
            {
                "X": need("X", **at("net/a", "A", "Limits apply")),
                "Y": need("Y", **at("net/a", "A", "Limits apply")),
                "Z": need("Z", **at("net/a", "A", "Z's section")),
            },
            schema,
        )
        head = doc(
            {
                # X leaves Y behind: a move within the document
                "X": need("X", **at("net/a", "A", "Other")),
                "Y": need("Y", **at("net/a", "A", "Limits apply")),
                # Z goes to another document, under the same titles
                "Z": need("Z", **at("net/b", "A", "Z's section")),
            },
            schema,
        )
        rep = compare(base, head)
        rows = {e["id"]: [f for f, _ in e["rows"]] for e in section(rep, "Changed")}
        self.assertEqual(rows, {"X": [nd.PLACE], "Z": [nd.PLACE]})
        [x] = [e for e in section(rep, "Changed") if e["id"] == "X"]
        self.assertIn("net/a › Limits apply", x["rows"][0][1])
        self.assertIn("net/a › Other", x["rows"][0][1])

    def test_a_new_section_title_is_not_a_move(self):
        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}
        base = doc(
            {i: need(i, docname="net/a", sections=["Old", "A"]) for i in ("X", "Y")},
            schema,
        )
        head = doc(
            {i: need(i, docname="net/a", sections=["New", "A"]) for i in ("X", "Y")},
            schema,
        )
        self.assertEqual(section(compare(base, head), "Changed"), [])

    def test_changed_prose_changes_the_items_under_it(self):
        def prose(text, *sections, items=("X", "Y")):
            return {
                "docname": "net/a",
                "sections": list(sections),
                "text": text,
                "items": list(items),
            }

        needs = {i: need(i) for i in ("X", "Y", "Z")}
        base = {
            **doc(needs),
            derived_fields.SECTION_PROSE: [
                prose("Expectations hold on Linux.", "A"),
                prose("Unchanged.", "A", "B", items=("Z",)),
            ],
        }
        head = {
            **doc(needs),
            derived_fields.SECTION_PROSE: [
                prose("Expectations hold on Linux only.", "A"),
                prose("Unchanged.", "A", "B", items=("Z",)),
            ],
        }
        rep = compare(base, head)
        rows = {e["id"]: [f for f, _ in e["rows"]] for e in section(rep, "Changed")}
        self.assertEqual(rows, {"X": [nd.PROSE_ROW], "Y": [nd.PROSE_ROW]})
        [p] = section(rep, "Prose")
        self.assertEqual(p["id"], "net/a")
        self.assertEqual(p["fields"], [("narrows", "X, Y")])
        self.assertIn("only", p["rows"][0][1])
        self.assertIn("prose of 1 section", nd.counts(rep))
        self.assertIn("net/a", nd.markdown(rep))

    def test_a_change_that_the_text_hides(self):
        def rev(form, with_form=True):
            sec = {"docname": "net/a", "sections": ["A"], "text": "| TCP |  |"}
            sec["items"] = ["X"]
            if with_form:
                sec["form"] = form
            return {**doc({"X": need("X")}), derived_fields.SECTION_PROSE: [sec]}

        # the same text, but the value is in the other cell
        rep = compare(rev("<entry>TCP</><entry></>"), rev("<entry></><entry>TCP</>"))
        [p] = section(rep, "Prose")
        self.assertEqual([f for f, _ in p["rows"]], ["structure"])
        [x] = section(rep, "Changed")
        self.assertEqual([f for f, _ in x["rows"]], [nd.PROSE_ROW])
        # a build without forms compares by the text
        rep = compare(rev(None, with_form=False), rev("<entry></><entry>TCP</>"))
        self.assertEqual(section(rep, "Prose"), [])

    def test_a_new_title_over_the_same_prose_is_no_change(self):
        def prose(*sections):
            return {
                "docname": "net/a",
                "sections": list(sections),
                "text": "Same.",
                "items": ["X"],
            }

        needs = {"X": need("X")}
        base = {**doc(needs), derived_fields.SECTION_PROSE: [prose("A", "Old")]}
        head = {**doc(needs), derived_fields.SECTION_PROSE: [prose("A", "New")]}
        rep = compare(base, head)
        self.assertEqual(section(rep, "Changed"), [])
        self.assertEqual(section(rep, "Prose"), [])

    def test_a_new_document_title_and_introduction(self):
        def prose(title, text, *sections, items=("X",)):
            return {
                "docname": "net/a",
                "sections": [title, *sections],
                "text": text,
                "items": list(items),
            }

        needs = {"X": need("X", sections=["S", "T"], docname="net/a")}
        base = {
            **doc(needs),
            derived_fields.SECTION_PROSE: [
                prose("T", "Old."),
                prose("T", "Same.", "S"),
            ],
        }
        head = {
            **doc({"X": need("X", sections=["S", "T2"], docname="net/a")}),
            derived_fields.SECTION_PROSE: [
                prose("T2", "New."),
                prose("T2", "Same.", "S"),
            ],
        }
        rep = compare(base, head)
        # the document's own prose changed; its section keeps its place
        self.assertEqual([p["id"] for p in section(rep, "Prose")], ["net/a"])
        [x] = section(rep, "Changed")
        self.assertEqual([f for f, _ in x["rows"]], [nd.PROSE_ROW])

    def test_a_section_with_a_new_title_and_new_prose(self):
        def prose(text, *sections, items=("X", "Y")):
            return {
                "docname": "net/a",
                "sections": ["T", *sections],
                "text": text,
                "items": list(items),
            }

        def at(*titles):
            return {"docname": "net/a", "sections": [*reversed(titles), "T"]}

        base = {
            **doc({"X": need("X", **at("Old", "Sub")), "Y": need("Y", **at("Old"))}),
            derived_fields.SECTION_PROSE: [
                prose("Old limit.", "Old"),
                prose("Same.", "Old", "Sub", items=("X",)),
            ],
        }
        head = {
            **doc({"X": need("X", **at("New", "Sub")), "Y": need("Y", **at("New"))}),
            derived_fields.SECTION_PROSE: [
                prose("New limit.", "New"),
                prose("Same.", "New", "Sub", items=("X",)),
            ],
        }
        rep = compare(base, head)
        # the same section, by its items: its subsection keeps its place, and no item
        # moves
        self.assertEqual([p["id"] for p in section(rep, "Prose")], ["net/a › New"])
        rows = {e["id"]: [f for f, _ in e["rows"]] for e in section(rep, "Changed")}
        self.assertEqual(rows, {"X": [nd.PROSE_ROW], "Y": [nd.PROSE_ROW]})

    def test_needs_json_without_prose(self):
        # a revision built before the build recorded prose: no comparison, rather than
        # every section's prose as new, and the report says so
        recorded = {
            **doc({"X": need("X")}),
            derived_fields.SECTION_PROSE: [
                {"docname": "a", "sections": ["A"], "text": "T.", "items": ["X"]}
            ],
        }
        rep = compare(doc({"X": need("X")}), recorded)
        self.assertEqual(section(rep, "Prose"), [])
        self.assertEqual(section(rep, "Changed"), [])
        self.assertIn("not compared: a records none", nd.counts(rep))
        # a revision without the project has no items to narrow
        rep = compare(recorded, nd.EMPTY)
        self.assertNotIn("not compared", nd.counts(rep))

    def test_moves_between_sections_that_keep_their_titles(self):
        def at(*titles):
            return {"docname": "net/a", "sections": list(reversed(titles))}

        def sec(*titles, items=(), text=""):
            return {
                "docname": "net/a",
                "sections": list(titles),
                "text": text,
                "items": list(items),
            }

        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}
        # X and Y swap sections; Z moves into a section that had no items
        base = {
            **doc(
                {
                    "X": need("X", **at("A", "IPv4")),
                    "Y": need("Y", **at("A", "IPv6")),
                    "Z": need("Z", **at("A", "Old home")),
                },
                schema,
            ),
            derived_fields.SECTION_PROSE: [
                sec("A", items=("X", "Y", "Z")),
                sec("A", "IPv4", items=("X",), text="Only IPv4."),
                sec("A", "IPv6", items=("Y",), text="Only IPv6."),
                sec("A", "Old home", items=("Z",)),
                sec("A", "Empty", text="Only on Linux."),
            ],
        }
        head = {
            **doc(
                {
                    "X": need("X", **at("A", "IPv6")),
                    "Y": need("Y", **at("A", "IPv4")),
                    "Z": need("Z", **at("A", "Empty")),
                },
                schema,
            ),
            derived_fields.SECTION_PROSE: [
                sec("A", items=("X", "Y", "Z")),
                sec("A", "IPv4", items=("Y",), text="Only IPv4."),
                sec("A", "IPv6", items=("X",), text="Only IPv6."),
                sec("A", "Old home"),
                sec("A", "Empty", items=("Z",), text="Only on Linux."),
            ],
        }
        rows = {
            e["id"]: [f for f, _ in e["rows"]]
            for e in section(compare(base, head), "Changed")
        }
        self.assertEqual(rows, {"X": [nd.PLACE], "Y": [nd.PLACE], "Z": [nd.PLACE]})

    def test_a_new_outer_title_is_no_change(self):
        def at(*titles):
            return {"docname": "net/a", "sections": list(reversed(titles))}

        def secs(top):
            return [
                {
                    "docname": "net/a",
                    "sections": [top],
                    "text": "Intro.",
                    "items": ["X", "Y"],
                },
                {
                    "docname": "net/a",
                    "sections": [top, "S"],
                    "text": "Limit.",
                    "items": ["X", "Y"],
                },
            ]

        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}
        base = {
            **doc({i: need(i, **at("Old title", "S")) for i in ("X", "Y")}, schema),
            derived_fields.SECTION_PROSE: secs("Old title"),
        }
        head = {
            **doc({i: need(i, **at("New title", "S")) for i in ("X", "Y")}, schema),
            derived_fields.SECTION_PROSE: secs("New title"),
        }
        rep = compare(base, head)
        self.assertEqual(section(rep, "Changed"), [])
        self.assertEqual(section(rep, "Prose"), [])

    def test_a_new_title_beside_a_new_item_is_no_move(self):
        def at(*titles):
            return {"docname": "net/a", "sections": list(reversed(titles))}

        def secs(top, items):
            return [
                {
                    "docname": "net/a",
                    "sections": [top],
                    "text": "Intro.",
                    "items": items,
                },
                {
                    "docname": "net/a",
                    "sections": [top, "S"],
                    "text": "",
                    "items": items,
                },
            ]

        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}
        base = {
            **doc({"X": need("X", **at("Old title", "S"))}, schema),
            derived_fields.SECTION_PROSE: secs("Old title", ["X"]),
        }
        head = {
            **doc(
                {i: need(i, **at("New title", "S")) for i in ("X", "Y")},
                schema,
            ),
            derived_fields.SECTION_PROSE: secs("New title", ["X", "Y"]),
        }
        rep = compare(base, head)
        self.assertEqual(section(rep, "Changed"), [])
        self.assertEqual(section(rep, "Prose"), [])
        self.assertEqual([e["id"] for e in section(rep, "Added")], ["Y"])

    @staticmethod
    def _sections(docname, *specs):
        """needs.json keys for the items and sections of specs: (titles, text, direct
        items, mirrored items), titles outermost first. The items of a section are
        its direct items, those of its subsections, and the mirrored items."""
        schema = {f: {"field_type": "core"} for f in ("docname", "sections")}
        needs = {
            # a title of its own, so that no two items pair as a rename
            i: need(
                i, title=f"Item {i}", docname=docname, sections=list(reversed(titles))
            )
            for titles, _, direct, _ in specs
            for i in direct
        }
        prose = [
            {
                "docname": docname,
                "sections": list(titles),
                "text": text,
                "items": sorted(
                    {
                        i
                        for t, _, direct, _ in specs
                        if tuple(t[: len(titles)]) == tuple(titles)
                        for i in direct
                    }
                    | set(mirrored)
                ),
            }
            for titles, text, _, mirrored in specs
        ]
        return needs, prose, schema

    def _two_docs(self, *docs):
        needs, prose, schema = {}, [], {}
        for d in docs:
            n, p, schema = self._sections(*d)
            needs.update(n)
            prose += p
        return {**doc(needs, schema), derived_fields.SECTION_PROSE: prose}

    def test_a_deleted_section_takes_no_new_title_of_a_sibling(self):
        base = self._two_docs(
            (
                "net/a",
                (("A",), "", (), ()),
                (("A", "S1"), "", ("X",), ()),
                (("A", "S2"), "", ("Y",), ()),
            )
        )
        head = self._two_docs(
            ("net/a", (("A",), "", (), ()), (("A", "T2"), "", ("Y",), ()))
        )
        rep = compare(base, head)
        self.assertEqual(section(rep, "Changed"), [])
        self.assertEqual([e["id"] for e in section(rep, "Removed")], ["X"])

    def test_a_new_title_beside_a_new_section_with_the_same_prose(self):
        base = self._two_docs(
            ("net/a", (("A",), "", (), ()), (("A", "S1"), "", ("X",), ()))
        )
        head = self._two_docs(
            (
                "net/a",
                (("A",), "", (), ()),
                (("A", "T1"), "", ("X", "Y"), ()),
                (("A", "T2"), "", ("Z",), ()),
            )
        )
        rep = compare(base, head)
        self.assertEqual(section(rep, "Changed"), [])
        self.assertEqual([e["id"] for e in section(rep, "Added")], ["Y", "Z"])

    def test_sections_with_no_items_in_common(self):
        def revision(*specs):
            return self._two_docs(("net/a", (("A",), "", (), ()), *specs))

        # each is the other's only candidate: the same section, with a new title
        rep = compare(
            revision((("A", "S1"), "P.", ("X",), ())),
            revision((("A", "T1"), "P.", ("Y",), ())),
        )
        self.assertEqual(section(rep, "Prose"), [])
        # two candidates each: no telling which is which, so the prose of each is
        # removed and added
        rep = compare(
            revision((("A", "S1"), "P.", ("X",), ()), (("A", "S2"), "P.", ("Z",), ())),
            revision((("A", "T1"), "P.", ("Y",), ()), (("A", "T2"), "P.", ("W",), ())),
        )
        self.assertEqual(
            [e["id"] for e in section(rep, "Prose")],
            [f"net/a › {t}" for t in ("S1", "S2", "T1", "T2")],
        )

    def test_the_pairs_with_most_items_in_common_go_first(self):
        def revision(*specs):
            return self._two_docs(("net/a", (("A",), "", (), ()), *specs))

        # S2 is T1, with Z and W; S1 is T2, with X; Y moves from S1 to T1
        rep = compare(
            revision(
                (("A", "S1"), "", ("X", "Y"), ()), (("A", "S2"), "", ("Z", "W"), ())
            ),
            revision(
                (("A", "T1"), "", ("Y", "Z", "W"), ()), (("A", "T2"), "", ("X",), ())
            ),
        )
        self.assertEqual([e["id"] for e in section(rep, "Changed")], ["Y"])

    def test_a_new_title_that_breaks_a_mirror(self):
        # the prose of the TCP section of net/dns narrows the item W of the section
        # of the mirror with the same path of titles
        def revision(net_tcp, swarm_tcp, mirrored):
            return self._two_docs(
                (
                    "net/dns",
                    (("DNS",), "", (), ()),
                    (("DNS", net_tcp), "Only TCP.", ("N",), mirrored),
                ),
                (
                    "swarm/net/dns",
                    (("DNS in a Swarm",), "", (), ()),
                    (("DNS in a Swarm", swarm_tcp), "", ("W",), ()),
                ),
            )

        base = revision("TCP", "TCP", ("W",))
        for head, what in (
            # either section gets a new title: W is narrowed no longer
            (revision("TCP transport", "TCP", ()), "no longer narrows it"),
            (revision("TCP", "Over TCP", ()), "no longer narrows it"),
        ):
            for b, h, why in ((base, head, what), (head, base, "narrows it now")):
                with self.subTest(why=why, head=h is base):
                    rep = compare(b, h)
                    rows = {e["id"]: e["rows"] for e in section(rep, "Changed")}
                    self.assertEqual(list(rows), ["W"])
                    [(row, text)] = rows["W"]
                    self.assertEqual(row, nd.PROSE_ROW)
                    self.assertIn(why, text)
                    [p] = section(rep, "Prose")
                    sign = "+" if why == "narrows it now" else "−"
                    self.assertEqual(p["rows"][0], ("narrows", sign + nd.code("W")))

    def test_a_new_section_without_prose_is_no_change(self):
        needs = {"X": need("X")}
        sec = {"docname": "net/a", "sections": ["A"], "text": "T.", "items": ["X"]}
        new = {"docname": "net/a", "sections": ["A", "B"], "text": "", "items": ["X"]}
        rep = compare(
            {**doc(needs), derived_fields.SECTION_PROSE: [sec]},
            {**doc(needs), derived_fields.SECTION_PROSE: [sec, new]},
        )
        self.assertEqual(section(rep, "Prose"), [])

    def test_the_prose_of_a_readme_names_what_it_governs(self):
        def readme(text):
            return {
                "docname": "net/README",
                "sections": ["Net"],
                "text": text,
                "items": [],
                "governs": ["net/a", "swarm/net/a"],
            }

        needs = {"X": need("X")}
        rep = compare(
            {**doc(needs), derived_fields.SECTION_PROSE: [readme("Old rule.")]},
            {**doc(needs), derived_fields.SECTION_PROSE: [readme("New rule.")]},
        )
        [p] = section(rep, "Prose")
        self.assertEqual(
            p["fields"],
            [
                (
                    "governs",
                    "net/a, swarm/net/a: a rule for every item of these documents",
                )
            ],
        )

    def test_the_same_prose_of_a_readme_that_governs_other_documents(self):
        def readme(governs):
            return {
                "docname": "net/README",
                "sections": ["Net"],
                "text": "A rule.",
                "items": [],
                "governs": governs,
            }

        # each document has an item at both revisions
        needs = {
            "X": {**need("X"), "docname": "net/a"},
            "Y-B": {**need("Y-B", "Other", "Not alike."), "docname": "net/b"},
        }
        rep = compare(
            {**doc(needs), derived_fields.SECTION_PROSE: [readme(["net/a"])]},
            {**doc(needs), derived_fields.SECTION_PROSE: [readme(["net/b"])]},
        )
        [p] = section(rep, "Prose")
        self.assertEqual(
            p["rows"],
            [("governs", f"+{nd.code('net/b')} −{nd.code('net/a')}")],
        )
        self.assertEqual(p["fields"], [])
        # the same documents in another order are no change
        rep = compare(
            {**doc(needs), derived_fields.SECTION_PROSE: [readme(["net/a", "net/b"])]},
            {**doc(needs), derived_fields.SECTION_PROSE: [readme(["net/b", "net/a"])]},
        )
        self.assertEqual(section(rep, "Prose"), [])

    def test_a_revision_without_specs_has_no_items(self):
        rep = compare(nd.EMPTY, doc({"X": need("X")}))
        self.assertEqual([e["id"] for e in section(rep, "Added")], ["X"])


class Escaping(unittest.TestCase):
    def test_word_diff_inside_a_literal(self):
        out = nd.word_diff(
            "Run ``docker network create --ipv6 net``",
            "Run ``docker network create --ipv4=false net``",
        )
        self.assertNotIn("`", out)
        self.assertIn("<del>--ipv6</del><ins>--ipv4=false</ins>", out)

    def test_whitespace_change_is_shown(self):
        self.assertIn(
            "<del>·</del><ins>··</ins>",
            nd.word_diff("invalid address", "invalid  address"),
        )
        self.assertEqual(nd.word_diff("a b", "a b "), "a b<ins>·</ins>")

    def test_code_stays_on_one_line(self):
        self.assertNotIn("\n", nd.render_change(None, "First.\n\nSecond."))
        long = "A sentence that is longer than forty characters."
        self.assertNotIn("\n", nd.render_change(long, long + "\n\n" + long))

    def test_summary_too_long(self):
        rep = compare(nd.EMPTY, doc({f"X{i}": need(f"X{i}") for i in range(50)}))
        limit, nd.SUMMARY_LIMIT = nd.SUMMARY_LIMIT, 500
        try:
            out = nd.summary(rep, "the full report")
        finally:
            nd.SUMMARY_LIMIT = limit
        self.assertIn("too long for the job summary; see the full report", out)
        self.assertNotIn("X49", out)

    def test_reports_escape_titles(self):
        title = "a`b*c<d"
        rep = compare(nd.EMPTY, doc({"X": need("X", title)}))
        for name, out in (
            ("markdown", nd.markdown(rep)),
            ("summary", nd.summary(rep, "r")),
            ("html", nd.html_page(rep)),
        ):
            with self.subTest(report=name):
                self.assertNotIn(title, out)
                self.assertIn("a&#96;b&#42;c&lt;d", out)

    def test_html_has_a_content_security_policy(self):
        rep = compare(nd.EMPTY, doc({"X": need("X")}))
        for name, out in (
            ("report", nd.html_page(rep)),
            ("message", nd.message_page("m")),
        ):
            with self.subTest(page=name):
                head = out.split("</head>", 1)[0]
                self.assertIn(nd.CSP, head)
                self.assertIn("default-src 'none'", nd.CSP)

    def test_attributes_are_quoted(self):
        self.assertEqual(nd.attr('a"b'), "a&quot;b")

    def test_markdown_markup_is_escaped(self):
        for c in "`*_[]\\|~":
            with self.subTest(c=c):
                self.assertNotIn(c, nd.esc(f"a{c}b"))


#: A stand-in for sphinx-build: it fails for a project that holds a file named "broken",
#: and gives a project without items otherwise.
FAKE_SPHINX = """import json, os, sys
src, out = sys.argv[-2:]
if os.path.exists(os.path.join(src, "broken")):
    sys.exit("broken")
os.makedirs(out, exist_ok=True)
with open(os.path.join(out, "needs.json"), "w", encoding="utf-8") as f:
    json.dump({"current_version": "", "versions": {"": {"needs": {}}}}, f)
"""


class Main(unittest.TestCase):
    """needs_diff.py on a repository whose first commit has no project, whose second
    commit has a project that does not build, and whose third commit fixes it."""

    @classmethod
    def setUpClass(cls):
        cls.tmp = tempfile.TemporaryDirectory()
        cls.repo = os.path.join(cls.tmp.name, "repo")
        git = [
            "git",
            "-C",
            cls.repo,
            "-c",
            "user.name=t",
            "-c",
            "user.email=t@example.com",
            "-c",
            "commit.gpgsign=false",
        ]
        os.makedirs(cls.repo)
        subprocess.run(["git", "init", "-q", cls.repo], check=True)
        Path(cls.repo, "README").write_text("", encoding="utf-8")
        subprocess.run(git + ["add", "."], check=True)
        subprocess.run(git + ["commit", "-q", "-m", "no project"], check=True)
        os.makedirs(os.path.join(cls.repo, "proj"))
        Path(cls.repo, "proj", "conf.py").write_text("", encoding="utf-8")
        Path(cls.repo, "proj", "broken").write_text("", encoding="utf-8")
        subprocess.run(git + ["add", "."], check=True)
        subprocess.run(git + ["commit", "-q", "-m", "broken"], check=True)
        subprocess.run(git + ["rm", "-q", "proj/broken"], check=True)
        subprocess.run(git + ["commit", "-q", "-m", "fixed"], check=True)
        cls.conf = os.path.join(cls.tmp.name, "conf.py")
        Path(cls.conf).write_text(
            f"READ_AGAINST_LINKS = {list(READ_AGAINST)!r}\n", encoding="utf-8"
        )
        cls.sphinx = os.path.join(cls.tmp.name, "sphinx-build")
        Path(cls.sphinx).write_text(
            "#!" + sys.executable + "\n" + FAKE_SPHINX, encoding="utf-8"
        )
        os.chmod(cls.sphinx, 0o755)

    @classmethod
    def tearDownClass(cls):
        cls.tmp.cleanup()

    def run_diff(self, base, head, conf=None):
        html = os.path.join(self.tmp.name, "report.html")
        if os.path.exists(html):
            os.remove(html)
        tmpdir = os.path.join(self.tmp.name, "tmpdir")
        os.makedirs(tmpdir, exist_ok=True)
        r = subprocess.run(
            [
                sys.executable,
                str(SCRIPT),
                "--repo",
                self.repo,
                "--project",
                "proj",
                "--sphinx-build",
                self.sphinx,
                "--conf",
                conf or self.conf,
                "--html",
                html,
                "--",
                base,
                head,
            ],
            capture_output=True,
            text=True,
            env={**os.environ, "TMPDIR": tmpdir},
            check=False,
        )
        # whatever the outcome, the run leaves no worktree and no temporary directory
        # behind
        worktrees = subprocess.run(
            ["git", "-C", self.repo, "worktree", "list", "--porcelain"],
            capture_output=True,
            text=True,
            check=True,
        ).stdout
        self.assertEqual(worktrees.count("worktree "), 1, worktrees)
        self.assertEqual(os.listdir(tmpdir), [])
        return r, html

    def test_a_base_without_the_project(self):
        r, html = self.run_diff("HEAD~2", "HEAD")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("HEAD&#126;2 (no specs)", r.stdout)
        self.assertIn("0 changed, 0 added, 0 removed", r.stdout)
        self.assertTrue(os.path.exists(html))

    def test_neither_with_the_project(self):
        r, html = self.run_diff("HEAD~2", "HEAD~2")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("No spec items to compare", r.stdout)
        self.assertIn(
            "No spec items to compare", Path(html).read_text(encoding="utf-8")
        )
        self.assertIn(nd.CSP, Path(html).read_text(encoding="utf-8"))

    def test_a_base_that_does_not_build(self):
        """A base that the toolchain cannot build gives a report that says so, not a
        failure."""
        r, html = self.run_diff("HEAD~1", "HEAD")
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("could not be built", r.stdout)
        self.assertIn("could not be built", Path(html).read_text(encoding="utf-8"))

    def test_a_head_that_does_not_build(self):
        for base in ("HEAD", "HEAD~1"):
            with self.subTest(base=base):
                r, _ = self.run_diff(base, "HEAD~1")
                self.assertNotEqual(r.returncode, 0)
                self.assertIn("sphinx-build failed at HEAD~1", r.stderr)

    def test_a_revision_that_does_not_exist(self):
        r, _ = self.run_diff("no-such-revision", "HEAD")
        self.assertNotEqual(r.returncode, 0)
        self.assertIn("cannot check out no-such-revision", r.stderr)
        self.assertNotIn("Traceback", r.stderr)

    def test_a_conf_without_the_links(self):
        """The links come from conf.py: without them, the tool fails before it builds
        anything."""
        Path(self.tmp.name, "empty.py").write_text("", encoding="utf-8")
        r, html = self.run_diff(
            "HEAD~2", "HEAD", os.path.join(self.tmp.name, "empty.py")
        )
        self.assertNotEqual(r.returncode, 0)
        self.assertIn("does not set READ_AGAINST_LINKS", r.stderr)
        self.assertFalse(os.path.exists(html))

    def test_a_conf_without_a_priced_link(self):
        """A link that READ_AGAINST_EFFORT prices and conf.py does not list fails the
        tool."""
        priced = next(iter(nd.READ_AGAINST_EFFORT))
        conf = os.path.join(self.tmp.name, "unpriced.py")
        Path(conf).write_text(
            f"READ_AGAINST_LINKS = {[x for x in READ_AGAINST if x != priced]!r}\n",
            encoding="utf-8",
        )
        r, html = self.run_diff("HEAD~2", "HEAD", conf)
        self.assertNotEqual(r.returncode, 0)
        self.assertIn(
            f"READ_AGAINST_LINKS does not list {priced}, which READ_AGAINST_EFFORT prices",
            r.stderr,
        )
        self.assertFalse(os.path.exists(html))


# Runs a script with Sphinx and docutils hidden: an import of either raises ImportError.
WITHOUT_SPHINX = """
import os, runpy, sys
for name in ("sphinx", "sphinx_needs", "docutils"):
    sys.modules[name] = None
sys.argv = sys.argv[1:]
sys.path.insert(0, os.path.dirname(sys.argv[0]))
runpy.run_path(sys.argv[0], run_name="__main__")
"""


class WithoutSphinx(unittest.TestCase):
    """needs_diff.py runs without Sphinx: only the build of needs.json at a revision
    needs it."""

    def test_help(self):
        r = subprocess.run(
            [sys.executable, "-c", WITHOUT_SPHINX, str(SCRIPT), "--help"],
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("usage:", r.stdout)

    def test_two_files(self):
        with tempfile.TemporaryDirectory() as tmp:
            base, head = os.path.join(tmp, "a.json"), os.path.join(tmp, "b.json")
            Path(base).write_text(json.dumps(doc({})), encoding="utf-8")
            Path(head).write_text(
                json.dumps(doc({"X-A-B": need("X-A-B")})), encoding="utf-8"
            )
            r = subprocess.run(
                [
                    sys.executable,
                    "-c",
                    WITHOUT_SPHINX,
                    str(SCRIPT),
                    "--base-json",
                    base,
                    "--head-json",
                    head,
                ],
                capture_output=True,
                text=True,
                check=False,
            )
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("0 changed, 1 added, 0 removed", r.stdout)


if __name__ == "__main__":
    unittest.main()
