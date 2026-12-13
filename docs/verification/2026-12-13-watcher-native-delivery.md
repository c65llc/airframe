# Native watcher test verification

Fix #243. Windows CI job150951665752 failed the previous exact-one-event assertion with two deliveries: b0+b1 then b2. Both had root2, expected scope and no truncation. This is the red evidence; local native timing is not claimed to reproduce Windows scheduling.

The integration test now waits for all expected paths and validates every received frame and their combined path set. Existing synthetic-clock tests retain exact debounce, max-wait and suppression assertions. Production code is unchanged. Local full desktop and Go validation results and the tested SHA belong in the PR evidence table; Windows/macOS/Linux CI remains mandatory. No dependencies, lockfiles, generated files, retry/skip/quarantine or CI configuration changed.
