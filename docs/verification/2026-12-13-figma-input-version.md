# Native input fingerprint verification

Part of #145. Public tests first failed on the missing read-only method. Complete importer/source-editor race suites pass17.275s/6.054s; both new version helpers100%, importer97.7%. Versions are stable across repeated reads and reversed input argument order, change for exact JSON bytes/unknown metadata/values/relative file paths/additional JSON files, and ignore reader-ignored text files. Mutating public edits or mappings cannot change the sealed version; nil/unplanned drafts return empty.

A filesystem test changes the native file immediately after its bytes have been read. The draft retains the original fingerprint and a fresh read detects the replacement, proving that the version is bound to consumed bytes rather than a later reread. Per-file SHA256 digests add bounded storage for the reader's maximum1024 files; raw documents are not retained for versioning. No writes, ownership proof or final apply conflict guard is claimed here. Full tested SHA and race/vet/build/WASM results belong in the PR evidence table. No dependencies, lockfiles, generated files or CI changes.

On 2026-12-19, the three previously unpublished input-version tests failed on
the missing `InputVersion` API after recovery onto current main. The recovered
implementation passed all three and the existing calculated-guard regression;
main's scalar calculation handling was retained. Full gate evidence is pending.
