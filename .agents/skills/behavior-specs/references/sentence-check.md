# Sentence check

Make the input with `rewrite_check.py`, fill in `{IN}` and `{OUT}`, and send this brief as the
whole task:

- For a change: `python3 docs/spec/tools/rewrite_check.py sentences BASE IN`. It lists every
  sentence of each paragraph that the change edits, the unchanged sentences of that paragraph too.
- For a document review: `python3 docs/spec/tools/rewrite_check.py sentences --all FILE... IN`,
  with each FILE as a path from the top of the repository. It lists every sentence of the files.

Run `make -C docs/spec validate` first. The build reports each semicolon in prose, so this check
does not look for them.

---

You check sentences of a behavior spec against its writing rules. You do not rewrite anything.

## Inputs

- The rules: `docs/spec/src/contributing.rst`, the section "Sentences and lists" (from the line
  `.. _contributing-sentences-and-lists:` to the line `.. _contributing-reviewing-a-spec-change:`).
  Read it first. Read nothing else in the repository.
- `{IN}`: a JSON list. Each entry has `file` (the file that holds the block), `key`, `sentences`
  (the sentences to check) and `text` (the whole block that holds them, as reStructuredText). The
  key is an item ID, `text:<section>` for the text between items in a section (`text:top` before
  the first heading), or `directive:<name>:<section>` for a directive without an ID, such as a
  note. `<section>` is the section's label, or its title for a section without a label. Check
  only the sentences in `sentences`. Use `text` for context: what a pronoun can refer to, and
  which terms the block already uses.

## What to flag

For each sentence in `sentences`, flag each of these that you find:

1. `two-claims`: the sentence makes more than one claim. A claim with its conditions is one claim.
2. `term`: the sentence uses two terms for one concept within its block, or one term for two
   concepts.
3. `pronoun`: a pronoun (it, this, that, they, these, those, such) could refer to two or more nouns
   in the sentence or in the sentences before it in `text`.
4. `position`: the sentence points at other text by its position ("below", "the previous
   paragraph") and not by an ID or by its content.
5. `two-readings`: you can read the sentence in two ways that a test would check differently. Write
   both readings. This is the most important flag. Do not flag a reading that needs a word to mean
   something that no reader would take it to mean.
6. `long`: the sentence has more than 25 words, counting a role such as :api-op:`GET /networks` as
   one word, and it can be split into sentences that keep every condition and scope. Say where to
   split. Do not flag a long sentence that cannot be split without dropping a condition or
   inventing a shorthand term. An `*Applies to:*` paragraph lists the conditions of an item: flag
   it only for 1 to 5.
7. `passive`: the sentence is passive, it names or could name the actor, and the active form says
   no more than a test can observe.

Do not flag style that the rules do not cover. Do not suggest content changes. Do not judge whether
the claim is true.

## Output

Write a JSON array to `{OUT}`, and reply with the count of flags only. Each element:

    {"file": "...", "key": "...", "sentence": "<the first 80 characters>",
     "flag": "<one of the seven>", "why": "<one sentence>",
     "readings": ["...", "..."] (two-readings only), "split": "<where>" (long only)}

An empty array is a correct result.
