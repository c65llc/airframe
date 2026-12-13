# Token change impact

- **Status:** Implementing
- **Date:** 2026-12-11
- **Related:** #181; Tokens Studio capability roadmap

`airframe usages <token> --transitive` reports downstream tokens and their
consumer reads in each effective mode context. Direct-only output remains
unchanged. MCP and the shared visual hosts use the same Go implementation.

The report follows active references, including composite properties and
relative colors. It never joins edges from mutually exclusive contexts.
Each dependent has one deterministic shortest chain from the selected
token. Cycles terminate. Platform filtering applies to consumer reads,
not the token graph. A dependency means a value *may* change, not that an
edit necessarily changes its resolved value.

An optional context restricts the report to the supplied axis values.
Unspecified axes vary only when a potentially dependent token varies on
them. Reports exceeding 4096 contexts require a narrower context rather
than returning partial results.

The visual design adds an opt-in “Show downstream impact” control to the
existing usages page, followed by context sections containing dependency
chains and consumer locations. Direct reads and aliases retain their
existing presentation. All file content is rendered as text.

Acceptance: multi-hop and diamond graphs, composite and derived references,
mode shadowing, cycles, empty results, platform filtering, invalid contexts,
CLI/worker parity and a shared-host browser flow are covered by tests.
Newly failing invariants remain in the existing edit-preview lint delta;
this report does not predict an edit that has not been supplied.
