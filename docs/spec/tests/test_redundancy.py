"""Tests of tools/redundancy.py: which pairs of expectations it reports, and how it
clusters them."""

import contextlib
import io
import json
import os
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
import needs_json
import redundancy as rd

ERR = ":api-error:`network x not found`"
INTENDED = needs_json.conf_links(rd.INTENDED)
FORMS = needs_json.conf_links(rd.FORMS)


def need(
    need_id, title, content, category="contract", need_type="expectation", **links
):
    return {
        "id": need_id,
        "type": need_type,
        "title": title,
        "content": content,
        "category": category,
        "docname": "network/x",
        **links,
    }


def needs(*ns):
    return {n["id"]: n for n in ns}


def candidates(ns, **kw):
    return rd.candidates(ns, INTENDED, FORMS, **kw)


def pairs(*ns):
    return [(p["a"], p["b"]) for p in candidates(needs(*ns))[1]]


class Candidates(unittest.TestCase):
    def test_same_error_and_words(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "X-B",
            "Connect to a missing network fails",
            f"A connect responds 404 with {ERR}.",
        )
        self.assertEqual(pairs(a, b), [("X-A", "X-B")])

    def test_no_shared_observable(self):
        a = need("X-A", "Connect fails", "The connect responds 404.")
        b = need("X-B", "Connect fails", "The connect responds 404.")
        self.assertEqual(pairs(a, b), [])

    def test_different_words(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "X-B",
            "Inspect of a deleted overlay on a worker",
            f"After the leader deletes it, {ERR} comes back.",
        )
        self.assertEqual(pairs(a, b), [])

    def test_strong_observable(self):
        """A shared error text raises the score of a pair whose words share little above
        MIN_SCORE, and a shared API operation does not."""

        def pair(role):
            a = need(
                "X-A",
                "Connect to a missing network fails",
                f"The daemon refuses the connect with :{role}:`x`.",
            )
            b = need(
                "X-B",
                "Inspect of a deleted overlay on a worker",
                f"After the leader deletes it, the daemon answers :{role}:`x`.",
            )
            return pairs(a, b)

        self.assertEqual(pair("api-error"), [("X-A", "X-B")])
        self.assertEqual(pair("api-op"), [])

    def test_widely_named_observable(self):
        """An observable that more than MAX_SHARING expectations name does not make a
        pair."""
        ns = [
            need(
                f"X-{i}",
                "Connect fails",
                "The connect fails with :api-op:`NetworkConnect`.",
            )
            for i in range(rd.MAX_SHARING + 1)
        ]
        self.assertEqual(pairs(*ns), [])
        self.assertEqual(len(pairs(*ns[:2])), 1)

    def test_intended_links(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        for field in INTENDED:
            b = need(
                "X-B",
                "Connect to a missing network fails",
                f"A connect responds 404 with {ERR}.",
                **{field: ["X-A"]},
            )
            self.assertEqual(pairs(a, b), [], field)
        # a link that conf.py does not list does not make a pair intended
        b = need(
            "X-B",
            "Connect to a missing network fails",
            f"A connect responds 404 with {ERR}.",
            requires=["X-A"],
        )
        self.assertEqual(pairs(a, b), [("X-A", "X-B")])

    def test_two_forms_of_one_item(self):
        a = need(
            "X-A-CLI",
            "Connect to a missing network fails",
            f"The connect fails with {ERR}.",
            cli_for=["X"],
        )
        b = need(
            "X-B-CLI",
            "Connect to a missing network fails",
            f"A connect fails with {ERR}.",
            cli_for=["X"],
        )
        self.assertEqual(pairs(a, b), [])

    def test_categories_differ(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "X-B",
            "Connect to a missing network fails",
            f"A connect to it gives {ERR} today.",
            category="detector",
        )
        self.assertEqual(pairs(a, b), [])
        c = need(
            "X-C",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
            category="detector",
        )
        self.assertEqual(pairs(a, c), [("X-A", "X-C")])

    def test_only_expectations(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "REQ-B",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
            need_type="req",
        )
        self.assertEqual(pairs(a, b), [])

    def test_known_pairs(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "X-B",
            "Connect to a missing network fails",
            f"A connect responds 404 with {ERR}.",
        )
        self.assertEqual(candidates(needs(a, b), known=[["X-B", "X-A"]])[1], [])


class Main(unittest.TestCase):
    def test_main(self):
        a = need(
            "X-A",
            "Connect to a missing network fails",
            f"The connect responds 404 with {ERR}.",
        )
        b = need(
            "X-B",
            "Connect to a missing network fails",
            f"A connect responds 404 with {ERR}.",
        )
        with tempfile.TemporaryDirectory() as tmp:

            def path(n):
                return os.path.join(tmp, n)

            Path(path("needs.json")).write_text(
                json.dumps(
                    {"current_version": "", "versions": {"": {"needs": needs(a, b)}}}
                ),
                encoding="utf-8",
            )
            Path(path("known.json")).write_text(
                json.dumps([["X-A", "X-B"]]), encoding="utf-8"
            )
            Path(path("conf.py")).write_text(
                f"INTENDED_PAIR_LINKS = {list(INTENDED)!r}\nFORM_LINKS = {list(FORMS)!r}\n",
                encoding="utf-8",
            )
            conf = ["--conf", path("conf.py")]
            with contextlib.redirect_stdout(io.StringIO()):
                self.assertEqual(
                    rd.main([*conf, path("needs.json"), path("out.json")]), 0
                )
                self.assertEqual(
                    len(json.loads(Path(path("out.json")).read_text(encoding="utf-8"))),
                    1,
                )
                self.assertEqual(
                    rd.main(
                        [
                            *conf,
                            "--known",
                            path("known.json"),
                            path("needs.json"),
                            path("out.json"),
                        ]
                    ),
                    0,
                )
                self.assertEqual(
                    json.loads(Path(path("out.json")).read_text(encoding="utf-8")), []
                )
                self.assertEqual(
                    rd.main([*conf, path("needs.json"), path("out.json"), "2"]), 0
                )
                self.assertEqual(
                    json.loads(Path(path("out.json")).read_text(encoding="utf-8")), []
                )
            with (
                contextlib.redirect_stderr(io.StringIO()),
                self.assertRaises(SystemExit) as e,
            ):
                rd.main([*conf, path("needs.json"), path("out.json"), "x"])
            self.assertEqual(e.exception.code, 2)
            # the links come from conf.py: without them, the tool fails
            Path(path("empty.py")).write_text("", encoding="utf-8")
            err = io.StringIO()
            with contextlib.redirect_stderr(err), self.assertRaises(SystemExit) as e:
                rd.main(
                    ["--conf", path("empty.py"), path("needs.json"), path("out.json")]
                )
            self.assertEqual(e.exception.code, 1)
            self.assertIn("does not set INTENDED_PAIR_LINKS", err.getvalue())


class Clusters(unittest.TestCase):
    def test_join(self):
        ns = [
            need(
                f"X-{c}",
                "Connect to a missing network fails",
                f"The connect responds 404 with {ERR}.",
            )
            for c in "ABC"
        ]
        ns.append(
            need(
                "Y-A",
                "Delete of a missing volume fails",
                "It responds with :api-error:`no such volume`.",
            )
        )
        ns.append(
            need(
                "Y-B",
                "Delete of a missing volume fails",
                "It responds with :api-error:`no such volume`.",
            )
        )
        items, ps = candidates(needs(*ns))
        out = rd.clusters(items, ps)
        self.assertEqual(
            [[i["id"] for i in c["items"]] for c in out],
            [["X-A", "X-B", "X-C"], ["Y-A", "Y-B"]],
        )
        self.assertEqual(len(out[0]["pairs"]), 3)


if __name__ == "__main__":
    unittest.main()
