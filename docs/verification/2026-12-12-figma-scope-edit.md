# Shared Figma scope source editing

Part of #145. PlanTokenSet initially rejected figma.scopes; a failing public planner regression preceded the change. The exact dotted key now uses the existing nested extension editor. Tests verify single-token and shared batch edits, a changed nonempty source recordVersion, untouched source before application, preserved custom extensions/description, explicit empty lists, null removal/empty-container cleanup, malformed arrays, duplicate/exclusive/unknown/type-incompatible scope lists and unknown dotted subkeys. Canonical parser validation refuses invalid proposals without generated output.

MCP and skill race suites pass in7.557s/1.547s. Existing preview, source-version conflict, writes-flag, approval and auditing paths are reused. No new write tool or dependency is introduced. This seam does not automatically import native metadata or deliver the native CLI/app/MCP import flow. Full local gate and tested SHA are recorded in the PR evidence table; native picker behavior remains covered by the previously recorded27-scope test, not re-tested here.


The first full gate failed the installed real-skill text/hash fixture after an unnecessary edit to its generic field list. The exhaustive new-field guidance now lives in the tool description and Figma guide; the generic embedded skill remains unchanged, preserving its installed footprint without updating generated fixture/lock contents. That failed gate is not claimed as passing. The final gate includes internal/skills as well as MCP/skills.
