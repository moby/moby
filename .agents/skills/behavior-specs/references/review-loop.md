# The review loop

Review a large change in a loop of subagents. The briefs are in `references/`, beside this file. Each brief says how
to make its input and which placeholders to fill in. Send a brief as the whole task: a reviewer who
knows the reasoning behind an item fills its gaps without noticing them. The checklists for a human
reviewer are in `contributing.rst`, "Reviewing a spec change". The reviewers of the loop ask the
questions of those checklists.

Reviewers, and when each one runs:

- **Builder checker** (`references/builder-check.md`): reads only a copy of the generated Markdown,
  as a test author would. Copy every generated Markdown file of `docs/spec`, except those under
  `tests`, into a new directory, with their paths under `docs/spec`, and give the builder that path:
  the items of one subsystem link to the READMEs and items of others. Before you start the builder,
  check the copy with `python3 docs/spec/tools/builder_files.py --check COPY NEEDS_JSON ITEM...`,
  where `make -C docs/spec needs` writes `NEEDS_JSON` to `docs/spec/_build/needs/needs.json`. It
  outlines a test for each item before it reports, because the outline brings out readings that a
  reader settles without noticing. A full round runs builder checkers on every item of the change. A
  scoped pass runs one new builder checker on the items that the closeout changed, and no others.
  Check its isolation: every file that it read is inside the copy. Check its reading too: write the
  files that it opened to a file, one to a line, also those that it read with a shell command such
  as `cat`, `sed` or `grep`, and run `python3 docs/spec/tools/builder_files.py --check COPY --opened
  FILE NEEDS_JSON ITEM...`. If it did not open a file that the tool lists, its verdicts lack that
  file's rules or items: start a new builder checker on its items. Where your harness cannot show a
  subagent's tool calls, say that the check is unaudited.
- **Scope reviewer** (`references/scope-review.md`): reads the sources, the rules and the code. A
  full round runs scope reviewers on the items of the change. A scoped pass runs one only when a fix
  rests on what the daemon does.
- **Prose reviewer** (`references/prose-review.md`): reads the rule documents and the prose between
  items, for one of four questions: structure, placement and generality, minimality, or audience.
  Run one prose reviewer for each question. A full round runs structure, placement and audience
  when the change adds or changes text of a rule document or prose between items. When the change
  writes or restructures a rule document, audience also runs once on the whole rule documents.
  Minimality runs once, on the whole spec, in the closeout. A scoped pass runs structure,
  placement and audience on the diff of the closeout.
- **Code reviewer** (`references/code-review.md`): reviews a change to the tooling, the files that
  `contributing.rst` lists under "Reviewing a spec change", against the rules that the code
  enforces. It runs in the code loop. A scoped pass runs it on the code that the closeout changed
  and that no clean pass of the code loop reviewed.
- **Redundancy judge** (`references/redundancy-judge.md`): judges the candidate pairs that
  `docs/spec/tools/redundancy.py` finds. A full round runs it.
- **Clause checker** (`references/clause-check.md`) and **sentence checker**
  (`references/sentence-check.md`): check a rewrite, with the input that
  `docs/spec/tools/rewrite_check.py` makes. The checks of each batch run them.

The loop:

1. **Code loop.** Do this first in each round whose findings need a change to the Python of the
   tooling: `ext/`, `tools/`, `tests/` and `conf.py`. Fix the code findings, then give the code
   reviewer only the diff of the latest fix. Repeat until a pass finds no bug and no important
   finding. Stop, and take the loop to the user, when a pass finds as many bug and important
   findings as the pass before it, or more, or when a fix opens an earlier finding again. Stop
   after 6 passes in any case. If the loop stops with open findings, run one review of the whole
   code diff since the loop started. A finding about the reST goes to the prose batch, not to the
   code loop. A code change that a spec finding needs waits for the next code loop, unless the gate
   needs it.
2. **Full round.** Run each reviewer that the list names for a full round. The items of the
   change are those that `make -C docs/spec diff` lists for it, also the items under a section whose
   prose the change edits. Decide each finding to the bar of a test author. A minor finding that the
   round's batch does not fix goes to a backlog. Do not reopen a settled finding unless the text
   that it rests on changes.
3. **Gate.** The round passes the gate when it has no important prose finding, no bug or important
   code finding, no builder finding whose fix needs a change of a rule, and no finding that a worker
   holds for the user and that survives your own check. Minor prose findings, nits and builder
   findings that a change of one item fixes do not block. When the round fails the gate, fix its
   findings in one batch and run the next full round. Before that full round, you can check only
   the findings that failed the gate again: give the changed text to the kind of reviewer that
   raised each one.
4. **Closeout.** When a round passes the gate, make one closeout batch: the fixes of that round,
   the backlog, and the findings of the one minimality review.
5. **Scoped passes.** Review only what the closeout changed, from the tree of the round that passed
   the gate. Builders get only the changed items, and prose reviewers get the diff. When a pass
   finds an important problem, a bug, or a builder finding that needs a change of a rule, fix it and
   run one more scoped pass. Run 2 scoped passes at most. Fix the minor findings of a scoped pass
   without another pass.
6. **Second read.** Get an independent read of the whole spec from a reviewer that took no part in
   the loop, such as another model. Fix what it finds and run one scoped pass on the fixes. Do not
   go back to full rounds.

The loop stops there, and not when a round finds nothing: fresh readers find new ambiguity in text
that the change did not touch on every pass.

Each batch of fixes:

- The worker of a batch fixes every important problem that it finds, also one that the batch did
  not cause.
- A fix that changes a definition or a rule, also inside a batch of minor fixes, gets its own
  builder check on every use of the term or the rule. A fix that changes the prose of a section,
  such as a limit or an introduction, gets a builder check on every item under that section:
  `make diff` lists them.
- Fixes made from the findings of a cold check get one more cold check.
- The batch passes these checks before you commit it:
  - Facts: a fix that rests on what the daemon does cites file:line or a run.
  - Clauses: the clause checker flags no clause that changed without an intent. Give the clause
    checker an intent for each block whose meaning the batch means to change.
  - Sentences: `make -C docs/spec validate` passes. Then the sentence checker runs, and each of its
    flags is fixed or rejected. The sentence checker checks every sentence of each paragraph that
    the batch edits, not only the new sentences.
  - Earns its place: each item that the batch adds, or whose claim it changes, states something that
    no other item states (search the sources for the same observable). Its category passes the
    reliance test, and a regression in the daemon would fail a test of it. Fold or drop an item that
    fails.

Practices that shortened the loop:

- Put a rule that a script can check in the build's lint, not in a reviewer's brief. Briefs hold
  only the judgement calls.
- Where the harness lets a subagent fork, the reviewers of one kind can share one reading: one cold
  reader reads the shared READMEs and the brief once, then forks one builder checker or prose
  reviewer for each group of items or question. This used about a third less and took half the time,
  and found as much. Never fork from a context that holds reasoning, such as yours, a
  batch worker's or a cold check's.
- Write a new rule in its most general form first. Ask which other subsystem needs the rule, such
  as storage drivers, logging drivers or the Windows container runtime. Put the rule in the
  document that covers every subsystem that needs it.
- Before the first builder check of new or rewritten rule text, write a table of each axis that the
  rule ranges over (such as node role, kind of change and kind of state) and what the rule says for
  each combination. Rewrite until every cell is settled.
- When a rule keeps producing problems caused by fixes, remove claims instead of adding qualifiers:
  state a looser bound that an existing ceiling already gives. Check what the cut drops with the
  clause checker's `dropped` verdicts.
- Ask the builder that found a problem only to confirm that its own finding is settled. A builder
  that has read an earlier version misses what a new reader finds, so only a new builder can end the
  loop.

## Document review

The loop reviews the text that a change edits. A document review reads whole documents.
`contributing.rst`, "Document review", says when to run one. A document review runs these
reviewers:

- The four prose reviewers, each on the whole documents.
- The sentence checker on every sentence of the documents. Make its input with
  `python3 docs/spec/tools/rewrite_check.py sentences --all FILE... OUT`. Give each sentence
  checker one document, or one part of a long document.

Decide the findings as in the loop, and fix them in batches that pass the gate.

## Models

The builder checker, the scope reviewer, the prose reviewer, the code reviewer and the redundancy
judge need a strong model. The clause and sentence checkers compare short texts against fixed
criteria, and a small, fast model does them well. In Claude Code, the definitions in
`.claude/agents/spec/` choose the model and the tools of the reviewers that have a definition: use
them as the subagent types `spec-builder-checker`, `spec-prose-reviewer`, `spec-clause-checker` and
`spec-sentence-checker`, and do not override their model. For a shared reading, use
`spec-builder-reader` or `spec-prose-reader` as the cold reader: these two alone have the Agent
tool, and they fork only where their task says so. The checkers have no Agent tool, so that a check
cannot hand its work to a subagent that is not bound by its rules. Run the scope reviewer, the code reviewer
and the redundancy judge as general-purpose subagents with the model `opus`. In another harness,
give a checker a small model where the harness lets you choose one, and the default model where it
does not. The model changes what a check costs, not what it finds.
