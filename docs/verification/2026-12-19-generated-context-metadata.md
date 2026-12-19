# Generated native context properties in consumer wrappers

- **Related:** #325
- **Baseline:** `ab9af97674cf54b7903c2ec0d39a92866f118f24`

The first regression reproduced four false wrapper findings for the Swift
constructor properties and five for Kotlin, including the shared color bundle.
The emitted reference inventory now identifies context properties separately
from token names and other generated symbols. The consumer uses that same
inventory and counts complete property reads as metadata. A missing or
non-emitted property, a nested type and a selector on metadata still produce
`wrapper-unmapped`. Reads of actual tokens retain their original references.

The Swift and Kotlin fixtures exercise the shared density and appearance axes,
a runtime platform axis, a runtime text-scale axis and a configured axis that is
not emitted. They check valid constructor arguments, incorrect spellings,
nested access, primitive token references through a wrapper and direct generated
references. A second failing regression covered comments around context reads.
The bounded lookahead recognizes native nested block comments and refuses
ambiguous selectors at its scan boundary without increasing the fallback scan
budget. The emitted name projection remains unchanged.

The initial full Go suite failed because the Kotlin compiler was absent from the
command environment and the new guide example assumed properties its example
platform did not emit. The guide now uses the emitted colors and density
constructor parameters and its executable findings test passes. The installed
Kotlin 2.2.10 compiler is available for the full rerun.

Focused consumer and emitter tests pass. The Corten application itself was not
changed or rebuilt; this is the Airframe consumer diagnostic boundary. The
full Go and WASM gates and current-head review/CI are recorded in the PR.
