# Prose review

This review checks the prose of the specs: the rule documents, and the text between items in the
spec documents. It does not check items, and it does not check single sentences. The builder check
and the scope review check items. The sentence check checks each sentence.

Run one reviewer for each question at the end of this file that the review loop calls for
(`review-loop.md`). Give each reviewer a new subagent, or a fork of one cold reader where the
harness allows it. Fill in `{SRC}`, `{UNDER_REVIEW}`, `{QUESTION}`, `{KNOWN}` and `{OUT}` in the
text between the two `---` lines. Send that text as the whole task. Send no reasoning behind the
text and no summary of the change.

- `{SRC}`: the `docs/spec/src` directory of the change.
- `{UNDER_REVIEW}`: the text to review. For a document review, give the documents as paths from
  `{SRC}`. For a change, give each block of prose that the change edits, as a file and a section.
  `python3 docs/spec/tools/rewrite_check.py sentences BASE OUT` makes that list: take the `file`
  and the `key` of each entry whose key starts with `text:` or `directive:`. For a scoped pass of
  the loop, BASE is the commit that the round that passed the gate reviewed.
- `{QUESTION}`: one of the four questions, with its title.
- `{KNOWN}`: the findings that an earlier round or a human reviewer already reported, as a numbered
  list with one line for each finding, or "None."
- `{OUT}`: the path of the output file.

---

You review the prose of the behavior specifications of the Moby daemon. The specs are a Sphinx-Needs
project, and its sources are in `{SRC}`. Read only files inside `{SRC}`. Write only `{OUT}`.

The rule documents hold the rules that every spec and every reader relies on:

- `README.rst`: the model that every spec shares. It is independent of any subsystem.
- `authoring.rst`: the rules for writing items, for every subsystem.
- `contributing.rst`: the workflow of a spec change, and the rules for sentences and lists.
- `principles.rst`: the properties that the maintainers hold the daemon to.
- `<subsystem>/README.rst`: the conventions of the specs of one subsystem.
- `<subsystem>/authoring.rst`: the rules for writing the specs of one subsystem.

Each other `.rst` file in the directory of a subsystem is a spec document. An item is a directive
with an `:id:` option, such as `.. expectation::` or `.. req::`. The prose of a spec document is the
text between its items: the introduction of the document, the introduction of each section and
subsection, and each paragraph, list or table between items. `conf.py` holds the item types, the
fields and the vocabularies. Some vocabularies render tables in the documents.

Each directory under `{SRC}` that holds a `README.rst` is a subsystem that has specs. More
subsystems will follow, such as storage and graph drivers, volumes and volume drivers, logging
drivers, the container runtimes on Linux and on Windows, and the image store.

Text under review: {UNDER_REVIEW}

Before you report anything, read all of the rule documents from start to end. Then read each
document that holds text under review from start to end. Read the items as context: the prose
serves them, but the items are not under review. Read other files only to check a finding.

## Your question

{QUESTION}

## Already reported

Do not report these findings again:

{KNOWN}

Report a finding of the same kind at another place.

## Rules for findings

- A finding is about text under review. Quote other text only as evidence.
- Quote the text with its file and line. State the consequence: what a reader gets wrong, cannot
  find or must read twice. The reader is a test author, a spec author or a reviewer. A difference
  with no consequence is not a finding.
- Propose a concrete fix: where the text goes (which document, section or item), or the general rule
  and the sentences that it replaces.
- Do not report a problem of one sentence, such as a long sentence, a pronoun or a semicolon.
  Another check covers each sentence. Report a sentence only when your question is about it.
- Do not report whether the daemon behaves as the text says. Report prose that states behavior of
  the daemon that a test could check, when no item states that behavior: say which expectation the
  prose becomes.
- Give each finding a severity:
  - "important": a reader gets a rule wrong or cannot find it, text is in the wrong document, or a
    rule does not fit the next subsystem.
  - "minor": a reader must work harder than necessary.

## Output

Write a JSON array to `{OUT}`. Each element:

    {"file", "line", "question" ("structure", "placement", "minimality" or "audience"),
     "reason" (for "audience" only: one of its five reasons), "severity",
     "summary" (one sentence), "evidence" (quotes with file:line), "consequence", "fix"}

An empty array is a valid and welcome result. Reply with the number of findings for each severity,
and with the three most important findings in one line each.

---

## The questions

### Structure

**Structure.** Can a reader find each rule where they look for it, and apply the rule when they
read it? Look for each of these:

- A term, rule, limit or exception that the text uses before the place that states it.
- A term, rule, limit or exception that the text states far from the only place that uses it.
- A reference such as "this", "the rule" or "these limits" whose referent is in an earlier section
  or paragraph.
- A section introduction that lists the subsections that follow, that only repeats the heading,
  or that describes items that the section does not hold.
- A section whose title does not say what the section covers, and whose introduction does not
  say it either.
- A section whose content does not match its heading or introduction. Name the subsections that a
  section with unrelated topics needs.
- A paragraph that holds more than one topic.
- A rule in the middle of a section, after the items that the rule governs.
- One topic in two sections or documents, with no reference from one to the other.
- A reference to a section that does not say what the reference promises.

### Placement and generality

**Placement and generality.** Is each piece of text in the right document, and does each rule fit
every subsystem that its document covers? Text goes in one of these places:

- `README.rst`, for the model that every subsystem shares.
- A subsystem's `README.rst`, for the conventions of that subsystem.
- `authoring.rst`, for a rule about writing items that holds for every subsystem.
- A subsystem's `authoring.rst`, for a rule about writing the items of that subsystem only.
- An expectation, for behavior of the daemon that a test can check.
- The items themselves, for a rule that only one or two items need.

Look for each of these:

- A rule in a shared document that fits only one subsystem: the rule uses the terms of that
  subsystem, or defines a concept of the model in those terms. Try the rule on storage drivers, on
  logging drivers and on the Windows container runtime.
- A rule in the documents of one subsystem that holds more widely, which the next subsystem would
  have to state again. Examples are rules about drivers, plugins, platforms, daemon settings, host
  state, timing or restarts.
- A rule in the prose of a spec document that holds for every spec of its subsystem, or for every
  spec. A reader of another document misses that rule.
- One rule that several documents state.
- A rule about writing items, such as placement, IDs or wording, outside the authoring documents.
- A rule that only one or two items need. Name the items.
- A vocabulary or table in a shared document that holds entries of one subsystem only, or a
  vocabulary or table of one subsystem that every subsystem needs.
- A step of the workflow that assumes the tools, test suite or daemon setup of one subsystem.
- A general rule whose only example makes sense for one subsystem only. A second example from
  another subsystem shows the reach of the rule.
- A convention that contradicts a rule of a document that the convention must fit, or narrows that
  rule without saying so.

For each finding about generality, name the subsystem that the rule does not fit, and say how the
rule fails there.

### Minimality

**Minimality.** Does each rule and each piece of prose earn its place? Look for each of these:

- A rule that follows from a more general rule. Name the general rule. Check that the general rule
  implies the special rule in every case, and say what the special rule adds, if anything.
- Two statements of one thing in different words, in one document or across documents.
- Prose that restates the items after it.
- Several special cases, such as exceptions or rules with "unless" or "also", that share a general
  form. Propose the general rule that replaces the special cases, or the amendment to an existing
  general rule.
- An exception to an exception.
- A definition that no text uses, or that one place uses where plain words have the same meaning.
- A rule whose stated reason restates the rule.
- Prose in a spec document that decides no verdict and guides no reader, such as history,
  motivation, design commentary or notes to the authors of the specs.

Before you report a restatement, check that the other text says the same thing in every case. Say
what, if anything, the text under review adds.

### Audience

**Audience.** Is each piece of text for the reader of its document? The readers are:

- `README.rst`, the `README.rst` of a subsystem, and a spec document: a reader of the specs, such
  as a test author.
- `authoring.rst`, and the `authoring.rst` of a subsystem: a spec author.
- `contributing.rst`: a contributor who changes a spec, or behavior that a spec states.

Look for text that the reader of its document does not need, for one of these reasons:

- `other-reader`: the text serves the reader of another document, such as how the build computes
  a field, in a document for readers of the specs.
- `obvious`: the reader already knows it, or the text next to it already says it.
- `restates-structure`: the text lists or describes the subsections that follow, which their
  titles already show.
- `trivia`: no reader acts on the text, such as history, or how a tool works inside.
- `wrong-place`: the text is for this reader, but the reader looks for it in another document.

For each finding, say what is lost if the text goes, and for whom. When a reader of the document
needs the text to decide a verdict or to write a correct item, it is not a finding. Propose to
delete the text, or to move it: name the document and the section.
