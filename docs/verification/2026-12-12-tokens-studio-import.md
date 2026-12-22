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

At this initial stage the live Tokens Studio GitHub sync, Figma/Penpot UI rendering,
remote designer edits/reconciliation, DTCG resolver-module interchange, and
lossless handling of unsupported token types and transforms were unverified. The normalized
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

## Penpot 2.20.0 editor round trip (2026-12-19)

A disposable self-hosted instance used the official Penpot 2.20.0 images and
was bound only to the local loopback interface. Airframe built a copy of
`app-design` with the Penpot profile. The actual editor imported its ZIP and
showed all 13 token sets and eight themes in four groups. The editor then
exported a single JSON file, retained verbatim as
[`internal/importer/testdata/penpot-2.20.0-app-design.json`](../../internal/importer/testdata/penpot-2.20.0-app-design.json).

![Imported Penpot token sets](penpot-2.20-app-design/import.png)

![All imported Penpot theme groups](penpot-2.20-app-design/themes.png)

The returned set order and every theme ID matched the input. Penpot's exporter
converted primitive set state from `source` to `enabled`, provided empty
descriptions in some entries, emitted shadow values with `offsetX`, `offsetY`
and `inset`, and represented font lists as arrays. It also serialized the
whole-family aliases `font-ui` and `font-mono` as single-element arrays
containing a reference. The first import treated the reference strings as
literal font names, even though it reported equivalent resolution.

The failing-first importer regression now preserves the singleton reference,
including within typography. Missing references and arrays mixing a reference
with fallback names produce a named import error. The corrected importer
reprocesses both the original Penpot profile and the actual returned JSON:
each contains 251 tokens and proves 4,016 token/context comparisons across
all 16 contexts. Their generated neutral JSON contracts are byte-identical.
Both resolved font family lists now agree with the original app-design values.
The complete fixture test repeats that comparison using the repository's
current app-design source.

The original Airframe contract retains extra metadata (54 original tiers are
inferred differently on fresh import, and component/widget ownership is not
recreated). Its original OKLCH colors and shadow colors are rounded through
Penpot's sRGB hex representation. These are existing format limitations;
they explain the differences between the original contract and the normalized
Penpot contract. All 251 names and axis mode definitions survive. The local
Penpot proof does not establish hosted compatibility, a GitHub sync through
Tokens Studio, or reconciliation. A complete importer race run passed at 97.0%
statement coverage, and Go vet passed.
