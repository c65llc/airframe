# Identity-aware native import preview

Part of #145. Extend the shared read-only preview with an explicit selected Figma file key and original lock bytes. With a key, use only the selected-file local IDs and known global publish aliases from that lock for mapping; reject a separate caller-supplied identity index to avoid ambiguous provenance. After canonical proof and lint, compose sealed native observations into proposed lock bytes. Include changed lock bytes in the source proposal and existing bytes in the current-source evidence, preserving absence versus an existing file. Return the selected key in the report.

Without a key, retain the original read-only mapping/proof API and require absent lock bytes. Source/file-key ownership and write/conflict authorization remain adapter responsibilities. No filesystem writes or new dependencies. Depends on the observation planner, #236, #241 and default-output fix #242.

Reserve figma.lock.json for identity bytes when a file key is selected. Reject generated files or folders at that path, including case variants on case-insensitive hosts, even if an output is unchanged on disk.

The reserved identity output path is now checked even when no Figma file key is selected. Actual regressions first reproduced lower/upper-case generated output replacing the existing identity file during an unscoped import. Every generated path, including unchanged outputs, is checked before optional identity planning. Corrective full gates and propagation remain pending.
