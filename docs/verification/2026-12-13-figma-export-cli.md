# Figma export command verification

Part of #144. Consumer tests first failed because the command was absent.
Subsequent tests reproduced duplicate-token failures after default exports and
a custom destination beneath content. The loader regression failed before
recognizing versioned generated provenance. Full affected CLI/project race
suites passed after the fixes, including executable guide examples, mixed
platform code syntax, platform ambiguity/filtering, offline missing/cached
base behavior, absolute/relative output directories, load/emitter/output errors,
retained unrelated files, unchanged reruns and authored-source retention.

The final source adds JSON UseNumber to preserve exact native numeric text.
The complete Go race/vet/CLI build/WASM gate and complete site lane remain
pending for that final source. Prior package coverage is baseline-inclusive,
not a claim that whole legacy CLI/project packages meet a new coverage floor.

Not verified here: native desktop import of the new root provenance extension,
app-design blank-file GUI round trip, the remaining per-token projection report,
or completion of #144. No dependency, lockfile, generated emitter golden or CI
configuration changed. The next layer must complete conversion diagnostics.
