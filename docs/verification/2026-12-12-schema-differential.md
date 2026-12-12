# Schema differential race budget

Issue #217: full repository race verification timed out after ten minutes in TestDifferential. The stack showed repeated diagnostic message-shape regex matching.

Reachability requires one witness per shape; occurrence counts were never asserted or reported. Stop matching already witnessed shapes, and stop classifying diagnostics once every shape has a witness. All documents, mutations, deterministic seed, sample counts, oracle comparisons, mismatch reports and final shape assertions remain unchanged. No timeout, retries or skips change. Production schema code is unchanged.

Verification pending: full differential corpus under race, full repository Go race suite, vet and build. No native UI/product behavior is changed or manually verified by this harness fix.

The witness-only optimization alone still timed out at600.3s under race. Process sampling showed peak footprint8.4GB. The mutation helper retained all cloned trees for one document before any comparison. It now visits each freshly cloned mutation immediately, preserving order, deterministic random choices and every comparison while releasing the large batch. Baseline normal-run case counts are being captured for exact comparison.

Streamed generation retains a small live working set. Two bounded comparison workers now process every case; generation/random choices remain serial, shared result accounting is locked, and the channel is closed/drained on normal or fatal return. Mismatch reporting is sorted for deterministic output. Final race and case-count validation is pending.
