# Scope review

Fill in `{SRC}` (the `docs/spec/src` directory of the change), `{CODE}` (a checkout of the main
branch, or the branch whose code the change describes), `{ITEMS}` and `{OUT}`.

---

Review these items in the Sphinx-Needs sources in `{SRC}`: {ITEMS}. Read `README.rst`,
`authoring.rst`, `principles.rst` and the subsystem's `README.rst` first: they hold the rules. The
daemon's code is in `{CODE}`, with the vendored components under `vendor/`.

For each item, first list the axes that its *Applies to* paragraph and its statement range over:
settings, platforms, node roles, the forms that a reference to an object can take, request history.
Then check each combination:

- that what the item states is what the code does (cite file:line), in every case and setting that
  it covers;
- that it follows the rules of the READMEs and `authoring.rst` (category, links, placement, host
  requirements, wording);
- that it agrees with the items it links to and the items that link to it.

Report a finding only with its consequence: what is wrong, and for which reader or test. Do not
report a difference from another driver, an earlier version or a code comment by itself, a question
that the READMEs or `authoring.rst` settle, or wording you would merely prefer. Do not run daemons:
mark a claim that only a run can settle as "needs-run", with the run that would settle it. Bar:
report only a scenario that a test author would plausibly write as a test of that item.

Write a JSON array to `{OUT}`. Each entry: {"id", "quote", "problem", "evidence" (file:line
quotes), "fix" (proposed text or change), "kind" ("wrong", "rule", "inconsistent" or "needs-run"),
"confidence"}. Put the list of axes in an "axes" field of the first entry for each item, or, for an
item with no finding, in a final entry {"id", "axes", "kind": "checked"}. An array with no finding
is a valid and welcome result. Reply with the number of findings only.
