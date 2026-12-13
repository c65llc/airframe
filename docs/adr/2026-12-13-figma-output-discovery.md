# Recognize generated Figma mode files during source discovery

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** #238, #144
- **Extends:** Native Figma export specification

## Context

Native mode exports use the canonical source filename extension and default to a folder beneath content. Ignoring a whole folder could hide authored source; recognizing a marker everywhere could hide unrelated native inputs.

## Decision

Share Figma output paths through config. Exclude a valid native mode document only inside a configured output folder, with its native mode marker and no canonical Airframe metadata. Keep malformed and authored files in the normal diagnostic path. Refuse Figma outputs whose paths collide with loaded source files.

## Consequences

Build→reload is stable for default/custom outputs, including content at the root. Generated modes do not enter source fingerprints. Authored files in an output folder remain sources and receive collision protection. Unconfigured native exports remain discoverable for diagnosis. No new package dependency or output-format change is needed.
