# Import proposal implementation

1. Write public composition tests first, using the independent native fixture, changed and unchanged existing tokens, invalid native input and platform selection.
2. Reuse the shared batch editor and project overlay; handle zero edits through the complete build/lint pipeline. Run both sealed proofs against the final source proposal.
3. Verify no input writes, extension preservation, source-located errors and generated outputs. Run scoped race/coverage and full local gates before review.

For #271, first reproduce a normalization alias on this Mac and in the public planner, then normalize existing comparison keys with the already pinned Unicode package; preserve legitimate generated updates and rerun the complete gate.

Protect proposed canonical source paths as well as existing paths before accepting generated outputs (PR #241 automated review); retain failing-first new-source alias coverage.
