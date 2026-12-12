"""Tests of tools/needs_json.py: the settings of conf.py that the tools read."""

import ast
import runpy
import sys
import tempfile
import unittest
from pathlib import Path

TOOLS = Path(__file__).resolve().parents[1] / "tools"
sys.path.insert(0, str(TOOLS))
import needs_json


def tool_reads(tools=TOOLS):
    """The settings of conf.py that the tools read: the names that each
    needs_json.conf_links and needs_json.conf_value call of tools/*.py passes, as a
    string or as a string constant of its module. A name that is neither fails, and so
    does an import of needs_json other than "import needs_json", a use of the module
    other than through an attribute, and a use of conf_links or conf_value other than a
    call, so that no read escapes the tests below."""
    reads = {"conf_links": set(), "conf_value": set()}
    for path in sorted(tools.glob("*.py")):
        if path.name == "needs_json.py":
            continue
        tree = ast.parse(path.read_text(encoding="utf-8"))
        for node in ast.walk(tree):
            if (isinstance(node, ast.ImportFrom) and node.module == "needs_json") or (
                isinstance(node, ast.Import)
                and any(a.name == "needs_json" and a.asname for a in node.names)
            ):
                raise AssertionError(
                    f'{path.name}:{node.lineno}: the test finds only calls through "import needs_json"'
                )
        calls = {id(n.func) for n in ast.walk(tree) if isinstance(n, ast.Call)}
        attrs = {id(n.value) for n in ast.walk(tree) if isinstance(n, ast.Attribute)}
        for node in ast.walk(tree):
            if (
                isinstance(node, ast.Name)
                and node.id == "needs_json"
                and id(node) not in attrs
            ) or (
                isinstance(node, ast.Attribute)
                and isinstance(node.value, ast.Name)
                and node.value.id == "needs_json"
                and node.attr in reads
                and id(node) not in calls
            ):
                raise AssertionError(
                    f'{path.name}:{node.lineno}: the test finds only calls through "import needs_json"'
                )
        consts = {
            t.id: node.value.value
            for node in tree.body
            if isinstance(node, ast.Assign)
            and isinstance(node.value, ast.Constant)
            and isinstance(node.value.value, str)
            for t in node.targets
            if isinstance(t, ast.Name)
        }
        for node in ast.walk(tree):
            if not (
                isinstance(node, ast.Call)
                and isinstance(node.func, ast.Attribute)
                and isinstance(node.func.value, ast.Name)
                and node.func.value.id == "needs_json"
                and node.func.attr in reads
            ):
                continue
            arg = node.args[0]
            if isinstance(arg, ast.Constant) and isinstance(arg.value, str):
                reads[node.func.attr].add(arg.value)
            elif isinstance(arg, ast.Name) and arg.id in consts:
                reads[node.func.attr].add(consts[arg.id])
            else:
                raise AssertionError(
                    f"{path.name}:{node.lineno}: the test cannot tell which setting this reads"
                )
    return sorted(reads["conf_links"]), sorted(reads["conf_value"])


# The link settings, and the other settings, of conf.py that a tool reads.
TOOL_LINKS, TOOL_SETTINGS = tool_reads()


class ConfValue(unittest.TestCase):
    def conf(self, text):
        with tempfile.NamedTemporaryFile("w", suffix=".py", delete=False) as f:
            f.write(text)
        self.addCleanup(Path(f.name).unlink)
        return f.name

    def test_literal(self):
        path = self.conf(
            'import os\nX: list = ["a", "b"]\nY = {"k": ("v",)}\nX = ["c"]\n'
        )
        self.assertEqual(needs_json.conf_value("X", path), ["c"])
        self.assertEqual(needs_json.conf_value("Y", path), {"k": ("v",)})
        self.assertEqual(needs_json.conf_links("X", path), ("c",))

    def test_missing(self):
        path = self.conf("def f():\n    X = 1\n")
        with self.assertRaisesRegex(needs_json.ConfError, "does not set X"):
            needs_json.conf_value("X", path)

    def test_not_a_literal(self):
        path = self.conf('A = ["a"]\nX = [*A, "b"]\n')
        with self.assertRaisesRegex(needs_json.ConfError, ":2: X must be a literal"):
            needs_json.conf_value("X", path)

    def test_not_a_list_of_names(self):
        for text in ('X = "a"\n', "X = [1]\n"):
            with (
                self.subTest(text=text),
                self.assertRaisesRegex(needs_json.ConfError, "list of link type names"),
            ):
                needs_json.conf_links("X", self.conf(text))


class SpecsConf(unittest.TestCase):
    def test_tool_links_are_link_types_of_an_expectation(self):
        """Each link that the specs' conf.py lists for a tool is a link type of an
        expectation, and the value that the tool parses is the one that Sphinx runs."""
        conf = runpy.run_path(str(needs_json.CONF))
        [expectation] = [
            t for t in conf["needs_types"] if t["directive"] == "expectation"
        ]
        for name in TOOL_LINKS:
            with self.subTest(name=name):
                links = needs_json.conf_links(name)
                self.assertEqual(list(links), list(conf[name]))
                self.assertLessEqual(set(links), set(expectation["links"]))

    def test_tools_read_settings(self):
        # the walk of tools/*.py finds the calls
        self.assertIn("READ_AGAINST_LINKS", TOOL_LINKS)
        self.assertIn("SUBSYSTEMS", TOOL_SETTINGS)

    def test_other_imports_fail(self):
        for text in (
            "from needs_json import conf_value\n",
            "import needs_json as nj\n",
            "import needs_json\nread = needs_json.conf_value\n",
            'import needs_json\ngetattr(needs_json, "conf_links")("X")\n',
            "import needs_json\nnj = needs_json\n",
        ):
            with self.subTest(text=text), tempfile.TemporaryDirectory() as d:
                Path(d, "tool.py").write_text(text, encoding="utf-8")
                with self.assertRaisesRegex(
                    AssertionError, 'tool.py:[12]: .*"import needs_json"'
                ):
                    tool_reads(Path(d))

    def test_tool_settings_are_what_sphinx_runs(self):
        """The value that a tool parses for each setting that it reads is the one that
        Sphinx runs, so that conf.py does not change a setting after it assigns the
        literal."""
        conf = runpy.run_path(str(needs_json.CONF))
        for name in TOOL_SETTINGS:
            with self.subTest(name=name):
                self.assertEqual(needs_json.conf_value(name), conf[name])


if __name__ == "__main__":
    unittest.main()
