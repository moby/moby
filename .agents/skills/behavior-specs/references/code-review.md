# Code review

Run this review for a change under `docs/spec` that edits code or configuration: `src/conf.py`,
`src/ext/`, `tools/`, `tests/`, the `Makefile`, the `Dockerfile`, `pyproject.toml`, the
requirements files, or the CI job `validate-specs` in `.github/workflows/test.yml`.

Fill in `{CHECKOUT}`, `{BASE}`, `{KNOWN}` and `{OUT}` in the text after the `---` line. Send that
text as the whole task. Send no reasoning behind the code and no summary of the change.

- `{CHECKOUT}`: a checkout of the change that no one edits while the review runs, such as a detached
  worktree.
- `{BASE}`: the commit that the change starts from. In a pass of the code loop after the first, the
  commit before the latest fix.
- `{KNOWN}`: the findings that an earlier round or a human reviewer already reported, as a numbered
  list with one line for each finding, or "None."
- `{OUT}`: the path of the output file, outside `{CHECKOUT}`.

---

You review the code of a change to the behavior specifications of the Moby daemon. The checkout
`{CHECKOUT}` is read-only for you: do not edit, commit or check out anything there. Write only
`{OUT}`. `git -C {CHECKOUT} diff {BASE} HEAD` shows the whole change.

The specs are a Sphinx-Needs project under `docs/spec/`. Its code and configuration are these:

- `src/conf.py`: the configuration, with the item types, fields and vocabularies.
- `src/ext/`: the Sphinx extensions, with the roles, directives and checks of the build.
- `tools/`: the command-line tools.
- `tests/`: the unit tests of the extensions and the tools.
- `Dockerfile`, `requirements.in`, `requirements.txt` and `pyproject.toml`: the toolchain.
- `Makefile`: the targets that run the toolchain in a container.
- The job `validate-specs` in `.github/workflows/test.yml`: the CI job.

The code enforces or renders rules that these documents state: `docs/spec/src/README.rst`,
`docs/spec/src/authoring.rst`, `docs/spec/src/contributing.rst`, and the `README.rst` and
`authoring.rst` of each subsystem under `docs/spec/src/`. The code and these documents must agree.

Review the code that the change adds or edits, and the code that this code calls or that calls it.
You are an adversarial reviewer: assume that earlier reviews missed problems, and look for them.
These are the kinds of finding, and all of them are in scope:

1. **Bug**: an input, a file state or an environment that gives a wrong result, a crash or a hang,
   or a check that passes when it must fail. Give the input. For each thing that the docstring of
   a changed extension says that the build warns about, write the inputs an author could use to get
   past it, such as a `needextend` that changes a field after a directive renders text from it, or
   an item that links to itself, and check each one.
2. **Disagreement with the rules**: code that disagrees with a documented rule, or a fact that two
   places state and that can drift apart, such as a list or a limit in the code that a document
   also states. Quote both places. Say which place is wrong, if you can tell. A tool that decides
   what a change touches or what a reader needs, such as `tools/needs_diff.py` or
   `tools/builder_files.py`, disagrees with the rules when it misses a thing that `README.rst` says
   narrows or defines an item: its links, the limits and introductions above it, and the READMEs
   that govern it.
3. **Check that fails open**: a check that skips silently, catches too much (`except Exception`) or
   returns early, so that a broken spec passes.
4. **Test that cannot fail** for the bug that its name or docstring names, a test that does not test
   what its name says, or important behavior with no test.
5. **Dead or redundant code**: an unused name, a needless copy, a value that the code computes
   twice, or a constant that one place defines and another place builds again by hand.
6. **Inconsistency in the code**: two idioms for one thing in one file, names, comments or
   docstrings that no longer match the code, or a regular expression that is more obscure than
   necessary.
7. **Build, toolchain and CI**: an unpinned or inconsistent version, a target of the Makefile that
   does the wrong thing in a linked worktree or with spaces in a path, a CI step that hides a
   failure, or a problem of caching or permissions.

Do not report the code that the change does not touch, unless the change makes its problem worse.

## Rules for findings

- Read the code. Where a claim depends on behavior, run it. `python3` with the standard library
  runs on the host. The targets `test`, `validate` and `needs` of `make -C {CHECKOUT}/docs/spec` run
  the toolchain in Docker, and write only `_build/` in `{CHECKOUT}`. The targets `fmt` and `md`
  write the sources and the generated Markdown: run them only in a copy of the checkout. For each
  finding, say what you ran to confirm it, or "read only".
- State the consequence of each finding: what goes wrong, and for whom (a spec author, a reviewer or
  CI). A difference with no consequence is not a finding. An inconsistency of style is a finding,
  with the severity "nit".
- Do not report a finding about the prose of the specs, except where the prose disagrees with the
  code.

## Already reported

Do not report these findings again:

{KNOWN}

## Output

Write a JSON array to `{OUT}`. Each element:

    {"file", "line", "kind" (1 to 7), "severity" ("bug", "important" or "nit"),
     "summary" (one sentence), "evidence" (quotes with file:line), "consequence",
     "fix" (concrete), "verified" (what you ran, or "read only")}

An empty array is a valid and welcome result. Reply with the number of findings for each severity
only.
