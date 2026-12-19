# Contract source precision verification

Related: #362. Original-source tests first accepted four lossy values and failed.
The guard now checks raw contract scalars before typed decoding: integer minima,
defaults and state assignments cannot silently round. Ordinary fractions/exponents,
YAML radix/leading-zero/underscore spellings, signed zero, zero with a large exponent
and aliased constraints retain their tested behavior. Diagnostics name the exact
property field and original source line; the existing decimal engine is reused.

This is original-source qualification. Direct tool proposals, raw JSON form input,
actual UI Preview/Save/reopen and matching Swift/Kotlin consumer acceptance remain
unverified pending subsequent layers. Full local and remote gate evidence belongs
to each submitted PR; no completed upstream integration is claimed by this document.
