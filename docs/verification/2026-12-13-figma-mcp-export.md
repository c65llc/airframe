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
The remBase direct-API repair #230 has merged; this branch relies on the merge
queue to test the combined current main before delivery.
No network client or write capability is added by this tool.

CI caught a missing tool entry in the website's machine-readable `llms.txt`.
The existing site checker failed for `airframe_figma_export` before the source
list was updated. At c30e5c8ff83940471fbd4bfed302438fb46078ee, the full
`CI=1 make site` gate passed: CLI/WASM/app/site production builds; all CSP,
link-checker, live-tree and site unit tests; binary/tool-list parity; all links;
and 128 Chromium end-to-end tests. This changes documentation only; the
previous complete Go race/vet/build evidence remains applicable to its unchanged
Go implementation. Native Figma desktop and diff/import tools remain unverified.

Automated review found that the adapter's Figma-only configuration discarded the
CSS/Swift/Kotlin platforms needed for native codeSyntax metadata. Four new
consumer regressions reproduced missing WEB/iOS/ANDROID bindings for a mixed
platform, default projection, explicit selection and a default-name collision.
The dedicated BuildFigma boundary now retains the original project context while
running only the requested Figma emitter and its diagnostics. All four cases
match the direct emitter byte for byte and return only its files and skip
warnings. Affected complete emitter/MCP race suites pass (10.633s and 9.087s).
The complete Go gate must be rerun after this implementation repair; the prior
Go and site evidence above describes the earlier implementation only.

After the code-binding repair, implementation
5c0bab80d8379ff3d9717139c5a18d0401745a33 passed the complete
`go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet` gate,
with the normal test timeout and full differential corpus (schema race 480.062s).
Heavy local integration Go gates now take one exclusive process lease to avoid
overlapping schema stress tests; no test is skipped and no timeout is raised.
The new BuildFigma boundary has 100% scoped coverage and the MCP adapter 96.9%;
the combined existing emit/MCP package coverage is 88.8%, not a claim of overall
coverage compliance. Site binary/tool/schema parity also passes with the rebuilt
5c0bab8 CLI against the earlier fully checked c30e5c8 site. The 128-browser-test
site run above remains evidence for c30e5c8, not a new browser run at this repair.
