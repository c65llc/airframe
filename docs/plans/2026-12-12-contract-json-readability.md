# Contract JSON readability delivery

- **Status:** Active
- **Related:** #222

1. Reproduce compact reopened contract fields with a failing form-model test.
2. Indent component JSON only; size native JSON textareas to bounded line counts.
3. Extend real component editor save/reopen checks for visible formatted content,
   unchanged source on open, and runtime property/state/event preservation.
4. Run the full Go/web/browser/native-panel gates before publishing; serialize
   browser work with the shared resource coordinator rather than changing checks.

The full gate exposed #232: first reproduce deferred focus stealing deterministically,
then cancel obsolete focus intent and retain native-name/environment values through
the actual WASM save/reopen/reset flow before the final full gate.
