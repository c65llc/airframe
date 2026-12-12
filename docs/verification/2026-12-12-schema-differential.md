# Schema differential race verification

Issue #217: full repository race verification timed out after ten minutes in TestDifferential. The harness retained every cloned mutation tree for one document and repeatedly classified diagnostics whose message shapes already had witnesses. A process sample recorded an8.4GB peak footprint.

The mutation helper now visits each clone immediately. Two workers compare a bounded queue while generation and random choices remain serial. Shared accounting is locked; the queue closes and drains on normal or fatal return. Mismatch reports sort deterministically. Each message shape needs one witness. Every document, mutation, deterministic seed, sample count, oracle comparison and final assertion remains. No timeout, retry or skip changes. Production schema code is unchanged.

Tested implementation694f55acbdbc18f5cfa368a01013d71d8c50e098:

- Pre-stream normal baseline:185 documents,290046 cases,222321 findings,0 mismatches,85.37s.
- Full differential race: exactly the same counts,355.38s (package356.535s), pass.
- Full repository go test -race ./...: pass; schema package378.636s.
- Full normal Go tests, go vet ./..., make build wasm-vet: pass. Final WASM-linked schema check49.389s.
- Process sample at4m of bounded race:83.1MB footprint, peak96MB at that point; this is not a final peak measurement.

Original full race, witness-only and stream-only versions exceeded600s; those failures were not retried unchanged. The final bounded implementation passed without reducing the corpus or extending the default test budget.

Not verified: application/native integration behavior and arbitrary host starvation. Remote required checks and automated review remain required before merge. No dependency, generated-file or CI configuration changes are included.
