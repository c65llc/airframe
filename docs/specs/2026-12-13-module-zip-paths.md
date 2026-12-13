# Module-safe Figma fixture paths

- **Related:** #261
- **Status:** Implemented; CI/review pending

Airframe's committed test fixtures must be downloadable in a Go module ZIP.
The exporter still emits the original Unicode collection names and paths. Store
the composite-collection golden under an ASCII directory and translate only its
storage path while reading/updating the fixture. Preserve every golden byte.

Add a dependency-free regression using Go's actual module downloader against a
local fixture proxy. Scope checksum bypass only to that synthetic example.invalid
module; real modules retain normal verification. Test caches are temporary and
removable. Do not replace an existing public tag. A fixed release requires the
repository owner's explicit approval under docs/releasing.md.
