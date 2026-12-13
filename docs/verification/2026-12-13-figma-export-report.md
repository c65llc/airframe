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

The parent CLI parity/source-protection fixes still need merging into this
layer before its complete affected race suites and full serial Go/site gates.
No full gate or native GUI import is claimed here. The app-design blank-file
native import, screenshot evidence, packaged plugin/REST routes and complete
#144 acceptance remain unverified by this layer.
