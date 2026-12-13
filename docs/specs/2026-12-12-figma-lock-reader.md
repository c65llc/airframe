# Figma lock identity index

- **Status:** Read boundary for #145, depending on reader #208 and test repair #219.
- **Date:** 2026-12-12.
- **Related:** Figma mapping spec §9, native identity observations §10.

Read version1 figma.lock.json bytes into an importer identity index for one explicitly selected file key. Local variable IDs enter the index only from that file. Known publish keys from every lock file enter using the observed native alias spelling VariableID:<key>/-1:-1, so library aliases can resolve without mixing local ID namespaces. Reject an identifier claimed by different canonical tokens, invalid names/identifier shapes and unsupported/malformed versions. Duplicate keys fail. Unknown fields, collections and styles are not interpreted or modified by this read-only boundary.

Missing lock bytes (nil) yield an empty index; an existing empty file is malformed. Bound input to16MiB,1024 files and100000 variable entries. No filesystem/network calls, synthetic identities, lock updates or writes occur here. Mapping still validates that a locked canonical token exists. A later lock editor must preserve other files/styles and learn native publish keys only where ownership is established.

Reserved field names version/files/variables/id/key are exact and case-sensitive; case variants are malformed rather than silently treated as aliases. Interpret only validated tree nodes, avoiding a second decoder with different field-matching semantics.
