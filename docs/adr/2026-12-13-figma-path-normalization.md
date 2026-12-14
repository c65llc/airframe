# Native and WASM path normalization

- **Status:** Accepted
- **Date:** 2026-12-13
- **Related:** #145, #271, PR #241

## Context

macOS can resolve composed/decomposed Unicode and case variants to the same
file. A public planner regression reproduced an output aliasing an unchanged
canonical source; another reproduced an alias of a newly proposed source.
Portable comparison must protect both sets before writes. Directly linking
Go Unicode normalization into the combined WASM measured 2,142,559 Brotli bytes,
exceeding the unchanged 2,100,000-byte budget.

## Decision

Normalize comparison keys through a private platform boundary. Native Go uses
the already pinned x/text NFD implementation. js/wasm uses the host's standard
String.normalize("NFD") after the same Go lowercase operation. Neither returns
a rewritten source path; actual path spellings remain in proposals/errors.
Both original and proposed canonical paths participate in collision protection.
No evaluator, network, new dependency, budget increase or reduced Unicode
coverage is introduced.

## Consequences

The browser implementation relies on the normalization intrinsic available in
the supported JavaScript hosts. Its behavior must be tested through a real
WASM call; native-only Go tests do not cover the syscall/js boundary. A read-only
combined overlay measured 2,098,723 Brotli bytes under Node 24.18.0 and passed the actual Unicode
refusal through the public agent bridge; final combined gates remain required
after production propagation. Existing-source/new-source refusals and legitimate
generated-output updates remain covered by native public planner regressions.
