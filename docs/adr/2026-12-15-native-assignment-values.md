# Native assignment values

- **Status:** Accepted
- **Date:** 2026-12-15
- **Related:** #297

## Context

Native hosts receive untrusted assignments, while current exported constructors
only provide compile-time types. Repeating schema checks in each app drifts from
UIJig authoring. Swift dictionaries merge canonically equivalent Unicode keys.

## Decision

Export tagged values and ordered assignment records under ComponentContracts.State,
which is already unavailable as a component name. Generate validation from the same
contract as defaults and presets. Resolve complete inputs into a fresh record.

## Consequences

Hosts gain one shared validation boundary without an app dependency or new property
type. They give up dictionary convenience and must qualify shared State helpers
separately from each component's State preset enum. Existing constructors remain
unchecked; untrusted hosts must use the resolver before changing views.

Qualified standard-library references require rejecting a Swift component named
`swift` and token containers named `Swift` (Swift) or `kotlin` (Kotlin), only when
contracts are exported. These names shadow the language module/package and yield
uncompilable helpers. This tightens accepted naming; rename those containers or
components. Other helper names remain available as components. Token-only output
keeps its previous naming validation. A native compiler reproduced the Swift
failure before adding the early, corrective diagnostic.
