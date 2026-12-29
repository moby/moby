"""Render a vocabulary of conf.py as a table: ``.. vocabulary:: NAME``.

conf.py's ``spec_vocabularies`` maps each name to the ``header`` of its table, a list of
column titles, and its ``rows``, each a list of cells in reST. A vocabulary whose rows
differ by subsystem gives a mapping of subsystem to rows: the option ``:subsystem:``
names the subsystems whose rows the table shows, separated by spaces, and without it the
table shows the rows of every subsystem, in the order of the mapping. A vocabulary
with ``names`` true holds only names, such as codes and the titles of sections: the
directive gives its table the class NAMES, and the build reads no term in it
(ext/terms.py). A vocabulary with ``group`` true gives each row's group first: the
directive renders the rows of each group, which follow each other, as a table under a
rubric that shows the group, and the header names the cells after the group.

The table is a list-table that the directive parses as if the document held it, so a
cell can hold roles and links, and every builder renders it as it renders a table of the
document.

conf.py's ``spec_readme_vocabularies`` names the vocabularies that the README of each
subsystem shows: the build warns about each subsystem that has rows in such a vocabulary
and whose README, ``<subsystem>/README``, does not render them. The README of the
subsystem that conf.py's ``spec_shared_subsystem`` names, whose rows hold for every
subsystem, is the root document.
"""

from typing import ClassVar

from docutils.parsers.rst import directives
from sphinx.util import logging
from sphinx.util.docutils import SphinxDirective
from subsystems import readme_of

LOGGER = logging.getLogger(__name__)

#: The class of the table of a vocabulary that holds only names.
NAMES = "spec-names"


def list_table(header, rows):
    """The reST of a list-table with one header row: each cell on one line."""
    lines = [".. list-table::", "    :header-rows: 1", ""]
    for row in [header, *rows]:
        if len(row) != len(header):
            raise ValueError(
                f"the row {row!r} has {len(row)} cells, the header {len(header)}"
            )
        for i, cell in enumerate(row):
            text = " ".join(str(cell).split())
            lines.append(("    - - " if i == 0 else "      - ") + text)
    return "\n".join(lines)


def grouped_tables(header, rows):
    """The reST of a rubric and a list-table for each group of rows: a run of rows whose
    first cell, the group, is the same."""
    groups = {}
    for group, *cells in rows:
        groups.setdefault(group, []).append(cells)
    return "\n\n".join(
        f".. rubric:: {group}\n\n{list_table(header, cells)}"
        for group, cells in groups.items()
    )


def select_rows(vocabulary, subsystems):
    """The rows of vocabulary for subsystems, a list of names or None for every
    subsystem."""
    rows = vocabulary["rows"]
    if not isinstance(rows, dict):
        if subsystems is not None:
            raise ValueError("its rows do not differ by subsystem")
        return rows
    unknown = [s for s in subsystems or () if s not in rows]
    if unknown:
        raise ValueError(f"it has no rows for {', '.join(map(repr, unknown))}")
    return [
        row for s in (rows if subsystems is None else subsystems) for row in rows[s]
    ]


class Vocabulary(SphinxDirective):
    required_arguments = 1
    option_spec: ClassVar[dict] = {"subsystem": directives.unchanged_required}

    def run(self):
        name = self.arguments[0]
        vocabulary = self.config.spec_vocabularies.get(name)
        subsystems = (
            self.options["subsystem"].split() if "subsystem" in self.options else None
        )
        try:
            if vocabulary is None:
                raise ValueError("conf.py's spec_vocabularies has no such vocabulary")
            rows = select_rows(vocabulary, subsystems)
            text = (grouped_tables if vocabulary.get("group") else list_table)(
                vocabulary["header"], rows
            )
        except ValueError as e:
            LOGGER.warning(
                f"vocabulary {name!r}: {e}",
                location=self.get_location(),
                type="spec",
                subtype="vocabulary",
            )
            return []
        # without the option, the table shows the rows of every subsystem
        if subsystems is None and isinstance(vocabulary["rows"], dict):
            subsystems = list(vocabulary["rows"])
        rendered = getattr(self.env, "spec_vocabulary_rendered", {})
        self.env.spec_vocabulary_rendered = rendered
        rendered.setdefault(self.env.docname, set()).update(
            (name, s) for s in subsystems or ()
        )
        result = self.parse_text_to_nodes(text)
        if vocabulary.get("names"):
            for node in result:
                node["classes"].append(NAMES)
        return result


def check_readmes(app, env):
    """Warn about each subsystem whose README does not render its rows of a vocabulary
    that spec_readme_vocabularies names."""
    rendered = getattr(env, "spec_vocabulary_rendered", {})
    for name in app.config.spec_readme_vocabularies:
        rows = app.config.spec_vocabularies.get(name, {}).get("rows")
        if not isinstance(rows, dict):
            LOGGER.warning(
                f"conf.py: spec_readme_vocabularies names {name!r}, which is no vocabulary whose rows "
                f"differ by subsystem",
                type="spec",
                subtype="vocabulary",
            )
            continue
        for subsystem, subsystem_rows in rows.items():
            readme = readme_of(subsystem, app.config.spec_shared_subsystem)
            if subsystem_rows and (name, subsystem) not in rendered.get(readme, ()):
                LOGGER.warning(
                    f"conf.py: the subsystem {subsystem!r} has rows in the vocabulary {name!r}, which its "
                    f"README, {readme}, does not render: add '.. vocabulary:: {name}' with "
                    f"':subsystem: {subsystem}'",
                    type="spec",
                    subtype="vocabulary",
                )


def purge(app, env, docname):
    getattr(env, "spec_vocabulary_rendered", {}).pop(docname, None)


def merge(app, env, docnames, other):
    env.spec_vocabulary_rendered = getattr(env, "spec_vocabulary_rendered", {})
    env.spec_vocabulary_rendered.update(
        {
            d: v
            for d, v in getattr(other, "spec_vocabulary_rendered", {}).items()
            if d in docnames
        }
    )


def setup(app):
    app.add_config_value("spec_vocabularies", {}, "env")
    app.add_config_value("spec_readme_vocabularies", [], "env")
    app.add_config_value("spec_shared_subsystem", None, "env")
    app.add_directive("vocabulary", Vocabulary)
    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    app.connect("env-check-consistency", check_readmes)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
