"""The fields that the build computes from an expectation's ``observed_from``, and from
conf.py's SUBSYSTEMS, and the key that the build adds to needs.json.

This module imports nothing, so that conf.py and the tools in tools/ can read the fields
without Sphinx.
"""

#: The fields that the build sets from observed_from (ext/observed_from.py).
DERIVED = ("vantage",)

#: The fields that the build sets from SUBSYSTEMS' ``hostreqs_cover``
#: (ext/hostreq_coverage.py).
COVERAGE = ("covered_by",)

#: The key of needs.json that holds the prose of each section (ext/section_prose.py).
SECTION_PROSE = "spec_section_prose"
