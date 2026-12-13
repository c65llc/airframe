# ASCII Figma folders: verification

`go run github.com/c65llc/airframe/cmd/airframe@v0.22.0` stopped working in
Starboard's CI: the go command looks up newer versions to check for
retractions, and the module proxy cannot zip v0.23.0 ("invalid char '×'"),
because the Figma fixture committed the folder
`internal/emit/testdata/figma/fixture/Appearance × Density/`. Go module zips
refuse a file path with a non-letter symbol.

Change: a combined collection keeps its name (`Appearance × Density`), and
its files go in a folder written with an ASCII `x`
(`Appearance x Density/`). IMPORT.md names both, so the import steps are
unchanged. go.mod retracts v0.23.0, so tools stop resolving it once the
next release is tagged.

Red: `TestFigmaFoldersAreASCII` failed before the change. Green:
`go test ./internal/emit ./internal/importer ./internal/schema` pass after
regenerating the goldens with `go test ./internal/emit -update`;
`git ls-files | grep -P '[^\x00-\x7F]'` (with `core.quotePath=false`) is
empty. No dependencies or CI configuration changed.

Needs a release (v0.23.1) from a machine that can push tags.

Review follow-up: the Figma importer keeps a folder's name as the
collection's identity (a native collection named with " x " is unchanged),
matches axes on " × " or on the export's " x ", and resolves an alias that
names `Appearance × Density` to the `Appearance x Density/` folder
(`TestFigmaReadsASCIICombinedFolders`, red before, green after).
`go test ./internal/importer ./internal/emit` pass.
