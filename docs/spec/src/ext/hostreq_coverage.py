"""The documents that host requirements cover, from one entry of conf.py's SUBSYSTEMS.

The host requirements of a spec cover the documents of the spec, by SUBSYSTEMS, and the
documents that mirror them (README.rst, Host requirements). An entry of SUBSYSTEMS
names, in ``hostreqs_cover``, the other documents that host requirements of its specs
cover: under the name of a spec document of the subsystem, as ``specs`` names it, the
documents that every host requirement of that document covers; under the ID of a host
requirement of the subsystem, the documents that that requirement covers. Each value
lists documents, by their path under src/ without .rst, and subsystems, by their key in
SUBSYSTEMS, each of which stands for each spec document of the subsystem and of each
subsystem whose directory is under its directory, as swarm stands for those of
swarm/network. A subsystem that such a list names has ``specs_phrase``, the words that
name its specs in text.

``.. hostreq-coverage::`` in a subsystem's README renders the ``hostreqs_cover`` of its
subsystem as one paragraph: one sentence for each list of documents, in the order of the
entry, that names each key with that list. The directive's content, if any, follows the
sentences in the same paragraph. The build warns about the directive where the subsystem
has no ``hostreqs_cover``.

The build sets the field ``covered_by`` of each expectation to the IDs of the host
requirements that cover the expectation's document, before the needextend directives, so
that a filter selects the documents that a requirement covers by ``"<ID>" in
covered_by``. The build warns about a needextend whose filter selects by ``"<ID>" in
covered_by`` and that does not add that ID with ``+requires``, about an item where
``covered_by`` is written or changed, about a key or a value of ``hostreqs_cover`` that
names nothing, about a value that is an empty list, and about a subsystem in a value
that stands for no spec document. A test under an odd number of negations, such as
``"<ID>" not in covered_by`` or ``not "<ID>" in covered_by``, does not select by the ID:
the polarity is that of compared_strings in spec_roles.py.
"""

from derived_fields import COVERAGE
from docutils import nodes
from scope import spec_documents
from spec_roles import compared_strings, parse_filter
from sphinx.util import logging
from sphinx.util.docutils import SphinxDirective
from sphinx_needs.data import SphinxNeedsData
from subsystems import mirror_of, subsystem_of

LOGGER = logging.getLogger(__name__)

#: The key of an entry of SUBSYSTEMS that names the further documents that host
#: requirements cover.
COVER = "hostreqs_cover"
#: The key of an entry of SUBSYSTEMS that names its specs in text.
PHRASE = "specs_phrase"
#: The field that the build sets on each expectation.
FIELD = COVERAGE[0]
#: The warning about a written FIELD.
WRITTEN = f"{FIELD} is computed from SUBSYSTEMS' {COVER}, never written"


def _spec_of(docname, subsystems):
    """(subsystem, the docnames of the spec of the document docname) by SUBSYSTEMS,
    subsystems, or (None, []) for a document of no spec."""
    for subsystem, entry in subsystems.items():
        for docs in entry.get("specs", {}).values():
            spec = [f"{subsystem}/{d}" for d in docs]
            if docname in spec:
                return subsystem, spec
    return None, []


def stands_for(value, subsystem):
    """Whether a subsystem that ``hostreqs_cover`` names, value, stands for subsystem:
    itself, and each subsystem whose directory is under its directory."""
    return subsystem == value or subsystem.startswith(value + "/")


def listed_documents(values, subsystems, docnames):
    """The documents of docnames that values, a list of ``hostreqs_cover``, names: a
    document itself, and a subsystem of SUBSYSTEMS, subsystems, as each spec document of
    the subsystem and of each subsystem whose directory is under its directory."""
    found = []
    for v in values:
        found.extend(
            [
                d
                for s in subsystems
                if stands_for(v, s)
                for d in spec_documents(subsystems, s)
                if d in docnames
            ]
            if v in subsystems
            else [v]
            if v in docnames
            else []
        )
    return list(dict.fromkeys(found))


def covered_documents(docname, subsystems, docnames, req_id=None):
    """The documents that a host requirement of the document docname, with the ID
    req_id, covers: the documents of its spec, by SUBSYSTEMS, subsystems, that are among
    docnames, then each document of docnames that mirrors one of them, then the
    documents that ``hostreqs_cover`` of its subsystem names under docname and under
    req_id. Empty for a document of no spec."""
    subsystem, spec = _spec_of(docname, subsystems)
    if subsystem is None:
        return []
    own = [d for d in spec if d in docnames]
    found = own + sorted(
        d
        for d in docnames
        if d not in own and mirror_of(d, subsystems, docnames) in own
    )
    cover = subsystems[subsystem].get(COVER, {})
    listed = [
        *cover.get(docname[len(subsystem) + 1 :], []),
        *(cover.get(req_id, []) if req_id else []),
    ]
    return list(dict.fromkeys(found + listed_documents(listed, subsystems, docnames)))


def _join(items):
    return items[0] if len(items) == 1 else ", ".join(items[:-1]) + " and " + items[-1]


def coverage_text(subsystem, subsystems):
    """The reST of the sentences that state ``hostreqs_cover`` of subsystem, by
    SUBSYSTEMS, subsystems: one for each list of documents, in the order of the entry,
    that names each key with that list. A sentence leaves out "also" where the list
    names subsystem, or a subsystem whose directory holds the directory of subsystem."""
    entry = subsystems.get(subsystem, {})
    names = {d for docs in entry.get("specs", {}).values() for d in docs}
    groups = {}
    for key, values in entry.get(COVER, {}).items():
        groups.setdefault(tuple(values), []).append(key)
    sentences = []
    for values, keys in groups.items():
        docs = [f":doc:`/{subsystem}/{k}`" for k in keys if k in names]
        ids = [f":need:`{k}`" for k in keys if k not in names]
        if docs and ids:
            subject = f"The requirements of {_join(docs)}, and {_join(ids)},"
        elif docs:
            subject = f"The requirements of {_join(docs)}"
        else:
            subject = _join(ids)
        verb = "covers" if not docs and len(ids) == 1 else "cover"
        also = "" if any(stands_for(v, subsystem) for v in values) else " also"
        specs = [
            f"the {subsystems[v].get(PHRASE, f'specs of ``{v}``')}"
            for v in values
            if v in subsystems
        ]
        objects = [f"every document of {' and of '.join(specs)}"] if specs else []
        others = [f":doc:`/{v}`" for v in values if v not in subsystems]
        if others:
            objects.append(_join(others))
        sentences.append(f"{subject}{also} {verb} {', and '.join(objects)}.")
    return " ".join(sentences)


class HostreqCoverage(SphinxDirective):
    has_content = True

    def run(self):
        subsystems = getattr(self.config, "spec_subsystems", {})
        text = coverage_text(subsystem_of(self.env.docname, subsystems), subsystems)
        if not text:
            LOGGER.warning(
                f"hostreq-coverage states nothing: the subsystem of this README has no {COVER}",
                location=self.get_location(),
                type="spec",
                subtype="coverage",
            )
            return []
        if self.content:
            text += " " + " ".join(line.strip() for line in self.content)
        parsed, messages = self.state.inline_text(text, self.lineno)
        return [nodes.paragraph("", "", *parsed), *messages]


def derive(app, needs):
    """Set covered_by on each expectation, before the needextend directives."""
    subsystems = getattr(app.config, "spec_subsystems", {})
    docnames = set(app.env.found_docs)
    covers = {
        n["id"]: set(covered_documents(n["docname"], subsystems, docnames, n["id"]))
        for n in needs.values()
        if n.get("type") == "hostreq"
    }
    app.env.spec_covered_by = computed = {}
    for need in needs.values():
        if need.get(FIELD):
            LOGGER.warning(
                f"{need['id']}: {WRITTEN}",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="coverage",
            )
        if need.get("type") == "expectation":
            need[FIELD] = computed[need["id"]] = sorted(
                i for i, docs in covers.items() if need["docname"] in docs
            )


def _added(extend):
    """The IDs that a needextend adds to ``requires``."""
    return {
        link.id
        for name, kind, value in extend.get("list_modifications", ())
        if name == "requires" and str(kind) == "+"
        for link in getattr(value, "value", ())
    }


def check(app, needs):
    """After the needextend directives: none of them changed covered_by, each filter
    that selects by ``"<ID>" in covered_by`` names an ID that its needextend adds, and
    each key and value of hostreqs_cover names something."""
    computed = getattr(app.env, "spec_covered_by", {})
    for need in needs.values():
        if need.get("type") == "expectation" and (
            need.get(FIELD) or []
        ) != computed.get(need["id"], []):
            LOGGER.warning(
                f"{need['id']}: {WRITTEN}",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="coverage",
            )
    for extend in SphinxNeedsData(app.env).get_or_create_extends().values():
        if extend["filter_is_id"]:
            continue
        added = _added(extend)
        for i in compared_strings(
            parse_filter(extend["filter"]), FIELD, sequence=True, positive=True
        ):
            if i not in added:
                LOGGER.warning(
                    f"a needextend selects by {i!r} in {FIELD} and does not add {i} with +requires: the "
                    f"filter names the requirement that the needextend adds",
                    location=(extend["docname"], extend["lineno"]),
                    type="spec",
                    subtype="coverage",
                )
    subsystems = getattr(app.config, "spec_subsystems", {})
    docnames = set(app.env.found_docs)
    for subsystem, entry in subsystems.items():
        names = {d for docs in entry.get("specs", {}).values() for d in docs}
        for key, values in entry.get(COVER, {}).items():
            req = needs.get(key)
            if key not in names and not (
                req
                and req.get("type") == "hostreq"
                and subsystem_of(req["docname"], subsystems) == subsystem
            ):
                LOGGER.warning(
                    f"conf.py: SUBSYSTEMS[{subsystem!r}][{COVER!r}] names {key!r}, which is neither a "
                    f"spec document of the subsystem nor the ID of one of its host requirements",
                    type="spec",
                    subtype="coverage",
                )
            if not values:
                LOGGER.warning(
                    f"conf.py: SUBSYSTEMS[{subsystem!r}][{COVER!r}][{key!r}] names no document or subsystem",
                    type="spec",
                    subtype="coverage",
                )
            for v in values:
                if v in subsystems and PHRASE not in subsystems[v]:
                    LOGGER.warning(
                        f"conf.py: SUBSYSTEMS[{subsystem!r}][{COVER!r}] names the subsystem {v!r}, which "
                        f"has no {PHRASE}",
                        type="spec",
                        subtype="coverage",
                    )
                elif v in subsystems and not listed_documents(
                    [v], subsystems, docnames
                ):
                    LOGGER.warning(
                        f"conf.py: SUBSYSTEMS[{subsystem!r}][{COVER!r}] names the subsystem {v!r}, which "
                        "stands for no spec document",
                        type="spec",
                        subtype="coverage",
                    )
                elif v not in subsystems and v not in docnames:
                    LOGGER.warning(
                        f"conf.py: SUBSYSTEMS[{subsystem!r}][{COVER!r}] names {v!r}, which is neither "
                        f"a subsystem nor a document",
                        type="spec",
                        subtype="coverage",
                    )


def setup(app):
    app.add_directive("hostreq-coverage", HostreqCoverage)
    # before the needextend directives, whose filters select by the field
    app.connect("needs-before-post-processing", derive)
    app.connect("needs-before-sealing", check)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
