# Native watcher test correction

1. Preserve the failing Windows job as red evidence; inspect the contract and existing deterministic timer tests.
2. Replace the one-delivery assumption with all-path collection and assertions across every native batch. Keep scope, own-write, root and truncation checks.
3. Run the complete desktop gate (app bundle, locked Rust tests/clippy, host tests), full Go build/gates and current-head CI on Windows before merge.
