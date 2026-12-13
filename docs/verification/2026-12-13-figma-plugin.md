# Offline Figma plugin design verification (#146)

This is a design-stage record. No plugin implementation, manifest, package,
Community upload or packaged-plugin UI verification is claimed.

The existing independent designer file was read through the connected Figma
Plugin API without mutation. Its Appearance collection still has light/dark
modes. The known FLOAT variable `space/base` (VariableID:1:3) retains 8/12 and
WEB code syntax `var(--spacing)`; `space/action` (VariableID:1:4) retains aliases
to that same ID in both modes. Both retain ALL_SCOPES, matching the original
native-export fixture. The full bounded report is saved in the task's
figma-plugin-qa/designer-fixture-native-read.json artifact. This is real file/API
read evidence, not a packaged plugin push/pull or desktop UI test.

The design's manifest network restriction, variable types (including TIMING and
EASING), code-syntax platforms, mode-limit failure and public file-key limitation
were checked against the primary API pages linked from the spec. Repository
inspection confirmed that the neutral JSON contract resolves root aliases and
that figma.lock.json, rather than token metadata, is the designated identity
location, including future style records. Internal document links and whitespace
were checked before committing this design.

Remaining: bounded transport/parser tests and implementation; workspace package,
production builds and locked dependency validation; pure planning and typed
native ports; approval/freshness and partial-error tests; native API writes and
binding-preserving rename; CLI plugin transport/proof; actual development-plugin
loading, file input, approval, accessibility, network denial and app-design
round-trip verification on this Mac.
