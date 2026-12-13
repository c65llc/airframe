# Read-only Figma MCP export verification

Part of #150/#144. The first tool test failed with unknown tool before the
adapter existed. Affected race suites now pass: internal/mcp (5.346s), skills
and internal/skills. New adapter coverage is 97.4%; the unforced branch is the
native absolute-directory resolution error. Existing whole MCP package coverage
is 89.8%; this is not a claim of whole-layer coverage compliance.

Tests cover native files and skip reasons, exclusion of CSS on a mixed-format
platform, platform filters, ambiguity/explicit choice/missing platform, transient
default projection, missing project, partial source load, emitter mode-limit
refusal without partial files, read-only MCP wire access, normal response fences,
audit and unchanged files, plus agent-memory calls. The shipped skill catalog
and deterministic text install fixtures pass, including preserving edited copies.

The full repository Go race, vet, CLI build and WASM gate passed at
3e36147 (the feature implementation and executable guide example).

Not verified: live Figma import, native app UI,
Figma drift/import tools, REST/plugin routes, plan entitlements, or screenshots.
The remBase direct-API repair #230 must land before the complete integration.
No network client or write capability is added by this tool.
