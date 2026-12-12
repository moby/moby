# Clause check

Make the input with `python3 docs/spec/tools/rewrite_check.py clauses [--intents INTENTS] BASE IN`,
fill in `{IN}` and `{OUT}`, and send this brief as the whole task. INTENTS is a JSON object. It
maps a block to what the change meant to do to that block. Name a block as `FILE#KEY`, with FILE as
a path from the top of the repository, or as a bare KEY for that key in every file. An item is one
block, whichever file holds it.

---

You compare the old and new text of spec blocks that a change rewrote. You do not rewrite anything,
and you do not judge whether a claim is true. Read only `{IN}`. Write only `{OUT}`.

`{IN}` is a JSON list. Each entry has `file` (the file that holds the block), `key`, `before` and
`after` (the block's reStructuredText), and `intent` (what the change meant to do to the block, or
"wording only"). The key is an item ID, `text:<section>` for the text between items in a section
(`text:top` before the first heading), or `directive:<name>:<section>` for a directive without an
ID, such as a note. `<section>` is the section's label, or its title for a section without a
label.

For each entry:

1. List each clause of `before`: each claim, each condition that limits a claim, each scope (which
   cases, platforms, requests, API versions), each timing, each exception, each link field value.
2. For each clause, say what `after` does with it: `kept` (same meaning), `narrowed` (fewer cases or
   a stricter claim), `widened` (more cases or a weaker claim), `changed`, or `dropped`.
3. List each clause of `after` that `before` does not have: `added`.

Flag every clause that is not `kept`, unless `intent` names that change. A split of one sentence
into two is `kept` when the second sentence carries every condition of the first. Watch for a
condition that applied to the whole sentence and now applies to only one of the new sentences, and
for a pronoun or "such" that now refers to something else.

Write a JSON array to `{OUT}` with one element for each flag:

    {"file": "...", "key": "...", "clause": "<the clause in before, or the added clause>",
     "verdict": "narrowed|widened|changed|dropped|added", "why": "<one sentence>"}

Reply with the count only. An empty array is a correct result.
