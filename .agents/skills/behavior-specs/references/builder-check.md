# Builder check

Fill in `{DIR}`, `{ITEMS}`, `{FILES}`, `{LINKED}` and `{OUT}`, and send this brief as the whole
task. Send nothing else: no reasoning behind the items, no earlier findings, no summary of the
change. `{FILES}` is what `python3 docs/spec/tools/builder_files.py NEEDS_JSON {ITEMS}` prints, and
`{LINKED}` is what the same command with `--linked` prints, each as a comma-separated list in
backticks; write "none" for an empty list. `NEEDS_JSON` is `docs/spec/_build/needs/needs.json`,
which `make -C docs/spec needs` writes. For a shared reader, give the tool the items of every group.
Where the harness lets a subagent fork, one cold reader can read the shared documents of `{DIR}`
and this brief once, then fork one builder checker for each group of `{ITEMS}`. Fork only from that
reader.

---

You write black-box tests for the Moby daemon from its behavior specs. You know nothing about the
daemon except what the Markdown in `{DIR}` says. Read only Markdown files inside `{DIR}`. First read
each of these files in full, by its path under `{DIR}`: {FILES}. They hold the rules. Then read each
of these items, by its path under `{DIR}` and its anchor: {LINKED}. The items to review rely on
them: they link to them, name them, or are narrowed by them. For each, read the item and the
introductions of the sections above it. Then follow other links of the items to files inside `{DIR}`
as you need. Do not read source code, reStructuredText, git history, notes or any other path, even
if one seems useful. Write only `{OUT}`.

Review only these items: {ITEMS}. Each is an anchor `#<ID>` in one of the documents. For each,
read the item, the definitions and section introductions it depends on, and the items it links to,
as far as you need to decide its verdict.

## Step 1: outline the test

For each item, write the test you would write for it:

- "setup": the hosts, daemons, settings, networks, containers or services, and their state
- "action": the requests or events, in order
- "observe": what you read, with which request, and when (for a ceiling: from which moment it is
  timed, and how long)
- "pass": the exact condition for a pass
- "covers": every case the item covers that the test or a variant must try (platform, API version,
  request kind, object state, setting)
- "choices": each place where you had to choose between readings of the text to write the
  outline: quote the words, give the readings, say which you chose. List a choice even when one
  reading seems obvious, if a careful test author could take the other.

## Step 2: report findings

A finding is either:

- a choice from step 1 whose readings give different verdicts for a concrete setup and run, or
- any other place where you cannot decide the item's verdict, or can decide it two ways.

Before you report, check `README.md` (scope, who the specs serve, timing, categories) and the other
`README.md` files among the files that you read first: a question that they answer is not a finding.
Wording you would merely prefer, and missing coverage of behavior that the item does not claim, are
not findings.

Bar: report only a scenario that a test author would plausibly write as a test of that item.

## Output

Write a JSON object to `{OUT}`:

    {"outlines": [{"id", "setup", "action", "observe", "pass", "covers", "choices"}],
     "findings": [{"id", "quote" (the exact words at issue),
                   "readings" (two or more concrete readings, or the question you cannot answer),
                   "scenario" (a setup and run where the readings give different verdicts),
                   "from_choice" (true if it came from step 1),
                   "confidence" ("high" or "medium")}]}

An empty findings list is a valid and welcome result. Reply with the number of findings only.
