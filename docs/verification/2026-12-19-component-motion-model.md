# Component transition model verification

- **Related:** #183
- **Status:** Contract model and load-time validation

The failing-first component regressions expected a transition resolver and a
canonical authored map that did not yet exist. The schema and model now accept
state-to-state and wildcard rules with transition token citations. Tests check
exact and fallback precedence, unchanged states, default state selection,
unknown states, inheritance and complete local replacement. Token ownership
and transition type validation are load-time errors with the original
contract's file and line, including inherited contracts.

The new transition model functions have 100% statement coverage under race
tests. Component tests, vet, golangci-lint, the all-rules self-test and rule
documentation tests pass. The TypeScript component contract includes the
optional transition map.

Native Swift and Kotlin transition helpers, structured authoring controls,
actual runtime trace validation and the other suite spec pointers remain
subsequent layers.
