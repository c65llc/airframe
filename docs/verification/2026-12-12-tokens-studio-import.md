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


## Accepted-parent CLI integration

Production source 2044192869e3ebed686a5bddf5090d40afd3548d passes formatting,
complete Go vet/race tests, CLI build, WASM vet/conformance, design checks and the
existing browser/process-governance coverage gates. The complete make site gate
also passes: frozen installs, production web/site builds, CSP/link/live-tree and
command/llms consistency checks, site units and all 134 browser cases.

The append-only integration retains the current contextual parent and accepted
main. The two manual conflicts retain the CLI verification superset and both the
Tokens Studio import and accepted Figma export command descriptions. No Go source
required a manual conflict resolution. After the parent was automatically rebased,
merge 9261dea3b91289288ef88c013b23dd418b469e00 preserves its new history with a
complete tracked tree byte-identical to tested 2044192 (tree
878f2738e6c2dce2558f4b277ce63bbd1e644455). This follow-up changes evidence only.

Full corpus, race detector, assertions and default timeouts remain unchanged.
No new dependency, lockfile, generated source or CI job is introduced by this
integration. Fresh current-head automated review and all remote checks remain
mandatory before protected stack merge. No new live Tokens Studio/Penpot/Figma
session, PWA functional suite, native GUI or Corten runtime verification is claimed.
