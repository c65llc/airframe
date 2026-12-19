# Runtime minimum precision

Related: #362; broader authoring acceptance remains #310/#106.

An authored integer minimum must retain its numeric meaning through loading,
Preview, Save and native export. The reproduced minimum 1.00000000000000000001
became 1 and accepted integer 1 in an actual compiled Swift consumer.

Refuse unsupported precision before writes or output publication, naming the
property/minimum and the corrective action. Preserve ordinary fractional minima,
equivalent decimal/exponent spellings, YAML aliases and supported nondecimal
integer spellings. Keep public runtime property types, native integer range,
state/event data, source ownership and stale-write protections intact.

Reuse existing exact-number machinery and draft controls where suitable. Do not
add dependencies, private property types or runner jobs. Original scalar meaning
must be checked before a binary64 conversion erases it; validating rounded data
cannot establish source fidelity. Raw JSON fallback and direct tool proposals need
the same qualification as the typed minimum control.

Verify failing-first source/proposal consumers, refusal without output/source
changes, shared Swift/Kotlin boundary vectors and actual UI Preview/Save/reopen.
Record remaining unverified routes explicitly. Existing component/source and native
exports alone do not establish browser or embedded authoring acceptance.
