"""Check that conf.py classifies every daemon and cluster setting, and lists each
vocabulary value once.

  settings.py [--repo DIR] [--conf CONF] check
  settings.py [--repo DIR] [--conf CONF] list {daemon,cluster}

The daemon settings are the keys of daemon.json: the JSON names of the fields of the
configuration structs that the daemon loads, with the fields of the structs that they
embed. The cluster settings are the fields of the requests and specs of a Swarm that
conf.py's SETTINGS_SOURCES names, with the fields of the structs that those fields hold,
as a path such as ``Raft.ElectionTick``. The program tools/go-structs reads them from
the Go sources (src/ext/go_structs.py).

conf.py classifies a setting by listing it in a list of a subsystem in SUBSYSTEMS, whose
names SETTINGS_LISTS gives, or in the list of unrelated settings of its kind. The
subsystem that conf.py's SHARED names holds the settings that README.rst lists for every
subsystem. An entry also classifies every setting whose path starts with the entry and a
dot. check fails for a setting that no entry classifies, for an entry that classifies no
setting, for a setting that is both unrelated and listed by a subsystem, for a setting
that a subsystem lists more than once, in one list or in two, for a setting that both
SHARED and another subsystem list, and for a setting that both a subsystem and a
subsystem that it extends, directly or not, list. check also fails for a value that a
subsystem lists more than once in a list of conf.py's spec_subsystem_vocabulary_fields,
such as ``observed_from``, and for a value that both a subsystem and a subsystem that it
extends, directly or not, list in such a list: ext/subsystems.py would drop the second
silently. The build warns about a value of such a list that both SHARED and another
subsystem list (ext/spec_roles.py). list prints the settings of a kind, one on each
line.
"""

import argparse
import sys
from pathlib import Path

import needs_json

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src" / "ext"))
from go_structs import SourceError, cluster_keys, daemon_keys
from subsystems import lineage

#: The root of the repository: this file is docs/spec/tools/settings.py.
REPO = Path(__file__).resolve().parents[3]


def settings(kind, conf=needs_json.CONF, repo=REPO):
    """The settings of kind, "daemon" or "cluster", that the Go sources of repo give, by
    the sources that conf.py's SETTINGS_SOURCES names."""
    source = needs_json.conf_value("SETTINGS_SOURCES", conf)[kind]
    directory = Path(repo) / source["package"]
    if kind == "daemon":
        return daemon_keys(repo, directory, source["root"])
    return cluster_keys(repo, directory, source["roots"])


def classification(kind, conf=needs_json.CONF):
    """The entries that classify the settings of kind: the subsystems that list each
    entry, once for each list of a subsystem that has it, and the entries that conf.py
    lists as unrelated."""
    lists = needs_json.conf_value("SETTINGS_LISTS", conf)[kind]
    listed = {}
    for subsystem, v in needs_json.conf_value("SUBSYSTEMS", conf).items():
        for name in lists:
            for entry in v.get(name, ()):
                listed.setdefault(entry, []).append(subsystem)
    unrelated = needs_json.conf_value("UNRELATED_SETTINGS", conf)[kind]
    return listed, list(unrelated)


def _covers(entry, key):
    return key == entry or key.startswith(entry + ".")


def problems(kind, keys, listed, unrelated, shared=None, subsystems=None):
    """What is wrong with the classification of the settings keys of kind: a list of
    messages. listed gives the subsystems that list each entry, once for each list of a
    subsystem that has it. shared names the subsystem whose settings hold for every
    subsystem, which no other subsystem lists again. subsystems, SUBSYSTEMS, gives the
    subsystems that each subsystem extends, whose settings it does not list again."""
    found = []
    entries = [*listed, *unrelated]
    both = {}  # (listed entry, unrelated entry): the first setting that both classify
    twice = {}  # (subsystem, its entries): the first setting that the entries classify
    again = {}  # (subsystem, its entries): the first setting that they and shared's entries classify
    # (subsystem, a subsystem that it extends, its entries): the first setting that they
    # and the extended subsystem's entries classify
    extended = {}
    for key in sorted(keys):
        if not any(_covers(e, key) for e in entries):
            found.append(
                f"the {kind} setting {key} is not classified: list it in SUBSYSTEMS for each subsystem "
                f"whose verdicts it changes, or in UNRELATED_SETTINGS[{kind!r}]"
            )
        covering = [e for e in listed if _covers(e, key)]
        for u in unrelated:
            if _covers(u, key):
                for e in covering:
                    both.setdefault((e, u), key)
        by_subsystem = {}
        for e in covering:
            for subsystem in listed[e]:
                by_subsystem.setdefault(subsystem, []).append(e)
        for subsystem, es in by_subsystem.items():
            if len(es) > 1:
                twice.setdefault((subsystem, tuple(sorted(es))), key)
            if shared in by_subsystem and subsystem != shared:
                again.setdefault((subsystem, tuple(sorted(es))), key)
            if subsystems and subsystem in subsystems:
                for other in lineage(subsystems, subsystem)[1:]:
                    if other in by_subsystem and other != shared:
                        extended.setdefault((subsystem, other, tuple(sorted(es))), key)
    for entry in sorted(set(entries)):
        if not any(_covers(entry, k) for k in keys):
            found.append(
                f"{entry}, a classified {kind} setting, is not a {kind} setting of the sources: remove it"
            )
    for (e, u), key in sorted(both.items()):
        if e == u:
            found.append(
                f"the {kind} setting {e} is listed by {', '.join(sorted(set(listed[e])))} and also unrelated"
            )
        else:
            found.append(
                f"the {kind} setting {key} is listed by {', '.join(sorted(set(listed[e])))} as {e} and "
                f"also unrelated as {u}"
            )
    for (subsystem, es), key in sorted(twice.items()):
        if len(set(es)) == 1:
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {es[0]} more than once"
            )
        else:
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {key} more than once, as {' and '.join(es)}"
            )
    for (subsystem, es), key in sorted(again.items()):
        if es == (key,):
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {key}, which {shared} lists for "
                f"every subsystem: remove it from {subsystem}"
            )
        else:
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {key} as {' and '.join(es)}, which "
                f"{shared} lists for every subsystem: narrow {' and '.join(es)} in {subsystem} to leave "
                f"{key} out"
            )
    for (subsystem, other, es), key in sorted(extended.items()):
        if es == (key,):
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {key}, which {other}, a subsystem "
                f"that it extends, lists: remove it from {subsystem}"
            )
        else:
            found.append(
                f"the subsystem {subsystem} lists the {kind} setting {key} as {' and '.join(es)}, which "
                f"{other}, a subsystem that it extends, lists: narrow {' and '.join(es)} in {subsystem} "
                f"to leave {key} out"
            )
    return found


def value_problems(subsystems, keys):
    """What is wrong with the lists keys of SUBSYSTEMS, subsystems, such as
    ``observed_from``: a list of messages, for a value that a subsystem lists twice in
    one list, and for a value that a subsystem lists and a subsystem that it extends,
    directly or not, lists in the same list."""
    found = []
    for subsystem in sorted(subsystems):
        extended = lineage(subsystems, subsystem)[1:]
        for key in keys:
            values = subsystems[subsystem].get(key, ())
            for value in sorted({v for v in values if values.count(v) > 1}):
                found.append(
                    f"the subsystem {subsystem} lists {value!r} in {key} more than once"
                )
            for value in dict.fromkeys(values):
                for other in extended:
                    if value in subsystems[other].get(key, ()):
                        found.append(
                            f"the subsystem {subsystem} lists {value!r} in {key}, which {other}, a "
                            f"subsystem that it extends, lists: remove it from {subsystem}"
                        )
    return found


def main(argv=None):
    p = argparse.ArgumentParser(
        description=__doc__.split("\n\n")[0],
        formatter_class=argparse.RawDescriptionHelpFormatter,
    )
    p.add_argument(
        "--repo",
        type=Path,
        default=REPO,
        help="the root of the repository (default: %(default)s)",
    )
    p.add_argument(
        "--conf",
        type=Path,
        default=needs_json.CONF,
        help="the conf.py (default: %(default)s)",
    )
    sub = p.add_subparsers(dest="command", required=True)
    sub.add_parser(
        "check",
        help="fail for a setting that conf.py does not classify, that a subsystem lists "
        "twice, that SHARED and another subsystem list, that a subsystem and a subsystem that it extends list, "
        "or that conf.py both lists and calls unrelated, or for a classification of no setting, and for a "
        "value that a subsystem lists twice in observed_from, when or hostreq_tags, or that a "
        "subsystem that it extends also lists there",
    )
    lister = sub.add_parser("list", help="print the settings of a kind")
    lister.add_argument("kind", choices=["daemon", "cluster"])
    args = p.parse_args(argv)
    try:
        if args.command == "list":
            for key in sorted(settings(args.kind, args.conf, args.repo)):
                print(key)
            return 0
        found = []
        for kind in ("daemon", "cluster"):
            found += problems(
                kind,
                settings(kind, args.conf, args.repo),
                *classification(kind, args.conf),
                shared=needs_json.conf_value("SHARED", args.conf),
                subsystems=needs_json.conf_value("SUBSYSTEMS", args.conf),
            )
        found += value_problems(
            needs_json.conf_value("SUBSYSTEMS", args.conf),
            needs_json.conf_value("spec_subsystem_vocabulary_fields", args.conf),
        )
    except (SourceError, needs_json.ConfError, OSError, KeyError, ValueError) as e:
        print(f"settings.py: {e}", file=sys.stderr)
        return 2
    for message in found:
        print(f"settings.py: {message}", file=sys.stderr)
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(main())
