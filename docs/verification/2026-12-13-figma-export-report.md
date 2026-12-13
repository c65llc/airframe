# Native projection report verification

Part of #144. The first emitter consumer test failed because ReportFigma was
absent. The implemented pure API passes all-type/collection, exact native-value,
font override, filtered alias, gamut mapping, deterministic rerun and invalid
plan tests; scoped source coverage is 95.8%. CLI text/JSON and readonly MCP
consumer tests then failed because projection fields were absent. Both adapters
now pass, alongside the full focused export consumer set and executable guide.
Native values are compared with actual generated mode files, rather than only
with reconstructed expectations. Expected projections are informational and do
not alter linter warning registration or ordinary build JSON.

The parent CLI parity/source-protection fixes were merged, preserving both the
informational adapter and guarded provenance. The complete affected emitter,
CLI and MCP race suites pass at source `cc78e4a8575174ae698648c81d725616846e790d`. This includes
empty projection arrays, unchanged ordinary build JSON and strict lint before
and after export. The new strict-lint fixture initially failed its baseline
format check; running the real fmt command before the baseline corrected the
fixture without changing lint rules. The failed and passing results are both
retained. ReportFigma has 95.8% scoped coverage; the text adapter is 87.5%, with
residual serialization/error boundaries. Whole legacy package coverage is
88.2% emitter, 83.7% CLI and 89.7% MCP, not a claim of whole-layer floors.

Source `5d6fdac02a01d022ab9877fe814bcc08d4518082` passed the complete serial
`go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate,
plus the full site lane: frozen installs, CLI/WASM/app/embed/site builds,
CSP/link/live/unit/interface checks and 128 Chromium workflows (30.7 seconds).
The later parent PR directory-alias correction must still be inherited and
verified before merging this layer; these results do not claim that future
source or native GUI import. The app-design blank-file
native import, screenshot evidence, packaged plugin/REST routes and complete
#144 acceptance remain unverified by this layer.

Reconciled source `3e2b780fa155915920aef604014df4e1415cc3ce` inherits the parent CLI's in-content directory-alias/source-digest correction and passed the complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate with the full corpus and default timeout unchanged. The complete site lane at 5d6fdac remains separate earlier-source evidence. The final follow-up records verification only.

The actual tracked app-design export from the full-site-tested 5d6fdac binary was imported through Figma's native UI into a newly created empty file. Read-only readback verifies five collections, eight modes, 194 variables and all 224 values (148 alias cells/76 literal cells); all 224 CSS code-syntax cells match. Numeric comparisons allow 1e-7 for native float32 representation; aliases require exact target identities. Screenshots, binary/file hashes, expected values and the complete readback/audit are inherited in `figma-export-267-native/`. Native scope normalization is explicit: empty scopes become ALL_SCOPES (64 mode cells), STROKE becomes STROKE_COLOR (27), and FONT_STYLE becomes FONT_WEIGHT (3). This verifies the blank-file value/alias acceptance, not byte-identical metadata round trips or application to bound design layers. The later parent correction changes source discovery, not these exported values. #144 can close only after both command and report PRs are merged with complete current-head checks and review.

## Accepted-parent integration

At c85f504f3f99d684a350d5c6bdf3dfeb6bba8e6f, an append-only merge integrates
accepted main 2b48eac after export parent #267, the source draft/import foundations
and fair admission merged. Four conflicts were the report additions overlapping
the parent's already accepted files. Their resolved bytes are identical to the
reviewed 169b538 head; all other accepted-main changes are retained. The net diff
against main is the eleven owning report files, not a duplicate parent.

Complete gofmt, `go vet ./...`, `go test -race ./...`, and
`make build wasm-vet design-check browser-gate-check` pass. The entire original
corpus/default timeout remain unchanged. The report adds no changes to accepted
web, website or app-design trees (`git diff origin/main HEAD` for those trees is
empty). Existing actual Figma/readback evidence remains historical proof of the
unchanged native export values; no fresh live Figma or UI inspection is claimed
for this merge-only correction. Fresh current-head CI/review remain required.
