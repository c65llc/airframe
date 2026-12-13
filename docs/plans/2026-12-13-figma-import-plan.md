# Import proposal implementation

1. Write public composition tests first, using the independent native fixture, changed and unchanged existing tokens, invalid native input and platform selection.
2. Reuse the shared batch editor and project overlay; handle zero edits through the complete build/lint pipeline. Run both sealed proofs against the final source proposal.
3. Verify no input writes, extension preservation, source-located errors and generated outputs. Run scoped race/coverage and full local gates before review.
