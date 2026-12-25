# Native Figma variable write orchestration

Related: #146. The private reviewed plan is detached from the UI response. A
single-use review ID is checked against a fresh native observation before any
mutation. New collections reuse their initial base mode, variables are allocated
before alias cells are written, and existing collection/mode/variable IDs are
preserved on supported renames. Orphans are retained. A native exception returns
the completed operation prefix and failed operation; a partially executed host
operation may require a fresh read before retrying.

Mocked native tests cover writes and their order, aliases, in-place identities,
changed observations, rejected approvals, overlapping review/apply calls,
partial failure, invalid API IDs and non-Error exceptions. Package coverage is
100% for lines, branches and functions. The thin concrete Plugin API adapter,
styles, actual UI and manual Figma run remain follow-up layers.
