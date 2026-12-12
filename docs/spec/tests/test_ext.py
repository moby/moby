"""Tests of the parts of the configuration and of the extensions in src/ext that need no
build."""

import itertools
import os
import re
import runpy
import subprocess
import sys
import tempfile
import tomllib
import unittest
from pathlib import Path
from types import SimpleNamespace
from typing import ClassVar
from unittest import mock

SRC = Path(__file__).resolve().parents[1] / "src"
sys.path.insert(0, str(SRC / "ext"))
sys.path.insert(0, str(SRC.parent / "tools"))

import go_sources
import hostreq_coverage
import labels
import limits
import md_needs
import mirrors
import needed_when
import observed_from
import prose_style
import redundancy
import retired_phrases
import scope
import section_prose
import spec_roles
import subsystems
import terms
import vocabulary
from docutils import nodes
from docutils.core import publish_doctree
from docutils.frontend import get_default_settings
from docutils.parsers.rst import Parser
from docutils.utils import new_document
from limits import limits_node
from scope import scope_node
from sphinx import addnodes
from sphinx_needs.directives.need import NeedDirective
from sphinx_needs.directives.needextend import Needextend
from sphinx_needs.nodes import Need
from sphinx_needs.roles.need_ref import NeedRef as NeedRefNode

#: The configuration of the specs.
CONF = runpy.run_path(str(SRC / "conf.py"))

CODES = [
    "task",
    "ctr",
    "node",
    "underlay",
    "client",
    "api:mgr",
    "api:wkr",
    "api:active",
    "api:solo",
    "api",
    "log",
]


class ObservedFrom(unittest.TestCase):
    parse = staticmethod(
        observed_from.parser(CODES, CONF["spec_observed_from_prepositions"])
    )

    def test_parts(self):
        cases = {
            "api:mgr": [([], ["api:mgr"])],
            "task, ctr": [([], ["task"]), ([], ["ctr"])],
            "underlay → task or ctr": [(["underlay"], ["task", "ctr"])],
            "task or ctr → underlay": [(["task", "ctr"], ["underlay"])],
            "task on two nodes": [([], ["task"])],
            "task or ctr on a task-free node": [([], ["task", "ctr"])],
            "api:mgr, api:wkr (on the task's node)": [
                ([], ["api:mgr"]),
                ([], ["api:wkr"]),
            ],
            "underlay (outer destination address)": [([], ["underlay"])],
            "api, ctr → ctr": [([], ["api"]), (["ctr"], ["ctr"])],
            # a narrowing in parentheses can hold "," and "→"
            "underlay (outer source, destination address)": [([], ["underlay"])],
            "underlay (a → b) → task": [(["underlay"], ["task"])],
            # and parentheses
            "api (on a node (a manager))": [([], ["api"])],
            # a word of a narrowing that is also a code, not after "or"
            "ctr on a node": [([], ["ctr"])],
        }
        for value, want in cases.items():
            with self.subTest(value=value):
                parts, errors = self.parse(value)
                self.assertEqual(errors, [])
                self.assertEqual([(p["sent_from"], p["at"]) for p in parts], want)

    def test_errors(self):
        cases = {
            "nowhere": "does not start with a vantage point",
            "api:manager": "does not start with a vantage point",
            "task ctr": "names two vantage points",
            "ctr,": "empty vantage point",
            "→ ctr": "empty vantage point",
            "task → ctr → node": "more than one '→'",
            "api:mgr (x), apu": "does not start with a vantage point",
            # words that are not a narrowing: a typo of a separator or of a code
            "underlay -> task": "in parentheses or start with a preposition",
            "task or ctrr": "in parentheses or start with a preposition",
            "task  or ctr": "in parentheses or start with a preposition",
            "api (on x) or ctr": "in parentheses or start with a preposition",
            # a word that starts like a code is not a second code
            "ctr node-local": "in parentheses or start with a preposition",
            # an arrow in words, and a vantage point in a narrowing
            "underlay to task": "in parentheses or start with a preposition",
            "task from client": "in parentheses or start with a preposition",
            # a preposition that no words follow, as when an edit cuts off the narrowing
            "ctr on": "in parentheses or start with a preposition",
            "ctr ()": "in parentheses or start with a preposition",
            "task → ctr ( )": "in parentheses or start with a preposition",
            "ctr (())": "in parentheses or start with a preposition",
            # two pairs of parentheses, or one that does not enclose all the words
            "api (a) (b)": "in parentheses or start with a preposition",
            # a vantage point with no space before its narrowing
            "api(on a node)": "a space separates a vantage point from the words after it",
            "task → ctr(x)": "a space separates a vantage point from the words after it",
            # another character after a vantage point, which a space would not fix
            "ctr's node": '"\'" follows a vantage point',
            "ctr.": "'.' follows a vantage point",
            "ctr/node": "'/' follows a vantage point",
            "api:mgr on api:wkr": "'api:wkr' in a narrowing is a vantage point",
            "api:mgr on api:wkr.": "'api:wkr' in a narrowing is a vantage point",
            "api:mgr on api:wkr's node": "'api:wkr' in a narrowing is a vantage point",
            "api:mgr (on api:wkr)": "'api:wkr' in a narrowing is a vantage point",
            "task on node or ctr": "'ctr' in a narrowing is a vantage point",
            "task (with node or ctr)": "'ctr' in a narrowing is a vantage point",
            # a parenthesis that is not closed would hide the separators after it
            "ctr on node (1, api": "unbalanced parentheses",
            "ctr on node 1), api": "unbalanced parentheses",
        }
        for value, want in cases.items():
            with self.subTest(value=value):
                _, errors = self.parse(value)
                self.assertEqual(len(errors), 1, errors)
                self.assertIn(want, errors[0])


class ObservedFromWithoutColonCodes(unittest.TestCase):
    """A subsystem whose vantage points have no ':'."""

    parse = staticmethod(
        observed_from.parser(
            ["task", "ctr", "node"], CONF["spec_observed_from_prepositions"]
        )
    )

    def test_parts(self):
        cases = {
            "task (on the same node)": [([], ["task"])],
            "ctr on a node.": [([], ["ctr"])],
            "node → task (any)": [(["node"], ["task"])],
        }
        for value, want in cases.items():
            with self.subTest(value=value):
                parts, errors = self.parse(value)
                self.assertEqual(errors, [])
                self.assertEqual([(p["sent_from"], p["at"]) for p in parts], want)

    def test_errors(self):
        cases = {
            "task (with node or ctr)": "'ctr' in a narrowing is a vantage point",
            "task from node": "in parentheses or start with a preposition",
        }
        for value, want in cases.items():
            with self.subTest(value=value):
                _, errors = self.parse(value)
                self.assertEqual(len(errors), 1, errors)
                self.assertIn(want, errors[0])


class EveryNode(unittest.TestCase):
    """The rule that an expectation whose Applies to paragraph names each node has a
    vantage point that observes each node."""

    PHRASES = CONF["spec_every_node_phrases"]
    SOME = CONF["spec_some_nodes_vantage_points"]

    @staticmethod
    def need(need_id, applies, vantage, type="expectation"):
        content = (
            f"*Applies to:* {applies}\n\nThe statement on any node."
            if applies
            else "On any node, it answers."
        )
        return {"id": need_id, "type": type, "content": content, "vantage": vantage}

    def test_applies_to(self):
        self.assertEqual(
            observed_from.applies_to(
                "*Applies to:* A Swarm, and\nany node\n\nOn every node."
            ),
            "A Swarm, and any node",
        )
        self.assertEqual(
            observed_from.applies_to("On every node.\n\n*Applies to:* is not first"),
            "is not first",
        )
        self.assertEqual(observed_from.applies_to("On every node."), "")
        self.assertEqual(observed_from.applies_to(None), "")

    def test_problems(self):
        needs = {
            n["id"]: n
            for n in (
                self.need("ANY", "A Swarm, and any node of it", ["api:active"]),
                self.need("EVERY", "A Swarm, and EVERY node of it", ["api:active"]),
                # vantage points that together miss the workers, or the workers that are
                # not active
                self.need("MGR", "A Swarm, and any node of it", ["api:mgr"]),
                self.need(
                    "MGR-ACTIVE",
                    "A Swarm, and any node of it",
                    ["api:mgr", "api:active"],
                ),
                # vantage points that together observe each node, and a vantage point
                # outside the classes of node
                self.need(
                    "WIDE", "A Swarm, and any node of it", ["api:mgr", "api:wkr"]
                ),
                self.need(
                    "NODE", "A Swarm, and any node of it", ["api:active", "node"]
                ),
                # a phrase only inside a word, or only in the statement
                self.need("MANY", "A Swarm whose many nodes answer", ["api:active"]),
                self.need("NONE", None, ["api:active"]),
                # no vantage point, and an item that is not an expectation
                self.need("UNPARSED", "Any node", []),
                self.need("REQ", "Any node", ["api:active"], type="req"),
            )
        }
        found = observed_from.every_node_problems(needs, self.PHRASES, self.SOME)
        self.assertEqual(
            [(n["id"], m.split(",")[0]) for n, m in found],
            [
                ("ANY", "its Applies to paragraph says 'any node'"),
                ("EVERY", "its Applies to paragraph says 'EVERY node'"),
                ("MGR", "its Applies to paragraph says 'any node'"),
                ("MGR-ACTIVE", "its Applies to paragraph says 'any node'"),
            ],
        )
        messages = {n["id"]: m for n, m in found}
        self.assertIn(
            "api:mgr, together observe no active worker, paused worker or drained worker:",
            messages["MGR"],
        )
        self.assertIn(
            "together observe no paused worker or drained worker:",
            messages["MGR-ACTIVE"],
        )

    def test_allowed(self):
        """An allowed item is not reported, and an allowed item that no longer breaks
        the rule is."""
        needs = {
            n["id"]: n
            for n in (
                self.need("ANY", "Any node", ["api:active"]),
                self.need("FIXED", "An active node", ["api:active"]),
            )
        }
        found = observed_from.every_node_problems(
            needs, self.PHRASES, self.SOME, allowed={"ANY", "FIXED"}
        )
        self.assertEqual([n["id"] for n, _ in found], ["FIXED"])
        self.assertIn("remove it from spec_every_node_allowed", found[0][1])

    def test_unknown_allowed(self):
        """An ID that no item has, or that names an item other than an expectation."""
        needs = {
            "ANY": self.need("ANY", "Any node", ["api:active"]),
            "HOST": self.need("HOST", "Any node", ["api:active"], type="hostreq"),
        }
        self.assertEqual(
            observed_from.unknown_allowed(needs, ["GONE", "ANY", "HOST", "ALSO-GONE"]),
            ["ALSO-GONE", "GONE", "HOST"],
        )

    def test_without_phrases(self):
        needs = {"ANY": self.need("ANY", "Any node", ["api:active"])}
        self.assertEqual(observed_from.every_node_problems(needs, [], self.SOME), [])
        self.assertEqual(observed_from.every_node_problems(needs, self.PHRASES, []), [])


class NeededWhen(unittest.TestCase):
    PHRASES: ClassVar[dict] = {
        "a": "The option a is set",
        "b": "The node is in B",
        "c": "IPv6 is on: the node has it",
    }

    def test_settings_sentence(self):
        sentence = needed_when.settings_sentence
        self.assertIsNone(sentence([], self.PHRASES))
        self.assertEqual(sentence(["b"], self.PHRASES), "The node is in B.")
        # in the order of the phrases, whatever the order of when
        self.assertEqual(
            sentence(["c", "a"], self.PHRASES),
            "The option a is set and IPv6 is on: the node has it.",
        )
        self.assertEqual(
            sentence(["b", "c", "a"], self.PHRASES),
            "The option a is set, the node is in B and IPv6 is on: the node has it.",
        )
        # a name without a phrase, which the schema reports, last and as code
        self.assertEqual(
            sentence(["x", "a"], self.PHRASES), "The option a is set and ``x``."
        )

    def test_settings_parts(self):
        # the directive parses each part once, and joins the parts with their followers
        parts = needed_when.settings_parts
        self.assertEqual(parts([], self.PHRASES), ([], []))
        self.assertEqual(
            parts(["c", "b", "a"], {**self.PHRASES, "c": "IPv6 is on."}),
            (
                [
                    ("a", "The option a is set"),
                    ("b", "the node is in B"),
                    ("c", "IPv6 is on"),
                ],
                [", ", " and ", "."],
            ),
        )
        self.assertEqual(
            parts(["x", "b"], self.PHRASES),
            ([("b", "The node is in B"), ("x", "``x``")], [" and ", "."]),
        )

    def test_conf_phrases_start_with_a_capital(self):
        for name, phrase in CONF["WHEN"].items():
            with self.subTest(name=name):
                self.assertTrue(phrase[:1].isupper())
                self.assertFalse(phrase.endswith("."))


class NodeRequirements(unittest.TestCase):
    def test_not_needing(self):
        req = {"id": "R", "platforms": ["linux"]}
        exps = [
            {"id": "E1", "docname": "net/a", "platforms": ["linux"], "requires": ["R"]},
            {
                "id": "E2",
                "docname": "net/a",
                "platforms": ["linux", "windows"],
                "requires": [],
            },
            {"id": "E3", "docname": "net/a", "platforms": ["windows"]},
            {"id": "E4", "docname": "net/a", "platforms": ["linux"], "pins": ["R"]},
            {"id": "E5", "docname": "net/c", "platforms": ["linux"]},
        ]
        # not E1, which requires it, E3, of another platform, E4, which pins it, nor E5,
        # of another document
        self.assertEqual(needed_when.not_needing(req, exps, ["net/a", "net/b"]), ["E2"])


class HostreqCoverage(unittest.TestCase):
    SUBSYSTEMS: ClassVar[dict] = {
        "net": {
            "specs": {"N": {"a": {}, "b": {}}, "M": {"c": {}}},
            "specs_phrase": "net specs",
        },
        "swarm/net": {
            "extends": ["net"],
            "specs": {"S": {"a": {}, "own": {}}},
            "specs_phrase": "Swarm specs",
        },
    }
    DOCS: ClassVar[set] = {
        "net/a",
        "net/b",
        "net/c",
        "swarm/net/a",
        "swarm/net/own",
        "net/README",
    }

    def covered(self, docname, req_id=None, cover=None):
        s = {k: dict(v) for k, v in self.SUBSYSTEMS.items()}
        for subsystem, entry in (cover or {}).items():
            s[subsystem]["hostreqs_cover"] = entry
        return hostreq_coverage.covered_documents(docname, s, self.DOCS, req_id)

    def test_covered_documents(self):
        # the documents of the spec, then those that mirror them
        self.assertEqual(self.covered("net/b"), ["net/a", "net/b", "swarm/net/a"])
        self.assertEqual(self.covered("net/c"), ["net/c"])
        self.assertEqual(
            self.covered("swarm/net/own"), ["swarm/net/a", "swarm/net/own"]
        )
        # a document of no spec
        self.assertEqual(self.covered("net/README"), [])

    def test_hostreqs_cover(self):
        cover = {
            "net": {"c": ["swarm/net"], "M-HOST-X": ["net/a"]},
            "swarm/net": {"own": ["net/c", "net/README"]},
        }
        # under the document: a subsystem gives each of its spec documents that exists
        self.assertEqual(
            self.covered("net/c", cover=cover),
            ["net/c", "swarm/net/a", "swarm/net/own"],
        )
        # under the ID too, for that requirement only
        self.assertEqual(
            self.covered("net/c", "M-HOST-X", cover),
            ["net/c", "swarm/net/a", "swarm/net/own", "net/a"],
        )
        self.assertEqual(
            self.covered("net/a", "M-HOST-X", cover), ["net/a", "net/b", "swarm/net/a"]
        )
        # documents, which need not be spec documents
        self.assertEqual(
            self.covered("swarm/net/own", cover=cover),
            ["swarm/net/a", "swarm/net/own", "net/c", "net/README"],
        )
        # a document of the spec without its own entry
        self.assertEqual(
            self.covered("swarm/net/a", cover=cover), ["swarm/net/a", "swarm/net/own"]
        )

    def test_listed_documents(self):
        listed = hostreq_coverage.listed_documents
        self.assertEqual(
            listed(["net", "swarm/net/own", "net/a"], self.SUBSYSTEMS, self.DOCS),
            ["net/a", "net/b", "net/c", "swarm/net/own"],
        )
        # a document that does not exist names nothing
        self.assertEqual(listed(["net/gone"], self.SUBSYSTEMS, self.DOCS), [])
        # a subsystem also stands for the spec documents of the subsystems under its
        # directory, and a directory that only starts with its name is not under it
        s = {
            **self.SUBSYSTEMS,
            "swarm": {"specs": {}},
            "swarmish": {"specs": {"X": {"z": {}}}},
        }
        self.assertEqual(
            listed(["swarm"], s, {*self.DOCS, "swarmish/z"}),
            ["swarm/net/a", "swarm/net/own"],
        )
        self.assertEqual(listed(["net"], s, self.DOCS), ["net/a", "net/b", "net/c"])

    def test_coverage_text(self):
        s = {k: dict(v) for k, v in self.SUBSYSTEMS.items()}
        s["net"]["hostreqs_cover"] = {
            "a": ["net", "swarm/net"],
            "N-HOST-X": ["net", "swarm/net"],
            "c": ["swarm/net/a", "swarm/net/own"],
        }
        s["swarm/net"]["hostreqs_cover"] = {"S-HOST-Y": ["net"]}
        self.assertEqual(
            hostreq_coverage.coverage_text("net", s),
            "The requirements of :doc:`/net/a`, and :need:`N-HOST-X`, cover every document of the net "
            "specs and of the Swarm specs. The requirements of :doc:`/net/c` also cover "
            ":doc:`/swarm/net/a` and :doc:`/swarm/net/own`.",
        )
        # one ID covers; a list without the subsystem itself, or a subsystem that holds
        # it, gives "also"
        self.assertEqual(
            hostreq_coverage.coverage_text("swarm/net", s),
            ":need:`S-HOST-Y` also covers every document of the net specs.",
        )
        s["swarm"] = {"specs": {}, "specs_phrase": "Swarm-wide specs"}
        s["swarm/net"]["hostreqs_cover"] = {"S-HOST-Y": ["swarm"]}
        self.assertEqual(
            hostreq_coverage.coverage_text("swarm/net", s),
            ":need:`S-HOST-Y` covers every document of the Swarm-wide specs.",
        )
        self.assertEqual(
            hostreq_coverage.coverage_text("swarm/net", self.SUBSYSTEMS), ""
        )

    def test_conf(self):
        s = CONF["SUBSYSTEMS"]
        for subsystem, entry in s.items():
            for key, values in entry.get("hostreqs_cover", {}).items():
                for v in values:
                    with self.subTest(subsystem=subsystem, key=key, value=v):
                        self.assertTrue(v not in s or "specs_phrase" in s[v], v)
        self.assertEqual(
            hostreq_coverage.coverage_text("swarm/network", s),
            "The requirements of :doc:`/swarm/network/swarm-networking` also cover every document of "
            "the networking specs. :need:`SWARM-HOST-FIREWALL-MANAGER-PORTS` covers every document of the "
            "Swarm specs.",
        )


class MirroringNone(unittest.TestCase):
    def test_mirroring_none(self):
        # a fixture subsystem with a document that mirrors one and a document that
        # mirrors none
        s = {
            "net": {"specs": {"N": {"x": {}}}},
            "swarm/net": {"extends": ["net"], "specs": {"S": {"x": {}, "y": {}}}},
        }
        docs = {"net/x", "swarm/net/x", "swarm/net/y"}
        self.assertEqual(mirrors.mirroring_none(s, "swarm/net", docs), ["swarm/net/y"])
        # a subsystem that extends none mirrors no document; a spec document that does
        # not exist is left out
        self.assertEqual(mirrors.mirroring_none(s, "net", docs), ["net/x"])
        self.assertEqual(
            mirrors.mirroring_none(s, "swarm/net", {"net/x", "swarm/net/x"}), []
        )


class Subsystems(unittest.TestCase):
    """A nested subsystem: the longest directory that SUBSYSTEMS lists, and the values
    of the subsystems that it extends."""

    SUBSYSTEMS: ClassVar[dict] = {
        "network": {
            "observed_from": ["ctr", "node"],
            "when": ["iptables"],
            "hostreq_tags": ["kernel"],
        },
        "swarm": {"observed_from": ["task", "node"], "when": ["swarm"]},
        "swarm/network": {
            "extends": ["network", "swarm"],
            "specs": {"SWARM": {"x": {"A": "Area"}}},
        },
        "swarm/storage": {"extends": ["swarm"], "observed_from": ["log"]},
        "api": {},
        "shared": {"observed_from": ["api", "log"]},
    }

    def test_subsystem_of(self):
        for docname, want in (
            ("network/x", "network"),
            ("network/templates/x", "network"),
            ("swarm/network/x", "swarm/network"),
            ("swarm/network/sub/x", "swarm/network"),
            ("swarm/README", "swarm"),
            ("swarm/other/x", "swarm"),
            ("storage/x", "storage"),
            ("README", ""),
        ):
            with self.subTest(docname=docname):
                self.assertEqual(
                    subsystems.subsystem_of(docname, self.SUBSYSTEMS), want
                )

    def test_readme_of(self):
        for subsystem, want in (
            ("swarm/network", "swarm/network/README"),
            ("", "README"),
            ("shared", "README"),
        ):
            with self.subTest(subsystem=subsystem):
                self.assertEqual(subsystems.readme_of(subsystem, "shared"), want)

    def test_inherited(self):
        s = self.SUBSYSTEMS
        self.assertEqual(
            subsystems.inherited(s, "swarm/network", "observed_from"),
            ["ctr", "node", "task"],
        )
        self.assertEqual(
            subsystems.inherited(s, "swarm/network", "when"), ["iptables", "swarm"]
        )
        self.assertEqual(
            subsystems.inherited(s, "swarm/network", "hostreq_tags"), ["kernel"]
        )
        self.assertEqual(
            subsystems.inherited(s, "swarm/storage", "observed_from"),
            ["log", "task", "node"],
        )
        self.assertEqual(
            subsystems.inherited(s, "swarm/network", "specs"),
            {"SWARM": {"x": {"A": "Area"}}},
        )
        # nothing leaks to the subsystems that are extended
        self.assertEqual(
            subsystems.inherited(s, "network", "observed_from"), ["ctr", "node"]
        )
        self.assertIsNone(subsystems.inherited(s, "swarm", "hostreq_tags"))
        self.assertIsNone(subsystems.inherited(s, "storage", "observed_from"))
        # every subsystem that SUBSYSTEMS lists has the values of the shared entry,
        # after its lineage's
        self.assertEqual(
            subsystems.inherited(s, "swarm/storage", "observed_from", "shared"),
            ["log", "task", "node", "api"],
        )
        self.assertEqual(
            subsystems.inherited(s, "network", "observed_from", "shared"),
            ["ctr", "node", "api", "log"],
        )
        self.assertEqual(
            subsystems.inherited(s, "swarm/network", "when", "shared"),
            ["iptables", "swarm"],
        )
        self.assertEqual(
            subsystems.inherited(s, "shared", "observed_from", "shared"), ["api", "log"]
        )
        # a listed subsystem with no values of its own nor of its lineage has those of
        # the shared entry
        self.assertIsNone(subsystems.inherited(s, "api", "observed_from"))
        self.assertEqual(
            subsystems.inherited(s, "api", "observed_from", "shared"), ["api", "log"]
        )
        # a subsystem that SUBSYSTEMS does not list has none
        self.assertIsNone(subsystems.inherited(s, "storage", "observed_from", "shared"))

    def test_shared_readme_vantage_points(self):
        """A vantage point that the rules of README.rst, authoring.rst or
        swarm/README.rst name, such as ``api:solo`` in the rule for the response to a
        swarm init or join, is a value of that document's entry or of SHARED, so that
        every subsystem that follows the document can list it."""
        s, shared = CONF["SUBSYSTEMS"], CONF["SHARED"]
        for readme, entry in (
            ("README.rst", shared),
            ("authoring.rst", shared),
            ("swarm/README.rst", "swarm"),
        ):
            text = (SRC / readme).read_text(encoding="utf-8")
            named = {c for c in CONF["OBSERVED_FROM"] if f"``{c}``" in text}
            with self.subTest(readme=readme):
                self.assertTrue(
                    named
                    <= set(subsystems.inherited(s, entry, "observed_from", shared)),
                    named
                    - set(subsystems.inherited(s, entry, "observed_from", shared)),
                )

    def test_extended_by(self):
        s = self.SUBSYSTEMS
        self.assertEqual(
            subsystems.extended_by(s, "swarm"),
            ["swarm", "swarm/network", "swarm/storage"],
        )
        self.assertEqual(
            subsystems.extended_by(s, "network"), ["network", "swarm/network"]
        )
        self.assertEqual(subsystems.extended_by(s, "swarm/network"), ["swarm/network"])
        self.assertEqual(subsystems.extended_by(s, "storage"), ["storage"])
        # every subsystem has the values of the shared entry
        self.assertEqual(subsystems.extended_by(s, "shared", "shared"), list(s))
        self.assertEqual(
            subsystems.extended_by(s, "network", "shared"), ["network", "swarm/network"]
        )

    def test_mirror_of(self):
        docs = {
            "network/x",
            "network/sub/y",
            "swarm/x",
            "swarm/network/x",
            "swarm/network/sub/y",
            "swarm/network/z",
            "swarm/storage/x",
            "storage/x",
        }
        # swarm/x also exists: the first in the lineage, network before swarm
        for docname, want in (
            ("swarm/network/x", "network/x"),
            ("swarm/network/sub/y", "network/sub/y"),
            ("swarm/storage/x", "swarm/x"),
            # no document of the same path in an extended subsystem
            ("swarm/network/z", "swarm/network/z"),
            # a subsystem that extends none
            ("network/x", "network/x"),
            ("storage/x", "storage/x"),
        ):
            with self.subTest(docname=docname):
                self.assertEqual(
                    subsystems.mirror_of(docname, self.SUBSYSTEMS, docs), want
                )

    def test_lineage_errors(self):
        with self.assertRaisesRegex(
            ValueError, "extends 'nope', which SUBSYSTEMS does not list"
        ):
            subsystems.lineage({"a": {"extends": ["nope"]}}, "a")
        with self.assertRaisesRegex(ValueError, "a subsystem does not extend itself"):
            subsystems.lineage({"a": {"extends": ["b"]}, "b": {"extends": ["a"]}}, "a")

    def test_check_codes(self):
        ok = {
            "a": {"specs": {"A": {"x": {"ONE": "One"}, "y": {"TWO": "Two"}}}},
            "b": {"extends": ["a"], "specs": {"B": {"x": {"ONE": "One"}}}},
        }
        subsystems.check_codes(ok, ["REQ"], ["HOST"])
        for bad, error in (
            (
                {**ok, "c": {"specs": {"A": {"z": {}}}}},
                "the spec code A is also a spec of 'a'",
            ),
            # in a subsystem that extends the other
            (
                {**ok, "b": {"extends": ["a"], "specs": {"A": {}}}},
                "the spec code A is also a spec of 'a'",
            ),
            ({**ok, "c": {"specs": {"REQ": {}}}}, "REQ is not a spec code"),
            (
                {"a": {"specs": {"A": {"x": {"ONE": "One"}, "y": {"ONE": "Two"}}}}},
                "an area of the spec A is in two",
            ),
            (
                {"a": {"specs": {"A": {"x": {"HOST": "Hosts"}}}}},
                "HOST, an area of the spec A, is not an area code",
            ),
            ({"a": {"extends": ["nope"], "specs": {}}}, "extends 'nope'"),
        ):
            with (
                self.subTest(error=error),
                self.assertRaisesRegex(ValueError, re.escape(error)),
            ):
                subsystems.check_codes(bad, ["REQ"], ["HOST"])

    def test_conf(self):
        """Each subsystem of the specs extends only subsystems that SUBSYSTEMS lists,
        without a cycle."""
        for name in CONF["SUBSYSTEMS"]:
            with self.subTest(subsystem=name):
                self.assertEqual(subsystems.lineage(CONF["SUBSYSTEMS"], name)[0], name)
        subsystems.check_codes(
            CONF["SUBSYSTEMS"], CONF["_PREFIXES"], CONF["_TYPE_WORDS"].values()
        )


class Terms(unittest.TestCase):
    """How ext/terms.py reads the words of a term and of the text, and where it places a
    term."""

    SUBSYSTEMS = Subsystems.SUBSYSTEMS

    def words(self, text):
        return terms.text_words(text)

    def test_case_plural_and_possessive_fold(self):
        term = self.words("node's address")
        for text in ("the Node's Addresses", "a node address", "nodes addresses"):
            with self.subTest(text=text):
                self.assertEqual(terms.matches(term, self.words(text)), 1)
        self.assertEqual(
            terms.matches(self.words("policy"), self.words("the policies")), 1
        )

    def test_articles_fold_only_in_an_indefinite_term(self):
        indefinite = terms.term_words("names a network")
        for text in ("names a network", "names an network", "names the network"):
            with self.subTest(text=text):
                self.assertEqual(terms.matches(indefinite, self.words(text)), 1)
        definite = terms.term_words("The ingress network")
        self.assertEqual(terms.matches(definite, self.words("the ingress network")), 1)
        for text in ("an ingress network", "a ingress network"):
            with self.subTest(text=text):
                self.assertEqual(terms.matches(definite, self.words(text)), 0)

    def test_a_hyphenated_word_is_one_word(self):
        self.assertEqual(
            terms.matches(self.words("empty"), self.words("a non-empty field")), 0
        )
        self.assertEqual(
            terms.matches(self.words("restores"), self.words("live-restore")), 0
        )

    def test_a_break_ends_a_match(self):
        self.assertEqual(
            terms.matches(
                self.words("published port"),
                [*self.words("published"), None, *self.words("port")],
            ),
            0,
        )

    def test_a_literal_matches_only_itself(self):
        term = [*self.words("valid"), terms.literal_word("ndots")]
        self.assertEqual(
            terms.matches(term, [*self.words("a valid"), terms.literal_word("ndots")]),
            1,
        )
        self.assertEqual(terms.matches(term, self.words("a valid ndots")), 0)

    def paragraph(self, *children):
        para = nodes.paragraph()
        para.extend(children)
        return para

    def test_a_quoted_phrase_is_no_use(self):
        para = self.paragraph(
            nodes.Text('Examples are "published '),
            nodes.literal("", "x"),
            nodes.Text(' port" and a published port.'),
        )
        self.assertEqual(
            terms.matches(self.words("published port"), terms.words_of(para)), 1
        )

    def test_an_odd_number_of_quotes_is_counted(self):
        # the build warns about such a block, whichever comes first: the stray quote or
        # a quoted phrase
        for text in (
            'A 3" pipe joins a user-defined network.',
            'A 3" pipe and the "user-defined network" term.',
            'The "user-defined network" term and a 3" pipe.',
        ):
            with self.subTest(text=text):
                self.assertEqual(
                    terms.quote_count(self.paragraph(nodes.Text(text))) % 2, 1
                )
        ref = addnodes.pending_xref("", nodes.inline("", '3" pipe'), refexplicit=True)
        para = self.paragraph(
            nodes.Text('The "user-defined network" term and a '), ref, nodes.Text(".")
        )
        self.assertEqual(terms.quote_count(para), 3)
        para = self.paragraph(
            nodes.Text('The "user-defined network" term and a 3 in. pipe.')
        )
        self.assertEqual(terms.quote_count(para), 2)

    def test_an_item_title_is_read_as_a_text_block(self):
        # a quoted phrase in an item's title is no use, and an odd number of quotes in
        # it warns
        def read(title):
            doctree = nodes.document(None, None)
            need = Need(ids=["NET-TEST-TITLE"])
            need.line = 7
            doctree += need
            t = terms.Terms(self.SUBSYSTEMS, ["network/a"])
            with mock.patch.object(terms, "LOGGER") as logger:
                t.add_doctree("network/a", doctree, {"NET-TEST-TITLE": title})
            return t.texts, logger.warning.call_args_list

        texts, warnings = read('Refuses a "user-defined network" name')
        self.assertEqual(warnings, [])
        self.assertEqual(texts[0][3:], ("NET-TEST-TITLE", 7))
        self.assertEqual(
            terms.matches(self.words("user-defined network"), texts[0][1]), 0
        )
        self.assertEqual(terms.matches(self.words("name"), texts[0][1]), 1)
        texts, warnings = read("Refuses a user-defined network name")
        self.assertEqual(
            terms.matches(self.words("user-defined network"), texts[0][1]), 1
        )
        self.assertEqual(warnings, [])
        _, warnings = read('Refuses a 3" pipe')
        self.assertEqual(len(warnings), 1)
        self.assertTrue(
            warnings[0]
            .args[0]
            .startswith("NET-TEST-TITLE: a text block holds an odd number")
        )
        self.assertEqual(warnings[0].kwargs["location"], ("network/a", 7))

    def test_a_reference_with_text_of_its_own_is_a_boundary(self):
        ref = addnodes.pending_xref("", nodes.inline("", "network"), refexplicit=True)
        para = self.paragraph(
            nodes.Text("A pipe joins a user-defined "), ref, nodes.Text(".")
        )
        self.assertEqual(
            terms.matches(self.words("user-defined network"), terms.words_of(para)), 0
        )
        ref = addnodes.pending_xref(
            "", nodes.inline("", "user-defined network"), refexplicit=True
        )
        para = self.paragraph(nodes.Text("A pipe joins a "), ref, nodes.Text("."))
        self.assertEqual(
            terms.matches(self.words("user-defined network"), terms.words_of(para)), 1
        )
        ref = nodes.reference("", "network", refuri="https://example.com")
        para = self.paragraph(nodes.Text("A user-defined "), ref, nodes.Text("."))
        self.assertEqual(
            terms.matches(self.words("user-defined network"), terms.words_of(para)), 0
        )

    def test_the_dfn_is_no_use(self):
        dfn = nodes.emphasis("", "flow", classes=["dfn"])
        para = self.paragraph(nodes.Text("A "), dfn, nodes.Text(" is a flow."))
        self.assertEqual(terms.matches(self.words("flow"), terms.words_of(para)), 1)

    def test_a_dfn_takes_the_literal_after_it(self):
        dfn = nodes.emphasis("", "valid", classes=["dfn"])
        self.paragraph(
            nodes.Text("A "),
            dfn,
            nodes.Text(" "),
            nodes.literal("", "ndots"),
            nodes.Text(" is"),
        )
        term, text = terms.dfn_term(dfn)
        self.assertEqual(text, "valid ndots")
        self.assertEqual(
            term, [*terms.term_words("valid"), terms.literal_word("ndots")]
        )

    def test_a_dfn_takes_the_literal_after_a_line_break(self):
        # make fmt can wrap the line between the :dfn: and the literal
        dfn = nodes.emphasis("", "valid", classes=["dfn"])
        self.paragraph(
            nodes.Text("A "),
            dfn,
            nodes.Text("\n"),
            nodes.literal("", "ndots"),
            nodes.Text(" is"),
        )
        term, text = terms.dfn_term(dfn)
        self.assertEqual(text, "valid ndots")
        self.assertEqual(
            term, [*terms.term_words("valid"), terms.literal_word("ndots")]
        )

    def test_a_dfn_takes_no_literal_after_a_word(self):
        dfn = nodes.emphasis("", "valid", classes=["dfn"])
        self.paragraph(
            nodes.Text("A "), dfn, nodes.Text(" or "), nodes.literal("", "ndots")
        )
        self.assertEqual(terms.dfn_term(dfn)[1], "valid")

    def test_in_introduction(self):
        section = nodes.section()
        section += nodes.title("", "S")
        intro = nodes.paragraph("", "Before.")
        section += intro
        container = nodes.container()
        container += Need()
        section += container
        after_item = nodes.paragraph("", "After an item.")
        section += after_item
        sub = nodes.section()
        sub += nodes.title("", "T")
        sub_intro = nodes.paragraph("", "In the subsection.")
        sub += sub_intro
        section += sub
        after_sub = nodes.paragraph("", "After a subsection.")
        section += after_sub
        self.assertTrue(terms.in_introduction(intro))
        self.assertTrue(terms.in_introduction(sub_intro))
        self.assertFalse(terms.in_introduction(after_item))
        self.assertFalse(terms.in_introduction(after_sub))
        # a paragraph of a list is where its list is
        for before in (True, False):
            listed = nodes.paragraph("", "In a list.")
            bullets = nodes.bullet_list()
            bullets += nodes.list_item("", listed)
            section.insert(1 if before else len(section), bullets)
            with self.subTest(before=before):
                self.assertEqual(terms.in_introduction(listed), before)

    def test_reach(self):
        t = terms.Terms(
            self.SUBSYSTEMS,
            [
                "README",
                "authoring",
                "network/README",
                "network/a",
                "swarm/network/a",
                "swarm/README",
                "api/x",
            ],
        )
        self.assertTrue(t.reaches("network/README", "swarm/network/a"))
        self.assertTrue(t.reaches("README", "api/x"))
        self.assertFalse(t.reaches("swarm/README", "network/a"))
        self.assertFalse(t.reaches("network/README", "README"))
        self.assertFalse(t.reaches("network/README", "authoring"))

    def test_narrowest(self):
        t = terms.Terms(
            self.SUBSYSTEMS,
            [
                "README",
                "authoring",
                "principles",
                "network/README",
                "network/a",
                "network/b",
                "swarm/README",
            ]
            + ["swarm/network/a"],
            ["authoring"],
        )
        cases = [
            (
                [("network/a", ("S", "T")), ("network/a", ("S",))],
                terms.Place("network/a", ("S",)),
            ),
            ([("network/a", ("S",)), ("network/a", ("U",))], terms.Place("network/a")),
            # swarm/network/a mirrors network/a: one family, so the introduction covers
            # both
            (
                [("network/a", ("S",)), ("swarm/network/a", ("S",))],
                terms.Place("network/a", ("S",)),
            ),
            (
                [("network/a", ()), ("network/b", ())],
                terms.Place("network/README", readme=True),
            ),
            (
                [("network/a", ()), ("swarm/README", ())],
                terms.Place("README", readme=True),
            ),
            ([("authoring", ())], terms.Place("README", readme=True)),
            # a document of no subsystem that is for readers, such as principles.rst,
            # has an introduction
            ([("principles", ())], terms.Place("principles")),
            (
                [("principles", ()), ("network/a", ())],
                terms.Place("README", readme=True),
            ),
        ]
        for uses, want in cases:
            with self.subTest(uses=uses):
                found = t.narrowest(
                    [(d, p, None, 1) for d, p in uses], "network/README"
                )
                self.assertEqual(found, want)

    def test_place_text(self):
        # the warnings name a place so
        for place, want in (
            (terms.Place("network/README", readme=True), "network/README.rst"),
            (
                terms.Place("network/a", ("S", "T")),
                "the introduction of 'S > T' in network/a.rst",
            ),
            (terms.Place("network/a"), "the introduction of network/a.rst"),
        ):
            with self.subTest(want=want):
                self.assertEqual(str(place), want)
        # and a failed comparison names a place so
        self.assertEqual(
            repr(terms.Place("network/a", ("S",))), "Place('network/a', ('S',), False)"
        )

    def test_lineage_of_a_subsystem_that_extends_an_unlisted_one(self):
        # SUBSYSTEMS's own check reports the error; a term of the subsystem reaches its
        # documents
        t = terms.Terms({"a": {"extends": ["nope"]}}, ["a/x"])
        self.assertEqual(t.lineage("a/x"), ["a", ""])
        self.assertTrue(t.reaches("a/README", "a/x"))


class SpecDocuments(unittest.TestCase):
    def test_listed(self):
        # the documents of the toctrees, in order, once, that have a scope directive, or
        # all
        toctree = ["a", "rules", "b", "a"]
        self.assertEqual(scope.listed_documents(toctree, {"a", "b"}), ["a", "b"])
        self.assertEqual(
            scope.listed_documents(toctree, {"a", "b"}, no_scope=True),
            ["a", "rules", "b"],
        )


class LimitsOrder(unittest.TestCase):
    SUBSYSTEMS: ClassVar[dict] = {"net": {"specs": {}}, "swarm/net": {"specs": {}}}

    def test_order(self):
        marks = {
            "net/b": [{"label": "b-y", "line": 9}, {"label": "b-x", "line": 3}],
            "net/a": [{"label": None, "line": 1}],
            "net/README": [
                {"label": "net-readme-limits", "line": 5},
                {"label": "net-readme-z", "line": 2},
            ],
            "swarm/net/c": [{"label": "c-x", "line": 1}],
            "top": [{"label": "top-x", "line": 1}],
        }
        # the README's own sections, without its section of limits; then by toctree;
        # then by docname
        self.assertEqual(
            limits.ordered_marks(
                "net/README", marks, ["net/b"], self.SUBSYSTEMS, "net-readme-limits"
            ),
            [
                ("net/README", "net-readme-z", None),
                ("net/b", "b-x", None),
                ("net/b", "b-y", None),
                ("net/a", None, None),
            ],
        )
        # a Swarm README governs only its own subsystem's documents
        self.assertEqual(
            limits.ordered_marks("swarm/net/README", marks, [], self.SUBSYSTEMS),
            [("swarm/net/c", "c-x", None)],
        )
        # the shared README governs the documents at the top of src/
        self.assertEqual(
            limits.ordered_marks("README", marks, [], self.SUBSYSTEMS),
            [("top", "top-x", None)],
        )

    def test_order_of_parts(self):
        # a marked introduction of a section, and a marked section of the README that
        # holds its section of limits, in the shared README
        marks = {
            "README": [
                {"label": "readme-x", "line": 1, "introduction": True},
                {"label": "readme-scope", "line": 5, "introduction": False},
                {"label": "readme-y", "line": 9, "introduction": False},
            ],
            "top": [{"label": "top-x", "line": 1, "introduction": True}],
        }
        self.assertEqual(
            limits.ordered_marks(
                "README",
                marks,
                [],
                self.SUBSYSTEMS,
                "readme-limits",
                ["readme-scope", "readme-x"],
            ),
            [
                ("README", "readme-x", "introduction"),
                ("README", "readme-scope", "rest"),
                ("README", "readme-y", None),
                ("top", "top-x", "introduction"),
            ],
        )

    def test_paragraph(self):
        self.assertEqual(
            limits.paragraph("net/README", [("net/a", None)]).astext(),
            "The introduction of net/a gives further limits.",
        )
        self.assertEqual(
            limits.paragraph(
                "net/README", [("net/README", "x"), ("net/a", "y"), ("net/b", "z")]
            ).astext(),
            "x, y in net/a and z in net/b give further limits.",
        )
        self.assertEqual(
            limits.paragraph(
                "s/README", [], [("a/README", "a-l"), ("b/README", "b-l")]
            ).astext(),
            "The limits of a-l in a/README and of b-l in b/README also hold.",
        )
        self.assertEqual(
            limits.paragraph(
                "a/README", [("a/README", "x")], [], [("s/README", "s-l")]
            ).astext(),
            "x gives further limits. The limits of s-l in s/README also hold where the conventions of "
            "that README hold.",
        )
        self.assertEqual(
            limits.paragraph(
                "a/README", [], [], [("s/README", "s-l"), ("t/README", "t-l")]
            ).astext(),
            "The limits of s-l in s/README and of t-l in t/README also hold, each where the conventions "
            "of its README hold.",
        )
        self.assertEqual(
            limits.paragraph(
                "README",
                [
                    ("README", "x", "introduction"),
                    ("README", "s", "rest"),
                    ("top", "t", "introduction"),
                ],
            ).astext(),
            "The introduction of x, the rest of s and the introduction of t in top give further limits.",
        )
        self.assertIsNone(limits.paragraph("a/README", []))

    def test_wording(self):
        for text in (
            "An expectation holds only on Linux.",
            "This spec covers only X.",
            "It applies only to Y.",
            "An expectation does not cover Z.",
            "The expectation states nothing about it.",
            "The expectations in this section hold under the iptables backend.",
            "An expectation that relies on the order holds on Linux nodes.",
            "In this subsection, the node's addresses are its IPv4 addresses.",
            "In an expectation about a partition, an end is a standalone container.",
        ):
            with self.subTest(text=text):
                self.assertTrue(limits.WORDING.search(text))
        for text in (
            "The daemon answers.",
            "This holds. The expectation is about a node.",
            "The rules in this section, in order, rank the networks.",
        ):
            with self.subTest(text=text):
                self.assertFalse(limits.WORDING.search(text))

    def test_marked_introduction_of_a_document(self):
        # a marker in the introduction of a document covers the text before its first
        # item, and not the text after it

        doctree = new_document("d", get_default_settings(Parser))
        top = nodes.section()
        top += nodes.title("", "D")
        top += limits.limit_node(introduction=False)
        top += nodes.paragraph(
            "", "An expectation of this document holds only on a manager."
        )
        container = nodes.container()
        container += Need()
        top += container
        top += nodes.paragraph(
            "", "An expectation of this document holds only on a worker."
        )
        doctree += top
        found = limits.unmarked(doctree, "d")
        self.assertEqual(
            [f["text"] for f in found],
            ["An expectation of this document holds only on a worker."],
        )
        # no marker covers it: the warning does not tell to mark the section
        self.assertEqual([f["after"] for f in found], ["document"])

    def test_marked_introduction_of_a_section(self):
        # a marker with the flag introduction covers the text before the first item of
        # its section; a paragraph after the item takes other advice than one in a
        # subsection, which a marker can cover

        doctree = new_document("d", get_default_settings(Parser))
        top = nodes.section()
        top += nodes.title("", "D")
        section = nodes.section()
        section += nodes.title("", "S")
        section += limits.limit_node(introduction=True)
        section += nodes.paragraph(
            "", "An expectation of this section holds only on a manager."
        )
        container = nodes.container()
        container += Need()
        section += container
        section += nodes.paragraph(
            "", "An expectation of this section holds only on a worker."
        )
        sub = nodes.section()
        sub += nodes.title("", "T")
        sub += nodes.paragraph(
            "", "An expectation of this subsection holds only on a worker."
        )
        section += sub
        top += section
        doctree += top
        found = limits.unmarked(doctree, "d")
        self.assertEqual(
            [(f["text"], f["after"]) for f in found],
            [
                (
                    "An expectation of this section holds only on a worker.",
                    "introduction",
                ),
                ("An expectation of this subsection holds only on a worker.", None),
            ],
        )

    def test_related(self):
        # the README of each subsystem before the README of a subsystem that extends it,
        # whatever the order of SUBSYSTEMS and of extends
        subs = {
            "s/n": {"extends": ["s", "n"]},
            "t": {"extends": ["s/n"]},
            "s": {"extends": ["n"]},
            "n": {},
            "x": {},
        }
        self.assertEqual(subsystems.extension_order(subs), ["n", "s", "s/n", "t", "x"])
        self.assertEqual(limits.related("t/README", subs), (["n", "s", "s/n"], []))
        self.assertEqual(limits.related("n/README", subs), ([], ["s", "s/n", "t"]))
        self.assertEqual(limits.related("x/README", subs), ([], []))
        # a document that is not its subsystem's README refers to no other README
        self.assertEqual(limits.related("s/n/other", subs), ([], []))
        lists = {
            "n/README": {"line": 1, "section": "n-l"},
            "s/README": {"line": 1, "section": None},
        }
        self.assertEqual(
            limits.related_sections("t/README", lists, subs),
            ([("n/README", "n-l")], []),
        )

    @staticmethod
    def bullets(text):
        para = nodes.paragraph("", text)
        bullets = nodes.bullet_list()
        bullets += nodes.list_item("", para)
        return bullets

    def test_paragraph_of_a_list(self):
        # a paragraph of a list is in the section and the introduction of its list: a
        # marker with the flag introduction covers it before the first item, and a
        # paragraph after the item, or in a section without a marker, takes the advice
        # of its section

        doctree = new_document("d", get_default_settings(Parser))
        top = nodes.section()
        top += nodes.title("", "D")
        section = nodes.section()
        section += nodes.title("", "S")
        section += limits.limit_node(introduction=True)
        section += self.bullets(
            "An expectation of this section holds only on a manager."
        )
        container = nodes.container()
        container += Need()
        section += container
        section += self.bullets(
            "An expectation of this section holds only on a worker."
        )
        top += section
        other = nodes.section()
        other += nodes.title("", "U")
        other += self.bullets("An expectation of this section holds only on a node.")
        top += other
        doctree += top
        found = limits.unmarked(doctree, "d")
        self.assertEqual(
            [(f["text"], f["after"]) for f in found],
            [
                (
                    "An expectation of this section holds only on a worker.",
                    "introduction",
                ),
                ("An expectation of this section holds only on a node.", None),
            ],
        )

    def test_not_a_limit_comment_in_an_item(self):
        # the build does not check the text of an item for limits, nor a "not a limit"
        # comment in it, which here precedes nothing

        doctree = new_document("d", get_default_settings(Parser))
        top = nodes.section()
        top += nodes.title("", "D")
        need = Need()
        need += nodes.paragraph("", "The daemon answers.")
        need += nodes.comment("", "not a limit: the daemon answers")
        top += need
        doctree += top
        with mock.patch.object(limits, "LOGGER") as logger:
            self.assertEqual(limits.unmarked(doctree, "d"), [])
        logger.warning.assert_not_called()

    def test_limits_directive_that_lists_nothing(self):
        # a README whose subsystem has no marked section, and that no other README with
        # a limits directive extends or is extended by: the directive renders nothing

        doctree = new_document("n/README", get_default_settings(Parser))
        doctree.settings.env = SimpleNamespace(
            config=SimpleNamespace(spec_subsystems={"n": {}}),
            docname="n/README",
            toctree_includes={},
            spec_limit_marks={"x/a": [{"label": "x-a", "line": 1}]},
            spec_limit_lists={"n/README": {"line": 3, "section": "n-l", "holders": []}},
        )
        top = nodes.section()
        top += nodes.title("", "N")
        top += limits.limits_node(lineno=3, section="n-l")
        doctree += top
        limits.FillLimits(doctree).run()
        self.assertEqual(list(doctree.findall(limits.limits_node)), [])
        self.assertEqual(top.astext(), "N")

    def test_extended_readme_with_a_limits_directive_without_a_label(self):

        subs = {"n": {}, "s": {"extends": ["n"]}}
        app = SimpleNamespace(
            config=SimpleNamespace(spec_subsystems=subs, spec_author_documents=[])
        )
        env = SimpleNamespace(
            spec_limit_lists={
                "n/README": {"line": 1, "section": None, "holders": []},
                "s/README": {"line": 5, "section": "s-l", "holders": []},
            }
        )
        with mock.patch.object(limits, "LOGGER") as logger:
            limits.check_marks(app, env)
        warned = [
            (c.args[0], c.kwargs["location"]) for c in logger.warning.call_args_list
        ]
        self.assertEqual(
            warned,
            [
                (
                    (
                        "the subsystem 's' extends 'n', whose README, n/README, has its limits directive "
                        "in a section without a label: this limits directive refers to the section that "
                        "holds that one"
                    ),
                    ("s/README", 5),
                )
            ],
        )


class ScopeCopies(unittest.TestCase):
    def test_repeated(self):
        summary = "the cases of ../../network/container-dns that need a Swarm."  # the text of a link is its target
        self.assertEqual(
            scope.repeated(
                summary,
                "All the cases of ../network/container-dns that need a swarm, here.",
            ),
            "the cases of network container-dns that need a",
        )
        # another document in the same words
        self.assertIsNone(
            scope.repeated(
                summary, "the cases of ../../network/network-common that need a Swarm."
            )
        )
        # a summary of fewer words than a run is not checked
        self.assertIsNone(
            scope.repeated("the ipvlan network driver.", "the ipvlan network driver.")
        )

    def test_no_scopes(self):
        # without a scope directive, nothing to compare: no document is read

        env = SimpleNamespace(found_docs={"a"}, get_doctree=mock.Mock())
        with mock.patch.object(scope, "LOGGER") as logger:
            scope.check_scope_copies(None, env)
        env.get_doctree.assert_not_called()
        logger.warning.assert_not_called()


class Tooling(unittest.TestCase):
    """conf.py's spec_tooling, which contributing.rst shows, names every file of the
    tooling."""

    @staticmethod
    def kind(path, tooling, root=SRC.parent):
        if any(path == t or (t.endswith("/") and path.startswith(t)) for t in tooling):
            return "tooling"
        if path.startswith("src/") and (
            path.endswith(".rst") or path == "src/retired-ids.txt"
        ):
            return "source"
        # only Markdown that starts with the header that make md writes is generated
        if path.endswith(".md"):
            with open(root / path, encoding="utf-8") as f:
                if f.readline().startswith(md_needs.HEADER.split("{source}")[0]):
                    return "generated"
        if path == ".gitignore":
            return "git"
        return None

    def test_every_file(self):
        spec = SRC.parent
        r = subprocess.run(
            ["git", "-C", str(spec), "ls-files", "."],
            capture_output=True,
            text=True,
            check=False,
        )
        self.assertEqual(r.returncode, 0, f"git ls-files: {r.stderr.strip()}")
        files = r.stdout.split()
        self.assertIn("Makefile", files)
        for path in files:
            with self.subTest(path=path):
                self.assertIsNotNone(
                    self.kind(path, CONF["spec_tooling"]),
                    "a file of the tooling that conf.py's spec_tooling does not name",
                )
        for t in CONF["spec_tooling"]:
            with self.subTest(tooling=t):
                self.assertTrue(
                    (spec / t).exists(), "spec_tooling names a path that does not exist"
                )

    def test_job(self):
        job, workflow = CONF["spec_tooling_job"]
        self.assertRegex(
            (SRC.parents[2] / workflow).read_text(encoding="utf-8"),
            rf"(?m)^  {re.escape(job)}:$",
        )

    def test_kind(self):
        self.assertIsNone(self.kind("tools2/x.py", ["tools/"]))
        self.assertEqual(self.kind("tools/x.py", ["tools/"]), "tooling")
        self.assertIsNone(self.kind("src/ext/x.py", []))
        self.assertIsNone(self.kind(".ruff.toml", []))
        self.assertEqual(self.kind("network/README.md", []), "generated")
        with tempfile.TemporaryDirectory() as d:
            Path(d, "NOTES.md").write_text("# Notes\n", encoding="utf-8")
            self.assertIsNone(self.kind("NOTES.md", [], Path(d)))


def _go_repo(files):
    """A temporary repository holding files, a map of path to content."""
    tmp = tempfile.TemporaryDirectory()
    for path, text in files.items():
        os.makedirs(os.path.join(tmp.name, os.path.dirname(path)), exist_ok=True)
        Path(tmp.name, path).write_text(text, encoding="utf-8")
    return tmp


class DriverOptions(unittest.TestCase):
    FILES: ClassVar[dict] = {
        "netlabel/labels.go": """package netlabel
const (
	Prefix = "com.docker.network"
	DriverPrefix = Prefix + ".driver"
	DriverMTU = DriverPrefix + ".mtu"
	OverlayVxlanIDList = DriverPrefix + ".overlay.vxlanid_list"
	EndpointSysctls = Prefix + ".endpoint.sysctls"
)
""",
        # another package's Prefix: each value counts
        "other/other.go": """package other
const Prefix = "com.example"
func f(id string) string { return id + ".json" + "daemon.json" + "parent" + "sock" + "com.docker.swarm." }
func g() string { return ".driver.mtu" }
// a field is not a name: Prefix stays "com.example"
func h(t *T) { t.Prefix = "com.docker.field"; x.y = t.Prefix + ".z" }
// in a comment: Prefix + ".commented"
""",
    }

    def setUp(self):
        self.tmp = _go_repo(self.FILES)
        self.options = go_sources.options(
            os.path.join(self.tmp.name, d) for d in ("netlabel", "other")
        )
        self.bare = {"parent", "dsr"}

    def tearDown(self):
        self.tmp.cleanup()

    def test_known(self):
        for opt in (
            "com.docker.network",
            "com.docker.network.driver",
            "com.docker.network.driver.mtu",
            "com.docker.network.endpoint.sysctls",
            "vxlanid_list",
            "parent",
        ):
            with self.subTest(opt=opt):
                self.assertTrue(spec_roles._known_option(opt, self.options, self.bare))

    def test_unknown(self):
        for opt in (
            "com.docker.network.bogus.driver",
            "com.docker.network.driver.mtu.bak",
            "totally.made.up.mtu",
            "json",
            "daemon",
            "com.docker.network.bridge.host_ipv4",
            "sysctls.endpoint",
            # a word that is a literal, but not one of libnetwork's
            "sock",
            # the end of a suffix that is not a driver's own
            "mtu",
            # a literal that ends or starts with a dot, and the concatenation of another
            # package's Prefix
            "com.docker.swarm.",
            ".driver.mtu",
            "com.example.driver",
            # a field's value, and a concatenation in a comment
            "com.docker.field.z",
            "com.docker.network.commented",
        ):
            with self.subTest(opt=opt):
                self.assertFalse(spec_roles._known_option(opt, self.options, self.bare))


class Chains(unittest.TestCase):
    #: The repository, whose iptables and nftables packages the reader type-checks.
    REPO = str(Path(__file__).resolve().parents[3])
    GO = """package libnetwork

import (
	"context"

	"github.com/moby/moby/v2/daemon/libnetwork/internal/nftables"
	"github.com/moby/moby/v2/daemon/libnetwork/iptables"
)

const (
	outputChain = "DOCKER_OUTPUT"
	userChain   = "DOCKER-USER"
)

type sandbox struct{}

// applyTable creates the table name.
func (sb *sandbox) applyTable(ctx context.Context, name string) error {
	_, err := nftables.NewTable(nftables.IPv4, name)
	return err
}

// two creates the tables a and b.
func two(a, b string) {
	nftables.NewTable(nftables.IPv4, a)
	nftables.NewTable(nftables.IPv6, b)
}

// prefixed creates a table whose name is not the parameter.
func prefixed(name string) {
	name = "docker-" + name
	nftables.NewTable(nftables.IPv4, name)
}

func f(ctx context.Context, ipt iptables.IPTable, sb *sandbox, bridge string) {
	ipt.NewChain(userChain, iptables.Filter)
	ipt.RawCombinedOutputNative("-t", "nat", "-N", outputChain)
	ipt.Raw("-t", "nat", "-F", "NOT-CREATED")
	ipt.NewChain("DOCKER-"+bridge, iptables.Filter)
	nftables.NewTable(nftables.IPv4, "docker-dns")
	sb.applyTable(ctx, "docker-lb-nat")
	two("table-a", "table-b")
	prefixed("not-the-name")
	_ = nftables.BaseChain{Name: "dns-dnat", Hook: nftables.BaseChainHookOutput}
	_ = nftables.Chain{Name: "enc-in"}
	_ = other{Name: "not-a-chain"}
	// ipt.NewChain("IN-A-COMMENT", iptables.Filter)
}

type other struct{ Name string }
"""

    def test_a_repository_without_a_go_mod(self):
        with (
            tempfile.TemporaryDirectory() as d,
            self.assertRaises(go_sources.SourceError),
        ):
            go_sources.chains(d, [d])

    def test_created_names(self):
        with tempfile.TemporaryDirectory() as d:
            Path(d, "chains_linux.go").write_text(self.GO, encoding="utf-8")
            Path(d, "windows.go").write_text(
                "//go:build windows\n\npackage libnetwork\n\n"
                'import "github.com/moby/moby/v2/daemon/libnetwork/iptables"\n\n'
                'func g(ipt iptables.IPTable) { ipt.NewChain("ON-WINDOWS", iptables.Filter) }\n',
                encoding="utf-8",
            )
            got = go_sources.chains(self.REPO, [d])
        self.assertEqual(
            got,
            {
                "ipt-chain": {"DOCKER-USER", "DOCKER_OUTPUT"},
                "nft-chain": {"dns-dnat", "enc-in"},
                "nft-table": {"docker-dns", "docker-lb-nat", "table-a", "table-b"},
            },
        )


class RepoPaths(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.repo = self.tmp.name
        os.makedirs(os.path.join(self.repo, "api", "docs"))
        Path(self.repo, "api", "openapi.yaml").touch()

    def tearDown(self):
        self.tmp.cleanup()

    def test_in_the_repository(self):
        for path in (
            "api",
            "api/openapi.yaml",
            "api/docs",
            "api/docs/",
            "./api/../api/openapi.yaml",
            "api/*.yaml",
            "api/*/",
            ".",
        ):
            with self.subTest(path=path):
                self.assertTrue(spec_roles._repo_path_exists(self.repo, path))

    def test_not_in_the_repository(self):
        for path in (
            "/etc/passwd",
            "/",
            "..",
            "../..",
            "../outside",
            "API/openapi.yaml",
            "api/OpenAPI.yaml",
            "API/*.yaml",
            "api/openapi.yaml/x",
            "api/openapi.yaml/",
            "api/missing",
            "api/*.json",
        ):
            with self.subTest(path=path):
                self.assertFalse(spec_roles._repo_path_exists(self.repo, path))


class RepoPathCaseInsensitive(unittest.TestCase):
    """On a file system that ignores case, as macOS's does, simulated for a repository
    whose names are all lowercase."""

    def test_case(self):

        with tempfile.TemporaryDirectory() as repo:
            os.makedirs(os.path.join(repo, "api"))
            Path(repo, "api", "openapi.yaml").touch()

            def fold(f):
                return lambda p, *a, **kw: f(
                    repo + p[len(repo) :].lower() if p.startswith(repo) else p, *a, **kw
                )

            with (
                mock.patch("os.path.exists", fold(os.path.exists)),
                mock.patch("os.path.isdir", fold(os.path.isdir)),
                mock.patch("os.path.lexists", fold(os.path.lexists)),
            ):
                self.assertTrue(
                    os.path.exists(os.path.join(repo, "API", "OpenAPI.yaml"))
                )
                self.assertTrue(spec_roles._repo_path_exists(repo, "api/openapi.yaml"))
                for path in ("API/openapi.yaml", "api/OpenAPI.yaml", "API/"):
                    with self.subTest(path=path):
                        self.assertFalse(spec_roles._repo_path_exists(repo, path))


class RepoPathCase(unittest.TestCase):
    """On the repository itself, which on macOS is on a file system that ignores
    case."""

    REPO = str(Path(__file__).resolve().parents[3])

    def test_case(self):
        self.assertTrue(spec_roles._repo_path_exists(self.REPO, "api/openapi.yaml"))
        for path in (
            "API/openapi.yaml",
            "API/*.yaml",
            "Api/openapi.*",
            "DAEMON/libnetwork/*.go",
        ):
            with self.subTest(path=path):
                self.assertFalse(spec_roles._repo_path_exists(self.REPO, path))


class DockerdFlags(unittest.TestCase):
    #: The repository, which vendors pflag and cobra, whose types the reader needs.
    REPO = str(Path(__file__).resolve().parents[3])
    GO = """package config

import (
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	FlagTLS       = "tls"
	FlagTLSVerify = "tlsverify"
)

func installFlags(flags *pflag.FlagSet, conf *Config, rootCmd, cmd *cobra.Command) {
	flags.Var(opts.NewNamedListOptsRef("dns-opts", &conf.DNSOptions, nil), "dns-opt", "DNS options to use")
	flags.StringVar(&conf.Root, "data-root", defaultDataRoot, "Root directory of persistent Docker state")
	flags.BoolVarP(&conf.Debug, "debug", "D", false, "Enable debug mode")
	flags.IntVar(&conf.MTU,
		"mtu", 0, "Set the containers network MTU")
	// marks a flag, defines none
	flags.MarkDeprecated("restart", "Please use a restart policy on docker run")
	flags.Lookup("not-a-definition")
	conf.Name = "default-address-pools"
	flags.BoolVar(&o.TLS, FlagTLS, false, "Use TLS; implied by --tlsverify")
	flags.BoolVar(&o.Verify, FlagTLSVerify, false, "Use TLS and verify the remote")
	flags.Int64Var(&conf.CPURealtimePeriod, "cpu-rt-period", 0, "Limit the CPU real-time period")
	rootCmd.PersistentFlags().BoolP("help", "h", false, "Print usage")
	cmd.Flags().StringVar(&conf.Pidfile, "pidfile", "", "Path to use for daemon PID file")
	// a value of another type, with methods of the same names
	other.StringVar(&conf.X, "not-a-flagset", "", "")
	a := "x\\"y" // flags.Bool("in-a-comment", false, "")
	b := `flags.Bool("in-a-raw-string", false, "")`
	/* flags.Bool("in-a-block-comment", false, "") */ c := '\\''
}
"""

    def flags(self, files):
        with tempfile.TemporaryDirectory() as d:
            for name, text in files.items():
                Path(d, name).write_text(text, encoding="utf-8")
            return go_sources.flags(self.REPO, [d, os.path.join(d, "no-such-dir")])

    def test_flag_names(self):
        got = self.flags(
            {
                "flags.go": self.GO,
                "flags_test.go": 'package config\n\nfunc f(flags *pflag.FlagSet) { flags.Bool("from-a-test", false, "") }\n',
            }
        )
        self.assertEqual(
            got,
            {
                "dns-opt",
                "data-root",
                "debug",
                "-D",
                "mtu",
                "tls",
                "tlsverify",
                "cpu-rt-period",
                "help",
                "-h",
                "pidfile",
            },
        )

    def test_the_flags_of_each_platform(self):
        def flag(name, tag=""):
            return (
                f"{tag}package config\n\n"
                'import "github.com/spf13/pflag"\n\n'
                f'func f{name.replace("-", "")}(flags *pflag.FlagSet) {{ flags.String("{name}", "", "") }}\n'
            )

        got = self.flags(
            {
                "unix.go": flag("on-unix", "//go:build unix\n\n"),
                "windows.go": flag("on-windows", "//go:build windows\n\n"),
                "linux_only_linux.go": flag("on-linux"),
                "ignored.go": flag("ignored", "//go:build ignore\n\n"),
            }
        )
        self.assertEqual(got, {"on-unix", "on-windows", "on-linux"})


class UnsafeNodes(unittest.TestCase):
    """The HTML output would carry raw content, and a link whose scheme is not https,
    as they are."""

    def problems(self, source):

        doctree = publish_doctree(
            source, settings_overrides={"report_level": 5, "doctitle_xform": False}
        )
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

    def test_line_breaks_of_the_github_flavor(self):
        # with markdown_flavor github, a line break of the text is a space, except where
        # the builder keeps line breaks, as in a literal block

        for preserve, want in ((False, "a b"), (True, "a\nb")):
            out = []
            translator = SimpleNamespace(
                config=SimpleNamespace(markdown_flavor="github"),
                status=SimpleNamespace(
                    preserve_line_breaks=preserve, escape_text=False
                ),
                add=out.append,
            )
            md_needs._visit_text(translator, nodes.Text("a\r\nb"))
            with self.subTest(preserve=preserve):
                self.assertEqual(out, [want])


class NeedRef(unittest.TestCase):
    def test_an_id_that_is_no_item(self):
        # a link to an ID that no item has shows the ID as code, not as a link
        ref = md_needs._need_ref(None, "d", {}, "NET-TEST-NO-SUCH", titled=True)
        self.assertIsInstance(ref, nodes.literal)
        self.assertEqual(ref.astext(), "NET-TEST-NO-SUCH")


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


class GoldenNames(unittest.TestCase):
    def test_tables_and_chains(self):
        tmp = _go_repo(
            {
                "integration/network/bridge/doc/generated/x.md": """
table inet docker-bridges {
    chain filter-FORWARD {
Chain DOCKER-USER (1 references)
-N DOCKER-CT
"""
            }
        )
        with tmp:
            self.assertEqual(
                spec_roles._golden_names(tmp.name, "doc"),
                ({"docker-bridges"}, {"filter-FORWARD", "DOCKER-USER", "DOCKER-CT"}),
            )


class TrackedPaths(unittest.TestCase):
    def test_tracked(self):
        with tempfile.TemporaryDirectory() as repo:
            with self.assertRaisesRegex(spec_roles.GitError, "not a git repository"):
                spec_roles._tracked_paths(repo)
            os.makedirs(os.path.join(repo, "api"))
            Path(repo, "api", "openapi.yaml").touch()
            Path(repo, "api", "draft.yaml").touch()
            subprocess.run(["git", "init", "-q", repo], check=True)
            subprocess.run(["git", "-C", repo, "add", "api/openapi.yaml"], check=True)
            tracked = spec_roles._tracked_paths(repo)
            self.assertEqual(tracked, {".", "api", "api/openapi.yaml"})
            for path, want in (
                ("api/openapi.yaml", True),
                ("api/", True),
                ("api/*.yaml", True),
                ("api/draft.yaml", False),
                (".git", False),
            ):
                with self.subTest(path=path):
                    self.assertEqual(
                        spec_roles._repo_path_exists(repo, path, tracked), want
                    )


class CheckTracked(unittest.TestCase):
    def test_check_refuses_an_untracked_path(self):
        """check() itself holds a :repo-path: to the files that git tracks."""

        with tempfile.TemporaryDirectory() as repo:
            os.makedirs(os.path.join(repo, "api"))
            Path(repo, "api", "openapi.yaml").touch()
            Path(repo, "api", "draft.yaml").touch()
            subprocess.run(["git", "init", "-q", repo], check=True)
            subprocess.run(["git", "-C", repo, "add", "api/openapi.yaml"], check=True)
            app = SimpleNamespace(
                config=SimpleNamespace(spec_repo_root=repo, spec_legacy_chains=[])
            )
            env = SimpleNamespace(
                spec_role_uses=[
                    ("repo-path", "api/openapi.yaml", "doc", 1),
                    ("repo-path", "api/draft.yaml", "doc", 2),
                ]
            )
            with (
                mock.patch.object(spec_roles, "LOGGER") as logger,
                mock.patch.object(spec_roles, "_kernel_options", return_value=set()),
            ):
                spec_roles.check(app, env)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(len(warned), 1, warned)
        self.assertIn(":repo-path:`api/draft.yaml`", warned[0])

    def test_check_reports_when_git_cannot_list_the_files(self):
        """Without git's list, a :repo-path: is checked against the file system, and the
        check says once that it could not hold it to the files that git tracks."""

        with tempfile.TemporaryDirectory() as repo:
            os.makedirs(os.path.join(repo, "api"))
            Path(repo, "api", "openapi.yaml").touch()
            app = SimpleNamespace(
                config=SimpleNamespace(spec_repo_root=repo, spec_legacy_chains=[])
            )
            env = SimpleNamespace(
                spec_role_uses=[
                    ("repo-path", "api/openapi.yaml", "doc", 1),
                    ("repo-path", "api/", "doc", 2),
                    ("repo-path", "api/missing.yaml", "doc", 3),
                ]
            )
            with (
                mock.patch.object(spec_roles, "LOGGER") as logger,
                mock.patch.object(spec_roles, "_kernel_options", return_value=set()),
            ):
                spec_roles.check(app, env)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(len(warned), 2, warned)
        self.assertIn("which git cannot list", warned[0])
        self.assertIn("not a git repository", warned[0])
        self.assertIn(":repo-path:`api/missing.yaml`", warned[1])


class CheckSources(unittest.TestCase):
    def test_missing_sources_are_reported(self):
        """A role whose source of truth the repository lacks is reported once, not
        passed."""

        with tempfile.TemporaryDirectory() as repo:
            # a Go module without the daemon's sources, which the Go readers read
            Path(repo, "go.mod").write_text("module example.com/x\n", encoding="utf-8")
            app = SimpleNamespace(
                config=SimpleNamespace(spec_repo_root=repo, spec_legacy_chains=[])
            )
            env = SimpleNamespace(
                spec_role_uses=[
                    ("api-op", "GET /x", "doc", 1),
                    ("api-op", "GET /y", "doc", 2),
                    ("nft-chain", "docker-x", "doc", 3),
                ]
            )
            with (
                mock.patch.object(spec_roles, "LOGGER") as logger,
                mock.patch.object(spec_roles, "_kernel_options", return_value=set()),
            ):
                spec_roles.check(app, env)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(
            len([w for w in warned if "which the repository does not have" in w]),
            2,
            warned,
        )
        self.assertEqual(
            len([w for w in warned if w.startswith(":api-op:`")]), 2, warned
        )

    def test_daemon_json_without_sources(self):
        """A :daemon-json: whose sources the build cannot read is reported once, not
        passed."""

        with tempfile.TemporaryDirectory() as repo:
            app = SimpleNamespace(
                config=SimpleNamespace(
                    spec_repo_root=repo,
                    spec_legacy_chains=[],
                    spec_daemon_settings={"package": "daemon/config", "root": "Config"},
                )
            )
            env = SimpleNamespace(
                spec_role_uses=[
                    ("daemon-json", "icc", "doc", 1),
                    ("daemon-json", "ipv6", "doc", 2),
                ]
            )
            with (
                mock.patch.object(spec_roles, "LOGGER") as logger,
                mock.patch.object(spec_roles, "_kernel_options", return_value=set()),
            ):
                spec_roles.check(app, env)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(len(warned), 1, warned)
        self.assertIn("which the build cannot read", warned[0])
        self.assertIn("no Go files", warned[0])

    def test_roles_without_the_go_program(self):
        """A role that is checked against the daemon's Go sources, where the program
        that reads them cannot run, is reported once for each role, not passed."""
        app = SimpleNamespace(
            config=SimpleNamespace(
                spec_repo_root=tempfile.gettempdir(), spec_legacy_chains=[]
            )
        )
        env = SimpleNamespace(
            spec_role_uses=[
                ("dockerd-flag", "--debug", "doc", 1),
                ("dockerd-flag", "--mtu", "doc", 2),
                ("drvopt", "com.docker.network.driver.mtu", "doc", 3),
            ]
        )
        with (
            mock.patch.object(spec_roles, "LOGGER") as logger,
            mock.patch.object(spec_roles, "_kernel_options", return_value=set()),
            mock.patch.object(
                go_sources, "options", side_effect=go_sources.SourceError("no Go")
            ),
        ):
            spec_roles.check(app, env)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(
            [w.split(" ", 1)[0] for w in warned], [":dockerd-flag:", ":drvopt:"], warned
        )
        self.assertIn("which the build cannot read: no Go", warned[0])

    def test_missing_repository(self):

        app = SimpleNamespace(
            config=SimpleNamespace(spec_repo_root="/nonexistent", spec_legacy_chains=[])
        )
        env = SimpleNamespace(spec_role_uses=[("errno", "EPERM", "doc", 1)])
        with mock.patch.object(spec_roles, "LOGGER") as logger:
            spec_roles.check(app, env)
        self.assertIn("is not a directory", logger.warning.call_args.args[0])

    def test_no_roles(self):
        # without a role to check, the build does not need the repository

        app = SimpleNamespace(
            config=SimpleNamespace(spec_repo_root="/nonexistent", spec_legacy_chains=[])
        )
        with mock.patch.object(spec_roles, "LOGGER") as logger:
            spec_roles.check(app, SimpleNamespace())
        logger.warning.assert_not_called()

    def test_anchor_of_a_path_that_cannot_be_read(self):
        # a directory whose name ends in .md: the path exists, but has no heading
        with tempfile.TemporaryDirectory() as repo:
            os.makedirs(os.path.join(repo, "notes.md"))
            Path(repo, "a.md").write_text("# A heading\n", encoding="utf-8")
            self.assertEqual(
                spec_roles._repo_anchor_problem(repo, "notes.md", "a-heading"),
                "the anchor names a heading of notes.md, which cannot be read: Is a directory",
            )
            Path(repo, "latin1.md").write_bytes(b"# Caf\xe9\n")
            self.assertEqual(
                spec_roles._repo_anchor_problem(repo, "latin1.md", "cafe"),
                "the anchor names a heading of latin1.md, which is not UTF-8: invalid continuation byte",
            )
            self.assertIsNone(
                spec_roles._repo_anchor_problem(repo, "a.md", "a-heading")
            )
            self.assertEqual(
                spec_roles._repo_anchor_problem(repo, "a.md", "b"),
                "no heading of a.md has the anchor 'b'",
            )


class WithoutTheToolchain(unittest.TestCase):
    """What the extensions do where the toolchain image or a build of the specs does
    not take them."""

    def test_go_sources_without_its_program(self):
        ran = subprocess.CompletedProcess([], 0, stdout="a b\n", stderr="")
        with (
            mock.patch.object(
                go_sources.shutil, "which", lambda p: "/go" if p == "go" else None
            ),
            mock.patch.object(go_sources.subprocess, "run", return_value=ran) as run,
        ):
            # the Go toolchain runs the program from its source
            self.assertEqual(go_sources._lines("x"), {"a", "b"})
        self.assertEqual(
            run.call_args.args[0], ["go", "-C", str(go_sources.SOURCE), "run", ".", "x"]
        )
        with (
            mock.patch.object(go_sources.shutil, "which", return_value=None),
            self.assertRaisesRegex(
                go_sources.SourceError, "neither spec-go-sources nor a Go toolchain"
            ),
        ):
            go_sources._run("x")

    def test_tracked_paths_without_git(self):
        with (
            mock.patch.object(
                spec_roles.subprocess, "run", side_effect=OSError("no git")
            ),
            self.assertRaisesRegex(spec_roles.GitError, "no git"),
        ):
            spec_roles._tracked_paths("/repo")

    def test_limits_of_a_build_in_which_nothing_changed(self):
        env = SimpleNamespace(spec_limit_lists={"README": {}})
        self.assertEqual(limits.outdated(None, env, set(), set(), set()), [])
        self.assertEqual(limits.outdated(None, env, {"a"}, set(), set()), ["README"])

    def test_markdown_only_for_the_markdown_builder(self):
        # the HTML build keeps the anchors and the doctree that the Markdown builder
        # changes
        app = SimpleNamespace(builder=SimpleNamespace(name="html"))
        doctree = new_document("a", get_default_settings(Parser))
        target = nodes.target(refid="needextend-network/a-0")
        doctree += target
        with mock.patch.object(md_needs, "unwrap_table_cells") as unwrap:
            md_needs.render(app, doctree, "a")
        unwrap.assert_not_called()
        md_needs.plain_needextend_ids(app, doctree, "a")
        self.assertEqual(target["refid"], "needextend-network/a-0")

    def test_headers_of_files_that_the_builder_did_not_write(self):
        with tempfile.TemporaryDirectory() as out:
            Path(out, "a.md").write_text("text\n", encoding="utf-8")
            app = SimpleNamespace(
                builder=SimpleNamespace(name="markdown"),
                env=SimpleNamespace(found_docs={"a", "b"}),
                outdir=out,
                config=SimpleNamespace(
                    spec_md_source="docs/spec/src", spec_md_command="make md"
                ),
            )
            md_needs.add_headers(app, None)
            self.assertTrue(
                Path(out, "a.md").read_text(encoding="utf-8").startswith("<!-- Code")
            )
            self.assertFalse(Path(out, "b.md").exists())

    def test_builder_patched_once(self):
        escape = md_needs.md_translator.escape_markdown_chars
        with mock.patch.object(md_needs, "_patched", True):
            md_needs._patch_builder()
        self.assertIs(md_needs.md_translator.escape_markdown_chars, escape)


class Categories(unittest.TestCase):
    LINKS = CONF["spec_category_links"]

    def test_first_link_that_fits(self):
        cases = [
            ({"violates": ["P"], "refines": ["R"]}, "defect"),
            ({"refines": ["R"], "provisional_on": ["Q"]}, "contract"),
            ({"provisional_on": ["Q"]}, "provisional"),
            ({}, "detector"),
        ]
        for links, want in cases:
            with self.subTest(links=links):
                self.assertEqual(
                    spec_roles._category({"type": "expectation", **links}, self.LINKS),
                    want,
                )
        self.assertIsNone(
            spec_roles._category({"type": "req", "refines": ["P"]}, self.LINKS)
        )


class Ids(unittest.TestCase):
    def test_accepted(self):
        for need_id in (
            "NET-API-CONNECT-MISSING-CREATED-LATER",
            "DNS-HOST-IPTABLES-COMMAND",
            "SWARM-CEIL-REASSIGNMENT",
            "REQ-NET-NAME-UNIQUE",
            "REQ-API-ERROR-STATUS",
            "RAT-SWARM-WORKER-HOLDS-WHAT-IT-USES",
            "PRIN-FAIL-FAST",
            "PRIN-ONE-TWO-THREE-FOUR-FIVE",
            # suffixes do not count toward the five words, and stack
            "NET-API-A-B-C-D-E-MSG-LINUX",
            "IPVL-OPT-MAC-ADDRESS-REFUSED-CONNECT-HTTP500",
            "BR-PUB-A-B-C-D-E-V6-NFT",
            # a status as the subject comes first in the slug
            "NET-API-HTTP409-ON-CONFLICT",
            # an area of another document of the same spec
            "SWARM-WIRE-X",
            "SWARM-OVL-X",
            # the tooling's tests
            "NET-TEST-CONTRACT",
            "NET-HOST-TEST-KERNEL",
            "NET-CEIL-TEST",
            "PRIN-TEST-ROOT",
        ):
            with self.subTest(need_id=need_id):
                self.assertTrue(re.fullmatch(CONF["needs_id_regex"], need_id))

    def test_refused(self):
        for need_id in (
            "NET-API-A-HTTP4000",
            "NET-API-HTTP40-X",
            "NET-API-A-B-C-D-E-F",
            "PRIN-A-B-C-D-E-F",
            "NET-NOTANAREA-X",
            "NET-PUB-X",
            "BR-API-X",
            "API-API-X",
            "net-api-x",
            "NET-API",
            "NET-API-X-",
            "FOO-API-X",
            "REQ-FOO-X",
            "REQ-NET",
            "PRIN",
            "NET-API-X_Y",
            "NET-HOST",
            "NET-API-A-B-C-D-E-F-MSG",
        ):
            with self.subTest(need_id=need_id):
                self.assertIsNone(re.fullmatch(CONF["needs_id_regex"], need_id))

    def test_reserved_for_the_tests(self):
        reserved = CONF["spec_reserved_ids"]
        for need_id, want in (
            ("NET-TEST-X", True),
            ("REQ-NET-TEST-X", True),
            ("RAT-SWARM-TEST-X", True),
            ("NET-HOST-TEST-X", True),
            ("NET-CEIL-TEST", True),
            ("PRIN-TEST-ROOT", True),
            ("NET-API-TEST-X", False),
            ("NET-HOST-X-TEST", False),
            ("PRIN-TESTING", False),
            ("REQ-NET-API-TEST", False),
        ):
            with self.subTest(need_id=need_id):
                self.assertEqual(bool(re.match(reserved, need_id)), want)

    def test_type_starts(self):
        """The ID of each type starts as its type's form says: HOST and CEIL only for
        their types."""
        cases = {
            "expectation": (
                ["NET-API-X", "NET-TEST-X"],
                ["NET-HOST-X", "NET-CEIL-X", "REQ-NET-X", "BR-RESOLV-X"],
            ),
            "hostreq": (
                ["NET-HOST-X", "SWARM-HOST-X"],
                ["NET-API-X", "NET-CEIL-X", "REQ-NET-HOST-X"],
            ),
            "ceiling": (["SWARM-CEIL-X"], ["SWARM-HOST-X", "SWARM-WIRE-X"]),
            "req": (["REQ-NET-X"], ["RAT-NET-X", "NET-API-X"]),
            "rationale": (["RAT-NET-X"], ["REQ-NET-X"]),
            "principle": (["PRIN-X"], ["REQ-NET-X"]),
        }
        for t, (good, bad) in cases.items():
            pattern = CONF["ID_STARTS"][t][1]
            for need_id in good + bad:
                with self.subTest(type=t, need_id=need_id):
                    self.assertEqual(bool(re.match(pattern, need_id)), need_id in good)

    def test_reserved_warning(self):

        app = SimpleNamespace(
            config=SimpleNamespace(
                spec_reserved_ids=CONF["spec_reserved_ids"],
                spec_category_links=CONF["spec_category_links"],
                spec_subsystems=CONF["spec_subsystems"],
                spec_shared_subsystem=CONF["spec_shared_subsystem"],
            )
        )
        needs = {
            i: {"id": i, "type": "req", "docname": "d", "lineno": 1}
            for i in ("REQ-NET-TEST-X", "REQ-NET-API-X")
        }
        with mock.patch.object(spec_roles, "LOGGER") as logger:
            spec_roles.check_links(app, needs)
        warned = [c.args[0] for c in logger.warning.call_args_list]
        self.assertEqual(
            warned,
            [
                "REQ-NET-TEST-X: the word TEST in this place of an ID is reserved for the items of the tooling's tests"
            ],
        )

    def test_a_category_that_a_needextend_changes_fails_the_build(self):
        app = SimpleNamespace(
            config=SimpleNamespace(
                spec_reserved_ids=CONF["spec_reserved_ids"],
                spec_category_links=CONF["spec_category_links"],
                spec_subsystems=CONF["spec_subsystems"],
                spec_shared_subsystem=CONF["spec_shared_subsystem"],
            ),
            statuscode=0,
        )
        need = {"type": "expectation", "docname": "d", "lineno": 1}
        # its links make it a detector
        needs = {"NET-API-X": {**need, "id": "NET-API-X", "category": "detector"}}
        with mock.patch.object(spec_roles, "LOGGER"):
            spec_roles.check_links(app, needs)
        self.assertEqual(app.statuscode, 0)
        needs["NET-API-X"]["category"] = "contract"
        with mock.patch.object(spec_roles, "LOGGER") as logger:
            spec_roles.check_links(app, needs)
        self.assertEqual(app.statuscode, 1)
        self.assertIn("a needextend makes the category", logger.error.call_args.args[0])


class SectionTitles(unittest.TestCase):
    def test_comparisons_with_sections(self):
        cases = {
            '"A" in sections': ["A"],
            "type == 'x' and 'B' in sections": ["B"],
            'sections[0] == "C"': ["C"],
            '"D" == sections[-1] or "E" not in sections': ["D", "E"],
            'title == "F"': [],
            "NET-TEST-X": [],
            'sections[0] in ["G", "H"]': ["G", "H"],
            'sections == ["I", "J"] or sections[1:] == ["K"]': ["I", "J", "K"],
            # a title is no list of titles, and a list of titles is no title
            'sections == "L" or ["M"] in sections or sections[0] in "N"': [],
        }
        for expression, want in cases.items():
            with self.subTest(expression=expression):
                self.assertEqual(
                    spec_roles.section_titles(spec_roles.parse_filter(expression)), want
                )


class Docnames(unittest.TestCase):
    def test_comparisons_with_docname(self):
        cases = {
            "docname in ['a/b', 'a/c'] and 'X' in sections": ["a/b", "a/c"],
            'docname == "a/d"': ["a/d"],
            "'a/e' == docname or docname not in {'a/f'}": ["a/e", "a/f"],
            "'a/g' in title": [],
            # a substring, a slice or a method call: no document name
            '"swarm/" in docname': [],
            'docname[:5] == "swarm"': [],
            'docname.startswith("swarm/netwrk/")': [],
            "('a/h',) == docname": [],
        }
        for expression, want in cases.items():
            with self.subTest(expression=expression):
                self.assertEqual(
                    spec_roles.docnames(spec_roles.parse_filter(expression)), want
                )


class ComparedStrings(unittest.TestCase):
    def test_positive(self):
        cases = {
            '"A" in covered_by and "B" not in covered_by': ["A"],
            'covered_by[0] == "C" or covered_by[0] != "D"': ["C"],
            'not "E" in covered_by': [],
            'id == "X" and not "K" in covered_by': [],
            'not ("A" in covered_by or "B" in covered_by)': [],
            'not "F" not in covered_by': ["F"],
            'not (covered_by[0] != "G")': ["G"],
            # a comparison with a boolean constant
            '("K" in covered_by) == False': [],
            '("K" in covered_by) is False': [],
            '("K" in covered_by) != True': [],
            '("K" in covered_by) is not True': [],
            'False == ("K" in covered_by)': [],
            '("L" in covered_by) == True': ["L"],
            '("L" in covered_by) is not False': ["L"],
            'not (("L" in covered_by) == False)': ["L"],
            # the condition of an if-expression
            'False if "K" in covered_by else True': [],
            'True if "L" in covered_by else False': ["L"],
            'id == "X" if "L" in covered_by else False': ["L"],
            'id == "X" if "L" in covered_by else id == "Y"': ["L"],
            # where "K" is in covered_by, the alternative selects
            'id == "X" if "K" not in covered_by else "M" in covered_by': ["K", "M"],
            # under negation, a true constant is the branch that cannot select
            'not (True if "K" in covered_by else id == "X")': [],
            '(True if "K" in covered_by else id == "X") == False': [],
            '(True if "K" in covered_by else id == "X") is not True': [],
            'not (id == "X" if "K" not in covered_by else True)': [],
            'not (id == "X" if "L" in covered_by else True)': ["L"],
            'not (True if "L" not in covered_by else id == "X")': ["L"],
            'not (False if "L" in covered_by else id == "X")': ["L"],
            'not not (False if "K" in covered_by else id == "X")': [],
            'not (id == "X" if "L" in covered_by else id == "Y")': ["L"],
            # == and != read 0 and 1 as False and True
            '("K" in covered_by) == 0': [],
            '("K" in covered_by) != 1': [],
            '("L" in covered_by) == 1': ["L"],
            '("L" in covered_by) != 0.0': ["L"],
        }
        for expression, want in cases.items():
            with self.subTest(expression=expression):
                tree = spec_roles.parse_filter(expression)
                self.assertEqual(
                    spec_roles.compared_strings(
                        tree, "covered_by", sequence=True, positive=True
                    ),
                    want,
                )
        tree = spec_roles.parse_filter('"A" in covered_by and "B" not in covered_by')
        self.assertEqual(
            spec_roles.compared_strings(tree, "covered_by", sequence=True), ["A", "B"]
        )
        # without positive, each comparison of the condition of an if-expression once
        tree = spec_roles.parse_filter('id == "X" if "A" in covered_by else id == "Y"')
        self.assertEqual(
            spec_roles.compared_strings(tree, "covered_by", sequence=True), ["A"]
        )


class RetiredPhrases(unittest.TestCase):
    """The text that the retired-phrase check searches, and the line of each of its
    characters."""

    def test_text(self):
        cases = {
            # a role, with an explicit target, a domain, and the prefixes ~ and !
            ":doc:`README <network/README>`": "readme",
            "the subsystem's :doc:`README <network/README>`": "the subsystem's readme",
            ":doc:`the\nREADME <network/\nREADME>`": "the readme",
            ":ref:`~a.b.c`": "a.b.c",
            ":ref:`!x`": "x",
            ":py:func:`f`": "f",
            # a role whose text is only a target keeps it
            ":doc:`<x>`": "<x>",
            # literal, strong and emphasized text
            "a ``lit  eral`` b": "a lit eral b",
            "**strong** text": "strong text",
            "*emphasized* text": "emphasized text",
            "a ``*`` b *c*": "a * b c",
            # references and interpreted text
            "`ref <https://example.com>`__": "ref",
            "`ref <https://example.com>`_": "ref",
            "`text`": "text",
            # a typographic apostrophe or quotation mark reads as a straight one
            "the subsystem’s README": "the subsystem's readme",
            "‘quoted’": "'quoted'",
            # no markup inside a word, in a run of its delimiters, or without its
            # closing delimiter
            "word*not*markup": "word*not*markup",
            "2 * 3 * 4": "2 * 3 * 4",
            "**": "**",
            # a title's underline is text, and the markup after it is markup
            "Title\n*****\n\nText *emph*": "title ***** text emph",
            # case and white space
            "  A\n\n  B": "a b",
        }
        for source, want in cases.items():
            with self.subTest(source=source):
                text, lines = retired_phrases.searchable(source)
                self.assertEqual(text, want)
                self.assertEqual(len(lines), len(text))

    def test_lines(self):
        """Each character of markup takes the line where the markup starts, and the text
        after markup that spans lines takes its own line."""
        cases = {
            "a *b\nc* d\ne": {"b": 1, "c": 1, "d": 2, "e": 3},
            "a ``x\ny`` b\nc": {"x": 1, "y": 1, "b": 2, "c": 3},
            ":doc:`the\nREADME <x/\ny>` z\nw": {"t": 1, "r": 1, "z": 3, "w": 4},
            "Title\n*****\n\nText": {"i": 1, "*": 2, "x": 4},
        }
        for source, want in cases.items():
            with self.subTest(source=source):
                text, lines = retired_phrases.searchable(source)
                self.assertEqual({c: lines[text.index(c)] for c in want}, want)

    def test_normalize(self):
        self.assertEqual(
            retired_phrases.normalize("The  Subsystem’s\nREADME"),
            "the subsystem's readme",
        )

    def test_conf_strings(self):
        """Each string of conf.py, with the line where the string starts, but none of a
        simple statement that names spec_retired_phrases."""
        source = (
            '"""A docstring."""\n'
            'spec_retired_phrases = [{"phrase": "a retired phrase"}]\n'
            'spec_retired_phrases.append({"phrase": "another"})\n'
            "if True:\n"
            '    X = {"rows": [["a *b*", "c"]]}\n'
            'Y = f"""first\n'
            'second {X} third"""\n'
        )
        found = retired_phrases.conf_strings(source)
        self.assertEqual(
            [text for text, _ in found],
            ["a docstring.", "rows", "a b", "c", "first second ", "third"],
        )
        self.assertEqual([line for _, line in found], [1, 5, 5, 5, 6, 6])

    def test_conf_string_lines(self):
        """Each form of a string literal builds, with the line where the string
        starts."""
        cases = {
            # implicit concatenation across lines, as conf.py writes long descriptions
            'X = ("first "\n     "second "\n     "third")\n': {"first second third": 1},
            # an escaped newline
            'X = "first\\nsecond"\nY = "third"\n': {"first second": 1, "third": 2},
            # a backslash at the end of a line continues the string on the next line
            'X = "first \\\nsecond"\n': {"first second": 1},
            'Y = 1\nX = """first \\\nsecond\nthird"""\n': {"first second third": 2},
            # a raw string keeps its backslashes
            'X = r"first\\nsecond"\n': {"first\\nsecond": 1},
            # an f-string, with doubled braces, concatenated with a string on the next
            # line
            'X = (f"first {{x}} {X}"\n     "second")\n': {"first {x}": 1, "second": 1},
            'X = f"""first\nsecond {X} third\nfourth"""\n': {
                "first second": 1,
                "third fourth": 1,
            },
            # an f-string with a self-documenting expression
            'X = f"{Y=} first"\nZ = f"second {Y = }"\n': {"first": 1, "second": 2},
            # three quotes inside a literal of another quote
            'X = \'first """ second\'\n': {'first """ second': 1},
            "X = '''first \"\"\" second'''\n": {'first """ second': 1},
            'X = f\'first """ {Y} second\'\n': {'first """': 1, "second": 1},
            # a line separator and a form feed, at which str.splitlines ends a line and
            # Python does not
            'X = "first second"\nY = "third"\n': {"first second": 1, "third": 2},
            '# a b\nX = "first"\n': {"first": 2},
            '# a\x0cb\nX = "first"\n\x0c\nY = "second"\n': {"first": 2, "second": 4},
            # a string after characters that UTF-8 encodes in more than one byte
            'X = {"’’": ("first "\n             "second")}\n': {"first second": 1},
        }
        for source, want in cases.items():
            with self.subTest(source=source):
                found = retired_phrases.conf_strings(source)
                got = {}
                for phrase in want:
                    got[phrase] = next(line for t, line in found if phrase in t)
                self.assertEqual(got, want)


class MarkdownAnchors(unittest.TestCase):
    def test_slugs(self):
        for heading, slug in (
            ("Embedded nftables", "embedded-nftables"),
            ("`DOCKER_BUILDTAGS`", "docker_buildtags"),
            ("Official Build vs Distro Build", "official-build-vs-distro-build"),
            (
                "[go issue #5855, comment #3](https://example.com/x)",
                "go-issue-5855-comment-3",
            ),
            ("Ünïcode & more", "ünïcode--more"),
        ):
            with self.subTest(heading=heading):
                self.assertEqual(spec_roles.github_slug(heading), slug)

    def test_anchors(self):
        text = "# Title\n\n## Same\n\n```\n# not a heading\n```\n\nSame\n----\n\n### Same ###\n\n    # indented code\n"
        self.assertEqual(
            spec_roles.markdown_anchors(text), {"title", "same", "same-1", "same-2"}
        )

    def test_anchor_problem(self):
        with tempfile.TemporaryDirectory() as repo:
            Path(repo, "doc.md").write_text("# A heading\n", encoding="utf-8")
            self.assertIsNone(
                spec_roles._repo_anchor_problem(repo, "doc.md", "a-heading")
            )
            self.assertIn(
                "no heading",
                spec_roles._repo_anchor_problem(repo, "doc.md", "b-heading"),
            )
            self.assertIn(
                "Markdown", spec_roles._repo_anchor_problem(repo, "doc.yaml", "x")
            )


class DocumentNames(unittest.TestCase):
    def test_names(self):
        self.assertEqual(
            labels.document_name("network/swarm-lifecycle"), "swarm-lifecycle"
        )
        self.assertEqual(labels.document_name("authoring"), "authoring")
        self.assertEqual(labels.document_name("README"), "readme")
        self.assertEqual(labels.document_name("network/README"), "network-readme")
        # a document named like one at the top takes its path
        docs = {
            "README",
            "authoring",
            "network/README",
            "network/authoring",
            "network/bridge",
        }
        self.assertEqual(
            labels.document_name("network/authoring", docs), "network-authoring"
        )
        self.assertEqual(labels.document_name("authoring", docs), "authoring")
        self.assertEqual(labels.document_name("network/bridge", docs), "bridge")
        # a document named like one with fewer directories in its path takes its path
        docs |= {
            "swarm/README",
            "swarm/network/README",
            "swarm/network/bridge",
            "swarm/network/swarm",
        }
        self.assertEqual(labels.document_name("swarm/README", docs), "swarm-readme")
        self.assertEqual(
            labels.document_name("swarm/network/README", docs), "swarm-network-readme"
        )
        self.assertEqual(
            labels.document_name("swarm/network/bridge", docs), "swarm-network-bridge"
        )
        self.assertEqual(labels.document_name("network/bridge", docs), "bridge")
        self.assertEqual(labels.document_name("swarm/network/swarm", docs), "swarm")


class Formatter(unittest.TestCase):
    """pyproject.toml tells docstrfmt the form of each directive that the specs'
    extensions and the item types add, so that it formats their content."""

    def _registered(self):
        directives = {}

        class App:
            def add_directive(self, name, cls):
                directives[name] = cls

            def __getattr__(self, name):
                return lambda *args, **kwargs: None

        for module in (e for e in CONF["extensions"] if e != "sphinx_needs"):
            __import__(module).setup(App())

        for need_type in CONF["needs_types"]:
            directives[need_type["directive"]] = NeedDirective
        return directives

    def test_custom_directives(self):
        with open(SRC.parent / "pyproject.toml", "rb") as f:
            declared = {
                d["name"]: d
                for d in tomllib.load(f)["tool"]["docstrfmt"]["custom_directives"]
            }
        registered = self._registered()
        self.assertEqual(sorted(declared), sorted(registered))
        for name, cls in registered.items():
            with self.subTest(directive=name):
                d = declared[name]
                self.assertEqual(d["has_content"], bool(cls.has_content))
                self.assertEqual(d.get("required_arguments", 0), cls.required_arguments)
                self.assertEqual(d.get("optional_arguments", 0), cls.optional_arguments)
                self.assertEqual(
                    d.get("final_argument_whitespace", False),
                    cls.final_argument_whitespace,
                )


class Configuration(unittest.TestCase):
    def test_subsystem_documents_exist(self):
        """Each document that SUBSYSTEMS names is a document of the specs."""
        for subsystem, v in CONF["SUBSYSTEMS"].items():
            for docs in v["specs"].values():
                for doc in docs:
                    with self.subTest(doc=f"{subsystem}/{doc}"):
                        self.assertIn(f"{subsystem}/{doc}", CONF["DOCS"])

    def test_rule_messages_name_the_type(self):
        messages = {
            r["id"]: r["message"] for r in CONF["needs_schema_definitions"]["schemas"]
        }
        self.assertTrue(
            messages["expectation-has-its-own-fields"].startswith(
                "an expectation has none of"
            )
        )
        self.assertTrue(
            messages["hostreq-id-start"].startswith(
                "the ID of a host requirement starts with"
            )
        )

    def test_id_forms(self):
        """authoring.rst's table of ID forms gives, for each type, the start of its ID
        that ID_STARTS gives, then the slug."""
        text = (SRC / "authoring.rst").read_text(encoding="utf-8")
        table = re.search(
            r"^The type of an item gives the form of its ID\.\n\n\.\. list-table::\n(.*?)\n\n(?=\S)",
            text,
            re.MULTILINE | re.DOTALL,
        )
        self.assertIsNotNone(table)
        rows = re.findall(
            r"^    - - (.+)\n      - ``(.+)``\n      - ", table[1], re.MULTILINE
        )
        titles = {t["directive"]: t["title"] for t in CONF["needs_types"]}
        forms = {item: form for item, form in rows}
        self.assertEqual(len(forms), len(CONF["ID_STARTS"]))
        for directive, (start, _) in CONF["ID_STARTS"].items():
            with self.subTest(directive=directive):
                item = next(
                    (
                        i
                        for i in forms
                        if i == titles[directive]
                        or i.startswith(titles[directive] + ",")
                    ),
                    None,
                )
                self.assertIsNotNone(item, f"no row for {titles[directive]}")
                self.assertEqual(forms[item], start + "<SLUG>")

    def test_vocabularies_rendered(self):
        """A document renders each vocabulary of spec_vocabularies, and of a vocabulary
        whose rows differ by subsystem, the rows of each subsystem that has rows."""
        vocabularies = CONF["spec_vocabularies"]
        rendered = set()
        for path in SRC.rglob("*.rst"):
            for m in re.finditer(
                r"^( *)\.\. vocabulary:: (\S+)\n((?:\1 +:.*\n)*)",
                path.read_text(encoding="utf-8"),
                re.MULTILINE,
            ):
                name = m[2]
                option = re.search(r":subsystem: (.+)", m[3])
                rows = vocabularies.get(name, {}).get("rows")
                if not isinstance(rows, dict):
                    rendered.add((name, None))
                else:
                    # without the option, the subsystems that have rows
                    rendered.update(
                        (name, s)
                        for s in (option[1].split() if option else rows)
                        if option or rows[s]
                    )
        expected = {
            (name, s)
            for name, v in vocabularies.items()
            for s in (v["rows"] if isinstance(v["rows"], dict) else [None])
            if s is None or v["rows"][s]
        }
        self.assertEqual(expected, rendered)


class Tools(unittest.TestCase):
    def test_redundancy_observables_are_roles(self):
        """redundancy.py names its observables by role: each is a role of spec_roles, or
        Sphinx's own role file."""
        self.assertLessEqual(redundancy.OBSERVABLE, set(spec_roles.ROLES) | {"file"})
        self.assertLessEqual(redundancy.STRONG, redundancy.OBSERVABLE)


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

    def test_go_version(self):
        """The GO_VERSION of the toolchain Dockerfile is the GO_VERSION of the
        repository's Dockerfile. (The go-sources stage checks that GOLANG_DIGEST gives
        that version.)"""

        def go_version(dockerfile):
            m = re.search(
                r"^ARG GO_VERSION=(\S+)$",
                dockerfile.read_text(encoding="utf-8"),
                re.MULTILINE,
            )
            self.assertIsNotNone(m, f"{dockerfile} has no ARG GO_VERSION")
            return m[1]

        self.assertEqual(
            go_version(SRC.parent / "Dockerfile"),
            go_version(SRC.parents[2] / "Dockerfile"),
            "docs/spec/Dockerfile's GO_VERSION differs from the repository's: update it and GOLANG_DIGEST",
        )


class SectionProse(unittest.TestCase):
    SUBSYSTEMS: ClassVar[dict] = {
        "shared": {},
        "network": {},
        "swarm": {"carries_over": True},
        "swarm/network": {"extends": ["network", "swarm"]},
        "api": {},
    }

    @staticmethod
    def sec(doc, *titles, items=(), text=""):
        return {
            "docname": doc,
            "sections": list(titles),
            "text": text,
            "items": list(items),
        }

    def entries(self):
        store = {
            "README": [self.sec("README", "Specs", text="Rules.")],
            "network/README": [self.sec("network/README", "Net", text="Net rules.")],
            "swarm/README": [self.sec("swarm/README", "Swarm", text="Swarm rules.")],
            "swarm/network/README": [self.sec("swarm/network/README", "SN")],
            "api/README": [self.sec("api/README", "API")],
            "network/authoring": [self.sec("network/authoring", "Authoring")],
            "network/dns": [
                self.sec("network/dns", "DNS", items=("DNS-A", "DNS-B")),
                self.sec("network/dns", "DNS", "TCP", items=("DNS-B",)),
            ],
            "network/ipvlan": [self.sec("network/ipvlan", "IPvlan", items=("IPV-A",))],
            "swarm/network/dns": [
                self.sec("swarm/network/dns", "DNS in a Swarm", items=("SWARM-DNS-C",)),
                self.sec("swarm/network/dns", "DNS in a Swarm", "TCP", text="Limit."),
            ],
            "swarm/services": [
                self.sec("swarm/services", "Services", items=("SVC-A",))
            ],
            "api/x": [self.sec("api/x", "X", items=("API-X",))],
            # a document of no subsystem
            "principles": [self.sec("principles", "Principles", items=("PRIN-A",))],
        }
        return {
            (e["docname"], tuple(e["sections"])): e
            for e in section_prose.entries(store, self.SUBSYSTEMS, "shared")
        }

    @staticmethod
    def prose(rst):
        doctree = publish_doctree(
            rst, settings_overrides={"report_level": 5, "doctitle_xform": False}
        )
        return section_prose._prose(next(doctree.findall(nodes.section)))

    def test_the_prose_keeps_its_structure(self):
        text = self.prose(
            "Title\n=====\n\n"
            "A rule that\nwraps, a ``two  spaces`` literal and a\n"
            "`link <https://example.com/b>`_.\n\n"
            "- A case\n\n  - with a nested case\n\n- another case\n\n"
            "3. three\n4. four\n\n"
            "::\n\n    code  with\n      indentation\n\n"
            ".. a comment\n"
        )
        self.assertEqual(
            text,
            "A rule that wraps, a two  spaces literal and a link "
            "<https://example.com/b>.\n\n"
            "- A case\n  - with a nested case\n- another case\n\n"
            "3. three\n4. four\n\n"
            "code  with\n  indentation",
        )

    def test_a_change_of_structure_changes_the_prose(self):
        flat = "T\n=\n\n- A\n- B\n"
        nested = "T\n=\n\n- A\n\n  - B\n"
        self.assertNotEqual(self.prose(flat), self.prose(nested))
        # the same words after another target
        self.assertNotEqual(
            self.prose("T\n=\n\nSee `x <https://a>`_.\n"),
            self.prose("T\n=\n\nSee `x <https://b>`_.\n"),
        )
        # a new wrap is no change
        self.assertEqual(
            self.prose("T\n=\n\nOne two\nthree.\n"),
            self.prose("T\n=\n\nOne\ntwo three.\n"),
        )

    def test_a_table_keeps_its_rows_and_cells(self):
        def table(a, b):
            return (
                "T\n=\n\n.. table:: Ports\n\n"
                "   ====  ====\n   Head  Next\n   ====  ====\n"
                f"   {a:4}  {b:4}\n   Wide\n   ==========\n"
            )

        self.assertEqual(
            self.prose(table("TCP", "")),
            "Ports\n| Head | Next |\n|---|\n| TCP |  |\n| Wide [1 more columns] |",
        )
        # a value that moves to another cell
        self.assertNotEqual(self.prose(table("TCP", "")), self.prose(table("", "TCP")))

    @staticmethod
    def form(rst):
        doctree = publish_doctree(
            rst, settings_overrides={"report_level": 5, "doctitle_xform": False}
        )
        return section_prose._form(next(doctree.findall(nodes.section)))

    def test_the_form_says_what_the_text_hides(self):
        # the same text, after another structure
        stressed = "T\n=\n\nIt *must* hold.\n"
        plain = "T\n=\n\nIt must hold.\n"
        self.assertEqual(self.prose(stressed), self.prose(plain))
        self.assertNotEqual(self.form(stressed), self.form(plain))
        # a new wrap is no change, but two spaces in a literal are
        self.assertEqual(
            self.form("T\n=\n\nOne two\nthree.\n"),
            self.form("T\n=\n\nOne\ntwo   three.\n"),
        )
        self.assertNotEqual(
            self.form("T\n=\n\n``a b``\n"), self.form("T\n=\n\n``a  b``\n")
        )

    def test_each_change_of_the_prose_of_the_specs_changes_its_form(self):
        """Each kind of change of the prose of each section of the specs changes its
        canonical form, and a new wrap does not."""

        def walk(node, verbatim=False):
            for c in node.children:
                if section_prose._unsaid(c):
                    continue
                # a literal keeps its runs of spaces
                inside = verbatim or isinstance(
                    c, (nodes.FixedTextElement, nodes.literal)
                )
                yield c, inside
                if isinstance(c, nodes.Element):
                    yield from walk(c, inside)

        def changes(found):
            """Each kind of change, as (kind, the node to change, do, undo)."""
            for n, verbatim in found:
                if isinstance(n, nodes.Text):
                    p, i, t = n.parent, n.parent.index(n), str(n)
                    kind = "verbatim" if verbatim else "text"
                    yield kind, (p, i, t, t + "  x" if verbatim else t + "x")
                    continue
                said = [k for k in n.attributes if k not in section_prose.UNSAID]
                for k in said:
                    if isinstance(n[k], str) and n[k]:
                        yield "attribute", (n, k)
                # the children that the prose says, a comment or a target left out
                cs = [i for i, c in enumerate(n.children) if section_prose._canon(c)]
                for i, j in itertools.pairwise(cs):
                    a, b = n.children[i], n.children[j]
                    if section_prose._canon(a) != section_prose._canon(b):
                        yield "order", (n, i, j)
                    if isinstance(a, nodes.Element) and not isinstance(
                        a, nodes.FixedTextElement
                    ):
                        yield "nesting", (n, i, j)

        def apply(kind, arg):
            if kind in ("text", "verbatim"):
                p, i, old, new = arg
                p[i] = nodes.Text(new)
                return lambda: p.__setitem__(i, nodes.Text(old))
            if kind == "attribute":
                n, k = arg
                old = n[k]
                n[k] = old + "x"
                return lambda: n.__setitem__(k, old)
            n, i, j = arg
            a, b = n.children[i], n.children[j]
            if kind == "order":
                n[i], n[j] = b, a
                return lambda: (n.__setitem__(i, a), n.__setitem__(j, b))
            n.remove(b)
            a.append(b)

            def undo():
                a.remove(b)
                n.insert(j, b)

            return undo

        kinds = {"text", "verbatim", "attribute", "order", "nesting"}
        tried = dict.fromkeys(kinds, 0)
        for path in sorted(SRC.rglob("*.rst")):
            doctree = publish_doctree(
                path.read_text(encoding="utf-8"),
                settings_overrides={
                    "report_level": 5,
                    "halt_level": 5,
                    "doctitle_xform": False,
                },
            )
            for sec in doctree.findall(nodes.section):
                prose = section_prose._prose_children(sec)
                # a directive of Sphinx is a system message to docutils alone
                found = [
                    x
                    for c in prose
                    if not isinstance(c, nodes.system_message)
                    for x in [(c, False), *walk(c)]
                ]
                base = section_prose._form(sec)
                done = set()
                for kind, arg in changes(found):
                    if kind in done:
                        continue
                    done.add(kind)
                    undo = apply(kind, arg)
                    with self.subTest(document=path.name, kind=kind):
                        self.assertNotEqual(section_prose._form(sec), base)
                    undo()
                    tried[kind] += 1
                    self.assertEqual(section_prose._form(sec), base)
                # a new wrap of each text outside a literal
                for n, verbatim in found:
                    if isinstance(n, nodes.Text) and not verbatim and " " in n:
                        p, i = n.parent, n.parent.index(n)
                        p[i] = nodes.Text(str(n).replace(" ", "\n  ", 1))
                        self.assertEqual(section_prose._form(sec), base)
                        p[i] = n
                        break
        # each kind of change was made somewhere
        self.assertTrue(all(tried.values()), tried)

    def test_what_the_form_leaves_out_and_keeps(self):
        # the line of a directive, and a choice of markup that renders the same
        self.assertEqual(
            self.form("T\n=\n\n- one\n- two\n"), self.form("T\n=\n\n* one\n* two\n")
        )
        section = nodes.section("", nodes.title("", "T"))
        section += nodes.paragraph("", "", nodes.Text("Rule."), lineno=3)
        moved = section.deepcopy()
        moved[1]["lineno"] = 5
        self.assertEqual(section_prose._form(section), section_prose._form(moved))
        # a line break in an inline literal is a space, as it renders
        self.assertEqual(
            self.form("T\n=\n\nRun ``make -C docs/spec\ntest``.\n"),
            self.form("T\n=\n\nRun ``make -C docs/spec test``.\n"),
        )
        self.assertEqual(self.prose("T\n=\n\nRun ``make\ntest``.\n"), "Run make test.")
        # the text of an inline target is read
        self.assertNotEqual(
            self.form("T\n=\n\nIt must _`refuse` it.\n"),
            self.form("T\n=\n\nIt must _`accept` it.\n"),
        )
        self.assertEqual(
            self.prose("T\n=\n\nIt must _`refuse` it.\n"), "It must refuse it."
        )

    def test_the_prose_beside_an_item(self):
        def section(intro):
            s = nodes.section("", nodes.title("", "T"))
            box = nodes.container("", nodes.paragraph("", intro))
            box += Need("", nodes.paragraph("", "The item."), ids=["ID-A"])
            box += Needextend("", nodes.paragraph("", "Extends."))
            s += box
            return s

        a, b = section("Only on IPv4."), section("On every network.")
        self.assertNotEqual(section_prose._form(a), section_prose._form(b))
        # neither the item nor a needextend is prose
        self.assertEqual(section_prose._prose(a), "Only on IPv4.")

    def test_what_the_build_generates_is_not_prose(self):
        def section(*extra):
            s = nodes.section("", nodes.title("", "T"), nodes.paragraph("", "Rule."))
            for e in extra:
                s += e
            return s

        plain = section()
        # an item in a list item or a container of its own
        listed = section(
            nodes.bullet_list(
                "", nodes.list_item("", Need("", nodes.paragraph("", "I."), ids=["A"]))
            ),
            nodes.container("", Need("", nodes.paragraph("", "J."), ids=["B"])),
        )
        # a limits list, which names its section by label, a toctree, and a list that a
        # directive generates
        generated = section(
            limits_node(section="readme-limits"),
            # the scope paragraph limits no expectation (README.rst, Limits)
            scope_node("", nodes.paragraph("", "Scope: the cases that need a Swarm.")),
            nodes.bullet_list(
                "",
                nodes.list_item("", nodes.paragraph("", "network/a")),
                spec_generated=True,
            ),
            nodes.compound("", addnodes.toctree(entries=[(None, "a")])),
        )
        # beside a list item of prose
        mixed = section(
            nodes.bullet_list(
                "",
                nodes.list_item("", nodes.paragraph("", "Then.")),
                nodes.list_item("", Need("", nodes.paragraph("", "I."), ids=["A"])),
            )
        )
        self.assertEqual(section_prose._prose(mixed), "Rule.\n\n- Then.")
        self.assertEqual(
            section_prose._form(mixed),
            section_prose._form(
                section(
                    nodes.bullet_list(
                        "", nodes.list_item("", nodes.paragraph("", "Then."))
                    )
                )
            ),
        )
        for other in (listed, generated):
            with self.subTest(other=other):
                self.assertEqual(section_prose._form(other), section_prose._form(plain))
                self.assertEqual(section_prose._prose(other), "Rule.")

    def test_a_need_role_is_prose(self):
        def section(target, explicit):
            s = nodes.section("", nodes.title("", "T"))
            para = nodes.paragraph("", "Within ")
            para += NeedRefNode(
                "",
                nodes.emphasis("", "the ceiling" if explicit else target),
                reftarget=target,
                reftype="need",
                refexplicit=explicit,
                need_link=target,
            )
            s += para
            return s

        a = section("SWARM-CEIL-REJOIN", True)
        b = section("SWARM-CEIL-ALLOCATION", True)
        self.assertNotEqual(section_prose._form(a), section_prose._form(b))
        self.assertNotIn("need_link", section_prose._form(a))
        self.assertEqual(
            section_prose._prose(a), "Within the ceiling <SWARM-CEIL-REJOIN>"
        )
        # without its own text, its text is what the build makes of the item, and a
        # new ID of the same item is the same form once make diff maps it
        self.assertNotIn(
            '"SWARM-CEIL-REJOIN"</>',
            section_prose._form(section("SWARM-CEIL-REJOIN", False)),
        )

    def test_a_reference_without_its_own_text(self):
        def section(target, explicit):
            s = nodes.section("", nodes.title("", "T"))
            para = nodes.paragraph("", "See ")
            para += addnodes.pending_xref(
                "",
                nodes.inline("", "the limits" if explicit else target),
                reftarget=target,
                refexplicit=explicit,
            )
            s += para
            return s

        # the name of the target is not its text
        self.assertNotIn('"lim"</>', section_prose._form(section("lim", False)))
        self.assertIn('"the limits"', section_prose._form(section("lim", True)))

    def test_the_target_of_an_unresolved_reference(self):
        section = nodes.section("", nodes.title("", "T"))
        para = nodes.paragraph("", "See ")
        para += addnodes.pending_xref(
            "", nodes.inline("", "the limits"), reftarget="lim"
        )
        para += addnodes.pending_xref("", nodes.inline("", "ID-A"), reftarget="ID-A")
        para += nodes.system_message("", nodes.paragraph("", "noise"))
        section += [para, nodes.container("", nodes.paragraph("", "Inside."))]
        section += nodes.system_message("", nodes.paragraph("", "noise"))
        self.assertEqual(
            section_prose._prose(section), "See the limits <lim>ID-A\n\nInside."
        )

    def test_a_section_narrows_the_items_of_its_mirror(self):
        e = self.entries()
        # the section with the same path of titles, under another document title
        self.assertEqual(
            e[("swarm/network/dns", ("DNS in a Swarm", "TCP"))]["items"], ["DNS-B"]
        )
        self.assertEqual(e[("network/dns", ("DNS", "TCP"))]["items"], ["DNS-B"])
        self.assertEqual(
            e[("network/dns", ("DNS",))]["items"], ["DNS-A", "DNS-B", "SWARM-DNS-C"]
        )

    def test_the_documents_that_a_readme_governs(self):
        e = self.entries()

        def governs(doc, title):
            return e[(doc, (title,))]["governs"]

        every = [
            "api/x",
            "network/dns",
            "network/ipvlan",
            "swarm/network/dns",
            "swarm/services",
        ]
        # only documents with items
        self.assertEqual(governs("README", "Specs"), sorted(["principles", *every]))
        # not the documents of swarm, which network/README does not govern
        self.assertEqual(
            governs("network/README", "Net"),
            ["network/dns", "network/ipvlan", "swarm/network/dns"],
        )
        # the carry-over rule: on a node in a Swarm, the README of swarm governs every
        # expectation, and that of swarm/network those of network
        self.assertEqual(governs("swarm/README", "Swarm"), every)
        self.assertEqual(
            governs("swarm/network/README", "SN"),
            ["network/dns", "network/ipvlan", "swarm/network/dns"],
        )
        self.assertEqual(governs("api/README", "API"), ["api/x"])
        self.assertEqual(governs("network/dns", "DNS"), [])

    def test_no_needs_json(self):

        with tempfile.TemporaryDirectory() as out:
            app = SimpleNamespace(builder=SimpleNamespace(name="needs"), outdir=out)
            with mock.patch.object(section_prose, "LOGGER") as logger:
                section_prose.write(app, None)
            self.assertEqual(os.listdir(out), [])
        self.assertIn(
            "needs.json does not exist: make diff cannot compare the prose of sections",
            logger.warning.call_args.args[0],
        )


class ProseStyle(unittest.TestCase):
    def test_references_only(self):
        # text that is not prose, other than inline code, is left out of the sentences
        def para(*children):
            p = nodes.paragraph()
            p += addnodes.pending_xref("", nodes.Text("x"), reftype="ref")
            p += nodes.Text(" gives the rules. ")
            p.extend(children)
            return p

        self.assertTrue(prose_style.references_only([para(nodes.math("", "n"))]))
        self.assertTrue(
            prose_style.references_only([para(nodes.target("", "An anchor"))])
        )
        self.assertFalse(prose_style.references_only([para(nodes.literal("", "n"))]))
        self.assertFalse(prose_style.references_only([para(nodes.Text("It holds."))]))

    def test_doc_link_text_in_a_document_for_authors(self):
        # a document for authors can give a :doc: link text of its own, but not the name
        # of a generated Markdown file

        def warned(docname, text):
            doctree = nodes.paragraph()
            doctree += addnodes.pending_xref(
                "", nodes.Text(text), reftype="doc", refexplicit=True, reftarget="x"
            )
            app = SimpleNamespace(
                env=SimpleNamespace(docname=docname),
                config=SimpleNamespace(spec_author_documents=["authoring"]),
            )
            with mock.patch.object(prose_style, "LOGGER") as logger:
                prose_style.check_doc_links(app, doctree)
            return [c.args[0] for c in logger.warning.call_args_list]

        self.assertEqual(warned("authoring", "the rules"), [])
        self.assertEqual(len(warned("authoring", "x.md")), 1)
        self.assertEqual(len(warned("network/x", "the rules")), 1)


class Vocabularies(unittest.TestCase):
    VOCABULARIES: ClassVar[dict] = {
        "by_subsystem": {"header": ["Value"], "rows": {"n": [["a"]], "s": [["b"]]}},
        "flat": {"header": ["Value"], "rows": [["a"]]},
        "names": {"names": True, "header": ["Title"], "rows": [["Published ports"]]},
    }

    def test_a_row_of_another_length(self):
        with self.assertRaisesRegex(ValueError, "has 2 cells, the header 1"):
            vocabulary.list_table(["Value"], [["a", "b"]])

    def run_directive(self, docname, name, options):

        env = SimpleNamespace(
            config=SimpleNamespace(spec_vocabularies=self.VOCABULARIES),
            docname=docname,
        )
        directive = vocabulary.Vocabulary.__new__(vocabulary.Vocabulary)
        directive.arguments = [name]
        directive.options = options
        directive.state = SimpleNamespace(
            document=SimpleNamespace(settings=SimpleNamespace(env=env))
        )
        with mock.patch.object(
            vocabulary.Vocabulary, "parse_text_to_nodes", return_value=[]
        ) as parse:
            directive.run()
        return env, parse.call_args.args[0]

    def test_grouped_tables(self):
        # a rubric and a table for each group, in the order of the rows
        self.assertEqual(
            vocabulary.grouped_tables(["Value"], [["g", "a"], ["g", "b"], ["h", "c"]]),
            ".. rubric:: g\n\n"
            + vocabulary.list_table(["Value"], [["a"], ["b"]])
            + "\n\n.. rubric:: h\n\n"
            + vocabulary.list_table(["Value"], [["c"]]),
        )

    def test_a_vocabulary_of_names(self):
        # its table gets the class NAMES, and the build reads no term in it
        env = SimpleNamespace(
            config=SimpleNamespace(spec_vocabularies=self.VOCABULARIES), docname="d"
        )
        directive = vocabulary.Vocabulary.__new__(vocabulary.Vocabulary)
        directive.arguments = ["names"]
        directive.options = {}
        directive.state = SimpleNamespace(
            document=SimpleNamespace(settings=SimpleNamespace(env=env))
        )
        cell = nodes.paragraph("", "Published ports")
        table = nodes.table("", nodes.tgroup("", nodes.tbody("", cell)))
        with mock.patch.object(
            vocabulary.Vocabulary, "parse_text_to_nodes", return_value=[table]
        ):
            [result] = directive.run()
        self.assertIn(vocabulary.NAMES, result["classes"])
        doc = new_document("d", get_default_settings(Parser))
        doc += nodes.paragraph("", "A published port.")
        doc += result
        self.assertEqual([b.astext() for b in terms.blocks(doc)], ["A published port."])

    def check_readmes(self, env, names):

        app = SimpleNamespace(
            config=SimpleNamespace(
                spec_readme_vocabularies=names,
                spec_vocabularies=self.VOCABULARIES,
                spec_shared_subsystem=None,
            )
        )
        with mock.patch.object(vocabulary, "LOGGER") as logger:
            vocabulary.check_readmes(app, env)
        return [c.args[0] for c in logger.warning.call_args_list]

    def test_without_the_subsystem_option(self):
        # the table shows the rows of every subsystem, so a README that holds it renders
        # the rows of its own subsystem; with the option, only those that it names
        def warned(subsystem):
            return (
                f"conf.py: the subsystem {subsystem!r} has rows in the vocabulary 'by_subsystem', "
                f"which its README, {subsystem}/README, does not render: add '.. vocabulary:: "
                f"by_subsystem' with ':subsystem: {subsystem}'"
            )

        env, text = self.run_directive("n/README", "by_subsystem", {})
        self.assertIn("- - a", text)
        self.assertIn("- - b", text)
        self.assertEqual(self.check_readmes(env, ["by_subsystem"]), [warned("s")])
        env, text = self.run_directive("n/README", "by_subsystem", {"subsystem": "s"})
        self.assertNotIn("- - a", text)
        self.assertEqual(
            self.check_readmes(env, ["by_subsystem"]), [warned("n"), warned("s")]
        )

    def test_readme_vocabulary_without_rows_by_subsystem(self):

        for name in ("flat", "no_such"):
            with self.subTest(name=name):
                self.assertEqual(
                    self.check_readmes(SimpleNamespace(), [name]),
                    [
                        (
                            f"conf.py: spec_readme_vocabularies names {name!r}, which is no "
                            "vocabulary whose rows differ by subsystem"
                        )
                    ],
                )


if __name__ == "__main__":
    unittest.main()
