# Verification: agent chat panel (web and desktop)

- **Date:** 2026-12-10
- **Change:** the Agent panel in the web and desktop apps, ported from Starboard's (`c65llc/starboard`, `docs/specs/2026-12-10-agent-chat-panel-design.md`)
- **Code:** `internal/mcp/agent.go`, `internal/wasmbridge/bridge.go`, `web/core/src/client.ts`, `web/app/src/agent/`, `web/app/src/components/AgentPanel.tsx`, `web/desktop/src-tauri/src/agent.rs`, `web/desktop/src-tauri/src/acp.rs`

## Verified

| Check | How | Result |
|-------|-----|--------|
| The panel's tools are the MCP server's, less airframe_diff (no git in the page); a write returns its sources and regenerated outputs as changes and leaves the caller's files alone; preview writes nothing; tool errors are results; unknown tools refused | `internal/mcp/agent_test.go`, `internal/wasmbridge` tests, `web/core/test/core.test.ts` on the real wasm | pass |
| The MCP server's writes still go through the root, with the symlink refusal, after the write path was made swappable | existing `internal/mcp` tests | pass |
| Providers, keys, settings, diff, session (proposals, apply, undo, discard, stop, step cap; outcomes of the app's write; undo leaves files a change created, since Airframe never deletes) | `web/app/test/unit/agent.test.ts` | pass |
| Local agents, page side | `web/app/test/unit/agent-local.test.ts` | pass |
| End to end in Chromium against a stand-in API: settings, chat, diff, apply, undo; axe 0 and CSP 0 | `web/app/e2e/agent.spec.ts` | pass |
| Desktop: keychain keys by origin, request plan and refusals; ACP client against a shell-script agent; clippy with warnings as errors; new crates the same vetted versions as Starboard's lock | `cargo test agent`, `cargo test acp`, `cargo clippy --all-targets -- -D warnings` | pass |
| Deployed site: /app/* detaches the site CSP and allows only the providers in connect-src | `website/scripts/site-check.mjs` (CI site job) | CI |

## Not verified

- A real provider, a real keychain, or a real local agent (Claude Code, Codex, Gemini CLI): they need the user's keys and sign-ins. The container has no keychain or display.
- WebKit and Firefox locally (CI runs them).
- The VS Code panel, which does not offer the panel yet.
- Two desktop tests fail in this container before and after the change (an empty `dist-desktop`, and a git partial-clone test); CI runs them on built assets.
