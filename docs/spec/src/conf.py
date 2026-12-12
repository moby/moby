"""Sphinx configuration for the behavior specifications.

Each spec item is a Sphinx-Needs need.
"""

import os
import sys

#: The directory of this file, src/.
_SRC = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(_SRC, "ext"))

project = "Moby behavior specifications"
extensions = [
    "sphinx_needs",
    "md_needs",
]
exclude_patterns = ["_build"]
root_doc = "README"
html_theme = "alabaster"
html_show_sourcelink = False
# Keep the source's straight quotes in the output.
smartquotes = False
