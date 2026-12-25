# Show read-input delivery

- **Status:** Active; provider/observer/owned-load layers merged, public show in development
- **Related:** c65llc/corten#178; c65llc/gantry#207
- **Spec:** ../specs/2026-12-22-show-read-inputs.md

1. Optional BaseReader with vendored/unsupported implementations, original error
   ownership and settings revalidation merged in #428. Preserve BaseSource.
2. Native Git/local adapters merged in #429. Select existing providers without
   fetch and name actual working-tree fallback. Finish platform qualification;
   discarded lower-level Git causes remain an explicit gap, not a provenance claim.
3. Recorder and owned ReadWith layers merged in #430 and #433. Record project/base
   reads through the report, validate settings, seal scopes and retain cleanup
   causes. Directory discovery is bounded before collecting excess entries.
   Vendored aliases use the app view; actual Swift/Kotlin consumers are covered.
4. Opt-in public MCP/Go show contract added with request context, same-owned-load
   observations, bounded encoded success/error data and preserved legacy bytes.
   Finish full compatibility and actual Corten acceptance before adoption.
5. Replay real Corten macOS/Android and mutation/base controls, full selected
   Go/browser/native gates, current-head review and protected merge.

These layers are prerequisites, not completion of Corten generation. Keep
focused review layers and unchanged tests, budgets and runner choices. Never
claim unavailable native/browser checks passed. Complete actual source authority,
Starboard closure and Corten generation/native adoption remain required.
