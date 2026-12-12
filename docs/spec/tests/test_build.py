"""Build the fixture project with the specs' configuration and extensions, and check
what the build reports: each rule reports the item of tests/fixture/network/broken.rst
that breaks it, and nothing about the valid items. The Markdown builder renders what
GitHub would otherwise misread.

make validate shows that the checks pass the real specs; these tests show that they
still fail a broken item, which no build of the real specs can show.
"""

import json
import os
import re
import runpy
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from typing import ClassVar

SPEC = Path(__file__).resolve().parents[1]
REPO = SPEC.parents[1]
FIXTURE = Path(__file__).resolve().parent / "fixture"
#: The golden Markdown files of the fixture, which make golden writes, and their
#: documents: markdown.rst, and the document that its links reach.
GOLDEN = Path(__file__).resolve().parent / "golden"
GOLDEN_DOCS = ("network/markdown", "network/companion")

#: The documents of the fixture whose items break rules.
BROKEN_DOCS = {
    "network/broken",
    "network/templates/nested",
    "storage/novocab",
    "swarm/network/broken",
}

#: Set by setUpModule: the warnings of the needs build, and its schema findings by item
#: ID.
WARNINGS = []
FINDINGS = {}
#: The exit status of the last build of the fixture, by builder.
STATUS = {}
NEEDS = {}
#: The needs.json of the needs build.
NEEDS_JSON = {}
MARKDOWN = ""
#: The built Markdown of GOLDEN_DOCS.
BUILT_GOLDEN = {}
#: The other generated Markdown files, by docname.
GENERATED = {}
#: The warnings of the Markdown build, which a needs build does not give: those of
#: writing a document.
MARKDOWN_WARNINGS = []
#: The line of the fixture's conf.py that uses a retired phrase.
CONF_RETIRED_LINE = 0


def _build(tmp, builder, retired_ids=None, jobs=1):
    global CONF_RETIRED_LINE
    src = tmp / "src"
    if not src.exists():
        shutil.copytree(
            SPEC / "src" / "ext",
            src / "ext",
            ignore=shutil.ignore_patterns("__pycache__"),
        )
        shutil.copy(SPEC / "src" / "conf.py", src)
        with open(src / "conf.py", "a", encoding="utf-8") as f:
            # a subsystem lists again a vantage point that the shared entry lists for
            # every subsystem
            f.write('SUBSYSTEMS["network"]["observed_from"].append("api")\n')
            # an ID that no item has, the ID of a host requirement, and an expectation
            # that does not break the rule of any node, in place of the specs' items
            # that break it
            f.write(
                'spec_every_node_allowed = ["SWARM-TEST-NO-SUCH-ITEM", "SWARM-HOST-TEST-DESCRIBES-NODE", "SWARM-TEST-MIRRORED-TARGET"]\n'
            )
            # the spec documents are the fixture's, and one that does not exist
            f.write(
                "for _s, _v in SUBSYSTEMS.items():\n"
                "    for _docs in _v['specs'].values():\n"
                "        for _d in [d for d in _docs if not os.path.exists(os.path.join(_SRC, _s, d + '.rst'))]:\n"
                "            del _docs[_d]\n"
                'SUBSYSTEMS["network"]["specs"]["NET"]["no-such-document"] = {"GONE": "A document that is gone"}\n'
                # a spec document of swarm/network that mirrors network/broken, beside
                # container-dns, which mirrors none
                'SUBSYSTEMS["swarm/network"]["specs"]["SWARM"]["broken"] = {}\n'
                # the fixture's coverage: a spec document of network covers the
                # documents of swarm/network; swarm/network's broken.rst covers
                # swarm/network/good.rst, and its requirement that describes the node,
                # by its ID, network/templates/nested.rst; and swarm/network names a
                # key, a document and a subsystem without a phrase that are wrong, a
                # subsystem that stands for no document of the fixture, and
                # container-dns with an empty list
                'SUBSYSTEMS["network"]["hostreqs_cover"] = {"ipvlan-networking": ["swarm/network"]}\n'
                'del SUBSYSTEMS["swarm"]["specs_phrase"]\n'
                'SUBSYSTEMS["api"]["specs_phrase"] = "API specs"\n'
                'SUBSYSTEMS["swarm/network"]["hostreqs_cover"] = {\n'
                '    "broken": ["swarm/network/good"],\n'
                '    "SWARM-HOST-TEST-DESCRIBES-NODE": ["network/templates/nested"],\n'
                '    "no-such-key": ["network/no-such", "swarm", "api"],\n'
                '    "container-dns": [],\n'
                "}\n"
                # the fixture's retired phrases: network/broken.rst uses the first twice
                # and the second, which it is allowed, and storage/novocab.rst, which
                # allows the first, does not use it
                "spec_retired_phrases = [\n"
                '    {"phrase": "A retired fixture phrase", "use": "a fixture term", "since": "the fixture",\n'
                '     "allow": ["storage/novocab.rst"]},\n'
                '    {"phrase": "an allowed fixture phrase", "use": "a fixture term", "since": "the fixture",\n'
                '     "allow": ["network/broken.rst"]},\n'
                "]\n"
                # text of conf.py that uses the first, in the second literal of a string
                # that starts on the line before
                '_FIXTURE_TEXT = ("Text of conf.py. "\n'
                '                 "It uses a retired fixture phrase.")\n'
                # the fixture's defined terms (ext/terms.py):
                # network/templates/nested.rst is a document for authors;
                # storage/novocab.rst's use of "fixture reach" is allowed, and the other
                # entries are wrong
                'spec_author_documents = [*spec_author_documents, "network/templates/nested"]\n'
                "spec_term_allowed = [\n"
                '    {"doc": "storage/novocab", "term": "fixture reach", "reason": "plain English"},\n'
                '    {"doc": "network/markdown", "term": "fixture reach",\n'
                '     "reason": "a document that does not use it"},\n'
                '    {"doc": "storage/novocab", "term": "fixture lane"},\n'
                '    {"doc": "storage/novocab", "term": "no such fixture term",\n'
                '     "reason": "a term that is not defined"},\n'
                "]\n"
                "spec_model_terms = {\n"
                '    "network/README": {"fixture model word": "the fixture model", "fixture reach": "",\n'
                '        "fixture model state": "used with a name in place of its words"},\n'
                '    "swarm/network/README": {"fixture flow": "a README that does not define it"},\n'
                "}\n"
                "spec_term_wider = {\n"
                '    "fixture wide word": "a later change uses it more widely",\n'
                '    "fixture later word": "only a later change uses it",\n'
                '    "fixture flow": "already the narrowest place",\n'
                '    "no such fixture term": "a term that is not defined",\n'
                '    "fixture section word": "",\n'
                "}\n"
            )
        shutil.copytree(FIXTURE, src, dirs_exist_ok=True)
        conf = (src / "conf.py").read_text(encoding="utf-8").splitlines()
        CONF_RETIRED_LINE = conf.index('_FIXTURE_TEXT = ("Text of conf.py. "') + 1
    if retired_ids is not None:
        (src / "retired-ids.txt").write_text(retired_ids, encoding="utf-8")
    out = tmp / builder
    r = subprocess.run(
        [
            sys.executable,
            # under make test, the coverage of the extensions, which it requires whole
            *(
                ["-m", "coverage", "run", f"--source={src / 'ext'}"]
                if "COVERAGE_FILE" in os.environ
                else []
            ),
            "-m",
            "sphinx",
            "-E",
            "-q",
            "--keep-going",
            "-b",
            builder,
            "-j",
            str(jobs),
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
            "-D",
            f"spec_repo_root={REPO}",
            # the fixture's items use the IDs that the specs reserve for them: only one
            # item breaks the rule
            "-D",
            "spec_reserved_ids=^NET-TEST-RESERVED$",
            str(src),
            str(out),
        ],
        capture_output=True,
        text=True,
        check=False,
    )
    # the fixture holds errors that fail the build (exit 1) once it has written its
    # output; any other exit is a crash
    if r.returncode not in (0, 1) or "Traceback" in r.stderr:
        raise RuntimeError(f"sphinx-build -b {builder} failed:\n{r.stderr[-3000:]}")
    STATUS[builder] = r.returncode
    return out, r.stderr


def setUpModule():
    global MARKDOWN
    with tempfile.TemporaryDirectory() as d:
        tmp = Path(d)
        out, stderr = _build(tmp, "needs")
        # A warning starts a line; the retired-id warning continues on indented lines.
        WARNINGS.extend(re.split(r"\n(?=\S)", stderr.strip()))
        violations = json.loads(
            (out / "schema_violations.json").read_text(encoding="utf-8")
        )
        for need_id, found in violations.get("validation_warnings", {}).items():
            FINDINGS[need_id] = {
                f["details"]["schema_path"].split("[", 1)[0] for f in found
            }
        doc = json.loads((out / "needs.json").read_text(encoding="utf-8"))
        NEEDS.update(doc["versions"][doc["current_version"]]["needs"])
        NEEDS_JSON.update(doc)
        out, stderr = _build(tmp, "markdown")
        MARKDOWN_WARNINGS.extend(re.split(r"\n(?=\S)", stderr.strip()))
        MARKDOWN = (out / "network" / "markdown.md").read_text(encoding="utf-8")
        for docname in GOLDEN_DOCS:
            BUILT_GOLDEN[docname] = (out / f"{docname}.md").read_text(encoding="utf-8")
        for docname in (
            "README",
            "network/README",
            "network/good",
            "network/vocabulary",
            "swarm/network/README",
            "swarm/network/good",
        ):
            GENERATED[docname] = (out / f"{docname}.md").read_text(encoding="utf-8")


def warnings_about(text):
    return [w for w in WARNINGS if text in w]


class SectionErrors(unittest.TestCase):
    def test_the_build_fails_after_each_error(self):
        """A document has one title, and a section has a path of titles of its own. The
        build reports an error at each top-level section after the first, and at each
        section with the path of another, of every document, then fails, without -W
        too."""
        two = "#####\n Doc\n#####\n\nIntro.\n\n#######\n Other\n#######\n\nText.\n"
        twins = "#####\n Doc\n#####\n\nTwin\n====\n\nOne.\n\nTwin\n====\n\nTwo.\n"
        for jobs in (1, 2):
            with self.subTest(jobs=jobs), tempfile.TemporaryDirectory() as d:
                src = Path(d) / "src"
                shutil.copytree(
                    SPEC / "src" / "ext",
                    src / "ext",
                    ignore=shutil.ignore_patterns("__pycache__"),
                )
                (src / "conf.py").write_text(
                    "import os, sys\n"
                    "sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'ext'))\n"
                    "extensions = ['section_prose']\n",
                    encoding="utf-8",
                )
                (src / "index.rst").write_text(".. toctree::\n\n   a\n   b\n   c\n")
                for doc in ("a", "b"):
                    (src / f"{doc}.rst").write_text(two, encoding="utf-8")
                (src / "c.rst").write_text(twins, encoding="utf-8")
                r = subprocess.run(
                    [
                        sys.executable,
                        *(
                            ["-m", "coverage", "run", f"--source={src / 'ext'}"]
                            if "COVERAGE_FILE" in os.environ
                            else []
                        ),
                        "-m",
                        "sphinx",
                        "-E",
                        "-q",
                        "--keep-going",
                        "-b",
                        "dummy",
                        "-j",
                        str(jobs),
                        str(src),
                        str(Path(d) / "out"),
                    ],
                    capture_output=True,
                    text=True,
                    check=False,
                )
                # a failed build, not a crash
                self.assertEqual(r.returncode, 1, r.stderr)
                self.assertNotIn("Traceback", r.stderr)
                self.assertIn("the build fails on the errors of a, b, c", r.stderr)
                for doc in ("a", "b"):
                    self.assertIn(f"{doc}.rst:9: ERROR: {doc} has a second", r.stderr)
                self.assertIn("c.rst:11: ERROR: another section of c has", r.stderr)


class Parallel(unittest.TestCase):
    def test_a_parallel_build(self):
        """A build that reads the documents in two processes, which merge what each
        read, gives the warnings and the items of a build in one process. A build that
        falls back to one process warns "doing serial read", which fails the test."""
        with tempfile.TemporaryDirectory() as d:
            out, stderr = _build(Path(d), "needs", jobs=2)
            doc = json.loads((out / "needs.json").read_text(encoding="utf-8"))

        def strip(warnings):
            # the path of the temporary copy of the fixture
            return sorted(re.sub(r"^/\S*?/src/", "", w) for w in warnings)

        self.assertEqual(strip(re.split(r"\n(?=\S)", stderr.strip())), strip(WARNINGS))

        # the items, and what the extensions add to needs.json, such as the prose of
        # each section
        def same(d):
            # without the times of the builds, and the path of the temporary copy of
            # the fixture, which system messages name
            text = re.sub(r"/[^\"]*?/src/", "/src/", json.dumps(d))
            return json.loads(
                text,
                object_hook=lambda o: {k: v for k, v in o.items() if k != "created"},
            )

        self.assertEqual(same(doc), same(NEEDS_JSON))


class ValidItems(unittest.TestCase):
    def test_no_warnings(self):
        # the Markdown build gives the warnings of writing a document, such as those of
        # a table of documents; swarm/network/README.rst has a second limits directive,
        # and its subsystem extends swarm, whose README has none: test_limits checks
        # those warnings swarm/README.rst lists the spec documents of swarm that mirror
        # none, and swarm has none: test_documents_mirroring_none checks that warning;
        # swarm's README renders the coverage of swarm, which has none:
        # test_hostreq_coverage checks that warning; README.rst states a limit outside
        # its marked introduction: test_unmarked_limit checks that warning
        def other(w):
            return (
                "one limits directive" not in w
                and "extends 'swarm'" not in w
                and "lists no document" not in w
                and "hostreq-coverage states nothing" not in w
                and "'expectation of the fixture holds only'" not in w
            )

        for doc in ("good.rst", "markdown.rst", "vocabulary.rst", "README.rst:"):
            with self.subTest(doc=doc):
                self.assertEqual([w for w in WARNINGS if doc in w and other(w)], [])
                self.assertEqual(
                    [w for w in MARKDOWN_WARNINGS if doc in w and other(w)], []
                )

    def test_no_warnings_about_the_fixture_itself(self):
        # only the checks warn about the broken documents
        for w in WARNINGS:
            with self.subTest(w=w[:80]):
                self.assertFalse(
                    "WARNING" in w and "[spec." not in w and "[needs." not in w, w
                )

    def test_no_schema_findings(self):
        valid = [i for i, n in NEEDS.items() if n["docname"] not in BROKEN_DOCS]
        self.assertGreater(len(valid), 10)
        for need_id in valid:
            with self.subTest(need_id=need_id):
                self.assertNotIn(need_id, FINDINGS)

    def test_no_errors_without_a_location(self):
        # a schema violation is reported without a file, by its item's ID; any other
        # error by its file and line
        for w in WARNINGS:
            with self.subTest(w=w[:80]):
                located = re.match(r"\S+\.rst:\d+: ERROR: ", w)
                self.assertFalse(
                    "ERROR" in w and not located and not any(i in w for i in FINDINGS),
                    w,
                )

    def test_the_errors_fail_the_build(self):
        # a needextend that changes a category, and two sections with one path of
        # titles, fail the build, which has still written its output
        self.assertEqual(STATUS, {"needs": 1, "markdown": 1})

    def test_needed_when_is_in_needs_json(self):
        """needs.json holds the settings that the build renders in *Needed when*, which
        make diff compares, so that it reports a change of the phrase of a setting."""
        cases = {
            "SWARM-HOST-TEST-WHEN": "The daemon option ``firewall-backend`` is ``iptables`` and the node is in "
            "a Swarm.",
            "NET-HOST-TEST-KERNEL": "Always.",
            "SWARM-HOST-TEST-CASE": "Always.",
        }
        for need_id, value in cases.items():
            with self.subTest(need_id=need_id):
                self.assertEqual(NEEDS[need_id].get("needed_when"), value)
        sys.path.insert(0, str(SPEC / "tools"))
        import needs_diff
        import needs_json

        base = json.loads(json.dumps(NEEDS_JSON))
        needs_json.needs_and_schema(base)[0]["SWARM-HOST-TEST-WHEN"]["needed_when"] = (
            "The node is in a Swarm."
        )
        result = needs_diff.compare(base, NEEDS_JSON, "base", "head", 0.6, [])
        self.assertIn("SWARM-HOST-TEST-WHEN", json.dumps(result))

    def test_category_is_computed(self):
        cases = {
            "NET-TEST-DEFECT": "defect",
            "NET-TEST-CONTRACT": "contract",
            "NET-TEST-PROVISIONAL": "provisional",
            "NET-TEST-DETECTOR": "detector",
            "REQ-NET-TEST-PROMISE": None,
            "PRIN-TEST-ROOT": None,
        }
        for need_id, category in cases.items():
            with self.subTest(need_id=need_id):
                self.assertEqual(NEEDS[need_id].get("category"), category)

    def test_vantage_field(self):
        need = NEEDS["NET-TEST-CONTRACT"]
        self.assertEqual(need["vantage"], ["underlay", "node", "ctr"])

    def test_needextend_selects_by_vantage(self):
        self.assertIn("NET-HOST-TEST-KERNEL", NEEDS["NET-TEST-CONTRACT"]["requires"])
        self.assertNotIn(
            "NET-HOST-TEST-KERNEL", NEEDS["NET-TEST-DETECTOR"].get("requires") or []
        )


class SchemaRules(unittest.TestCase):
    #: Each broken item, and the one rule that it breaks.
    CASES: ClassVar[dict] = {
        "NET-TEST-NOT-A-REQ": "req-id-start",
        "NET-TEST-NOT-A-RATIONALE": "rationale-id-start",
        "NET-TEST-NOT-A-PRINCIPLE": "principle-id-start",
        "REQ-NET-TEST-NOT-AN-EXPECTATION": "expectation-id-start",
        "NET-HOST-TEST-NOT-AN-EXPECTATION": "expectation-id-start",
        "NET-TEST-NOT-A-HOSTREQ": "hostreq-id-start",
        "NET-TEST-NOT-A-CEILING": "ceiling-id-start",
        "NET-TEST-NONE-AND-OS": "depends-on-none-alone",
        "NET-TEST-CLI-WITHOUT-CLI": "cli-form-of-api-expectation",
        "NET-TEST-CLI-OF-CLI": "cli-form-of-api-expectation",
        "NET-TEST-OS-LINUX-ON-WINDOWS": "os-linux-on-linux",
        "NET-TEST-OS-WINDOWS-ON-LINUX": "os-windows-on-windows",
        "REQ-NET-TEST-NO-SOURCE": "requirement-cites-a-source",
        "NET-TEST-REFINES-UNSTABLE": "refines-a-stable-promise",
        "NET-TEST-PROVISIONAL-ON-STABLE": "provisional-on-an-unstable-promise",
        "REQ-NET-TEST-UNSTABLE-UNUSED": "provisional-requirement-is-used",
        # broken.rst is not in LAX_DOCS, so the rules for linked specs fail it
        "NET-HOST-TEST-UNNEEDED": "host-requirement-is-needed-violation",
        "NET-TEST-SAYS-NOTHING": "detector-says-what-it-detects-violation",
        "NET-TEST-NARROWS-NOT-DEFECT": "narrows-is-a-defect-link-violation",
        "NET-TEST-CONCERNS-NOT-DEFECT": "concerns-is-a-defect-link-violation",
        # nor is a document in a subdirectory
        "NET-TEST-NESTED": "detector-says-what-it-detects-violation",
        "NET-CEIL-TEST-UNUSED": "links > schema > properties > within_back > minItems",
        "RAT-NET-TEST-UNUSED": "links > schema > properties > rationale_back > minItems",
        "NET-TEST-OBSERVED-NOTHING": "fields > schema > properties > observed_from > minLength",
        "NET-TEST-OWN-KCONFIG": "expectation-has-its-own-fields",
        # and for a string field and an integer field
        "NET-TEST-OWN-KIND": "expectation-has-its-own-fields",
        "NET-HOST-TEST-OWN-SECONDS": "hostreq-has-its-own-fields",
    }

    def test_each_rule_reports_its_item(self):
        for need_id, rule in self.CASES.items():
            with self.subTest(need_id=need_id):
                self.assertEqual(FINDINGS.get(need_id), {rule})

    def test_no_other_findings(self):
        self.assertEqual(set(FINDINGS) - set(self.CASES), set())


class Checks(unittest.TestCase):
    def assertWarns(self, *texts):
        for text in texts:
            with self.subTest(text=text):
                self.assertTrue(warnings_about(text), f"no warning contains {text!r}")

    def test_written_category(self):
        self.assertWarns(
            "NET-TEST-WRITTEN-CATEGORY: category is written",
            "REQ-NET-TEST-CATEGORY: category is written",
            # even as its links give it
            "NET-TEST-WRITTEN-MATCHING: category is written",
            # a needextend adds a violation after the category was computed
            "NET-TEST-EXTENDED-CATEGORY: a needextend makes the category 'contract' where its links make it 'defect'",
            # a needextend writes a category on a requirement
            "REQ-NET-TEST-UNREFINED: a needextend makes the category 'contract' where its links make it None",
        )
        self.assertEqual(NEEDS["NET-TEST-WRITTEN-CATEGORY"]["category"], "defect")
        self.assertIsNone(NEEDS["REQ-NET-TEST-CATEGORY"].get("category"))

    def test_requirement_is_covered(self):
        # neither refined nor violated
        self.assertWarns(
            "REQ-NET-TEST-UNREFINED: a requirement is refined by an expectation, or violated by a defect"
        )
        # violated by a defect only: covered, by authoring.rst's rule for a clause that
        # the daemon meets in no case
        self.assertEqual(warnings_about("REQ-NET-TEST-BROKEN-PROMISE"), [])
        self.assertEqual(
            NEEDS["REQ-NET-TEST-BROKEN-PROMISE"]["violates_back"], ["NET-TEST-DEFECT"]
        )

    def test_defect_placement(self):
        # a defect of broken.rst that narrows an expectation of good.rst
        self.assertWarns(
            "NET-TEST-SEMICOLON: a defect sits in the section that holds most of what it narrows"
        )
        # good.rst's defect sits next to the contract that it narrows
        self.assertEqual(warnings_about("NET-TEST-DEFECT: a defect sits"), [])
        # once, not once for each document
        self.assertEqual(len(warnings_about("NET-TEST-SEMICOLON: a defect sits")), 1)
        # in the right section, but a detector stands between it and what it narrows
        self.assertWarns(
            "NET-TEST-PLACED-APART: a defect sits next to what it narrows or concerns"
        )
        # a section of a mirror counts as the section with the same path of titles in
        # the mirrored document
        self.assertEqual(warnings_about("SWARM-TEST-MIRROR-PLACED: a defect sits"), [])
        self.assertWarns(
            "SWARM-TEST-MIRROR-MISPLACED: a defect sits in the section that holds most of what it "
            "narrows or concerns: Placement"
        )
        # a section is its path of titles: two subsections of one title under different
        # sections differ
        self.assertWarns(
            "NET-TEST-PLACED-TWIN: a defect sits in the section that holds most of what it narrows or "
            "concerns: Placement > Repeated title"
        )
        # so two sections of one document with one path of titles are one section
        self.assertWarns(
            "another section of network/broken has the path of titles "
            "Broken items › A section with two of one title › Twin"
        )
        self.assertEqual(
            len(warnings_about("another section of network/broken has the path")), 1
        )
        # a section of another document is named with its document
        self.assertWarns(
            "NET-TEST-PLACED-OTHER-DOC: a defect sits in the section that holds most of what it "
            "narrows or concerns: storage/novocab: Placement ["
        )
        # its target is in the mirror of its section, not under its heading, so it need
        # not sit next to it
        self.assertEqual(
            warnings_about("NET-TEST-PLACED-MIRROR-TARGET: a defect sits"), []
        )
        # a subsection is a section of its own, apart from the section that holds it
        self.assertWarns(
            "NET-TEST-STORAGE-SWARM: a defect sits in the section that holds most of what it narrows"
        )
        # the exact form of another spec's expectation is placed by review, not by the
        # build
        self.assertEqual(warnings_about("BR-TEST-PLACED-EXACT-FORM: a defect sits"), [])

    def test_needextend_section_title(self):
        self.assertWarns(
            "a needextend selects the section 'A retitled section', which holds no item",
            "a needextend selects the section 'A section in single quotes', which holds no item",
            # indented, and comparing with one title of sections
            "a needextend selects the section 'A nested section by index', which holds no item",
        )

    def test_needextend_docname(self):
        self.assertWarns(
            "a needextend selects the document 'network/no-such-spec', which does not exist",
            "a needextend selects the document 'network/brokn', which does not exist",
            "a needextend selects the document 'network/retitled', which does not exist",
        )
        # also a typo in a list that names an existing document, whose filter selects an
        # item
        self.assertEqual(len(warnings_about("selects the document 'network/brokn'")), 2)
        # a substring test is no document name
        self.assertEqual(warnings_about("selects the document 'swarm/'"), [])

    def test_needextend_selects_no_item(self):
        self.assertWarns(
            """a needextend selects no item: no item matches its filter: type == "expectation" and """
            """("linx" in platforms)""",
            # a document and a section that exist, but not together
            """a needextend selects no item: no item matches its filter: type == "expectation" and """
            """docname == "network/good" and "In a Swarm" in sections""",
            # a substring test, which the check of document names does not read
            """a needextend selects no item: no item matches its filter: type == "expectation" and """
            """docname == "network/broken" and "swarm/" in docname""",
        )
        # the check that names the cause reports these
        self.assertEqual(
            warnings_about(
                'no item matches its filter: type == "expectation" and docname == "network/retitled"'
            ),
            [],
        )
        self.assertEqual(
            warnings_about(
                """no item matches its filter: type == "expectation" and "A retitled"""
            ),
            [],
        )
        # Sphinx-Needs reports a filter that does not parse
        self.assertWarns(
            'Invalid filter \'type == "expectation" and (docname == "network/broken"\''
        )
        self.assertEqual(
            warnings_about(
                'no item matches its filter: type == "expectation" and (docname'
            ),
            [],
        )
        # and a filter that fails on an item: a name that no field has, or a method that
        # a value lacks
        self.assertWarns(
            "Filter 'type == \"expectation\" and nosuchname == 1' not valid",
            "Filter 'type == \"expectation\" and id.nosuchmethod()' not valid",
        )
        self.assertEqual(
            warnings_about(
                'no item matches its filter: type == "expectation" and nosuchname'
            ),
            [],
        )
        self.assertEqual(
            warnings_about(
                'no item matches its filter: type == "expectation" and id.nosuch'
            ),
            [],
        )

    def test_observed_from(self):
        self.assertWarns(
            "NET-TEST-OBSERVED-TWO: observed_from: 'node ctr' names two vantage points",
            "NET-TEST-OBSERVED-UNKNOWN: observed_from: 'api:manager' does not start with a vantage point",
            "NET-TEST-OBSERVED-EMPTY: observed_from: 'api,' has an empty vantage point",
            "NET-TEST-OBSERVED-ARROWS: observed_from: 'node → ctr → node' has more than one '→'",
            "NET-TEST-OBSERVED-WORDS: observed_from: 'underlay to node': words after a vantage point",
            "NET-TEST-VANTAGE-WRITTEN: vantage is computed from observed_from",
            "NET-TEST-EXTENDED-VANTAGE: vantage is computed from observed_from",
            "NET-TEST-EXTENDED-OBSERVED: a needextend changes observed_from",
            "REQ-NET-TEST-NO-SOURCE: vantage is computed from observed_from",
            "NET-TEST-NO-VOCABULARY: no vantage points are listed for the subsystem 'storage'",
        )

    def test_roles(self):
        self.assertWarns(
            ":dockerd-flag:`--default-address-pools`: dockerd defines no such flag",
            ":drvopt:`com.docker.network.bogus.driver`:",
            ":ipt-chain:`bridge`:",
            ":nft-chain:`bridge`:",
            ":repo-path:`/etc/passwd`:",
            ":repo-path:`../..`:",
            ":repo-path:`API/openapi.yaml`:",
            ":repo-path:`project/PACKAGERS.md#no-such-heading`: no heading of project/PACKAGERS.md has the anchor",
            ":repo-path:`api/openapi.yaml#paths`: an anchor names a heading of a Markdown file",
            ":api-op:`POST /networks/create trailing`:",
            ":api-op:`GET /networks/abc/bogus`:",
            ":dockerd-flag:`-X`:",
            ":kconfig:`NOT_A_KCONFIG`:",
            ":kconfig:`CONFIG_BRIDGE`: written with its CONFIG_ prefix",
            ":errno:`ENOTANERRNO`:",
            ":signal:`SIGNOPE`:",
            ":nft-table:`filter-FORWARD`:",
            ":drvopt:`com.docker.netwrok.brige.*`:",
            ":daemon-json:`userland-proxi`: the daemon's configuration has no such daemon.json key",
            ":daemon-json:`--icc`:",
            ":kconfig:`ONLY_ON_AN_EXPECTATION`: not in the kernel_options of any host requirement",
        )

    def test_roles_that_hold_pass(self):
        for text in (
            ":dockerd-flag:`--mtu`",
            ":drvopt:`com.docker.network.driver.mtu`",
            ":ipt-chain:`DOCKER-USER`",
            ":repo-path:`api/openapi.yaml`",
            ":repo-path:`integration/network/bridge/`",
            ":repo-path:`project/PACKAGERS.md#building-docker`",
            ":api-op:`POST /networks/create`",
            ":api-op:`GET /networks/{id}`",
            ":dockerd-flag:`--debug`",
            ":dockerd-flag:`-D`",
            ":kconfig:`BRIDGE`",
            ":kconfig:`CONFIG_`",
            ":errno:`EPERM`",
            ":errno:`ENOTCONN`",
            ":signal:`SIGTERM`",
            ":signal:`SIGSEGV`",
            ":nft-table:`docker-bridges`",
            ":nft-chain:`filter-FORWARD`",
            ":drvopt:`com.docker.network.bridge.*`",
            ":daemon-json:`userland-proxy`",
            ":daemon-json:`registry-mirrors`",
            ":ipt-chain:`DOCKER_OUTPUT`",
            ":nft-chain:`dns-dnat`",
            ":nft-table:`docker-lb-nat`",
        ):
            with self.subTest(text=text):
                self.assertEqual(warnings_about(text), [])

    def test_vocabulary(self):
        self.assertWarns(
            "vocabulary 'no_such_vocabulary': conf.py's spec_vocabularies has no such vocabulary",
            "vocabulary 'observed_from': it has no rows for 'storage'",
            "vocabulary 'categories': its rows do not differ by subsystem",
        )

    def test_when_of_another_subsystem(self):
        self.assertWarns(
            "NET-HOST-TEST-STORAGE-WHEN: when names 'swarm', which the subsystem 'storage' does not list"
        )
        self.assertEqual(warnings_about("NET-HOST-TEST-KERNEL: when"), [])
        # a subsystem does not take the settings of a subsystem that extends it
        self.assertWarns(
            "NET-HOST-TEST-SWARM-WHEN: when names 'swarm', which the subsystem 'network' does not list"
        )
        # a subsystem takes the settings of each subsystem that it extends
        self.assertEqual(warnings_about("SWARM-HOST-TEST-WHEN: when"), [])

    def test_tags_of_another_subsystem(self):
        self.assertWarns(
            "NET-HOST-TEST-STORAGE-WHEN: tags names 'macvlan', which the subsystem 'storage' does not "
            "list in hostreq_tags",
            # a subsystem does not take the tags of a subsystem that extends it
            "NET-HOST-TEST-SWARM-WHEN: tags names 'encrypted', which the subsystem 'network' does not "
            "list in hostreq_tags",
        )
        self.assertEqual(warnings_about("NET-HOST-TEST-KERNEL: tags"), [])
        # a subsystem takes the tags of each subsystem that it extends
        self.assertEqual(warnings_about("SWARM-HOST-TEST-WHEN: tags"), [])

    def test_unused_vocabulary_value(self):
        # no item of the fixture uses these values
        self.assertWarns(
            "conf.py: the vocabulary of when has the value 'nft-command', which no item uses",
            "conf.py: the vocabulary of kind has the value 'program', which no item uses",
            "conf.py: the vocabulary of source_kind has the value 'issue', which no item uses",
            "conf.py: the vocabulary of vantage has the value 'client', which no item uses",
            "conf.py: the subsystem 'network' lists 'client' in observed_from, which no item of the "
            "subsystem, or of a subsystem that extends it, uses",
            # only an expectation, SWARM-TEST-VANTAGES, has the tag swarm: an
            # expectation's tags are not host-requirement tags
            "conf.py: the vocabulary of tags has the value 'swarm', which no item uses",
            "conf.py: the subsystem 'swarm' lists 'swarm' in hostreq_tags, which no item of the "
            "subsystem, or of a subsystem that extends it, uses",
        )
        for field, value in (
            ("depends_on", "none"),
            ("platforms", "linux"),
            ("vantage", "api"),
            ("kind", "os"),
            ("source_kind", "docs"),
            ("when", "swarm"),
        ):
            with self.subTest(field=field, value=value):
                self.assertEqual(
                    warnings_about(
                        f"the vocabulary of {field} has the value {value!r}"
                    ),
                    [],
                )
        # an item of swarm/network uses these: ctr through the shared entry, the others
        # through extends
        for value, key in (
            ("task", "observed_from"),
            ("ctr", "observed_from"),
            ("api:mgr", "observed_from"),
            ("swarm", "when"),
            ("iptables-backend", "when"),
            ("macvlan", "hostreq_tags"),
            ("encrypted", "hostreq_tags"),
        ):
            with self.subTest(value=value, key=key):
                self.assertEqual(warnings_about(f"lists {value!r} in {key}"), [])

    def test_shared_vantage_points(self):
        """Every subsystem that SUBSYSTEMS lists has the vantage points of the shared
        entry, an item of any subsystem uses them, and a subsystem that lists one again
        is reported."""
        self.assertWarns(
            "conf.py: the subsystem 'network' lists 'api' in observed_from, which 'shared' lists for "
            "every subsystem: remove it from 'network'"
        )
        # good.rst's items of network use log, which only the shared entry lists
        self.assertEqual(warnings_about("lists 'log' in observed_from"), [])
        # a subsystem that SUBSYSTEMS does not list has none
        self.assertWarns(
            "NET-TEST-NO-VOCABULARY: no vantage points are listed for the subsystem 'storage'"
        )

    def test_readme_vocabularies(self):
        """A subsystem's README that does not render its rows of a vocabulary of
        spec_readme_vocabularies, or renders another subsystem's rows, is reported."""
        self.assertWarns(
            "conf.py: the subsystem 'swarm/network' has rows in the vocabulary 'behavior_settings', "
            "which its README, swarm/network/README, does not render",
            # the README of the shared settings is the root document
            "conf.py: the subsystem 'shared' has rows in the vocabulary 'behavior_settings', which its "
            "README, README, does not render",
        )
        self.assertEqual(len(warnings_about("which its README")), 2)

    def test_scope(self):
        # broken.rst's first scope holds two paragraphs, and its third is a second
        # scope. The warnings name the directive's line, counted from 1.
        lines = [
            i + 1
            for i, line in enumerate(
                (FIXTURE / "network" / "broken.rst")
                .read_text(encoding="utf-8")
                .splitlines()
            )
            if line.startswith(".. scope::")
        ]
        self.assertWarns(
            f"broken.rst:{lines[0]}: WARNING: a scope holds one paragraph",
            f"broken.rst:{lines[2]}: WARNING: a document has one scope",
        )
        # a document of a toctree that has a scope directive belongs in a table with
        # scopes
        self.assertTrue(
            [
                w
                for w in MARKDOWN_WARNINGS
                if "broken.rst" in w
                and "spec-documents with no-scope lists 'network/vocabulary', which has a scope directive"
                in w
            ],
            MARKDOWN_WARNINGS,
        )
        self.assertEqual(
            [
                w
                for w in MARKDOWN_WARNINGS
                if "spec-documents" in w and "broken.rst" not in w
            ],
            [],
        )

    def test_limits(self):
        # a marker in a section without a label, a limits directive outside a README, a
        # marker of a subsystem whose README lists no limits, a second limits directive
        # in one README, and a README whose subsystem extends a subsystem whose README
        # has no limits directive
        lines = [
            i + 1
            for i, line in enumerate(
                (FIXTURE / "network" / "broken.rst")
                .read_text(encoding="utf-8")
                .splitlines()
            )
            if line.startswith((".. limit::", ".. limits::"))
        ]
        second = [
            i + 1
            for i, line in enumerate(
                (FIXTURE / "swarm" / "network" / "README.rst")
                .read_text(encoding="utf-8")
                .splitlines()
            )
            if line.startswith(".. limits::")
        ][1]
        self.assertWarns(
            f"broken.rst:{lines[0]}: WARNING: a section that holds a limit directive has a label",
            f"broken.rst:{lines[1]}: WARNING: a limits directive is in a README",
            "novocab.rst:9: WARNING: a limit directive marks a section of the subsystem 'storage', whose "
            "README, storage/README, has no limits directive that lists it",
            f"swarm/network/README.rst:{second}: WARNING: a README has one limits directive",
            f"swarm/network/README.rst:{second}: WARNING: the subsystem 'swarm/network' extends 'swarm', "
            "whose README, swarm/README, has no limits directive: this limits directive refers to the "
            "section that holds that one",
        )
        self.assertEqual(
            len(warnings_about("[spec.limits]")), 5, warnings_about("[spec.limits]")
        )

    def test_unmarked_limit(self):
        # a paragraph with the wording of a limit in a section without a limit
        # directive, and a "not a limit" comment before a paragraph or a list without
        # that wording; the paragraph after a "not a limit" comment that has the wording
        # passes, as does the nested item of a list after one
        lines = (
            (FIXTURE / "network" / "broken.rst")
            .read_text(encoding="utf-8")
            .splitlines()
        )
        unmarked = (
            lines.index("An expectation of this section holds only on Linux nodes.") + 1
        )
        stale = lines.index("The daemon answers.", unmarked) + 1
        # a "not a limit" comment before a list covers the paragraphs of its items,
        # those of its nested lists included
        stale_list = lines.index("- The daemon answers in a second list.") + 1
        # a "not a limit" comment before anything else is stale too; the warning names
        # the line of the node after it
        stale_other = lines.index("A fixture definition") + 1
        # a marker with the flag introduction covers only the introduction of its
        # section: not the text after its first item, nor its subsections
        after_item = (
            lines.index("An expectation of this section holds only on a worker.") + 1
        )
        outside = (
            lines.index("An expectation of this subsection holds only on a manager.")
            + 1
        )
        # a marker in the introduction covers only the introduction; good.rst's
        # subsection of a marked section passes, as test_no_warnings checks
        lines = (
            (FIXTURE / "swarm" / "network" / "broken.rst")
            .read_text(encoding="utf-8")
            .splitlines()
        )
        uncovered = (
            lines.index(
                "This section is outside the marked introduction: an expectation of it holds only on a worker."
            )
            + 1
        )
        # README.rst has a limits directive, and its subsection outside the marked
        # introduction has the wording of a limit
        readme = (FIXTURE / "README.rst").read_text(encoding="utf-8").splitlines()
        rule = (
            readme.index(
                "An expectation of the fixture holds only where the fixture says so."
            )
            + 1
        )
        # the advice of a warning says what covers the paragraph where it is: after a
        # marked introduction of a section, a second marker does not
        covers = "is outside the text that a limit directive covers"
        self.assertWarns(
            f"network/broken.rst:{unmarked}: WARNING: a paragraph with the wording of a limit, "
            f"'expectation of this section holds only', {covers}: mark its section, or put a 'not a limit' "
            "comment",
            f"network/broken.rst:{after_item}: WARNING: a paragraph with the wording of a limit, "
            f"'expectation of this section holds only', {covers}: remove the flag introduction from the "
            "limit directive of its section, or move it into the introduction of that section or into a "
            "marked subsection, or put a 'not a limit' comment",
            f"network/broken.rst:{stale}: WARNING: a 'not a limit' comment precedes a paragraph without "
            "the wording of a limit",
            f"network/broken.rst:{stale_list}: WARNING: a 'not a limit' comment precedes a list without "
            "the wording of a limit",
            f"network/broken.rst:{stale_other}: WARNING: a 'not a limit' comment precedes neither a "
            "paragraph nor a bulleted or numbered list: put it right before the paragraph or list that it "
            "means",
            f"network/broken.rst:{outside}: WARNING: a paragraph with the wording of a limit, "
            f"'expectation of this subsection holds only', {covers}: mark its section",
            f"swarm/network/broken.rst:{uncovered}: WARNING: a paragraph with the wording of a limit, "
            f"'expectation of it holds only', {covers}: mark its section",
            f"/src/README.rst:{rule}: WARNING: a paragraph with the wording of a limit, "
            f"'expectation of the fixture holds only', {covers}: mark its section",
        )
        # network/templates/nested.rst, a document for authors, has the wording of a
        # limit: the build does not check the documents for authors
        self.assertEqual(
            [w for w in warnings_about("[spec.unmarked-limit]") if "nested.rst" in w],
            [],
        )
        self.assertEqual(
            len(warnings_about("[spec.unmarked-limit]")),
            8,
            warnings_about("[spec.unmarked-limit]"),
        )

    def test_scope_written_twice(self):
        self.assertWarns(
            "broken.rst:{}: WARNING: the scope of 'network/good' is written once, in its scope directive: "
            "this paragraph repeats 'the items that meet every rule with a'".format(
                next(
                    i + 1
                    for i, line in enumerate(
                        (FIXTURE / "network" / "broken.rst")
                        .read_text(encoding="utf-8")
                        .splitlines()
                    )
                    if line.startswith("A paragraph that repeats the scope")
                )
            )
        )
        # good.rst's own paragraphs, and the table of documents that shows its scope, do
        # not count
        self.assertEqual(
            len(warnings_about("is written once")), 1, warnings_about("is written once")
        )

    def test_mirror_sections(self):
        for title in (
            "A label that starts with the file name alone",
            "A section that network/broken.rst lacks",
        ):
            with self.subTest(title=title):
                self.assertWarns(
                    f"WARNING: the section {title!r} of a mirror has no section with the same path of "
                    f"titles in 'network/broken'"
                )
        # good.rst's sections match
        self.assertEqual(
            len(warnings_about("of a mirror has no section")),
            2,
            warnings_about("[spec.mirror]"),
        )

    def test_spec_document_without_scope(self):
        self.assertWarns(
            "ipvlan-networking.rst: WARNING: 'network/ipvlan-networking' is a spec document of the "
            "subsystem 'network', and has no scope directive",
            "container-dns.rst: WARNING: 'swarm/network/container-dns' is a spec document of the "
            "subsystem 'swarm/network', and has no scope directive",
        )
        # good.rst has a scope directive, and is no spec document
        self.assertEqual(warnings_about("'network/good' is a spec document"), [])

    def test_requirement_that_describes_the_node(self):
        # the expectations of the spec's documents, and of those that hostreqs_cover
        # names for its document (swarm/network/good) and for its ID
        # (network/templates/nested), that neither require nor pin it; the needextend
        # adds it to SWARM-TEST-MIRRORED-TARGET
        self.assertWarns(
            "broken.rst:{}: WARNING: SWARM-HOST-TEST-DESCRIBES-NODE: a host requirement whose *Needed "
            "when:* states no case describes the node, and every expectation of its platforms in "
            "swarm/network/container-dns, swarm/network/broken, swarm/network/good, "
            "network/templates/nested needs it: a needextend adds it to the requires of NET-TEST-NESTED, "
            "SWARM-TEST-ACTIVE-NODE, SWARM-TEST-ANY-NODE-ACTIVE, SWARM-TEST-ANY-NODE-MGR, "
            "SWARM-TEST-ANY-NODE-MGR-ACTIVE, SWARM-TEST-ANY-NODE-MGR-ONLY, "
            "SWARM-TEST-CONTRACT, SWARM-TEST-EVERY-NODE-ACTIVE, SWARM-TEST-MIRROR-MISPLACED, "
            "SWARM-TEST-MIRROR-PLACED and 1 more; one of those whose "
            "*Applies to* names a host without it pins it instead (authoring.rst, Link rules)".format(
                next(
                    i + 1
                    for i, line in enumerate(
                        (FIXTURE / "swarm" / "network" / "broken.rst")
                        .read_text(encoding="utf-8")
                        .splitlines()
                    )
                    if line.startswith(
                        ".. hostreq:: A host requirement that describes the node"
                    )
                )
            )
        )
        # the requirements of good.rst that describe the node are in documents of no
        # spec
        self.assertEqual(
            len(warnings_about("describes the node")),
            1,
            warnings_about("describes the node"),
        )

    def test_hostreq_coverage(self):
        # the README of network renders its subsystem's hostreqs_cover, with the
        # directive's content after it
        self.assertIn(
            "\nThe requirements of [A spec document without a scope](ipvlan-networking.md) also cover every "
            "document of the Swarm networking specs. The content follows.\n",
            GENERATED["network/README"],
        )
        # swarm has none
        self.assertWarns(
            "swarm/README.rst:{}: WARNING: hostreq-coverage states nothing".format(
                next(
                    i + 1
                    for i, text in enumerate(
                        (FIXTURE / "swarm" / "README.rst")
                        .read_text(encoding="utf-8")
                        .splitlines()
                    )
                    if text.startswith(".. hostreq-coverage::")
                )
            )
        )
        self.assertWarns(
            "SUBSYSTEMS['swarm/network']['hostreqs_cover'] names 'no-such-key', which is neither a spec "
            "document of the subsystem nor the ID of one of its host requirements",
            "SUBSYSTEMS['swarm/network']['hostreqs_cover'] names 'network/no-such', which is neither a "
            "subsystem nor a document",
            "SUBSYSTEMS['swarm/network']['hostreqs_cover'] names the subsystem 'swarm', which has no specs_phrase",
            "SUBSYSTEMS['swarm/network']['hostreqs_cover'] names the subsystem 'api', which stands for no spec "
            "document",
            "SUBSYSTEMS['swarm/network']['hostreqs_cover']['container-dns'] names no document or subsystem",
        )
        self.assertEqual(
            len(warnings_about("[spec.coverage]")), 9, warnings_about("[spec.coverage]")
        )

    def test_covered_by(self):
        # the host requirements whose documents hold the expectation's document; none
        # for a document of no spec
        self.assertEqual(
            NEEDS["SWARM-TEST-MIRRORED-TARGET"]["covered_by"],
            ["SWARM-HOST-TEST-DESCRIBES-NODE"],
        )
        self.assertEqual(NEEDS["NET-TEST-CONTRACT"]["covered_by"], [])
        # by hostreqs_cover, under the requirement's document and under its ID
        self.assertEqual(
            NEEDS["SWARM-TEST-VANTAGES"]["covered_by"],
            ["SWARM-HOST-TEST-DESCRIBES-NODE"],
        )
        self.assertEqual(
            NEEDS["NET-TEST-NESTED"]["covered_by"], ["SWARM-HOST-TEST-DESCRIBES-NODE"]
        )
        self.assertWarns(
            "NET-TEST-WRITTEN-COVERED-BY: covered_by is computed from SUBSYSTEMS' hostreqs_cover, never written",
            "NET-TEST-EXTENDED-COVERED-BY: covered_by is computed from SUBSYSTEMS' hostreqs_cover, never written",
            "WARNING: a needextend selects by 'SWARM-HOST-TEST-DESCRIBES-NODE' in covered_by and does not "
            "add SWARM-HOST-TEST-DESCRIBES-NODE with +requires",
        )
        # swarm/network/broken.rst's needextend leaves out the documents that
        # NET-HOST-TEST-KERNEL covers, and does not add it
        self.assertEqual(warnings_about("'NET-HOST-TEST-KERNEL' in covered_by"), [])

    def test_spec_document_that_does_not_exist(self):
        self.assertWarns(
            "SUBSYSTEMS names 'network/no-such-document' as a spec document of the subsystem 'network', "
            "and it is no document"
        )
        # the fixture's other spec documents exist
        self.assertEqual(
            len(warnings_about("and it is no document")),
            1,
            warnings_about("and it is no document"),
        )

    def test_label_of_another_document(self):
        self.assertWarns("the label 'not-broken-label' does not start with 'broken-'")
        # markdown.rst's label markdown-cells starts with its name
        self.assertEqual(warnings_about("markdown-cells"), [])
        # network/broken.rst has the file name of swarm/network/broken.rst, so the
        # labels of the latter start with its path
        self.assertWarns(
            "the label 'broken-not-swarm-network' does not start with 'swarm-network-broken-'"
        )
        # and those of swarm/network/good.rst do
        self.assertEqual(warnings_about("swarm-network-good-placement"), [])

    def test_doc_link_text(self):
        self.assertWarns(
            "the text of :doc:`README.md <../README>` names a generated Markdown file",
            "the text of :doc:`README.rst <../README>` is text of its own in a document for readers",
            "the text of :doc:`the fixture <../README>` is text of its own in a document for readers",
        )
        # markdown.rst links a document without text
        self.assertEqual(warnings_about("markdown.rst"), [])

    def test_ceiling_named_but_not_linked(self):
        self.assertWarns(
            "NET-TEST-CEILING-UNLINKED: names the ceiling NET-CEIL-TEST but does not link it"
        )

    def test_defect_affects_nothing(self):
        self.assertWarns(
            "NET-TEST-DEFECT-AFFECTS-NOTHING: a defect narrows or concerns an expectation, or is pinned by one"
        )

    def test_links_form_a_cycle(self):
        self.assertWarns("links form a cycle among NET-TEST-CYCLE, RAT-NET-TEST-CYCLE")

    def test_a_reserved_id(self):
        self.assertWarns(
            "NET-TEST-RESERVED: the word TEST in this place of an ID is reserved"
        )

    def test_an_item_that_links_to_itself(self):
        self.assertWarns("NET-TEST-SELF-LINK: pins names the item itself")

    def test_host_requirement_of_another_platform(self):
        self.assertWarns(
            "NET-TEST-WRONG-PLATFORM: needs NET-HOST-TEST-KERNEL, a host requirement of none of its platforms"
        )

    def test_retired_ids_hold_only_ids(self):
        with (
            tempfile.TemporaryDirectory() as d,
            self.assertRaisesRegex(
                RuntimeError, "'NET-TEST-RETIRED \\(in 29.0\\)' is not an ID"
            ),
        ):
            _build(Path(d), "needs", retired_ids="NET-TEST-RETIRED (in 29.0)\n")

    def test_wrapped_observed_from(self):
        self.assertEqual(warnings_about("NET-TEST-OBSERVED-WRAPPED"), [])
        self.assertEqual(
            NEEDS["NET-TEST-OBSERVED-WRAPPED"]["vantage"], ["underlay", "node", "ctr"]
        )

    def test_every_node_from_some_nodes(self):
        """An expectation whose Applies to paragraph says "any node" or "every node", in
        any case and over a line break, and whose every vantage point observes only some
        nodes."""
        self.assertWarns(
            "SWARM-TEST-ANY-NODE-ACTIVE: its Applies to paragraph says 'any node', and the vantage "
            "points of its observed_from, api:active, together observe no paused manager, drained manager, "
            "paused worker or drained worker",
            "SWARM-TEST-EVERY-NODE-ACTIVE: its Applies to paragraph says 'Every node'",
            "SWARM-TEST-ANY-NODE-MGR-ONLY: its Applies to paragraph says 'any node', and the vantage "
            "points of its observed_from, api:mgr, together observe no active worker, paused worker or "
            "drained worker",
            "SWARM-TEST-ANY-NODE-MGR-ACTIVE: its Applies to paragraph says 'any node', and the vantage "
            "points of its observed_from, api:mgr, api:active, together observe no paused worker or "
            "drained worker",
        )
        # good.rst's items: one has vantage points that together observe each node, and
        # one names an active node
        self.assertEqual(len(warnings_about("its Applies to paragraph says")), 4)

    def test_every_node_allowed_unknown(self):
        """An ID of spec_every_node_allowed that no item has, and one that names a host
        requirement."""
        self.assertWarns(
            "conf.py: spec_every_node_allowed names 'SWARM-TEST-NO-SUCH-ITEM', which no expectation has: remove it",
            "conf.py: spec_every_node_allowed names 'SWARM-HOST-TEST-DESCRIBES-NODE', which no expectation "
            "has: remove it",
        )
        self.assertEqual(len(warnings_about("spec_every_node_allowed names")), 2)

    def test_every_node_allowed_unbroken(self):
        """An expectation of spec_every_node_allowed that does not break the rule."""
        self.assertWarns(
            "SWARM-TEST-MIRRORED-TARGET: it no longer breaks the rule of an Applies to paragraph "
            "that names each node: remove it from spec_every_node_allowed in conf.py"
        )

    def test_kernel_option_prefix(self):
        self.assertWarns(
            "NET-HOST-TEST-UNNEEDED: kernel option CONFIG_BRIDGE is written with its CONFIG_ prefix"
        )

    def test_needed_when_paragraph(self):
        self.assertWarns(
            "NET-HOST-TEST-OWN-SECONDS: the body has 2 paragraphs that start with *Needed when:*",
            "NET-HOST-TEST-UNNEEDED: the body has no paragraph that starts with *Needed when:*",
            # a case that does not start with the lead, without when and with it
            "NET-HOST-TEST-OWN-SECONDS: the case of a host requirement starts with 'An expectation links it when'",
            "NET-HOST-TEST-SWARM-WHEN: the case of a host requirement starts with 'An expectation links it when'",
            # text about a host without the facility in the place of a case
            "NET-TEST-NOT-A-HOSTREQ: the *Needed when:* paragraph starts with 'Without the facility'",
            # a case that repeats the phrase of a setting of its own when, which then
            # shows twice
            "NET-HOST-TEST-SWARM-WHEN: the case repeats 'The node is in a Swarm', the setting swarm of when",
            # needed_when is computed, as category is
            "NET-TEST-WRITTEN-NEEDED-WHEN: needed_when is written",
            "NET-HOST-TEST-WRITTEN-NEEDED-WHEN: needed_when is written",
            # and a needextend that writes it on a host requirement
            "NET-HOST-TEST-EXTENDED-NEEDED-WHEN: needed_when is written",
            # and a needextend that changes when, after the build rendered it
            "NET-HOST-TEST-EXTENDED-WHEN: a needextend changes when",
            # and one that replaces it with another of the same length
            "NET-HOST-TEST-REPLACED-WHEN: a needextend changes when",
        )
        # text about a host without the facility gets that warning only, not the one
        # about the lead
        self.assertEqual(
            warnings_about("NET-TEST-NOT-A-HOSTREQ: the case of a host requirement"), []
        )
        self.assertEqual(
            [
                w
                for w in WARNINGS
                if "[spec.needed-when]" in w and "broken.rst" not in w
            ],
            [],
        )

    def test_one_warning_each(self):
        for text in (
            "NET-TEST-VANTAGE-WRITTEN: vantage",
            "REQ-NET-TEST-NO-SOURCE: vantage",
            "REQ-NET-TEST-CATEGORY: vantage",
            "NET-TEST-NO-VOCABULARY: no vantage points",
        ):
            with self.subTest(text=text):
                self.assertEqual(len(warnings_about(text)), 1)

    def test_semicolon(self):
        self.assertWarns(
            "NET-TEST-SEMICOLON: semicolon in the title",
            "NET-TEST-SEMICOLON: semicolon in prose: 'The body joins two clauses; with a semicolon.",
        )
        self.assertEqual(len(warnings_about("semicolon in prose")), 1)

    def test_positional_reference(self):
        self.assertWarns(
            "NET-TEST-POSITIONAL: names a position of other text: 'previous sentence'",
            # in the title, but not the quoted example there
            "NET-TEST-POSITIONAL: names a position of other text: 'list below'",
            "names a position of other text: 'table below'",
            "names a position of other text: 'following section'",
            "names a position of other text: 'next table'",
            # in a nested item, under its own ID only
            "RAT-NET-TEST-POSITIONAL-INNER: names a position of other text: 'following item'",
        )
        # not the quoted examples, the code, or the outer item of the nested one
        self.assertEqual(len(warnings_about("names a position of other text")), 6)

    def test_introduction_of_references(self):
        """An introduction whose every sentence starts with a reference, whether a
        subsection or an item ends it, but not one that says what its section covers
        first, one that goes on with a sentence of its own after a reference, or one
        that also holds a list."""
        self.assertWarns(
            "the introduction of 'A pointing introduction' only refers to other text",
            "the introduction of 'A pointing introduction before an item' only refers to other text",
        )
        self.assertEqual(len(warnings_about("only refers to other text")), 2)

    def test_opens_with_state(self):
        self.assertWarns(
            "NET-TEST-OPENS-WITH-STATE: the statement opens with a starting state",
            "NET-TEST-OPENS-WITH-EMPHASIS: the statement opens with a starting state",
        )
        self.assertEqual(len(warnings_about("opens with a starting state")), 2)

    def test_defined_terms(self):
        """Each rule of defined terms warns about the fixture's term that breaks it, and
        about nothing that network/good.rst and network/README.rst use as the rules
        allow."""
        terms = warnings_about("[spec.term]")
        expected = [
            (
                "broken.rst",
                "the term 'fixture flow' is defined again: network/README.rst defines it",
            ),
            (
                "novocab.rst",
                "uses the term 'fixture flow', which network/README.rst defines, in a document whose subsystem is not 'network'",
            ),
            (
                "broken.rst",
                "NET-TEST-TERMS-BROKEN: uses the term 'fixture author word', which network/templates/nested.rst, a document for authors, defines",
            ),
            ("broken.rst", "the term 'fixture item word' is defined in an item"),
            (
                "broken.rst",
                "the term 'fixture late word' is defined after a subsection or an item of its section",
            ),
            (
                "broken.rst",
                "the term 'fixture dead word' is defined, but no document uses it",
            ),
            ("broken.rst", "a text block holds an odd number of double quotes"),
            (
                "broken.rst",
                "uses the term 'fixture section word' outside the scope of the introduction of 'Defined terms' in network/broken.rst, which defines it",
            ),
            (
                "broken.rst",
                "the term 'fixture lane' is defined in the introduction of 'Another section' in network/broken.rst, but the narrowest place whose scope covers every use of the term is the introduction of 'Another section > A subsection' in network/broken.rst",
            ),
            (
                "",
                "spec_term_allowed allows 'fixture reach' in network/markdown, which does not use it",
            ),
            (
                "",
                "spec_term_allowed allows 'fixture lane' in storage/novocab without a reason",
            ),
            (
                "",
                "spec_term_allowed lists 'no such fixture term', which no :dfn: marks",
            ),
            (
                "",
                "spec_model_terms lists 'fixture reach' for network/README without a reason",
            ),
            (
                "",
                "spec_model_terms lists 'fixture flow' for swarm/network/README, which does not define it",
            ),
            (
                "",
                "spec_term_wider lists 'fixture flow', which network/README.rst defines, the narrowest place",
            ),
            ("", "spec_term_wider lists 'no such fixture term', which no :dfn: marks"),
            ("", "spec_term_wider lists 'fixture section word' without a reason"),
        ]
        for where, text in expected:
            with self.subTest(text=text):
                found = [w for w in terms if text in w and where in w]
                self.assertEqual(len(found), 1, terms)
        self.assertEqual(len(terms), len(expected), terms)
        for w in terms:
            with self.subTest(w=w[:80]):
                self.assertNotIn("good.rst", w)
                self.assertNotIn("fixture model word", w)
                self.assertNotIn("fixture wide word", w)
                self.assertNotIn("fixture later word", w)
                self.assertNotIn("fixture model state", w)

    def test_retired_phrase(self):
        """A retired phrase, in any case, over a line break and with markup: one warning
        per document, at the line where the first use starts, and none for a phrase that
        the document is allowed. And one in the text of conf.py, at the line where the
        string that uses it starts, but not in spec_retired_phrases, which comes before
        it."""
        self.assertWarns(
            "broken.rst:732: WARNING: retired phrase 'A retired fixture phrase': use 'a fixture term' (the fixture)"
        )
        self.assertEqual(
            [
                re.search(r"conf\.py:(\d+): WARNING", w).group(1)
                for w in warnings_about("retired phrase")
                if re.search(r"conf\.py:\d+: WARNING", w)
            ],
            [str(CONF_RETIRED_LINE)],
        )
        self.assertEqual(len(warnings_about("retired phrase")), 2)

    def test_unused_retired_phrase_allow(self):
        self.assertWarns(
            "conf.py: spec_retired_phrases allows 'A retired fixture phrase' in storage/novocab.rst, "
            "which does not use it"
        )
        self.assertEqual(len(warnings_about("spec_retired_phrases allows")), 1)

    def test_retired_id(self):
        retired = warnings_about("retired-id")
        self.assertEqual(len(retired), 1)
        self.assertIn("NET-TEST-RETIRED", retired[0])
        self.assertNotIn("# An indented comment", retired[0])

    def test_raw_content_and_schemes(self):
        self.assertWarns(
            "broken.rst:",
            "raw content is not allowed: the HTML output would carry it as it is",
            "only https links are allowed: the HTML output would carry the link to 'javascript:alert(1)' as it is",
        )
        self.assertEqual(len(warnings_about("raw content is not allowed")), 1)
        self.assertEqual(len(warnings_about("only https links are allowed")), 1)


class Markdown(unittest.TestCase):
    def test_angle_brackets_are_escaped(self):
        self.assertIn("named eth\\<N> in text", MARKDOWN)
        self.assertIn("## The interface eth\\<N> in a title", MARKDOWN)
        self.assertIn(
            "**Rationale RAT-NET-TEST-OUTER**: An interface is named eth\\<N>", MARKDOWN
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
        # a :repo-path: link, from the directory of the generated file
        self.assertIn(
            "[packagers' notes](../../../../../project/PACKAGERS.md#building-docker)",
            MARKDOWN,
        )
        self.assertIn(
            "](broken.md#NET-TEST-NARROWS-NOT-DEFECT)", GENERATED["network/good"]
        )

    def test_table_cells_are_one_line(self):
        self.assertIn("Either one or the other", MARKDOWN)

    def test_contents_link_the_label(self):
        # the title's id, markdown-cells-and-anchors, starts like a label of the
        # document
        self.assertIn("(markdown.md#markdown-cells)", GENERATED["network/README"])

    def test_needextend_anchor_has_no_slash(self):
        good = GENERATED["network/good"]
        self.assertIn("needextend-network-good", good)
        self.assertNotIn("needextend-network/", good)

    def test_item_lines(self):
        good = GENERATED["network/good"]
        for line in (
            # the heading names the type by its title in conf.py, and an expectation's
            # category
            "**Expectation (contract) NET-TEST-CONTRACT**: Traffic from the underlay reaches the node or a container",
            "**Convergence ceiling NET-CEIL-TEST**: The fixture converges in time",
            "*End of convergence ceiling NET-CEIL-TEST*",
            # the fields, in conf.py's order
            "*Observed from:* underlay → node or ctr (on the same node) · *Depends on:* os-linux · *Platforms:* linux",
            "*Platforms:* linux · *Kind:* os · *Kernel options:* `BRIDGE`",
            "*Source kind:* docs · *Source:* The fixture",
            # outgoing and incoming links, and a titled back link
            "*Refines:* [REQ-NET-TEST-PROMISE](#REQ-NET-TEST-PROMISE) · *Exact form:* ",
            "*Within:* [NET-CEIL-TEST](#NET-CEIL-TEST) · *Does not cover:* ",
            "The daemon breaks its promise ([NET-TEST-DEFECT](#NET-TEST-DEFECT))",
            "*Bounds:* [NET-TEST-CONTRACT](#NET-TEST-CONTRACT)",
        ):
            with self.subTest(line=line):
                self.assertIn(line, good)

    def test_needed_when_renders_the_settings(self):
        # the phrases of when, in the order of conf.py's WHEN, then the case of the
        # body; the fixture separates its when with ";", which Sphinx-Needs accepts as
        # well as ","
        self.assertIn(
            "\n\n*Facility:* A facility of the fixture\n\n*Needed when:* The daemon option `firewall-backend` "
            "is `iptables` and the node is in a Swarm. An expectation links it when a case of the "
            "expectation has a task on an overlay network. Without the facility, the task does not "
            "start.\n",
            GENERATED["swarm/network/good"],
        )
        # without when, with a case: "Always.", then the case
        self.assertIn(
            "\n\n*Needed when:* Always. An expectation links it when a case of the expectation has a task "
            "on an overlay network.\n\n*End of host requirement "
            "SWARM-HOST-TEST-CASE*",
            GENERATED["swarm/network/good"],
        )
        # with when, without a case: the settings alone
        self.assertIn(
            "\n\n*Needed when:* The node is in a Swarm.\n\nWithout the facility, the task does not start.\n",
            GENERATED["swarm/network/good"],
        )
        # without when and without a case
        good = GENERATED["network/good"]
        start = good.index("**Host requirement NET-HOST-TEST-KERNEL**")
        self.assertIn(
            "\n\n*Needed when:* Always.\n\n*End of host requirement NET-HOST-TEST-KERNEL*",
            good[start:],
        )

    def test_item_lines_show_every_written_field_and_link(self):
        """Each field and link type of conf.py that an author writes has a label in the
        Markdown."""
        sys.path.insert(0, str(SPEC / "src" / "ext"))
        from types import SimpleNamespace

        import md_needs

        conf = runpy.run_path(str(SPEC / "src" / "conf.py"))
        config = SimpleNamespace(
            needs_fields=conf["needs_fields"],
            needs_types=conf["needs_types"],
            spec_computed_fields=conf["spec_computed_fields"],
        )
        fields = {f for f, _ in md_needs.item_fields(config)}
        self.assertEqual(
            fields,
            {
                "observed_from",
                "depends_on",
                "platforms",
                "key",
                "when",
                "kind",
                "kernel_options",
                "seconds",
                "source_kind",
                "source",
                "tags",
            },
        )
        links = {f: (out, inc) for f, out, inc in md_needs.item_links(config)}
        self.assertEqual(links["narrows"], ("Narrows", "Does not cover"))
        self.assertEqual(links["cli_for"], ("CLI form of", "CLI form"))
        self.assertNotIn("affects", links)
        self.assertEqual(
            set(links),
            {
                link
                for t in conf["needs_types"]
                for link, spec in t.get("links", {}).items()
                if "derive" not in spec
            },
        )

    def test_scope(self):
        good = GENERATED["network/good"]
        self.assertIn(
            "\nScope: the items that meet every rule, with a link to [Markdown rendering](markdown.md).\n\n"
            "This document is not yet complete.\n",
            good,
        )
        readme = GENERATED["network/README"]
        # each document by its title, and its scope from its own scope directive, with
        # links resolved
        self.assertRegex(
            readme,
            r"\| \[Valid items\]\(good.md\) +\| The items that meet every rule, with a link to "
            r"\[Markdown rendering\]\(markdown.md\). Not yet complete. +\|",
        )
        self.assertRegex(
            readme, r"\| \[Broken items\]\(broken.md\) +\| The broken items. +\|"
        )
        self.assertRegex(
            readme,
            r"\| \[Vocabularies\]\(vocabulary.md\) +\| The tables of conf.py's vocabularies. +\|",
        )

    def test_limits(self):
        # the README's own section first, then the other documents, a marked
        # introduction of a document and of a section included; good.rst's section that
        # states a limit also marks its introduction, and the marker of the whole
        # section covers that marker
        self.assertIn(
            "\n[Nodes](#network-readme-nodes), the introduction of [Valid items](good.md), [A section that "
            "states a limit](good.md#good-a-section-that-states-a-limit) in [Valid items](good.md) and the "
            "introduction of [A marked introduction](broken.md#broken-a-marked-introduction) in [Broken "
            "items](broken.md) give further limits.",
            GENERATED["network/README"],
        )
        self.assertNotIn("limit::", GENERATED["network/good"])

    def test_limits_of_the_shared_readme(self):
        # README.rst renders its own list: a marked introduction of a section, and the
        # section that holds its section of limits as the rest of that section
        self.assertIn(
            "\nThe introduction of [Rules](#readme-rules) and the rest of [Scope](#readme-scope) "
            "give further limits.\n",
            GENERATED["README"],
        )
        self.assertNotIn("limit::", GENERATED["README"])

    def test_limits_of_extended_readmes(self):
        # the README of a subsystem that extends network refers to network's section of
        # limits, and network's README refers back; swarm's README has no limits
        # directive, so nothing refers to it
        self.assertIn(
            "\nThe introduction of [Broken items in a subsystem that extends others](broken.md) gives "
            "further limits. The limits of [Limits](../../network/README.md#network-readme-limits) in "
            "[Networking](../../network/README.md) also hold.\n",
            GENERATED["swarm/network/README"],
        )
        self.assertIn(
            " give further limits. The limits of [Limits](../swarm/network/README.md#swarm-network-readme-limits) "
            "in [Networking in a Swarm](../swarm/network/README.md) also hold where the conventions of that "
            "README hold.\n",
            GENERATED["network/README"],
        )

    def test_documents_mirroring_none(self):
        # of the spec documents of swarm/network, broken mirrors network/broken, and
        # container-dns mirrors none; the label before the list is the target of a
        # reference
        self.assertIn(
            '\n<a id="swarm-network-readme-documents-that-mirror-none"></a>\n'
            "* [A nested spec document without a scope](container-dns.md)\n\n",
            GENERATED["swarm/network/README"],
        )
        # swarm has no spec documents
        line = next(
            i + 1
            for i, text in enumerate(
                (FIXTURE / "swarm" / "README.rst")
                .read_text(encoding="utf-8")
                .splitlines()
            )
            if text.startswith(".. documents-mirroring-none::")
        )
        self.assertEqual(
            len(
                warnings_about(
                    f"swarm/README.rst:{line}: WARNING: documents-mirroring-none lists no document"
                )
            ),
            1,
            WARNINGS,
        )

    def test_documents_without_scopes(self):
        self.assertIn(
            "\n* [Networking](network/README.md)\n* [Swarm](swarm/README.md)\n",
            GENERATED["README"],
        )

    def test_vocabulary_tables(self):
        vocabulary = GENERATED["network/vocabulary"]
        self.assertIn("| Category", vocabulary)
        self.assertIn("| `defect`", vocabulary)
        self.assertIn("| `api:mgr`", vocabulary)

    def test_html_is_kept(self):
        # the header follows Go's convention for generated files: "Code generated ... DO
        # NOT EDIT."
        first = MARKDOWN.split("\n", 1)[0]
        self.assertEqual(
            first,
            '<!-- Code generated from tests/fixture/network/markdown.rst by "make golden". DO NOT EDIT. -->',
        )
        self.assertIn('<a id="RAT-NET-TEST-OUTER"></a>', MARKDOWN)

    def test_table_cell_pipes_are_escaped(self):
        row = next(line for line in MARKDOWN.splitlines() if "Either" in line)
        self.assertEqual(row.count("|") - row.count("\\|"), 3, row)

    def test_item_ends_before_the_prose_that_follows(self):
        # the closing line of each item comes after its body and before the section's
        # next paragraph
        outer = MARKDOWN.index("**Rationale RAT-NET-TEST-OUTER**")
        inner_end = MARKDOWN.index("*End of rationale RAT-NET-TEST-INNER*")
        outer_end = MARKDOWN.index("*End of rationale RAT-NET-TEST-OUTER*")
        prose = MARKDOWN.index("A role in code:")
        self.assertLess(outer, MARKDOWN.index("The outer rationale holds another."))
        self.assertLess(MARKDOWN.index("The inner rationale."), inner_end)
        self.assertLess(inner_end, outer_end)
        self.assertLess(outer_end, prose)

    def test_nested_need_is_rendered(self):
        self.assertIn("**Rationale RAT-NET-TEST-INNER**", MARKDOWN)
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
