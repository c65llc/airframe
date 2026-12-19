# Figma drift verification

- **Related:** #148
- **Status:** Shared, lint and CLI implementation layers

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
snapshots with the real self-test. The preceding lint head passed all 468 functional browser cases (15 existing skips), including focus and desktop watcher reloads, and all 65 actual VS Code cases. The review correction is independently retested.

The first complete web gate on the lint layer failed the existing WASM raw-size
budget (12,165,439 bytes versus 12,000,000). Separating the emitted native mapping
from import-only type inference retained the same canonical token types, native
reader and scalar tolerances, and brought the raw size to 12,128,698 bytes. A
named WebAssembly function profile attributed most of the remaining growth to
the native scalar conversion, source mapping and native-mode parser now reached
by shared lint.

Temporary builds evaluated disabling inlining for individual packages. The
configuration package alone measured 11,884,079 raw bytes and 2,206,735 Brotli
bytes; the emitter package alone measured 11,818,320 / 2,193,605. The WASM build
uses the configuration-only setting to retain the emitter's compiler settings.
The browser gate must still pass its existing 12,000,000 / 2,300,000 limits and
its normal performance cases. Native CLI compiler settings are untouched.

The automated lint-layer review identified that reasoned token exemptions were
not honored by the new rule. A failing-first strict-lint test showed both the
canonical difference and the extra snapshot variable despite the exemption.
The rule now uses the shared token exemption recorder. The canonical finding
is suppressed and the source reason is retained for gate auditing. Extra
variables, snapshot load/comparison failures and empty exemption reasons remain
findings; an unused exemption produces no audit entry. The focused drift rule
suite passes at the corrected source. The standalone comparator continues to
report raw differences for an explicit review.

The CLI tests failed first because `figma diff` was unavailable. They now check
an actual export, change a native variable, and compare the text, Markdown and
versioned JSON reports and exit codes. They also exercise configured and explicit
inputs under the project root, an ambiguous platform resolved by selection,
path traversal refusal, missing snapshots, unknown formats, and an uncached git
base refused offline. The native snapshot is byte-identical after comparison.
