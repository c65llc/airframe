# Public show input qualification

Part of c65llc/corten#178; follows the owned read-only project/report load.

The advertised optional includeInputs boolean adds version 1 readInputs with the
exact requested name/component context and actual owned source observations.
The report and recordVersion use the same describe path as ordinary show. Eight
new consumer tests were written, beginning with missing-option/API failures.
They verify byte-identical omitted/false responses for token/component/dotted
lookups; the same ordinary record under the added metadata; actual Swift/Kotlin
consumer reads; referenced-value changes while component recordVersion remains
unchanged; exact source restoration; new native consumer discovery; late source
mutation refusal; original typed failures and fenced malicious diagnostics;
unknown lookups; exact encoded bounds and escaping expansion; complete owned-read
overflow refusal; and original serialization error types. The complete MCP suite
passed, all new show_inputs.go functions reached 100% statement coverage, and the
MCP package reached 91.1%; this is not a workspace coverage-gate pass.

The conservative 8 MiB bound counts fenced text, structured data and escaping.
Oversized diagnostics retain the failure and direct the caller to local lint
rather than publish partial observations. Protocol audit behavior and ordinary
errors remain unchanged; only qualified failures gain fenced diagnostic data.
No dependency, lock, workflow, runner, assertion or source-byte budget changes.

Not verified here: real Corten project/base/provider controls in both native
contexts, complete original lower Git causes, whole local Go/native compiler
lane, Wasm/browser/native-host and platform CI, clean exact-head automated
review, Starboard closure, or Corten generation/native adoption. Source metadata
is optimistic read qualification, not an atomic snapshot or binary attestation.

The full Go/native tests and existing wasm-vet classic-JSON tests/link guards
passed at c159ad30. Its temporary Wasm build failed the existing raw budget:
12,158,283 bytes against 12,000,000. Preserve that failure. Measured compiler-only
variants retained all functionality; a targeted request/import/report/bridge
no-inlining combination produced 11,988,354 bytes. The build now applies those
flags for Wasm only, preserving normal token-resolution and CLI compilation.
Raw/Brotli limits and browser performance assertions are unchanged; complete
exact-commit rebuild and browser/platform qualification remain required.
