# Native watcher rescan verification

Related: #407. A pathless native notify event with its rescan flag set must
request a full project refresh, including when ordinary paths arrive in the
same debounce window. The new clock-controlled regression exercises the flag,
the reported partial paths and the reset of the flag between batches.

`cargo test --locked watch::tests -- --nocapture` passed all 11 tests on macOS,
including the real filesystem notification test with its original named files
and filtering checks. The native case now also recognizes an explicit full
rescan as valid delivery, while requiring any concrete paths to be expected.
An empty event sequence still fails.

A real operating-system queue overflow was not deliberately induced. The earlier
missing-event failure did not establish whether such an overflow occurred.
