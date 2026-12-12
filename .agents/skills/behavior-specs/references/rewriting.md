# Rewriting prose

When you convert or tighten existing prose to the rules of `contributing.rst`:

- Leave a sentence that follows the rules as it is.
- Keep every fact, condition, case, scope qualifier, number, hedge, quantifier and negation. Add no
  cause, mechanism or case. Keep each outcome as strong as it is: "deletes" never becomes
  "attempts to delete". Keep "then", "after", "before", "until" and "once".
- Keep each condition with the claim that it limits. Never follow a claim with "This holds when
  ..." that narrows it. Keep "After X ...", "While X ...", "Once X ..." and "When X ..." as a
  clause of the same sentence.
- Keep a relative clause next to the noun that it limits. Shortening one of two relative clauses
  can move the other onto a different noun.
- Do not pick a reading of a sentence that can be read two ways, even a likely one. Leave the
  sentence word for word and settle it first, as the next section says.

## Settling a sentence with two readings

1. Record the sentence, and each reading that it allows.
2. Settle the right reading as [establishing-facts.md](establishing-facts.md)
   says: from the code, then by a run where the code leaves it open. Ask the user only when the
   answer is a new commitment of the product.
3. Rewrite the sentence so that it states the settled reading and follows the rules.
4. Check the rewrite against the settled reading, not against the original. A check against the
   original can only report that the original is ambiguous.
5. Make the change in the commit that introduced the sentence, when the branch is still under
   review.
