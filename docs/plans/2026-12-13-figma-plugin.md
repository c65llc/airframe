# Offline Figma plugin plan (#146)

Implement the [plugin spec](../specs/2026-12-13-figma-plugin.md) as focused layers,
with tests before implementation and a full relevant gate per published layer.

1. Define bounded transport/domain records and parse existing native/neutral
   inputs. Use the independent designer fixture and current Figma API reads as
   external evidence. Test malformed/ambiguous inputs and projection fidelity.
2. Add the pure snapshot-to-plan engine: aliases, metadata, styles, ID/name
   matching, mode capacity, orphans and nondestructive updates. Prove repeat
   planning is stable and input/config objects remain unchanged.
3. Add typed Figma read/apply ports and a private approval/freshness session.
   Cover changed snapshots, out-of-order replies and exact partial-write reports.
4. Add the pnpm workspace package, offline bundled manifest/UI, and build/tests
   with the existing pinned compiler and tooling. Validate every new dependency's
   purpose and age; integrate its checks into the existing CI route and gate.
5. Add the versioned plugin-pull adapter to #145, preserving IDs, metadata,
   styles and aliases through canonical import and equivalence proof.
6. Test the actual development plugin on this Mac in an isolated test file.
   Record push/pull/app-design parity, changed values, a bound rename, styles,
   declared limits, no network and the remaining unverified boundaries.

Separate domain/transport, native adapter, UI and CLI transport work into reviewable
PRs when they cross multiple layers. Merge through the protected queue only after
complete current-head checks, clean automated review and resolved threads. Do not
publish to the Community as an incidental part of native testing.
