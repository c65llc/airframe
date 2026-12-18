# Instance overlay delivery

1. Add shared overlay vectors and native consumer regression tests. Observe Swift
   compilation fail because `updating` is absent; Kotlin copy remains a control.
2. Emit the Swift instance API independently of preset availability. Document its
   retention and validation semantics.
3. Run native consumers, complete Go tests/vet/format/build and WASM checks. Run
   affected broader repository gates and record exact scope and limitations.
4. Submit a draft PR for #351 and obtain current-head automated review and CI.
   Adopt a released/pinned emitter in Corten separately, with actual native and
   authoring propagation evidence before claiming the dogfood gap closed.
