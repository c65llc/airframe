# Native Figma scalar conversion verification

Part of #145, after mapping records in PR212. This is a private pure converter, not a user-facing import operation.

Tests were written first and failed on the missing converter. Unit and importer race tests then passed. A later failing regression caught needless conversion of unchanged rem units; identical source/target units now retain their numeric value without arithmetic or requiring remBase. Another failing regression caught an array accepted under native string type; native string now requires one family name.

Coverage: converter100% scoped statements; whole importer96.9% on the targeted race/coverage run. Tests cover unitless FLOAT dimensions/durations/font weights; native DTCG unit objects; mapped aliases; number/color/family values; compatible source types; finite positive remBase when needed; overflow, malformed JSON, unknown/missing object fields and units, invalid weight bounds and empty/mixed family lists. Source records remain unchanged; parser/color causes are retained in source-located errors.

Not verified or implemented: automatic type inference, existing-token type/unit selection, export-projection comparison, preserving unchanged authored colors/derived expressions/font fallback stacks, graph type/cycle proof, source-preserving canonical file edits, lock persistence, native write/update, CLI/app/MCP entry points. The whole proposed project must pass proof before a later layer offers writes.

Normal full Go/vet/build/WASM gates passed on the scalar implementation; later test additions pass importer race too. The final full repository race gate passed as recorded below. Independent native designer fixture records convert 8/12px into0.5/0.75rem and retain their mapped alias edge. The inherited schema differential race timeout was repaired in #219 before this final full gate.

Scoped pre-PR checks: Security scan:0 P0 critical,0 P1 high,0 P2 warnings across the six Figma Go files and adjacent native fixture data; no process/network/SQL/HTML execution boundary or dependency change is introduced. Naming review uses Go snake_case files and camelCase private identifiers. Automated standards audit is unavailable: no .standards.yml exists in this Airframe checkout; no onboarding/config changes are included. Coverage numbers above are scoped/importer results, not a claim of repository-wide95% coverage.

Final tested implementation b773313c0cc8aebb5dc9b03c7e076d6e7aec504d passed full go test -race ./... (schema369.446s), go vet ./... and make build wasm-vet (WASM-linked schema56.378s). Latest importer race/coverage on that implementation passed4.576s:converter100%, importer96.9%. The branch includes #219 and #195 repairs; subsequent parent merges only add verification documentation. No failed local check remains. Remote CI and automated review remain required before merge.

Projection work exposed nonzero inputs silently becoming zero during unit conversion. A failing smallest-float regression reproduced it; positive/negative dimension and duration underflow now return a located error, while genuine zero remains valid. Tested repair dc32dc53dba5adbebd7e1cab6339c6fd52306221 passed full go test -race ./... (schema396.054s), go vet ./... and make build wasm-vet (WASM-linked schema50.994s). Targeted importer race passed3.814s with scalar helpers100% and importer96.9% coverage.
