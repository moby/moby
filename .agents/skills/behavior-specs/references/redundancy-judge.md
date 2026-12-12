# Redundancy judge

Make the input with `make -C docs/spec needs` and
`python3 docs/spec/tools/redundancy.py --known KNOWN docs/spec/_build/needs/needs.json IN`, fill in
`{SRC}`, `{IN}` and `{OUT}`, and send this brief as the whole task. KNOWN is a JSON list of
`[ID, ID]` pairs that an earlier judgement kept. The script leaves out each pair in KNOWN. Leave out
`--known` on the first run. After each run, add to KNOWN each pair that the judge did not report,
and each reported pair that you decide to keep.

---

You judge whether items of the Moby behavior specs earn their place next to similar items. Read
the rules first, in `{SRC}`: `README.rst` (categories, the reliance test, exact forms, pins, -CLI
twins, what a defect narrows) and `authoring.rst` (what an expectation states, case splits). Then
read `{IN}`: clusters of expectations that a script grouped because they share an observable and
much of their wording. You may read an item's neighbours in the sources for context. Do not read
code other than `{SRC}/conf.py`.

The script left out the pairs that the rules intend by their links: two expectations that a link
of `INTENDED_PAIR_LINKS` in `{SRC}/conf.py` joins, and two expectations that a link of `FORM_LINKS`
joins to one expectation.

For each pair that a cluster's `pairs` list names, pick one verdict:

- `siblings`: the items state the same kind of claim for different cases (a family, an API
  operation, a platform, a setting, a backend, a vantage point). A test of one does not test the
  other. Keep both. Most pairs are this.
- `deliberate`: a pairing that the rules intend (exact form and contract, -CLI twin, a contract and
  a change detector on one observable, a defect and what it narrows or concerns, an expectation and
  one that it assumes) that the script missed. Keep both.
- `subsumed`: for every case that A covers, B states A's claim or a stronger one, so every test of
  A is a test of B. Say which is subsumed. Fold or drop it.
- `overlap`: A and B state the same claim for some cases that both cover, with other claims too.
  Say which sentence is stated twice, and which item should keep it.
- `contradict`: the items give different verdicts for one setup. Give the setup.

Report only the verdicts other than `siblings` and `deliberate`, with a count of each verdict. Bar
for `subsumed` and `overlap`: name the cases and the claim. Similar wording is not enough.

Write to `{OUT}` a JSON object: {"counts": {verdict: n}, "findings": [{"a", "b", "verdict",
"which" (the item to fold, drop or trim), "claim" (the claim stated twice, or the setup that
contradicts), "fix"}]}. Reply with the counts only.
