# Runtime minimum precision delivery

Spec: ../specs/2026-12-19-contract-minimum-precision.md; issue #362.

1. Add failing original-source and proposal numeric boundary tests before fixing
   conversion. Trace aliases and source-aware failure diagnostics.
2. Add the smallest exact round-trip qualification without new dependencies or
   unsupported property vocabulary. Keep valid ordinary fractional cases.
3. Qualify raw JSON Preview and direct tool routes; reuse the typed control's
   existing precision-preserving draft behavior. Split independently reviewable
   layers if the required routes exceed a focused PR.
4. Replay original CLI/native failure, shared Swift/Kotlin consumers and actual
   UI transactions. Run the repository's complete relevant local Go/WASM/web/native
   gates, required CI and clean current-head automated review before merge.
5. Update the consumer pin only after upstream acceptance; retain the broader
   generator reader and authoring scope as incomplete until separately verified.

Focused stack boundaries: original YAML source guard and reusable comparison first;
raw tool-proposal qualification second; shared JSON form guard plus actual authoring
and native consumer acceptance third. Each submitted layer needs its own exact-head
gates/review/CI. The first two layers do not close #362 or broader #310/#106.
