# Tokens Studio receipt verification

- **Related:** #155, #157

The failing-first receipt tests exercised both folder and single-file layouts,
canonical DTCG token hashes independent of key ordering, CRLF file equivalence,
metadata and inherited group properties, and refusal of malformed or
out-of-layout paths. Receipts derived successfully from the actual app-design
emitters in Tokens Studio, Penpot and single-file formats. Version-one
standalone and base-extending locks validate against the updated schema;
base-only lock bytes and the previous filtered-build behavior remain compatible.
Vendoring base sources preserves an existing Studio receipt.

An additional CLI regression reproduced receipt advancement before a later
output write failed. The receipt is now installed only after the outputs in an
unfiltered Studio build. A normal state-save test reproduced the same hazard
with native host ordering; all 39 state tests now pass, including partial
failure, retained old receipt and successful retry. Canonical-source and reserved
lock-path collisions are refused before writes.

The exact plain-config WASM compilation measured 12,013,682 bytes, which is
above the existing raw budget. The separately tested pending shared emitter
inlining optimization measured 11,702,891 bytes with this work. The complete
gate must run with that accepted build configuration before publication.
The file receipt is the first layer; changed-leaf reconciliation, build refusal
for designer edits, the lint rule and command remain subsequent work. No tokens
were synced to an external account for this test.
