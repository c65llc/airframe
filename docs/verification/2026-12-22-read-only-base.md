# Read-only base selection qualification

- **Status:** Scoped provider consumers pass; complete show provenance open
- **Related:** c65llc/corten#178; c65llc/gantry#207
- **Spec:** ../specs/2026-12-22-show-read-inputs.md

The optional project.BaseReader capability preserves the existing BaseSource
interface and ordinary Base behavior. Vendored selection uses the supplied app
filesystem without fetching or writing; Unsupported refuses without I/O. The
result retains original info/diagnostics, provider identity, original errors and
returned resource ownership even when a provider returns both an FS and error.
The caller closes owned returned resources; the supplied app remains borrowed.

A settings revalidator captures complete extends data, including cloned override
and exemption slices and nested token names. Mutation refuses; exact restoration
passes. This callback does not attest source bytes or complete observations.

The first tests failed on the missing BaseReader/ReadBase API. Five provider
consumers and the complete existing project package pass on macOS. They cover
vendored data, unchanged legacy behavior, settings changes/restoration, original
stat/sub-provider failures, resource ownership on failure, missing/directory
configs, invalid/nil arguments and unsupported providers. No new dependency,
lock, workflow, runner, schema flag or ordinary show response was changed.

The repository has no make ci target. Its existing Go lane uses gofmt, go vet
and go test; full committed-source Go checks/build and per-file coverage are
recorded separately. All web/WASM/native/OS lanes and clean current-head review
remain required before merge. No unavailable check is counted as passing.

Native Git/local readonly adapters, actual read observations (including native
consumer discovery), same-load public opt-in show results, real Corten mutation
controls and release/pin adoption remain unimplemented. No native app, cloud or
collaboration behavior is introduced.

A failing-first regression found that the generic fs.Stat fallback discarded a
file-close failure. The read-only path now uses an owned fallback that joins stat
and close failures, refusing adoption while preserving both original causes.
Direct StatFS providers and legacy BaseIn behavior remain unchanged. The full
project package passes with this regression; corrected full Go/native validation
remains queued under the canonical coordinator.
