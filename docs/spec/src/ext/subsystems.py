"""The subsystem of a document, and the values that a subsystem uses.

conf.py's SUBSYSTEMS lists the subsystems by the directory of their documents under
src/, such as ``network`` or ``swarm/network``. A document belongs to the subsystem
whose directory is the longest directory of the document's path that SUBSYSTEMS lists:
``swarm/network/x`` belongs to ``swarm/network``, ``network/templates/x`` to
``network``. A document that no listed directory holds belongs to the first directory of
its path, which names a subsystem that SUBSYSTEMS does not list, or to no subsystem, "",
at the top of src/. The README of a subsystem is the document ``README`` in its
directory. The entry that conf.py's SHARED names has no directory: its README is the
document ``README`` at the top of src/, as is that of "".

An entry of SUBSYSTEMS can name, in ``extends``, the subsystems that it extends. The
values of a subsystem's list or mapping, such as its ``observed_from``, ``when`` or
``hostreq_tags``, are its own and those of each subsystem that it extends, directly or
through other subsystems. The entry that conf.py's SHARED names holds values of every
subsystem that SUBSYSTEMS lists, after the values of its lineage.

This module imports nothing, so that conf.py can check SUBSYSTEMS with it.
"""


def is_readme(docname):
    return docname.rsplit("/", 1)[-1] == "README"


def readme_of(subsystem, shared=None):
    """The README of subsystem; shared names the entry of SHARED, whose README is at the
    top of src/."""
    return f"{subsystem}/README" if subsystem and subsystem != shared else "README"


def subsystem_of(docname, subsystems):
    """The subsystem of the document docname, by SUBSYSTEMS, subsystems."""
    parts = docname.split("/")[:-1]
    for i in range(len(parts), 0, -1):
        if "/".join(parts[:i]) in subsystems:
            return "/".join(parts[:i])
    return parts[0] if parts else ""


def lineage(subsystems, subsystem):
    """subsystem, then each subsystem that it extends, directly or not, each once, depth
    first in the order of each ``extends``. A ``ValueError`` for an extended subsystem
    that SUBSYSTEMS does not list, or for a cycle."""
    order = []

    def walk(s, path):
        if s in path:
            raise ValueError(
                f"SUBSYSTEMS: {' extends '.join(map(repr, [*path, s]))}: a subsystem does not extend itself"
            )
        if s in order:
            return
        order.append(s)
        for e in subsystems.get(s, {}).get("extends", ()):
            if e not in subsystems:
                raise ValueError(
                    f"SUBSYSTEMS[{s!r}] extends {e!r}, which SUBSYSTEMS does not list"
                )
            walk(e, [*path, s])

    walk(subsystem, [])
    return order


def readmes_of(docname, subsystems, shared):
    """The READMEs of the expectations of the document docname (README.rst,
    Subsystems): the README of its subsystem and of each subsystem that its subsystem
    extends, the README of each subsystem whose entry has ``carries_over``, and the
    README of each subsystem that extends both such a subsystem and docname's
    subsystem; then README.rst. The README of the entry shared is README.rst. A
    document of no subsystem, such as principles.rst, has README.rst only."""
    sub = subsystem_of(docname, subsystems)
    top = readme_of("", shared)
    if sub not in subsystems:
        return [top]
    own = lineage(subsystems, sub)
    out = [s for s in own if s != shared]
    for c, entry in subsystems.items():
        if not entry.get("carries_over"):
            continue
        out.append(c)
        if sub != c:
            out += [
                u
                for u in subsystems
                if c in lineage(subsystems, u) and sub in lineage(subsystems, u)
            ]
    readmes = list(dict.fromkeys(readme_of(s, shared) for s in out))
    return [r for r in readmes if r != top] + [top]


def extension_order(subsystems):
    """The subsystems of SUBSYSTEMS, subsystems, each after every subsystem that it
    extends, directly or not, and otherwise in the order of SUBSYSTEMS and of each
    ``extends``."""
    order = []

    def walk(s):
        if s in order:
            return
        for e in subsystems.get(s, {}).get("extends", ()):
            walk(e)
        order.append(s)

    for s in subsystems:
        lineage(subsystems, s)
        walk(s)
    return order


def check_codes(subsystems, reserved_codes=(), reserved_areas=()):
    """Check the codes of the specs and areas of SUBSYSTEMS, subsystems: a
    ``ValueError`` for a spec code that two subsystems use or that is in reserved_codes,
    for an area code that two documents of a spec use, and for an area code in
    reserved_areas. Each code is a part of the IDs of a single kind of item, so that the
    start of an ID gives its spec and its type."""
    specs = {}
    for s, v in subsystems.items():
        lineage(subsystems, s)
        for code, docs in v["specs"].items():
            if code in reserved_codes:
                raise ValueError(
                    f"SUBSYSTEMS[{s!r}]: {code} is not a spec code: IDs use it in another place"
                )
            if code in specs:
                raise ValueError(
                    f"SUBSYSTEMS[{s!r}]: the spec code {code} is also a spec of {specs[code]!r}"
                )
            specs[code] = s
            areas = [a for areas in docs.values() for a in areas]
            if len(areas) != len(set(areas)):
                raise ValueError(
                    f"SUBSYSTEMS[{s!r}]: an area of the spec {code} is in two documents"
                )
            for a in areas:
                if a in reserved_areas:
                    raise ValueError(
                        f"SUBSYSTEMS[{s!r}]: {a}, an area of the spec {code}, is not an area code: "
                        f"it is the word of a type of item"
                    )


def _with_shared(subsystems, subsystem, shared):
    """The lineage of subsystem, then shared, the entry whose values every subsystem of
    subsystems has, when subsystems lists both."""
    order = lineage(subsystems, subsystem)
    if shared in subsystems and subsystem in subsystems and shared not in order:
        order.append(shared)
    return order


def inherited(subsystems, subsystem, key, shared=None):
    """The values of key for subsystem: its own, then those of each subsystem in its
    lineage that the earlier ones do not have, then those of shared, the entry of
    subsystems whose values every subsystem that subsystems lists has. A list gives a
    list, a mapping a mapping. None when no subsystem of the lineage, nor shared, has
    key."""
    found = [
        subsystems[s][key]
        for s in _with_shared(subsystems, subsystem, shared)
        if key in subsystems.get(s, {})
    ]
    if not found:
        return None
    if isinstance(found[0], dict):
        merged = {}
        for values in found:
            merged.update({k: v for k, v in values.items() if k not in merged})
        return merged
    return list(dict.fromkeys(v for values in found for v in values))


def extended_by(subsystems, subsystem, shared=None):
    """subsystem and each subsystem of SUBSYSTEMS whose values include its values: each
    subsystem whose lineage holds it, and every subsystem for shared, the entry whose
    values every subsystem has."""
    return [
        s for s in subsystems if subsystem in _with_shared(subsystems, s, shared)
    ] or [subsystem]


def mirror_of(docname, subsystems, docnames):
    """The document that docname mirrors: the first document of docnames, in the order
    of the lineage of docname's subsystem, that has docname's path within its subsystem
    and belongs to a subsystem that docname's subsystem extends. docname itself when
    there is none."""
    subsystem = subsystem_of(docname, subsystems)
    if subsystem not in subsystems or not docname.startswith(subsystem + "/"):
        return docname
    rest = docname[len(subsystem) + 1 :]
    for s in lineage(subsystems, subsystem)[1:]:
        if f"{s}/{rest}" in docnames:
            return f"{s}/{rest}"
    return docname
