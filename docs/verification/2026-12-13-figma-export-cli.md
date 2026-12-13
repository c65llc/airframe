# Figma export command verification

Part of #144. Consumer tests first failed because the command was absent.
Subsequent tests reproduced duplicate-token failures after default exports and
a custom destination beneath content. The loader regression failed before
recognizing versioned generated provenance. Full affected CLI/project race
suites passed after the fixes, including executable guide examples, mixed
platform code syntax, platform ambiguity/filtering, offline missing/cached
base behavior, absolute/relative output directories, load/emitter/output errors,
retained unrelated files, unchanged reruns and authored-source retention.

Source `2029e00c538cfa0f6a22d941e98650817706c6f9` passed the complete
Go race/vet/CLI build/WASM gate and complete site lane, including 128 browser
checks and CLI reference parity. It uses JSON UseNumber for custom exports.
Additional consumer regressions then exposed source collisions (configured,
explicit and directory aliases) and configured-output byte drift. The fixes
preflight source identities before staging any writes and limit provenance
metadata to custom destinations, preserving standard build/check bytes for
configured output and equivalent explicit paths/aliases. All export consumer
regressions pass. The superseded final gate at 8466fab was deliberately stopped
for this proven parity correction, not retried for a test timeout. The corrected source `07d1a3f68b353f78f3f5e35eb6b6cec3a18fe043` passed the
complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet`
gate, with the full corpus and default timeout unchanged. The earlier complete
site lane at 2029e00 remains separate historical evidence; this source changed
only destination/source safety, byte parity, tests and explanatory documents. Prior package coverage is baseline-inclusive,
not a claim that whole legacy CLI/project packages meet a new coverage floor.

Native blank-file import and the root provenance extension were subsequently verified as described below. The remaining per-token projection report is a separate dependent PR; this command layer alone does not complete #144. No dependency, lockfile, generated emitter golden or CI
configuration changed. The next layer must complete conversion diagnostics.

PR #267 review found a remaining in-content alias case: byte-identical output was not recognized through `ds/review` pointing to `fg`, producing duplicate-token errors on reload. New CLI regressions failed first, as did a resolved-base source-digest regression. The fix gives project/base classification the source filesystem and recognizes equivalent output roots only for validated native mode files without canonical facts. Canonical authored files through the same aliases remain visible. Focused export/project race regressions pass. Corrective source `89bcf1b43d226f1e40695984bc2caba971c72cc6` passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate with the full corpus and default timeout unchanged. Fresh current-head review and CI remain required after publication.


## Actual native blank-file import

On 2026-12-13, exported the tracked `app-design/` using the report-layer binary built at `5d6fdac02a01d022ab9877fe814bcc08d4518082` (the report-layer follow-up `297609e` changes verification only). The binary SHA, build metadata, file hashes, expected values and full readback are retained with the QA artifacts. Native bytes in this run include the custom-output root provenance marker; the later 89bcf1b correction affects source classification, not these export bytes.

Created [a new Figma file](https://www.figma.com/design/yJ2oS92k8EJRE9vRE4Rphf/Airframe-export-267-blank-file-verification?node-id=0-1&view=variables) through the signed-in Chrome UI and observed “No variables created in this file.” Created the five collections through the UI and imported all eight real mode files using Figma’s native file chooser in dependency order: Primitives, Appearance, Density, Titlebar, Tokens. No Plugin API writes created the file, collections or variables. Native success alerts, row counts and mode columns were observed during import.

Read-only Plugin API verification then resolved the imported IDs and compared every exported cell: five collections, eight modes, 194 variables, 224 value cells (148 alias cells and 76 literal cells), and 224 code-syntax cells all match. Numeric tolerance is 1e-7 for Figma’s float32 readback; aliases require exact target identity. Exported default modes match the first imported modes. Scope metadata is reported separately: the importer maps STROKE to STROKE_COLOR and widens empty scopes to ALL_SCOPES. This value/alias acceptance does not assert byte-identical metadata round trips or UI application of tokens to a design.

![Initially empty file](figma-export-267-native/before.jpg)
![Imported light/dark values and primitive aliases](figma-export-267-native/appearance.jpg)
![All collections and imported Tokens](figma-export-267-native/tokens.jpg)

The structured readback, expected values, audit report and source manifest are in the same evidence directory. The full export/report implementation, remaining import routes and plugin still require their own PR verification.
