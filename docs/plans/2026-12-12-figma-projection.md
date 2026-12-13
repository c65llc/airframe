# Figma projection plan

Part of #145; after PR221.

1. Add failing tests for real exporter projection, font/alias/color preservation, changed alias presence and broad/partial context matching.
2. Use project.MemFS and the existing native pipeline to consume actual emitter output; validate selected remBase and preserve causes.
3. Compare literals in native units with documented color tolerance and narrowly defined numeric precision. Index by token to avoid scanning unrelated records.
4. Test malformed generated outputs, empty baselines, real app-design data and meaningful edits. Run importer race/coverage and full local gates before a focused PR.
