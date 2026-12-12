"""Semantic roles for the behavior specs, and the checks of what they name.

Each role marks what a piece of inline code is: an API operation, a daemon
flag, a Kconfig symbol, an iptables chain, and so on. It renders as inline code.
Readers of the source, of needs.json and of the output all see the kind of
thing that the text names.

Where a source of truth exists in the repository, the build checks the text of
a role against it, and warns about text that it does not find there.

``:repo-path:`` can name a heading of a Markdown file, as ``path#anchor``: the
anchor is the one that GitHub gives the heading. With text of its own, as
``:repo-path:`text <path#anchor>```, it renders as a link with that text to the
file, which md_needs points at the right place in each output.
"""

import ast
import errno
import fnmatch
import glob
import itertools
import os
import posixpath
import re
import signal
import subprocess

import go_structs
from docutils import nodes
from sphinx.util import logging
from sphinx.util.nodes import split_explicit_title
from sphinx_needs.config import NeedsSphinxConfig
from sphinx_needs.data import SphinxNeedsData
from sphinx_needs.exceptions import NeedsInvalidFilter
from sphinx_needs.filter_common import filter_single_need, quiet_filters
from subsystems import extended_by, inherited, mirror_of, subsystem_of

LOGGER = logging.getLogger(__name__)

#: role name: what it marks. "file" and "program" are Sphinx's own roles.
ROLES = {
    "api-op": "An Engine API operation, METHOD /path",
    "api-field": "A field of an Engine API object",
    "api-query": "A query parameter or filter term of an Engine API request",
    "api-value": "An Engine API field with its value, written field=value",
    "api-event": "An action of an Engine API event",
    "api-error": "Text of the message of an Engine API error response",
    "cli": "A docker CLI command",
    "cli-flag": "A flag of a docker CLI command",
    "dockerd-flag": "A flag of dockerd",
    "daemon-json": "A daemon setting, by its daemon.json key",
    "env": "An environment variable",
    "log": "Text of an entry in the daemon log",
    "driver": "A network or IPAM driver",
    "network": "A network, by name",
    "drvopt": "A driver, network or endpoint option",
    "kconfig": "A Linux kernel configuration option, without CONFIG_",
    "sysctl": "A sysctl",
    "errno": "An errno name",
    "signal": "A signal name",
    "cap": "A Linux capability",
    "netdev": "A network device, by name",
    "link-kind": "A kind of Linux network link",
    "ipt-table": "An iptables or ip6tables table",
    "ipt-chain": "An iptables or ip6tables chain",
    "ipt-target": "An iptables or ip6tables target, or a rule fragment ending in one",
    "nft-table": "An nftables table",
    "nft-chain": "An nftables chain",
    "fwd-zone": "A firewalld zone",
    "fwd-policy": "A firewalld policy",
    "dns-name": "A DNS name, or a pattern of names",
    "rr-type": "A DNS resource record type",
    "rcode": "A DNS response code",
    "resolv-opt": "A resolv.conf directive or option",
    "repo-path": "A path in the moby repository, or a heading of a Markdown file in it as path#anchor",
}

#: The names of errnos and signals, aliases included, as Python's errno and signal
#: modules give them in the toolchain container, which runs Linux.
ERRNOS = frozenset(n for n in dir(errno) if re.fullmatch(r"E[A-Z0-9]+", n))
SIGNALS = frozenset(signal.Signals.__members__)
#: Chains that the kernel defines. conf.py's spec_legacy_chains adds the chains of
#: earlier releases.
BUILTIN_IPT_CHAINS = {"INPUT", "FORWARD", "OUTPUT", "PREROUTING", "POSTROUTING"}


def _make_role(name):
    def role(typ, rawtext, text, lineno, inliner, options=None, content=None):
        text = nodes.unescape(text)
        explicit, title, target = split_explicit_title(text)
        if explicit and name == "repo-path":
            # a link from the repository's root, which md_needs resolves for each output
            node = nodes.reference(rawtext, title, refuri=target, spec_repo_path=True)
            text = target
        else:
            node = nodes.literal(rawtext, text, classes=["spec-role", f"spec-{name}"])
        env = inliner.document.settings.env
        uses = getattr(env, "spec_role_uses", None)
        if uses is None:
            uses = env.spec_role_uses = []
        uses.append((name, text, env.docname, lineno))  # (role, text, docname, lineno)
        return [node], []

    return role


def _openapi_ops(repo):
    path = os.path.join(repo, "api", "openapi.yaml")
    if not os.path.exists(path):
        return None
    import yaml

    with open(path, encoding="utf-8") as f:
        spec = yaml.safe_load(f) or {}
    ops = []
    for p, methods in spec.get("paths", {}).items():
        rx = "^" + re.sub(r"\\\{[^}]*\\\}", "[^/ ]+", re.escape(p)) + "$"
        for m in methods:
            if m in ("get", "post", "put", "delete", "head", "patch"):
                ops.append((m.upper(), re.compile(rx)))
    return ops


def _go_strings(texts):
    """The contents of the double-quoted string literals of texts, Go sources."""
    return {
        m.group(0)[1:-1]
        for text in texts
        for m in GO_STRING.finditer(text)
        if m.group(0)[0] == '"'
    }


#: A call of a pflag FlagSet that defines a flag, or marks one, by its name: on a
#: FlagSet named like ``flags``, or on the one that a cobra command's ``Flags()`` or
#: ``PersistentFlags()`` gives.
FLAG_CALL = re.compile(
    r"(?:\b[A-Za-z_]*[Ff]lags|Flags\(\))\."
    r"(?P<method>[A-Z][A-Za-z0-9]*Var|Var|Bool|String|Int|Int64|Uint|Uint64|Float64|Duration|IP|Count|StringSlice"
    r"|StringArray|IntSlice)(?P<p>P?)\(|(?:\b[A-Za-z_]*[Ff]lags|Flags\(\))\.(?P<mark>MarkDeprecated|MarkHidden)\("
)
GO_STRING = re.compile(r'"(?:[^"\\\n]|\\.)*"|`[^`]*`')
#: A Go constant or variable set to a string literal: ``Name = "value"``, also in a
#: const block.
GO_STRING_DEF = re.compile(
    r'(?<![\w.])([A-Za-z_]\w*)\s*(?:string\s*)?=\s*"((?:[^"\\\n]|\\.)*)"'
)
#: A concatenation of an identifier and a string literal, ``netlabel.Prefix +
#: ".driver"``.
GO_CONCAT = re.compile(
    r'(?:(?<![\w.])([A-Za-z_]\w*)\s*(?:string\s*)?=\s*)?(?<![\w.])(?:[A-Za-z_]\w*\.)?([A-Za-z_]\w*)\s*\+\s*"(\.[^"\\\n]*)"'
)
FLAG_NAME = re.compile(r"[a-z0-9][a-z0-9-]*")


def _go_files(repo, *dirs):
    """The Go sources in dirs of repo, tests left out: their texts by their paths in
    repo."""
    files = {}
    for d in dirs:
        for f in sorted(glob.glob(os.path.join(repo, d, "**", "*.go"), recursive=True)):
            if not f.endswith("_test.go"):
                with open(f, encoding="utf-8", errors="replace") as fh:
                    files[posixpath.relpath(f, repo)] = fh.read()
    return files


def _under(files, *dirs):
    """The texts of files, from _go_files, in dirs."""
    return [
        text
        for path, text in files.items()
        if any(path.startswith(d + "/") for d in dirs)
    ]


def _call_args(text, start):
    """The arguments of the call whose "(" ends at start, as source text, split at the
    commas that are not inside a nested call, literal or composite."""
    args, depth, i, begin = [], 1, start, start
    while i < len(text) and depth:
        c = text[i]
        if c in '"`':
            lit = GO_STRING.match(text, i)
            i = lit.end() if lit else i + 1
            continue
        if c in "([{":
            depth += 1
        elif c in ")]}":
            depth -= 1
            if not depth:
                break
        elif c == "," and depth == 1:
            args.append(text[begin:i].strip())
            begin = i + 1
        i += 1
    args.append(text[begin:i].strip())
    return args


def _dockerd_flags(texts):
    """The names of the flags that dockerd defines in texts, its Go sources, and their
    shorthands, such as "-D". The name is the argument after the variable of an ``XVar``
    call and the first argument of any other call of FLAG_CALL, and the shorthand of an
    ``XP`` call follows the name: a string literal, or a constant set to one, such as
    FlagTLS."""
    consts = {
        name: value for text in texts for name, value in GO_STRING_DEF.findall(text)
    }

    def value(arg):
        return (
            arg[1:-1]
            if GO_STRING.fullmatch(arg)
            else consts.get(arg.rsplit(".", 1)[-1], "")
        )

    flags = set()
    for text in texts:
        for m in FLAG_CALL.finditer(text):
            args = _call_args(text, m.end())
            i = 1 if m.group("method") and m.group("method").endswith("Var") else 0
            if len(args) > i and FLAG_NAME.fullmatch(value(args[i])):
                flags.add(value(args[i]))
            if (
                m.group("p")
                and len(args) > i + 1
                and re.fullmatch(r"[A-Za-z]", value(args[i + 1]))
            ):
                flags.add("-" + value(args[i + 1]))
    return flags


def _go_option_names(texts):
    """The string literals of texts, Go sources; the values of their concatenations of a
    named string and a literal that starts with ".", such as DriverPrefix + ".mtu",
    where DriverPrefix is Prefix + ".driver" and Prefix is "com.docker.network"; and the
    suffixes of those concatenations, such as ".overlay.vxlanid_list". A name has each
    value that some package gives it."""
    literals = _go_strings(texts)
    values = {}
    for text in texts:
        for name, value in GO_STRING_DEF.findall(text):
            values.setdefault(name, set()).add(value)
    concats = [m.groups() for text in texts for m in GO_CONCAT.finditer(text)]
    names, suffixes = set(), set()
    for _ in range(4):  # a concatenation of a concatenation, a few levels deep
        for target, prefix, suffix in concats:
            for value in list(values.get(prefix, ())):
                if target:
                    values.setdefault(target, set()).add(value + suffix)
                # only the concatenations that make Docker's own options, not file names
                # such as path + ".hash"
                if value.startswith("com.docker."):
                    names.add(value + suffix)
                    suffixes.add(suffix)
    return literals | names, suffixes


def _known_option(opt, options, bare):
    """Whether opt is an option that the Go sources name: in full, or as the end of a
    driver's suffix of a concatenation, such as vxlanid_list, the end of
    ".overlay.vxlanid_list". A name without a dot, such as parent, is one of bare,
    libnetwork's string literals: the daemon's other literals include words such as
    sock, which name no option. A word that is a literal of libnetwork, such as json,
    passes."""
    names, suffixes = options
    if not opt or opt.startswith(".") or opt.endswith("."):
        return False
    # the end of a driver's own suffix, such as ".overlay.vxlanid_list": not "mtu", the
    # end of ".mtu"
    return (opt in names if "." in opt else opt in bare) or any(
        s.endswith("." + opt) and s.count(".") > 1 for s in suffixes
    )


def _docker_chains(strings):
    """The names among strings that have the form of Docker's own iptables chains,
    DOCKER-INGRESS, and of its nftables chains and tables, docker-overlay."""
    ipt = {s for s in strings if re.fullmatch(r"DOCKER(?:-[A-Z0-9]+)*", s)}
    nft = {s for s in strings if re.fullmatch(r"docker(?:-[a-z0-9]+)+", s)}
    return ipt, nft


class GitError(Exception):
    pass


def _tracked_paths(repo):
    """The files that git tracks in repo, and their directories. GitError where git
    cannot list them: repo is not a git checkout, or its Git directory is not readable,
    as for a linked worktree whose common Git directory is not mounted in the
    container."""
    try:
        r = subprocess.run(
            ["git", "-c", "safe.directory=*", "-C", repo, "ls-files", "-z"],
            capture_output=True,
            check=False,
        )
    except OSError as e:
        raise GitError(str(e)) from None
    if r.returncode != 0:
        raise GitError(
            r.stderr.decode("utf-8", "replace").strip()
            or f"git exited with {r.returncode}"
        )
    paths = {"."}
    for f in r.stdout.decode("utf-8", "replace").split("\0"):
        while f and f not in paths:
            paths.add(f)
            f = posixpath.dirname(f)
    return paths


def _repo_path_exists(repo, text, tracked=None):
    """Whether text names a path in the repository, compared case by case, as on Linux,
    and one that git tracks where tracked, from _tracked_paths, is given: not a build
    output or a file of the developer's own. A path that ends with "/" names a
    directory."""
    if text.startswith("/"):
        return False
    is_dir = text.endswith("/")
    rel = posixpath.normpath(text)
    if rel == ".." or rel.startswith("../"):
        return False
    if glob.has_magic(rel):
        # glob compares a part without wildcards as the file system does:
        # case-insensitively on macOS
        return any(
            _repo_path_exists(
                repo, os.path.relpath(m, repo) + ("/" if is_dir else ""), tracked
            )
            for m in glob.glob(os.path.join(repo, rel))
        )
    if tracked is not None and rel not in tracked:
        return False
    path = repo
    for part in rel.split("/"):
        if part == ".":
            continue
        try:
            if part not in os.listdir(path):
                return False
        except NotADirectoryError:
            return False
        path = os.path.join(path, part)
    return os.path.isdir(path) if is_dir else True


def github_slug(heading):
    """The anchor that GitHub gives a Markdown heading, before a suffix for a repeated
    heading: the text as it renders, in lowercase, without punctuation other than "-"
    and "_", with each space replaced by "-"."""
    text = re.sub(
        r"!?\[([^\]]*)\]\([^)]*\)", r"\1", heading
    )  # a link or image shows its text
    text = re.sub(r"<[^>]+>", "", text)
    return re.sub(r"[^\w\- ]", "", text.strip().lower()).replace(" ", "-")


def markdown_anchors(text):
    """The anchors that GitHub gives the headings of the Markdown text, a repeated one
    with "-1", "-2" and so on."""
    anchors, count = set(), {}
    fence = None
    lines = text.splitlines()
    for i, line in enumerate(lines):
        m = re.match(r" {0,3}(`{3,}|~{3,})", line)
        if fence:
            if m and m.group(1)[0] == fence[0] and len(m.group(1)) >= len(fence):
                fence = None
            continue
        if m:
            fence = m.group(1)
            continue
        m = re.match(r" {0,3}#{1,6}(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$", line)
        if m:
            heading = m.group(1) or ""
        elif (
            line.strip()
            and not line.startswith("    ")
            and i + 1 < len(lines)
            and re.fullmatch(r" {0,3}(=+|-+)[ \t]*", lines[i + 1])
        ):
            heading = line
        else:
            continue
        slug = github_slug(heading)
        n = count.get(slug, 0)
        count[slug] = n + 1
        anchors.add(slug if n == 0 else f"{slug}-{n}")
    return anchors


def _repo_anchor_problem(repo, path, anchor):
    """Why path#anchor names no heading of a Markdown file of the repository, or
    None."""
    if not path.endswith(".md"):
        return "an anchor names a heading of a Markdown file, which this path is not"
    try:
        with open(os.path.join(repo, path), encoding="utf-8") as f:
            anchors = markdown_anchors(f.read())
    except OSError:
        return None  # the path check reports it
    if anchor not in anchors:
        return f"no heading of {path} has the anchor {anchor!r}"
    return None


def _golden_names(repo, subdir):
    """The tables and the chains that the reference rulesets in subdir show."""
    tables, chains = set(), set()
    for f in glob.glob(
        os.path.join(
            repo, "integration", "network", "bridge", subdir, "generated", "*.md"
        )
    ):
        with open(f, encoding="utf-8") as fh:
            text = fh.read()
        chains.update(re.findall(r"(?m)^\s*Chain ([A-Za-z0-9_-]+)", text))
        chains.update(re.findall(r"(?m)^\s*-N ([A-Za-z0-9_-]+)", text))
        chains.update(re.findall(r"chain ([A-Za-z0-9_-]+) \{", text))
        tables.update(re.findall(r"table [a-z0-9]+ ([A-Za-z0-9_-]+) \{", text))
    return tables, chains


def _kernel_options(env):
    """The kernel options of the host requirements."""
    return {
        o
        for need in SphinxNeedsData(env).get_needs_view().values()
        if need["type"] == "hostreq"
        for o in need.get("kernel_options") or []
    }


#: The source of truth of each role that the build checks against a file of the
#: repository, which the check cannot do without.
SOURCES = {
    "api-op": "api/openapi.yaml",
    "ipt-chain": "the reference rulesets in integration/network/bridge/iptablesdoc",
    "nft-chain": "the reference rulesets in integration/network/bridge/nftablesdoc",
    "nft-table": "the reference rulesets in integration/network/bridge/nftablesdoc",
}


def check(app, env):
    uses = getattr(env, "spec_role_uses", [])
    if not uses:
        return
    repo = app.config.spec_repo_root
    if not repo or not os.path.isdir(repo):
        LOGGER.warning(
            f"spec_repo_root {repo!r} is not a directory: the build cannot check the text of the roles",
            type="spec",
            subtype="role",
        )
        return
    ops = _openapi_ops(repo)
    kconfig = _kernel_options(env)
    go = _go_files(repo, "daemon", "api/types", "cmd/dockerd")
    drvopts = _go_option_names(_under(go, "daemon", "api/types"))
    dockerd = _dockerd_flags(
        _under(go, "cmd/dockerd", "daemon/command", "daemon/config")
    )
    ipt_golden = _golden_names(repo, "iptablesdoc")[1]
    nft_tables, nft_chains = _golden_names(repo, "nftablesdoc")
    missing = {
        role
        for role, ok in (
            ("api-op", ops is not None),
            ("ipt-chain", ipt_golden),
            ("nft-chain", nft_tables or nft_chains),
            ("nft-table", nft_tables or nft_chains),
        )
        if not ok
    }
    ipt = ipt_golden | BUILTIN_IPT_CHAINS | set(app.config.spec_legacy_chains)
    seen = set()
    # Chains and tables that no reference ruleset shows, such as those of overlay
    # networks and ingress, are found among libnetwork's string literals of the form of
    # Docker's own names.
    try:
        tracked, untracked_why = _tracked_paths(repo), None
    except GitError as e:
        tracked, untracked_why = None, str(e)
    libnet = _go_strings(_under(go, "daemon/libnetwork"))
    libnet_ipt, libnet_nft = _docker_chains(libnet)
    daemon_json = None  # read on first use
    for role, text, docname, lineno in uses:
        text = " ".join(text.split())
        key = (role, text)
        if key in seen:
            continue
        seen.add(key)
        if role in missing:
            missing.discard(role)
            LOGGER.warning(
                f":{role}: is checked against {SOURCES[role]}, which the repository does not have",
                location=(docname, lineno),
                type="spec",
                subtype="role",
            )
        problem = None
        if role == "api-op":
            m = re.match(r"^([A-Z]+) (/\S*)$", text)
            if not m or not any(
                meth == m.group(1) and rx.match(m.group(2).split("?")[0])
                for meth, rx in ops or ()
            ):
                problem = "no such operation in api/openapi.yaml"
        elif role == "kconfig":
            # the README names the prefix itself, as :kconfig:`CONFIG_`
            if text == "CONFIG_":
                pass
            elif text.startswith("CONFIG_"):
                problem = "written with its CONFIG_ prefix, which the role leaves out"
            elif text not in kconfig:
                problem = "not in the kernel_options of any host requirement"
        elif role == "drvopt":
            opt = text.split("=", 1)[0]
            if not (
                any(fnmatch.fnmatchcase(n, opt) for n in drvopts[0])
                if "*" in opt
                else _known_option(opt, drvopts, libnet)
            ):
                problem = "no Go string literal in the daemon names this option"
        elif role == "dockerd-flag":
            flag = text.split("=", 1)[0].split(" ", 1)[0]
            flag = flag.removeprefix("--")
            if flag not in dockerd:
                problem = "dockerd defines no such flag"
        elif role == "daemon-json":
            if daemon_json is None:
                try:
                    source = app.config.spec_daemon_settings
                    daemon_json = go_structs.daemon_keys(
                        repo, os.path.join(repo, source["package"]), source["root"]
                    )
                except go_structs.SourceError as e:
                    daemon_json = frozenset()
                    LOGGER.warning(
                        f":daemon-json: is checked against the daemon.json keys of the sources, which "
                        f"the build cannot read: {e}",
                        location=(docname, lineno),
                        type="spec",
                        subtype="role",
                    )
            if daemon_json and text not in daemon_json:
                problem = "the daemon's configuration has no such daemon.json key"
        elif role == "ipt-chain":
            if text not in ipt and text not in libnet_ipt:
                problem = "no reference ruleset in integration/network/bridge/iptablesdoc has this chain"
        elif role in ("nft-chain", "nft-table"):
            # libnetwork's names of the form of Docker's own count for both: their form
            # does not say which they are
            if (
                text not in (nft_tables if role == "nft-table" else nft_chains)
                and text not in libnet_nft
            ):
                problem = "no reference ruleset in integration/network/bridge/nftablesdoc has this name"
        elif role == "repo-path":
            if untracked_why:
                LOGGER.warning(
                    f":repo-path: is checked against the files that git tracks, which git cannot list: {untracked_why}",
                    location=(docname, lineno),
                    type="spec",
                    subtype="role",
                )
                untracked_why = None
            path, _, anchor = text.partition("#")
            if not _repo_path_exists(repo, path, tracked):
                problem = (
                    "no such path in the repository, or one that git does not track"
                )
            elif anchor:
                problem = _repo_anchor_problem(repo, path, anchor)
        elif role == "errno" and text not in ERRNOS:
            problem = "not a known errno name"
        elif role == "signal" and text not in SIGNALS:
            problem = "not a known signal name"
        if problem:
            LOGGER.warning(
                f":{role}:`{text}`: {problem}",
                location=(docname, lineno),
                type="spec",
                subtype="role",
            )


NEED_REF = re.compile(r":need:`(?:[^`<]*<)?([A-Z0-9-]+)>?`")


def _category(need, category_links):
    """The category of an expectation: by the first of category_links, conf.py's (link,
    category) pairs, that it has; else detector."""
    if need["type"] != "expectation":
        return None
    return next((c for link, c in category_links if need.get(link)), "detector")


def set_categories(app, needs):
    """Give each expectation the category that its links give, before the needextend
    directives, whose filters can select by it. A written category is a warning."""
    for need in needs.values():
        if need.get("category"):
            LOGGER.warning(
                f"{need['id']}: category is written; it is computed from the links, never written",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="category",
            )
        need["category"] = _category(need, app.config.spec_category_links)


def check_links(app, needs):
    """Rules README.rst and authoring.rst state that the schema cannot express:

    - an item's category is still the one that its links give after the needextend
      directives: a needextend neither writes a category nor adds a link that changes
      it;
    - a host requirement's kernel options are written without their CONFIG_ prefix;
    - an expectation's :need: references to ceilings agree with its ``within`` links
      (each referenced ceiling is linked);
    - an expectation does not need a host requirement of none of the expectation's
      platforms;
    - an ID does not use a word that spec_reserved_ids reserves for the items of the
      tooling's tests;
    - a host requirement's ``when`` names only settings, and its ``tags`` only tags
      (``hostreq_tags``), that its subsystem, a subsystem that it extends, or the entry
      spec_shared_subsystem, lists in spec_subsystems.
    """
    reserved = app.config.spec_reserved_ids
    subsystems = app.config.spec_subsystems
    shared = app.config.spec_shared_subsystem
    for need in needs.values():
        loc = (need["docname"], need["lineno"])
        subsystem = subsystem_of(need["docname"], subsystems)
        listed = inherited(subsystems, subsystem, "when", shared) or ()
        for setting in need.get("when") or []:
            if setting not in listed:
                LOGGER.warning(
                    f"{need['id']}: when names {setting!r}, which the subsystem {subsystem!r} does not list",
                    location=loc,
                    type="spec",
                    subtype="when",
                )
        if need["type"] == "hostreq":
            listed = inherited(subsystems, subsystem, "hostreq_tags", shared) or ()
            for tag in need.get("tags") or []:
                if tag not in listed:
                    LOGGER.warning(
                        f"{need['id']}: tags names {tag!r}, which the subsystem {subsystem!r} does not "
                        f"list in hostreq_tags",
                        location=loc,
                        type="spec",
                        subtype="tags",
                    )
        if reserved and re.match(reserved, need["id"]):
            LOGGER.warning(
                f"{need['id']}: the word TEST in this place of an ID is reserved for the items of the tooling's tests",
                location=loc,
                type="spec",
                subtype="id",
            )
        category = _category(need, app.config.spec_category_links)
        if (need.get("category") or None) != category:
            LOGGER.warning(
                f"{need['id']}: a needextend makes the category {need.get('category')!r} where its "
                f"links make it {category!r}: the category is computed before the needextend "
                f"directives, which neither write it nor change the links it depends on",
                location=loc,
                type="spec",
                subtype="category",
            )
        for option in need.get("kernel_options") or []:
            if option.startswith("CONFIG_"):
                LOGGER.warning(
                    f"{need['id']}: kernel option {option} is written with its CONFIG_ prefix",
                    location=loc,
                    type="spec",
                    subtype="kconfig",
                )
        if need["type"] != "expectation":
            continue
        within = set(need.get("within") or [])
        for ref in NEED_REF.findall(need.get("content") or ""):
            target = needs.get(ref)
            if target is not None and target["type"] == "ceiling" and ref not in within:
                LOGGER.warning(
                    f"{need['id']}: names the ceiling {ref} but does not link it with within",
                    location=loc,
                    type="spec",
                    subtype="ceiling",
                )
        platforms = set(need.get("platforms") or [])
        for req in need.get("requires") or []:
            target = needs.get(req)
            if (
                target is not None
                and platforms
                and not platforms & set(target.get("platforms") or [])
            ):
                LOGGER.warning(
                    f"{need['id']}: needs {req}, a host requirement of none of its platforms",
                    location=loc,
                    type="spec",
                    subtype="platform",
                )


def _values(need, field):
    value = need.get(field)
    if not value:
        return []
    return value if isinstance(value, list) else [value]


def check_vocabularies(app, needs):
    """contributing.rst's rule that a vocabulary has no value that no spec uses: each
    value of spec_vocabulary_fields is used by an item, and each value that a subsystem
    lists in spec_subsystems is used by an item of that subsystem or of a subsystem that
    extends it, or, for the entry spec_shared_subsystem, by an item of any subsystem.
    For a field of spec_vocabulary_item_types, only the items of the types that it lists
    count. Also a subsystem that lists a value that the entry spec_shared_subsystem
    lists for every subsystem."""
    used, by_subsystem = {}, {}
    subsystems = app.config.spec_subsystems
    shared = app.config.spec_shared_subsystem
    item_types = app.config.spec_vocabulary_item_types
    for need in needs.values():
        subsystem = subsystem_of(need["docname"], subsystems)
        for field in app.config.spec_vocabulary_fields:
            if field in item_types and need["type"] not in item_types[field]:
                continue
            values = _values(need, field)
            used.setdefault(field, set()).update(values)
            by_subsystem.setdefault((subsystem, field), set()).update(values)
    for field, values in app.config.spec_vocabulary_fields.items():
        for value in values:
            if value not in used.get(field, ()):
                LOGGER.warning(
                    f"conf.py: the vocabulary of {field} has the value {value!r}, which no item uses",
                    type="spec",
                    subtype="vocabulary",
                )
    for subsystem, v in subsystems.items():
        users = extended_by(subsystems, subsystem, shared)
        for key, field in app.config.spec_subsystem_vocabulary_fields.items():
            for value in v.get(key, ()):
                if subsystem != shared and value in subsystems.get(shared, {}).get(
                    key, ()
                ):
                    LOGGER.warning(
                        f"conf.py: the subsystem {subsystem!r} lists {value!r} in {key}, which {shared!r} "
                        f"lists for every subsystem: remove it from {subsystem!r}",
                        type="spec",
                        subtype="vocabulary",
                    )
                if not any(value in by_subsystem.get((s, field), ()) for s in users):
                    LOGGER.warning(
                        f"conf.py: the subsystem {subsystem!r} lists {value!r} in {key}, which no item "
                        f"of the subsystem, or of a subsystem that extends it, uses",
                        type="spec",
                        subtype="vocabulary",
                    )


def parse_filter(expression):
    """The syntax tree of a filter of Sphinx-Needs, a Python expression, or None for a
    filter that is no Python expression. Sphinx-Needs reads past leading spaces and
    tabs, and so does this."""
    try:
        return ast.parse(expression.lstrip(" \t"), mode="eval")
    except (SyntaxError, ValueError):
        return None


def compared_strings(tree, name, sequence=False, positive=False):
    """The strings that a filter of Sphinx-Needs, parsed by parse_filter, compares with
    the field name for equality or membership. For a string field: ``docname == "a/b"``
    and ``docname in ["a/b", "a/c"]``. For a list field (sequence): ``"Title" in
    sections``, ``sections[0] == "Title"``, ``sections[0] in ["A", "B"]`` and ``sections
    == ["A", "B"]``. Other forms, such as a substring test (``"a/" in docname``), a
    slice of a string field or a method call, give no strings, and so does a filter that
    does not parse (None). With positive, only the strings of comparisons under an even
    number of negations, counting each ``not``, ``!=`` and ``not in``: ``not "A" in f``
    and ``not ("A" in f or "B" in f)`` give no strings, and ``not "A" not in f`` gives
    "A". A comparison with False, such as ``("A" in f) == False`` or ``("A" in f) is not
    True``, counts as a negation, and ``==`` and ``!=`` read 0 and 1 as False and True.
    The condition of an if-expression counts as a negation only where the if-expression,
    under the negations that hold it, cannot be true when the condition holds: where its
    value is then a false constant under an even number of negations, or a true constant
    under an odd number. ``False if "A" in f else True`` and ``not (True if "A" in f
    else id == "X")`` give no strings, and ``id == "X" if "A" in f else False`` gives
    "A"."""
    if tree is None:
        return []

    def is_name(node):
        return isinstance(node, ast.Name) and node.id == name

    def is_scalar(node):
        """The node is one value of the field: the field itself, or one item of a list
        field."""
        if not sequence:
            return is_name(node)
        return (
            isinstance(node, ast.Subscript)
            and not isinstance(node.slice, ast.Slice)
            and is_name(node.value)
        )

    def is_list(node):
        """The node is a list of values of a list field: the field itself, or a slice of
        it."""
        return sequence and (
            is_name(node)
            or (
                isinstance(node, ast.Subscript)
                and isinstance(node.slice, ast.Slice)
                and is_name(node.value)
            )
        )

    def string(node):
        return (
            [node.value]
            if isinstance(node, ast.Constant) and isinstance(node.value, str)
            else []
        )

    def collection(node):
        if isinstance(node, (ast.List, ast.Tuple, ast.Set)):
            return [s for e in node.elts for s in string(e)]
        return []

    def boolean(node, op):
        """The node is True or False, or, for ``==`` and ``!=``, a number equal to one
        of them."""
        if not isinstance(node, ast.Constant):
            return False
        if isinstance(op, (ast.Eq, ast.NotEq)):
            return type(node.value) in (bool, int, float) and node.value in (0, 1)
        return isinstance(node.value, bool)

    def selects(node, negated):
        """The value node, under the negations that hold it, can make the filter true:
        it is no constant, or a constant whose truth differs from negated."""
        return not isinstance(node, ast.Constant) or bool(node.value) != negated

    def compares(node, negated):
        """The comparisons under node, each with whether an odd number of negations hold
        it. An ``and`` or ``or`` keeps the polarity of its operands (De Morgan)."""
        if isinstance(node, ast.UnaryOp) and isinstance(node.op, ast.Not):
            yield from compares(node.operand, not negated)
            return
        if (
            isinstance(node, ast.Compare)
            and len(node.ops) == 1
            and isinstance(node.ops[0], (ast.Eq, ast.NotEq, ast.Is, ast.IsNot))
            and boolean(node.left, node.ops[0])
            != boolean(node.comparators[0], node.ops[0])
        ):
            # a comparison with True or False: its other operand, negated where it must
            # be false
            constant, operand = (
                (node.left, node.comparators[0])
                if boolean(node.left, node.ops[0])
                else (node.comparators[0], node.left)
            )
            equal = isinstance(node.ops[0], (ast.Eq, ast.Is))
            yield from compares(operand, negated != (equal != bool(constant.value)))
            return
        if isinstance(node, ast.IfExp):
            # the filter can hold where the condition holds and the body can select, or
            # where it does not and the alternative can: the negations that hold the
            # if-expression apply to its value, not to its condition. Without positive,
            # each comparison once.
            polarities = [
                p
                for p, value in ((False, node.body), (True, node.orelse))
                if selects(value, negated)
            ]
            for p in polarities if positive else polarities[:1] or [False]:
                yield from compares(node.test, p)
            yield from compares(node.body, negated)
            yield from compares(node.orelse, negated)
            return
        if isinstance(node, ast.Compare):
            yield node, negated
        for child in ast.iter_child_nodes(node):
            yield from compares(child, negated)

    found = []
    for node, negated in compares(tree, False):
        operands = [node.left, *node.comparators]
        for op, (left, right) in zip(
            node.ops, itertools.pairwise(operands), strict=True
        ):
            if positive and negated != isinstance(op, (ast.NotEq, ast.NotIn)):
                continue
            if isinstance(op, (ast.Eq, ast.NotEq)):
                for x, y in ((left, right), (right, left)):
                    if is_scalar(x):
                        found.extend(string(y))
                    elif is_list(x):
                        found.extend(collection(y))
            elif isinstance(op, (ast.In, ast.NotIn)):
                if is_list(right):
                    found.extend(string(left))
                elif is_scalar(left):
                    found.extend(collection(right))
    return found


def section_titles(tree):
    """The section titles that a parsed filter compares with ``sections``: as in
    ``"Title" in sections`` or ``sections[0] == "Title"``."""
    return compared_strings(tree, "sections", sequence=True)


def docnames(tree):
    """The document names that a parsed filter compares with ``docname``: as in
    ``docname == "a/b"`` or ``docname in ["a/b", "a/c"]``."""
    return compared_strings(tree, "docname")


def reported_by_sphinx_needs(tree, extend, needs, config):
    """Whether Sphinx-Needs reports the filter of a needextend itself: the filter is no
    Python expression (tree is None), or it fails on at least one item, such as for a
    name that no field has, or for a constant. Sphinx-Needs evaluates the filter on the
    items before any needextend changes them, and this evaluates it on the items after;
    a filter that fails on the one and not on the other is not seen."""
    if tree is None:
        return True
    with quiet_filters():
        for need in needs.values():
            try:
                filter_single_need(
                    need,
                    config,
                    extend["filter"],
                    needs.values(),
                    origin_docname=extend["docname"],
                )
            except NeedsInvalidFilter:
                return True
    return False


def check_placement(needs, subsystems):
    """authoring.rst's placement rule for a defect: it sits in the section that holds
    most of the expectations that it narrows or concerns (or, if none, that pin it), and
    next to one of them, to one of their exact or CLI forms, or to one of its own forms,
    with only defects between. A section of a document that mirrors another
    (subsystems.mirror_of) counts as the section with the same path of titles
    (README.rst: the titles below the document title) in the mirrored document. A
    section is its path of titles, not its own title alone, so two subsections of one
    title under different sections are two sections. The defect must be next to one of
    these items only when one of its targets (or, if none, of the items that pin it)
    sits directly under its own heading. A defect that is the exact form of another
    spec's expectation is exempt."""
    exp = {i: n for i, n in needs.items() if n.get("type") == "expectation"}
    item_docs = {n["docname"] for n in needs.values() if n.get("docname")}
    mirrored = {d: mirror_of(d, subsystems, item_docs) for d in item_docs}

    def area(n):
        # sections runs from the innermost title out to the document title, which a
        # mirror does not share
        s = (n.get("sections") or [""])[:-1]
        return mirrored[n["docname"]], tuple(s)

    groups = {}
    for i in sorted(exp, key=lambda i: (exp[i]["docname"], exp[i]["lineno"])):
        groups.setdefault(
            (exp[i]["docname"], tuple(exp[i].get("sections") or ())), []
        ).append(i)
    forms, pinned_by = {}, {}
    for i, n in exp.items():
        for t in (n.get("exact_form_of") or []) + (n.get("cli_for") or []):
            forms.setdefault(t, set()).add(i)
        for t in n.get("pins") or []:
            pinned_by.setdefault(t, set()).add(i)
    for i, n in exp.items():
        if n.get("category") != "defect":
            continue
        ef = n.get("exact_form_of") or []
        if ef and ef[0].split("-")[0] != i.split("-")[0]:
            continue
        targets = {
            t for t in (n.get("narrows") or []) + (n.get("concerns") or []) if t in exp
        }
        base = targets or pinned_by.get(i, set())
        if not base:
            continue
        count = {}
        for t in base:
            count[area(exp[t])] = count.get(area(exp[t]), 0) + 1
        if count.get(area(n), 0) != max(count.values()):
            # a section of another document is named with its document
            best = sorted(
                (f"{a[0]}: " if a[0] != area(n)[0] and a[1] else "")
                + " > ".join(reversed(a[1]))
                or a[0]
                for a, c in count.items()
                if c == max(count.values())
            )
            LOGGER.warning(
                f"{i}: a defect sits in the section that holds most of what it narrows or concerns: {', '.join(best)}",
                location=(n["docname"], n["lineno"]),
                type="spec",
                subtype="placement",
            )
            continue
        near = (
            set(base)
            | pinned_by.get(i, set())
            | forms.get(i, set())
            | set(ef)
            | set(n.get("cli_for") or [])
        )
        for t in targets:
            near |= forms.get(t, set())
        group = groups[(n["docname"], tuple(n.get("sections") or ()))]
        if not base & set(group):
            continue
        k = group.index(i)
        ok = False
        for step in (-1, 1):
            j = k + step
            while 0 <= j < len(group):
                if group[j] in near:
                    ok = True
                    break
                if exp[group[j]].get("category") != "defect":
                    break
                j += step
        if not ok:
            LOGGER.warning(
                f"{i}: a defect sits next to what it narrows or concerns, a form of it, or its own "
                "form, with only defects between",
                location=(n["docname"], n["lineno"]),
                type="spec",
                subtype="placement",
            )


def check_graph(app, needs):
    """Rules of authoring.rst's Links section that the schema cannot express:

    - a defect narrows or concerns at least one expectation, or is pinned by one;
    - a requirement that does not violate spec_stable_principle is refined by an
      expectation, or violated by a defect: a defect covers a clause that the daemon
      meets in no case;
    - a needextend filter selects at least one item;
    - a needextend filter that selects by section names the title of a section that
      holds an item, and one that selects by document names a document that exists
      (compared_strings gives the forms that are read), even where the filter selects
      other items;
    - a defect sits where authoring.rst's placement rule puts it (check_placement);
    - the links between items and the :need: references in item text form a directed
      acyclic graph.
    """
    # every link type that an author writes: the ones that Sphinx-Needs derives repeat
    # others
    fields = {"links"} | {
        link
        for t in app.config.needs_types
        for link, spec in (t.get("links") or {}).items()
        if "derive" not in spec
    }
    pinned = {}
    for need in needs.values():
        for target in need.get("pins") or []:
            pinned.setdefault(target, []).append(need["id"])
    graph = {}
    for need in needs.values():
        out = set()
        for f in fields:
            out.update(r for r in (need.get(f) or []) if r in needs and r != need["id"])
        out.update(
            r
            for r in NEED_REF.findall(need.get("content") or "")
            if r in needs and r != need["id"]
        )
        graph[need["id"]] = out
        if (
            need.get("category") == "defect"
            and not (need.get("narrows") or need.get("concerns"))
            and not pinned.get(need["id"])
        ):
            LOGGER.warning(
                f"{need['id']}: a defect narrows or concerns an expectation, or is pinned by one",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="defect",
            )
    covered = set()
    for need in needs.values():
        if need.get("type") != "expectation":
            continue
        # an expectation that violates is a defect
        covered.update(need.get("refines") or [])
        covered.update(need.get("violates") or [])
    stable = app.config.spec_stable_principle
    for need in needs.values():
        if (
            need.get("type") == "req"
            and stable not in (need.get("violates") or [])
            and need["id"] not in covered
        ):
            LOGGER.warning(
                f"{need['id']}: a requirement is refined by an expectation, or violated by a defect",
                location=(need["docname"], need["lineno"]),
                type="spec",
                subtype="requirement",
            )
    titles = {t for need in needs.values() for t in need.get("sections") or []}
    # the needextends that selected at least one item, by location: Sphinx-Needs records
    # a modification of each item that a needextend selects
    selected = {
        (m.docname, m.lineno) for need in needs.values() for m in need.modifications
    }
    config = NeedsSphinxConfig(app.config)
    for extend in SphinxNeedsData(app.env).get_or_create_extends().values():
        location = (extend["docname"], extend["lineno"])
        tree = None if extend["filter_is_id"] else parse_filter(extend["filter"])
        named = False
        for title in section_titles(tree):
            if title not in titles:
                named = True
                LOGGER.warning(
                    f"a needextend selects the section {title!r}, which holds no item: a filter "
                    "names the title of a section",
                    location=location,
                    type="spec",
                    subtype="needextend",
                )
        for docname in docnames(tree):
            if docname not in app.env.found_docs:
                named = True
                LOGGER.warning(
                    f"a needextend selects the document {docname!r}, which does not exist: a filter "
                    "names a document by its path under src, without .rst",
                    location=location,
                    type="spec",
                    subtype="needextend",
                )
        # Sphinx-Needs reports an ID that names no item, and a filter that it cannot
        # evaluate; a warning above names the cause already
        if (
            not extend["filter_is_id"]
            and not named
            and location not in selected
            and not reported_by_sphinx_needs(tree, extend, needs, config)
        ):
            LOGGER.warning(
                f"a needextend selects no item: no item matches its filter: {extend['filter']}",
                location=location,
                type="spec",
                subtype="needextend",
            )
    check_placement(needs, app.config.spec_subsystems)
    # Tarjan's algorithm, iterative
    index, low, stack, on, comps, counter = {}, {}, [], set(), [], [0]

    def visit(v):
        index[v] = low[v] = counter[0]
        counter[0] += 1
        stack.append(v)
        on.add(v)

    for root, edges in graph.items():
        if root in index:
            continue
        work = [(root, iter(sorted(edges)))]
        visit(root)
        while work:
            v, it = work[-1]
            w = next(it, None)
            if w is not None:
                if w not in index:
                    visit(w)
                    work.append((w, iter(sorted(graph[w]))))
                elif w in on:
                    low[v] = min(low[v], index[w])
                continue
            work.pop()
            if work:
                low[work[-1][0]] = min(low[work[-1][0]], low[v])
            if low[v] == index[v]:
                comp = []
                while True:
                    x = stack.pop()
                    on.discard(x)
                    comp.append(x)
                    if x == v:
                        break
                if len(comp) > 1:
                    comps.append(sorted(comp))
    for comp in comps:
        first = needs[comp[0]]
        LOGGER.warning(
            f"links form a cycle among {', '.join(comp)}: link each relation in one direction only",
            location=(first["docname"], first["lineno"]),
            type="spec",
            subtype="cycle",
        )


def setup(app):
    app.connect("needs-before-post-processing", set_categories)
    app.connect("needs-before-sealing", check_links)
    app.connect("needs-before-sealing", check_graph)
    app.connect("needs-before-sealing", check_vocabularies)
    app.add_config_value("spec_repo_root", "", "env")
    app.add_config_value("spec_legacy_chains", [], "env")
    app.add_config_value("spec_daemon_settings", {}, "env")
    app.add_config_value("spec_reserved_ids", "", "env")
    app.add_config_value("spec_subsystems", {}, "env")
    app.add_config_value("spec_vocabulary_fields", {}, "env")
    app.add_config_value("spec_vocabulary_item_types", {}, "env")
    app.add_config_value("spec_subsystem_vocabulary_fields", {}, "env")
    app.add_config_value("spec_category_links", [], "env")
    app.add_config_value("spec_stable_principle", "", "env")
    for name in ROLES:
        app.add_role(name, _make_role(name))

    def purge(app, env, docname):
        env.spec_role_uses = [
            u for u in getattr(env, "spec_role_uses", []) if u[2] != docname
        ]

    def merge(app, env, docnames, other):
        env.spec_role_uses = getattr(env, "spec_role_uses", []) + [
            u for u in getattr(other, "spec_role_uses", []) if u[2] in docnames
        ]

    app.connect("env-purge-doc", purge)
    app.connect("env-merge-info", merge)
    app.connect("env-check-consistency", check)
    return {"parallel_read_safe": True, "parallel_write_safe": True}
