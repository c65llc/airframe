# DTCG resolver export verification

Related #158.

- Validated the actual app-design output and every referenced set against the
  bundled published 2025.10 JSON Schema using an offline schema loader.
- Independently merged the resolution order and followed alias values for
  every declared mode combination. Compared these values with Airframe.
- Covered combined overrides, entirely fixed axes, exclusion and resolution
  of aliases to omitted tokens, shape of shadow-property aliases, widget
  inventory, path-safe separate output directories, and invalid projections.
- Exercised actual CLI build and stale-output detection for referenced files.
- Confirmed byte-identical repeated exports.

The import command and exact source-to-resolver-to-import contract comparison
are the next layer of #158. No external resolver consumer was used in this
verification.
