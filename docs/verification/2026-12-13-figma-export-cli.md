# Figma export command verification

Part of #144. Consumer tests first failed because the command was absent.
Subsequent tests reproduced duplicate-token failures after default exports and
a custom destination beneath content. The loader regression failed before
recognizing versioned generated provenance. Full affected CLI/project race
suites passed after the fixes, including executable guide examples, mixed
platform code syntax, platform ambiguity/filtering, offline missing/cached
base behavior, absolute/relative output directories, load/emitter/output errors,
retained unrelated files, unchanged reruns and authored-source retention.

Source `2029e00c538cfa0f6a22d941e98650817706c6f9` passed the complete
Go race/vet/CLI build/WASM gate and complete site lane, including 128 browser
checks and CLI reference parity. It uses JSON UseNumber for custom exports.
Additional consumer regressions then exposed source collisions (configured,
explicit and directory aliases) and configured-output byte drift. The fixes
preflight source identities before staging any writes and limit provenance
metadata to custom destinations, preserving standard build/check bytes for
configured output and equivalent explicit paths/aliases. All export consumer
regressions pass. The superseded final gate at 8466fab was deliberately stopped
for this proven parity correction, not retried for a test timeout. Complete
verification of the corrected final source remains pending. Prior package coverage is baseline-inclusive,
not a claim that whole legacy CLI/project packages meet a new coverage floor.

Not verified here: native desktop import of the new root provenance extension,
app-design blank-file GUI round trip, the remaining per-token projection report,
or completion of #144. No dependency, lockfile, generated emitter golden or CI
configuration changed. The next layer must complete conversion diagnostics.
