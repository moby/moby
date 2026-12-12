"""Read the fields of Go structs from Go sources: the daemon.json keys of the daemon's
configuration, and the fields of a package's structs as paths.

The program tools/go-structs parses the sources with go/parser. The toolchain image
installs it as spec-go-structs. Without it, this module runs the program's source with
``go run``, if a Go toolchain is installed. The program's doc comment gives the rules by
which it reads the fields.
"""

import shutil
import subprocess
from pathlib import Path

#: The name of the program in the toolchain image.
PROGRAM = "spec-go-structs"
#: The source of the program: this file is docs/spec/src/ext/go_structs.py.
SOURCE = Path(__file__).resolve().parents[2] / "tools" / "go-structs"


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
    return set(r.stdout.split())


def daemon_keys(repo, directory, root):
    """The daemon.json keys of the struct root of the package in directory, a set. repo
    is the root of the repository, which holds the packages that the structs embed."""
    return _run(
        "daemon", str(Path(repo).resolve()), str(Path(directory).resolve()), root
    )


def cluster_keys(repo, directory, roots):
    """The cluster settings of the structs of the package in directory, a set: for each
    root, a mapping of a struct's name to the fields that it leaves out, each field of
    the root that is not left out, as a path such as ``Raft.ElectionTick``."""
    return _run(
        "cluster",
        str(Path(repo).resolve()),
        str(Path(directory).resolve()),
        *(f"{root}={','.join(leave_out)}" for root, leave_out in roots.items()),
    )
