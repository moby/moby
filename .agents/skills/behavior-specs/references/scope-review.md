# Scope review

Fill in `{SRC}` (the `docs/spec/src` directory of the change), `{CODE}` (a checkout of the main
branch, or the branch whose code the change describes), `{ITEMS}` and `{OUT}`.

---

Review these items in the Sphinx-Needs sources in `{SRC}`: {ITEMS}. First read `README.rst`,
`authoring.rst` and `principles.rst`, then the `README.rst` and `authoring.rst` of the item's
subsystem and of each subsystem that it extends. These hold the rules. A subsystem with no
`authoring.rst` gives its authoring rules in its `README.rst`. The daemon's code is in `{CODE}`,
with the vendored components under `vendor/`.

For each item, list its axes in four steps. First, list the axes that its *Applies to* paragraph and
its statement range over: settings, platforms, node roles, the forms that a reference to an object
can take, request history. Second, trace the code from the request or event to what the item
observes, and add an axis for each setting, option, field or mode that the code reads on that path,
also where the item does not name it. Third, add each setting that the authoring rules of the item's
subsystem, or of a subsystem that it extends, list as changing that subsystem for a container as a
whole. Fourth, list each party outside the daemon that the item relies on, such as an upstream
nameserver, a plugin or a peer node. Then check each combination:

- that what the item states is what the code does (cite file:line), in every case and setting that
  it covers;
- that it follows the rules of the READMEs and `authoring.rst` (category, links, placement, host
  requirements, wording);
- that it agrees with the items it links to and the items that link to it;
- for each party outside the daemon, what the daemon does when the party breaks its protocol.

Report a finding only with its consequence: what is wrong, and for which reader or test. Do not
report a difference from another driver, an earlier version or a code comment by itself, a question
that the READMEs or `authoring.rst` settle, or wording you would merely prefer. Do not run daemons:
mark a claim that only a run can settle as "needs-run", with the run that would settle it. Bar:
report only a scenario that a test author would plausibly write as a test of that item.

Write a JSON array to `{OUT}`. Each entry: {"id", "quote", "problem", "evidence" (file:line quotes),
"fix" (proposed text or change), "kind", "confidence"}. Put the list of axes in an "axes" field of
the first entry for each item, or, for an item with no finding, in a final entry {"id", "axes",
"kind": "checked"}. An array with no finding is a valid and welcome result. Reply with the number of
findings only.

The kind of a finding is one of these:

- "wrong": the daemon makes the item false.
- "counterparty": the item is false only when a party outside the daemon breaks its protocol.
  `authoring.rst`, "Expectations", says how to fix such a case.
- "rule": the item breaks a rule of the READMEs or `authoring.rst`.
- "inconsistent": the item disagrees with an item that it links to or that links to it.
- "needs-run": only a run can settle the claim; give the run that would settle it.
