"""Read the needs.json that the needs builder writes, and the settings of conf.py that
the tools use."""

import ast
import json
from pathlib import Path

#: The conf.py of the specs.
CONF = Path(__file__).resolve().parents[1] / "src" / "conf.py"


def current(doc):
    """The current version of the parsed needs.json doc: a dict with "needs", the items
    by ID, and "needs_schema"."""
    return doc["versions"][doc["current_version"]]


def load(path):
    """The items of the needs.json at path, by ID."""
    with open(path, encoding="utf-8") as f:
        return current(json.load(f))["needs"]


class ConfError(Exception):
    pass


def conf_value(name, path=CONF):
    """The value that conf.py at path assigns to name at its top level.

    conf.py is parsed, not run, so that a tool runs without Sphinx: the value must be a
    literal."""
    path = Path(path)
    tree = ast.parse(path.read_text(encoding="utf-8"), str(path))
    # the last assignment is the one that holds
    found = None
    for node in tree.body:
        if isinstance(node, ast.Assign):
            targets = node.targets
        elif isinstance(node, ast.AnnAssign) and node.value is not None:
            targets = [node.target]
        else:
            continue
        if any(isinstance(t, ast.Name) and t.id == name for t in targets):
            found = node
    if found is None:
        raise ConfError(f"{path} does not set {name}")
    try:
        return ast.literal_eval(found.value)
    except ValueError:
        raise ConfError(f"{path}:{found.lineno}: {name} must be a literal") from None


def conf_links(name, path=CONF):
    """The link types that conf.py at path lists in name, a list of strings."""
    value = conf_value(name, path)
    if not (
        isinstance(value, (list, tuple)) and all(isinstance(v, str) for v in value)
    ):
        raise ConfError(f"{path}: {name} must be a list of link type names")
    return tuple(value)
