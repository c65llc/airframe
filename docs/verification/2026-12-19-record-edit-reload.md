# Record Apply and reload verification

- **Related:** #403

The macOS installed VS Code job for #400 reported a timeout after a contrast
removal preview. Two deterministic state regressions reproduced a compatible
failure: a guarded Apply queued behind a same-project reload returned
`discarded` whether the source was unchanged or changed. The fix retains the
project identity across routine reads, revalidates the exact held source, and
retains the existing post-await ownership checks. Explicit opening or closing
still discards stale operations, including a reopen of the same host object.

The two failing-first tests and the reopen test pass. All 49 state and contrast
editor unit tests pass. The web workspace lint and typecheck pass. The exact
commit's full local gate and installed-editor checks are required before merge.
