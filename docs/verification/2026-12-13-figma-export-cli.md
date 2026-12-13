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
for this proven parity correction, not retried for a test timeout. The corrected source `07d1a3f68b353f78f3f5e35eb6b6cec3a18fe043` passed the
complete `go test -race -p 2 ./...`, `go vet ./...` and `make build wasm-vet`
gate, with the full corpus and default timeout unchanged. The earlier complete
site lane at 2029e00 remains separate historical evidence; this source changed
only destination/source safety, byte parity, tests and explanatory documents. Prior package coverage is baseline-inclusive,
not a claim that whole legacy CLI/project packages meet a new coverage floor.

Not verified here: native desktop import of the new root provenance extension,
app-design blank-file GUI round trip, the remaining per-token projection report,
or completion of #144. No dependency, lockfile, generated emitter golden or CI
configuration changed. The next layer must complete conversion diagnostics.

PR #267 review found a remaining in-content alias case: byte-identical output was not recognized through `ds/review` pointing to `fg`, producing duplicate-token errors on reload. New CLI regressions failed first, as did a resolved-base source-digest regression. The fix gives project/base classification the source filesystem and recognizes equivalent output roots only for validated native mode files without canonical facts. Canonical authored files through the same aliases remain visible. Focused export/project race regressions pass; the corrective source still requires the complete serial gate before publication and fresh review.
