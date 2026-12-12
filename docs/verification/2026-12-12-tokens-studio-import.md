# Tokens Studio import verification

- **Status:** Core and CLI verified; restricted arithmetic follows separately
- **Date:** 2026-12-12
- **Related:** #156, #188

The complete Go suite and vet pass. Export/import round trips cover both
single-file and multi-file forms and independent appearance/density axes.
The source merge and generated modes resolve equally in every tested context.
Tests cover legacy/DTCG fields, source set precedence, inherited types, fonts
with quoted commas, percentages, typography, borders, shadow layers, invalid
references and cycles, unsupported types/transforms, malformed JSON, input
bounds, incompatible configuration, tier maps and context limits.

The importer package has 95.2% statement coverage in the measured test run.
The reader's remaining file-read failures and defensive serialization failures
are not all exercised; no whole-repository coverage claim is made.

The CLI tests cover dry-run, existing-file refusal, forced preview, confined
source reads and no-write validation failures. Writes reuse project.WriteStaged.
No dependencies, lock files or CI configuration were changed.

Not verified: live Tokens Studio GitHub sync, Figma/Penpot UI rendering,
remote designer edits/reconciliation, DTCG resolver-module interchange, or
lossless handling of unsupported token types and transforms. The normalized
source equivalence check does not claim those behaviors. Arithmetic and color
modifiers are currently refused with named errors, rather than silently lost.

The complete site gate (`make site`) passed for the CLI layer, including
command/llms consistency, schema/link/CSP checks, site unit tests and all 125
browser tests. The shared OS-simulation test correction from the impact stack
is included so that the site suite is portable on macOS.
