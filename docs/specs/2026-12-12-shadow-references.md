# Typed references inside shadow layers

- **Status:** Implemented in PR stack; merge in progress
- **Date:** 2026-12-12
- **Related:** #193; composite-token roadmap

Shadow color and dimension properties may reference tokens of their respective
types. Every layer retains its own references; inset remains a literal boolean.
Existing literal shadows and whole-shadow aliases retain their representation.
Resolution follows property references in the effective mode context, reusing
the shared alias graph for type/tier/retirement/usages and rename checks.

Resolved values remain ordinary shadow layers, so native emitters consume the
same literal model. CSS and Tokens Studio preserve property references where
supported, resolving filtered dependencies as their existing policies require.
The editor's source representation must retain references rather than save
placeholder literals. Equality and mode ambiguity compare referenced targets.

Acceptance tests cover mode-dependent values, property types, unresolved
references, equality, schema validation, source round trips and emitters.
