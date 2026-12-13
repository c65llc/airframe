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

The complete serial Go gate and full site lane remain pending for this source.
No full gate or native GUI import is claimed here. The app-design blank-file
native import, screenshot evidence, packaged plugin/REST routes and complete
#144 acceptance remain unverified by this layer.
