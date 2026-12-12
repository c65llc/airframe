# Tokens Studio import plan

- **Status:** Implementing
- **Date:** 2026-12-12
- **Related:** #156; ../specs/2026-12-12-tokens-studio-import.md

1. Test ordered sets, both input formats, independent axes and no-write errors.
2. Normalize supported values and preserve references and descriptions.
3. Materialize contexts, report tier inference and prove resolution equality.
4. Add a confined CLI importer with dry-run, overwrite protection and staged writes.
5. Verify exporter/importer round trips, malformed inputs, full Go and wasm gates.
6. Extend arithmetic and designer review in focused follow-ups.
