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
