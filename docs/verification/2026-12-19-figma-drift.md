# Figma drift verification

- **Related:** #148
- **Status:** Shared comparison and configured lint layers

Failing-first tests required an offline comparator and identified changed,
missing and extra variable contexts. The implementation reuses the actual Figma
emitter, native export reader and mapping, and the same numeric and color
comparison used by native import proof. Tests verify a real app-design export
has no drift, a changed primitive also flags the dependent alias, one dark-mode
change flags that context alone, type changes and alias cycles surface named
findings, missing and malformed snapshots fail, and alias traversal is bounded.
The comparison has no network or write path. Later layers expose the shared
comparison through configured lint and CLI reporting; browser and editor lint
visibility will be checked there.

The lint layer reads the project-relative `figma.snapshot` configuration,
reports a warn-level finding for each difference and records the source name
on the tally. It reports `no figma.snapshot configured` in the gate's
`notApplicable` list when the option is absent. The clean and flag self-test
fixtures use real native-mode documents; the shared WASM scope regression
checks that a configured snapshot reaches the lint core without importing
unrelated files. The gate JSON regression exercises both configured and absent
snapshots with the real self-test. Browser and editor end-to-end runs remain
pending.
