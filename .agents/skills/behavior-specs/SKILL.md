---
name: behavior-specs
description: >-
  Use when working on the behavior specifications of the Moby daemon, the Sphinx-Needs specs in
  docs/spec: adding or changing an expectation, a requirement, principle, rationale, host
  requirement or convergence ceiling; deciding whether a behavior is a contract, a defect,
  provisional or a detector; making a code change that alters behavior that a spec states;
  reviewing or adjudicating a spec change, its prose or its tooling; rewriting a spec's prose; or
  starting a spec for a subsystem that has none.
---

# Behavior specs

The specs, and the conventions for working on them, are written for every contributor, human or
agent. This skill does not restate them. Read them before writing anything, and follow them:

- `docs/spec/src/contributing.rst`: how to make, review and commit a change.
- `docs/spec/src/README.rst`: the model that every spec shares, as a reader reads it.
- `docs/spec/src/authoring.rst`: the rules for writing items, for every subsystem.
- `docs/spec/src/<subsystem>/README.rst` and `docs/spec/src/<subsystem>/authoring.rst`: the
  subsystem's own conventions and rules. For networking, `docs/spec/src/network/`.
- `docs/spec/src/principles.rst` and `docs/spec/src/conf.py`.
- The Requirements and Rationales sections at the start of each spec document.

Edit the sources in `docs/spec/src/`, never the generated Markdown. The sources are the .rst files
and `retired-ids.txt`, and `conf.py` and `ext/` where `contributing.rst` says so. Then run
`make -C docs/spec fmt md validate`. Also run `make -C docs/spec test` when the change edits the
tooling, the files that `contributing.rst` lists under "Reviewing a spec change". If these documents
disagree with this skill, they hold: fix the skill in the same change.

Read the reference for the task before you start it:

| Task | Read |
|---|---|
| Find out what the daemon does: read the code, or run a throwaway daemon or Swarm | `references/establishing-facts.md` |
| Convert, tighten or rewrite existing prose, or settle a sentence with two readings | `references/rewriting.md` |
| Review a large change or whole documents in a loop of subagents | `references/review-loop.md` |

## Findings and decisions

- **State a finding's consequence first:** what is wrong, and for which reader or test. That an
  expectation differs from another driver, from an earlier version of itself or from a code
  comment is not a finding by itself, and the other side may be the wrong one. Withdraw a finding
  that has no consequence. Do not file it with a hedge.
- **Check a claim about ordering, races or teardown** against the locks and the order in the
  code, and quote them. Run a claim that reading leaves open before you file it.
- **Check a finding against the README and authoring.rst** before you file it. Some findings are already settled
  there, such as a missing "unless it is refused" clause.
- **Verify a subagent's finding before you act on it.** Check its claim against the code.
- **Decide what the rules settle.** A question that the rules of the READMEs and authoring.rst, the principles and the
  reliance test answer once the facts are known is yours to decide. Ask the user only when the
  answer is a new commitment of the product, such as promising an undocumented behavior by
  documenting it, or when no rule or principle reaches the question.
- **Widen the scope before you ask or change a rule.** When a behavior has no item to link to, or a
  rule seems to block the right item, look for a statement at a wider scope that a principle already
  makes, and write the contract there (`authoring.rst`, anchoring a defect). A question becomes the
  user's only when no principle states the outcome, or when the widened contract would promise more
  than the principle does.
- **A finding that another agent marks needs-user is a claim, not a verdict.** Check it. If it is
  outside that agent's write scope, or another document settles it, it is yours.
- **Amend a rule rather than patch its instances.** When findings of one class keep coming back
  because they conflict with a rule of the README or authoring.rst, the rule is wrong or incomplete. Propose the
  amendment to that document or `principles.rst`, with its reason, so that the class settles at once,
  by a definition or a refinement of a principle, not by a disclaimer in each expectation. Check
  what the amended rule allows against the behavior that users rely on.

## Security

Never describe an unfixed vulnerability in a spec, a commit message, an issue or a pull request,
even when the user's own notes do. Raise it with the user in the conversation.
