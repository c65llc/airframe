# Explicit native export provenance

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** #144, #142

## Context

Native mode files use the same `.tokens.json` extension as authored sources. A one-off CLI export can select any destination, including beneath content, without persisting that destination in configuration. Reloading such output as authored tokens causes duplicates. Excluding every native-looking file would hide unconfigured source documents that are intentionally linted.

## Decision

Mode documents exported to a custom destination add the versioned root extension `com.c65llc.airframe.figmaExport: "v1"`. Project and base loading recognize that marker only alongside valid native mode metadata and without authored Airframe facts. Existing configured/default native folders retain the same guarded detection. Unknown versions remain visible. Configured/default destinations retain the standard emitter bytes, including equivalent explicit paths or existing directory aliases, so build --check remains current. Custom export serialization remains deterministic; token values and all native metadata are preserved.

## Consequences

Exporting beneath content remains safe without changing project configuration. Explicit provenance distinguishes arbitrary output paths from foreign source inputs. Canonical documents are never hidden solely by location or a marker. This adds only root extension metadata, and leaves existing emitter/app output contracts and goldens unchanged. Native desktop import of the new CLI extension remains a manual verification step.
