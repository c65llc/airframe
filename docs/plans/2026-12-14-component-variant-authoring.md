# Component variant delivery plan

- **Status:** Active; native component authoring is accepted on main
- **Related:** Airframe #282

1. Core/report origin metadata: failing-first inherited/local/empty/reset consumer
   cases through actual Go/WASM bindings. Add only optional report fields and the
   minimal read-only source accessor; retain existing componentSet semantics. Full
   Go/WASM and web/native gates. One independently reviewable layer.
2. Typed variant controls: failing-first form adapter and browser cases. Add one
   variants field plus controls operating on its existing draft. Test preservation,
   malformed drafts, empty override versus reset, keyboard focus and stale results.
3. Native and Corten acceptance: fixed bounded action for the variants field; actual
   webview Apply/save/reopen and disposable project proof. Preserve base/source/
   output guards; inspect captures. State explicitly that Corten has no configured
   component variants if the accepted source still has none, using public fixtures
   for inheritance semantics rather than inventing production definitions.

Decide final stack size from the diff before code; keep each layer below about 400
lines and independently gated. Fresh exact-head clean automated review and all CI
remain mandatory. Do not start this implementation on a parent being restacked.
