# Native component motion verification

Related #183.

- Compared every state pair (including defaults) with the shared Go
  transition resolver and ran equivalent generated Swift and Kotlin helpers
  under both standard and reduced-motion token contexts.
- Verified precedence, explicit same-state rules, filtered tokens returning
  no value, and unchanged existing contract assignment APIs.
- Built and executed the actual generated SwiftUI token file using the native
  compiler with a complete authored component contract. Its standard
  transition resolves to 0.2 seconds and reduced motion to zero.
- Checked Kotlin emitted member spellings and the compiled typed lookup.
  In a separate local fixture, generated a complete Kotlin file from an authored
  component, compiled it with Kotlin 2.2.10 and installed AndroidX Compose
  animation 1.8.0 libraries, and executed it on the JVM. Standard motion was
  200 ms, reduced motion was zero, unchanged state returned null, and the
  two native Compose animation specifications differed.
- Tested absent helpers on platforms that omit transition values and
  rejection of shadowed native token type names.

The native helper functions reached 100% statement coverage in the focused
race-tested Go suite. Actual on-device animation traces and visual feedback
remain scoped to the suite motion epic.

Linux CI on the first PR head measured 12,003,608 raw WASM bytes, above the
unchanged 12 MB threshold. The narrow emitter inlining configuration in
`2026-12-19-wasm-emitter-size.md` reduces the motion branch's local bundle to
11,688,278 raw and 2,162,717 Brotli bytes. The full gate is rerun on the changed
head before it is submitted for review.
