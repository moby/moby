"""Read the daemon's Go sources: the daemon.json keys of the daemon's configuration, the
fields of a package's structs as paths, the flags that dockerd defines, the iptables and
nftables names that libnetwork creates, string literals, and the names of driver
options.

The program tools/go-sources reads the sources with go/parser and go/types. The
toolchain image installs it as spec-go-sources. Without it, this module runs the
program's source with ``go run``, if a Go toolchain is installed. The program's doc
comment gives the rules by which it reads the sources.
"""

import json
import shutil
import subprocess
from pathlib import Path

#: The name of the program in the toolchain image.
PROGRAM = "spec-go-sources"
#: The source of the program: this file is docs/spec/src/ext/go_sources.py.
SOURCE = Path(__file__).resolve().parents[2] / "tools" / "go-sources"


class SourceError(Exception):
    pass


def _run(*args):
    exe = shutil.which(PROGRAM)
    if exe:
        cmd = [exe, *args]
    elif shutil.which("go"):
        cmd = ["go", "-C", str(SOURCE), "run", ".", *args]
    else:
        raise SourceError(
            f"neither {PROGRAM} nor a Go toolchain is installed: run this in the toolchain image"
        )
    r = subprocess.run(cmd, capture_output=True, text=True, check=False)
    if r.returncode:
        raise SourceError(
            r.stderr.strip() or f"{cmd[0]} exited with status {r.returncode}"
        )
    return r.stdout


def _lines(*args):
    return set(_run(*args).split())


def _json(kind, dirs):
    return json.loads(_run(kind, *(str(Path(d).resolve()) for d in dirs)))


def daemon_keys(repo, directory, root):
    """The daemon.json keys of the struct root of the package in directory, a set. repo
    is the root of the repository, which holds the packages that the structs embed."""
    return _lines(
        "daemon", str(Path(repo).resolve()), str(Path(directory).resolve()), root
    )


def cluster_keys(repo, directory, roots):
    """The cluster settings of the structs of the package in directory, a set: for each
    root, a mapping of a struct's name to the fields that it leaves out, each field of
    the root that is not left out, as a path such as ``Raft.ElectionTick``."""
    return _lines(
        "cluster",
        str(Path(repo).resolve()),
        str(Path(directory).resolve()),
        *(f"{root}={','.join(leave_out)}" for root, leave_out in roots.items()),
    )


def flags(repo, dirs):
    """The names of the flags that the packages under dirs define on a pflag FlagSet,
    and their shorthands, such as "-D", by the types that go/types gives the calls: a
    set. repo is the root of the repository, which vendors pflag and cobra."""
    return set(_json("flags", [repo, *dirs]))


def strings(dirs):
    """The interpreted string literals of the Go files under dirs: a set."""
    return set(_json("strings", dirs))


def chains(repo, dirs):
    """The names of the iptables chains, nftables chains and nftables tables that the
    packages under dirs create on linux, by the types that go/types gives the code that
    creates them: a dict of sets, by the roles ipt-chain, nft-chain and nft-table. A
    name built at run time, such as a chain of each network, is none."""
    return {k: set(v) for k, v in _json("chains", [repo, *dirs]).items()}


def options(dirs):
    """The names of options that the Go files under dirs give, and the suffixes of their
    concatenations, such as ".overlay.vxlanid_list": a pair of sets. The names are the
    string literals, and the values that start with "com.docker." of concatenations of
    a named string and a literal that starts with ".", such as DriverPrefix + ".mtu"."""
    v = _json("options", dirs)
    return set(v["names"]), set(v["suffixes"])
