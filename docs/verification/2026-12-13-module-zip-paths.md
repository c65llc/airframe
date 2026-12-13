# Module-safe fixture verification

- **Related:** #261
- **Status:** Full local Go/build checks pass; current-head CI/review pending

The new TestFigmaGoldenPathsCanBeDownloadedAsAGoModule first fails through
Go's real downloader: all four Appearance × Density fixture paths are rejected
as malformed ZIP paths. The test uses only a local synthetic module proxy,
standard-library ZIP creation and the installed Go executable. Only that
example.invalid module is exempt from checksum lookup; real module verification
and user configuration are untouched. Its writable test cache is removed with
the temporary directory. No dependency is added.

Storage paths now use Appearance-x-Density. Golden reads and update writes map
that known directory to the original exported Unicode name. All four files are
100% renames with byte identity checked against HEAD; no baseline was regenerated.
The module-download regression and unchanged Figma golden/mapping assertions
pass together. Production source, public API and exported names are unchanged.

Full Go race/vet/build/WASM/design checks, current-head CI and automated review
remain required. No browser/native UI behavior is changed or newly verified.
This source fix does not by itself repair the already-published v0.23.0 module:
a newer valid release must be approved and cut under docs/releasing.md. Do not
replace or delete the published tag.

## Completed local gate

At 90a17cf60245a4ebb5823e8a3b47c0029a333cd5, full `go test -race ./...`,
`go vet ./...`, and `make build wasm-vet design-check merge-queue-check` pass.
The actual `make wasm` production build also passes. The existing Figma output
assertions retain their original Unicode paths and exact JSON bytes. The final
evidence commit changes docs only; production code, module/dependency files,
CI configuration and all browser/native UI source remain untouched.

This change needs no browser/native UI revalidation because it only changes test
fixture storage and tests. Windows/macOS/Linux CI must validate the new local
file-proxy regression. A clean exact-head review and all current checks remain
required for merge. The release and downstream pinned-command recovery are not
yet verified.
