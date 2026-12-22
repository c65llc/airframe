# Code Connect template verification

- **Related:** #149
- **Status:** Generator and offline parser proof

Failing-first tests cover deterministic template generation across four source
languages, all four contract property types, absent mappings, inherited base
records, unavailable platforms, unsafe path declarations, dry-run, formatting,
stale detection and deletion of obsolete marked outputs. Unrelated files stay
in place. The focused Go race tests and the complete emitter, CLI and lint suites
pass with the native Swift and Kotlin toolchains.

A disposable copy of the current `app-design` base was given synthetic Figma
node mappings, example source paths and a four-property contract for each of its
nine actual component records. `airframe figma connect` wrote 36 templates, and
`@figma/code-connect@2.2.0` ran its real `connect parse --skip-update-check
--exit-on-unreadable-files` command against four separate configurations.
Each configuration returned nine parserless documents with the expected label,
source paths and template code (React/JSX, SwiftUI/Swift, Compose/Kotlin, WinUI/XML).
The synthetic records and source paths are disposable parser fixtures. This
proof establishes template syntax, without establishing real Figma node links,
production implementation signatures, rendered Dev Mode examples or publishing.

Automated parser CI, opt-in unmapped lint and snapshot-based property matching
are subsequent work for #149.

## WebAssembly size follow-up

The first full gate stopped at the existing raw WebAssembly ceiling:
12,003,983 bytes against the 12,000,000-byte budget. The concurrent plugin
test run was cancelled when the workspace test command failed. The rebased
build disables compiler inlining for the shared emitters, in addition to
the existing config setting. No feature, dependency, or size threshold
was removed or changed. The measured rebased artifact was 11,719,583 bytes
raw and 2,168,267 bytes with Brotli. Its browser and worker gate is rerun
with the committed compiler setting.
