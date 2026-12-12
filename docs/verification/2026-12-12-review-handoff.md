# Review workflow verification

- **Date:** 2026-12-12
- **Related:** #201

| Check | Result |
| --- | --- |
| Complete deterministic notes, provenance, escaped agent data, project-bound draft queue | Passed |
| Fresh lint downloads, stale host/files/results, local selection changing during lint, actionable failure cause | Passed |
| Actual Agent panel preserves existing text, consumes once, sends nothing automatically, clears on project change | Passed |
| Out-of-order imported reports and outdated evidence after failed recomparison | Passed regression tests |
| Full `go test ./...`, `go vet ./...`, `make wasm-vet` | Passed |
| `CI=1 make web-test` | Passed, 518 tests and all lint/builds |
| Review downloads and desktop Git comparisons via bridge stand-ins, Chromium/WebKit/Firefox | Passed, 18 browser tests; review axe 0 and CSP 0 |
| `make site` | Passed, 125 browser tests and static/unit checks |

Not verified: native WebView download dialogs, a real signed-in local agent,
its filesystem/Git actions, or GitHub publication. The UI prepares an editable request; it does not publish a PR or
send a message automatically. API-provider agents are not offered the Git handoff.
No native Rust code, dependencies, lockfiles or visual baselines changed.
