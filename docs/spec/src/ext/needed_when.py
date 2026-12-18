"""Render the settings of a host requirement's *Needed when* from its ``when`` field.

conf.py's ``spec_when`` gives the phrase of each setting that a ``when`` can name. The
body of a host requirement has one paragraph that starts with ``*Needed when:*``. After
that label, the body states the case that needs the requirement, where only some
expectations need it, and nothing where every expectation of what the requirement covers
needs it. Where the paragraph states no case, text about a host without the facility
goes in the paragraphs that follow.

The build renders the settings as one sentence after the label, before the case: the
phrases of the requirement's ``when``, in the order of ``spec_when``, joined by "and". A
requirement without ``when`` has "Always." there. A case starts with "An expectation
links it when", so that it cannot read as a condition of where the requirement applies,
and the build warns about one that does not. The sentence is parsed as the body's own
text, so a phrase can hold roles and links. The build also sets the field
``needed_when`` to what it renders there, so that needs.json, and make diff, show a
change of a phrase, and warns about an item of any type where ``needed_when`` is
written, by its directive or by a needextend, and about a host requirement whose
``when`` a needextend changes, as the paragraph is rendered before the needextend
directives. The build warns about a body without such
a paragraph, or with more than one. It also warns about a case that holds the plain text
of the phrase of a setting of the requirement's own ``when``, which would then show
twice, and about a case that starts with "Without the facility", which is text about a
host without the facility in the place of a case. It cannot see a case that restates a
setting in other words, or such text in other words.

A host requirement whose *Needed when* states no case describes the node: every
expectation of its platforms in the documents that it covers needs it (README.rst, Host
requirements). It covers the documents of its spec, by conf.py's SUBSYSTEMS, the
documents that mirror them, and the documents that SUBSYSTEMS' ``hostreqs_cover`` names
for its document or its ID (ext/hostreq_coverage.py). The build warns about such a
requirement where an expectation of those documents, of one of its platforms, neither
links it with ``requires``, directly or by a ``needextend``, nor pins it. An expectation
whose *Applies to* names a host that lacks the requirement (README.rst, Host
requirements), which a needextend leaves out (authoring.rst, Host requirements), pins
the requirement when it states what the daemon does on such a host (authoring.rst, Link
rules), so the check leaves it out too.
"""

from docutils import nodes
from hostreq_coverage import covered_documents
from sphinx.util import logging
from sphinx_needs.data import SphinxNeedsData
from sphinx_needs.directives.need import NeedDirective
from sphinx_needs.nodes import Need

LOGGER = logging.getLogger(__name__)

#: The type of item whose *Needed when* the build renders.
TYPE = "hostreq"
#: The field that holds what the build renders after the label.
FIELD = "needed_when"
#: The label of the paragraph that states the settings and the case.
LABEL = "Needed when:"
#: The settings part of a requirement without ``when``.
ALWAYS = "Always."
#: The start of the case of a requirement, after the settings part.
CASE_LEAD = "An expectation links it when"
#: The start of text about a host without the facility, which is no case.
WITHOUT = "Without the facility"
#: The warning about a written FIELD.
WRITTEN = f"{FIELD} is written; the build computes it from a host requirement's when, never written"


def _lower_first(phrase):
    """phrase with its first letter lowercased where its first word is a capital and
    lowercase letters, as "The": not "IPv6"."""
    word = phrase.split(" ", 1)[0]
    if word[:1].isupper() and (len(word) == 1 or word[1:].islower()):
        return phrase[0].lower() + phrase[1:]
    return phrase


def settings_parts(when, phrases):
    """The parts of the sentence that states the settings of a ``when``, a list of
    names, from phrases, the phrase of each name: (name, reST) for each name, in the
    order of phrases, then the text that follows each part, so that the sentence is the
    parts and their followers joined. A name that phrases lacks is written as code,
    last: the schema reports it."""
    order = list(phrases)
    names = sorted(
        dict.fromkeys(when), key=lambda n: order.index(n) if n in order else len(order)
    )
    texts = [phrases.get(n, f"``{n}``") for n in names]
    texts = texts[:1] + [_lower_first(t) for t in texts[1:]]
    if texts:
        texts[-1] = texts[-1].rstrip(".")
    followers = (
        [", "] * (len(texts) - 2) + [" and "] * (len(texts) > 1) + ["."] * bool(texts)
    )
    return list(zip(names, texts, strict=True)), followers


def settings_sentence(when, phrases):
    """The reST of the sentence that states the settings of a ``when``, a list of names,
    from phrases, the phrase of each name; None for an empty ``when``. A name that
    phrases lacks is written as code: the schema reports it."""
    return _joined(*settings_parts(when, phrases))


def _joined(parts, followers):
    """The reST of the sentence of the parts and followers of settings_parts; None for
    no parts."""
    return "".join(t + f for (_, t), f in zip(parts, followers, strict=True)) or None


def _labelled(node, label):
    """Whether node is a paragraph whose first child is the emphasized label."""
    return (
        isinstance(node, nodes.paragraph)
        and len(node) > 0
        and isinstance(node[0], nodes.emphasis)
        and node[0].astext() == label
    )


def has_case(para):
    """Whether the *Needed when:* paragraph para states a case: text after its label."""
    return bool(para.astext()[len(LABEL) :].strip())


def render(need, sentence, rendered, warn, settings=None):
    """Put the settings sentence (reST, or None), parsed as the inline nodes rendered,
    into the *Needed when:* paragraph of the Need node need. warn reports a malformed
    body. settings gives the plain text of the phrase of each setting of the
    requirement's ``when``, which the case does not repeat. What it renders, the
    sentence or ALWAYS; None for a body without the paragraph."""
    labelled = [p for p in need.children if _labelled(p, LABEL)]
    if not labelled:
        warn(
            f"the body has no paragraph that starts with *{LABEL}*, where the build renders the settings"
        )
        return None
    if len(labelled) > 1:
        warn(
            f"the body has {len(labelled)} paragraphs that start with *{LABEL}*: the case goes in one"
        )
    para = labelled[0]
    case = " ".join(para.astext()[len(LABEL) :].split())
    if case.lower().startswith(WITHOUT.lower()):
        warn(
            f"the *{LABEL}* paragraph starts with {WITHOUT!r}: it holds the case only, and text about a host "
            f"without the facility goes in the paragraph that follows"
        )
    elif has_case(para) and not case.startswith(CASE_LEAD):
        warn(
            f"the case of a host requirement starts with {CASE_LEAD!r}, after the settings that the build "
            f"renders, so that it cannot read as a condition of where the requirement applies"
        )
    for name, text in (settings or {}).items():
        text = " ".join(text.split()).rstrip(".")
        if text and text.lower() in case.lower():
            warn(
                f"the case repeats {text!r}, the setting {name} of when, which the build renders: remove it "
                f"from the case"
            )
    if not sentence:
        sentence, rendered = ALWAYS, [nodes.Text(ALWAYS)]
    # a case keeps the space that follows the label
    para[1:1] = [nodes.Text(" "), *rendered]
    return sentence


class HostreqDirective(NeedDirective):
    """The directive of a host requirement, which renders the settings of its *Needed
    when*."""

    def run(self):
        result = super().run()
        needs = SphinxNeedsData(self.env).get_needs_mutable()
        location = self.get_location()

        def parse(text):
            parsed, messages = self.state.inline_text(text, self.lineno)
            return [*parsed, *messages]

        def warn(message):
            LOGGER.warning(
                f"{self.options.get('id', '')}: {message}",
                location=location,
                type="spec",
                subtype="needed-when",
            )

        if FIELD in self.options:
            warn(WRITTEN)
        for node in result:
            for need in node.findall(Need) if isinstance(node, nodes.Element) else ():
                # the when that Sphinx-Needs parsed from the option, with each separator
                # it accepts
                item = needs.get(need["refid"], {})
                labelled = [p for p in need.children if _labelled(p, LABEL)]
                if labelled and not has_case(labelled[0]):
                    node_reqs = self.env.spec_node_hostreqs = getattr(
                        self.env, "spec_node_hostreqs", {}
                    )
                    node_reqs.setdefault(self.env.docname, []).append(need["refid"])
                when = item.get("when") or []
                phrases = self.config.spec_when
                # each phrase is parsed once: a parse records the uses of the roles in
                # it
                parts, followers = settings_parts(when, phrases)
                parsed = [parse(text) for _, text in parts]
                settings = {
                    n: "".join(x.astext() for x in p)
                    for (n, _), p in zip(parts, parsed, strict=True)
                    if n in phrases
                }
                rendered_nodes = [
                    x
                    for p, f in zip(parsed, followers, strict=True)
                    for x in (*p, nodes.Text(f))
                ]
                rendered = render(
                    need, _joined(parts, followers), rendered_nodes, warn, settings
                )
                if item:
                    item[FIELD] = rendered
                    by_doc = self.env.spec_needed_when = getattr(
                        self.env, "spec_needed_when", {}
                    )
                    by_doc.setdefault(self.env.docname, {})[need["refid"]] = rendered
                    rendered_from = self.env.spec_needed_when_from = getattr(
                        self.env, "spec_needed_when_from", {}
                    )
                    rendered_from.setdefault(self.env.docname, {})[need["refid"]] = (
                        list(when)
                    )
        return result


def check_written(app, needs):
    """Warn about each item other than a host requirement where FIELD is written, and
    about each host requirement whose FIELD or ``when`` a needextend changed: the
    directive of a host requirement warns about its own option, and renders FIELD from
    the ``when`` that it has before the needextend directives."""
    rendered = getattr(app.env, "spec_needed_when", {})
    rendered_from = getattr(app.env, "spec_needed_when_from", {})
    for need in needs.values():
        if need.get("type") == TYPE and list(need.get("when") or []) != (
            rendered_from.get(need["docname"], {}).get(need["id"], [])
        ):
            LOGGER.warning(
                f"{need['id']}: a needextend changes when, from which the build renders "
                f"{FIELD} before the needextend directives",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="needed-when",
            )
        if need.get("type") == TYPE:
            written = (need.get(FIELD) or None) != (
                rendered.get(need["docname"], {}).get(need["id"]) or None
            )
        else:
            written = bool(need.get(FIELD))
        if written:
            LOGGER.warning(
                f"{need['id']}: {WRITTEN}",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="needed-when",
            )


def not_needing(req, expectations, documents):
    """The IDs of the expectations, items of needs.json, of documents and of one of the
    platforms of the host requirement req, that neither require nor pin it."""
    platforms = set(req.get("platforms") or [])
    return sorted(
        e["id"]
        for e in expectations
        if e["docname"] in documents
        and platforms & set(e.get("platforms") or [])
        and req["id"] not in (e.get("requires") or [])
        and req["id"] not in (e.get("pins") or [])
    )


#: The number of expectations that a warning about a requirement that describes the node
#: names.
SHOWN = 10


def check_node_requirements(app, needs):
    """Warn about each host requirement that describes the node and that an expectation
    of the documents that it covers does not need (the module's docstring)."""
    subsystems = getattr(app.config, "spec_subsystems", {})
    docnames = set(app.env.found_docs)
    expectations = [n for n in needs.values() if n.get("type") == "expectation"]
    for docname, ids in sorted(getattr(app.env, "spec_node_hostreqs", {}).items()):
        for i in ids:
            req = needs.get(i)
            documents = covered_documents(docname, subsystems, docnames, i)
            if req is None or not documents:
                continue
            missing = not_needing(req, expectations, documents)
            if missing:
                shown = ", ".join(missing[:SHOWN]) + (
                    f" and {len(missing) - SHOWN} more" if len(missing) > SHOWN else ""
                )
                LOGGER.warning(
                    f"{i}: a host requirement whose *{LABEL}* states no case describes the node, and "
                    f"every expectation of its platforms in {', '.join(documents)} needs it: a needextend "
                    f"adds it to the requires of {shown}; one of those whose *Applies to* names a host "
                    f"without it pins it instead (authoring.rst, Link rules)",
                    location=(req["docname"], req["lineno"]),
                    type="spec",
                    subtype="needed-when",
                )


#: The attributes of the environment that the directive fills, by docname.
ENV_ATTRS = ("spec_node_hostreqs", "spec_needed_when", "spec_needed_when_from")


def purge(app, env, docname):
    for attr in ENV_ATTRS:
        getattr(env, attr, {}).pop(docname, None)


def merge(app, env, docnames, other):
    for attr in ENV_ATTRS:
        mine = getattr(env, attr, {})
        setattr(env, attr, mine)
        mine.update(
            {d: v for d, v in getattr(other, attr, {}).items() if d in docnames}
        )


def register(app, config):
    # after Sphinx-Needs has registered the directive of each type, at the default
    # priority
    app.add_directive(TYPE, HostreqDirective, override=True)


def setup(app):
    app.add_config_value("spec_when", {}, "env")
    app.connect("config-inited", register, priority=800)
    app.connect("needs-before-sealing", check_written)
    app.connect("needs-before-sealing", check_node_requirements)
    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
