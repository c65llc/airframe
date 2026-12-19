# Original contract JSON precision

Part of #362. This layer follows the source and raw tool proposal guards; it does
not complete the broader component-authoring acceptance in #310.

Seven new form assertions failed before implementation: Preview serialized rounded
minimum/preset numbers. Additional default coverage uses the same raw-number boundary. The form now reads original JSON Number tokens
before conversion. It reuses the typed minimum control's exact decimal predicate,
preserves invalid draft text and sends no partial edit. Ordinary fractional and
exponent values, zero, numeric strings and existing non-contract parsing remain.

Local evidence:

- Full workspace build, lint and units: app 756, core 63 and VS Code 87 pass.
  The first adjacent-form invocation lacked the fresh checkout's core build;
  the normal make web-test target supplied it and passed.
- Chromium, WebKit and Firefox each pass actual Preview refusal with unchanged
  complete host files, stale-preview Save invalidation, fractional Save/reopen,
  Unicode/preset/event preservation and matching Swift/Kotlin constraints.
- Chromium desktop and 390px captures were inspected with the actual property
  field entirely in view; the narrow inspector was closed through its own button.
- Unmodified UI-saved Swift and Kotlin exports compile and execute: default depth
  2 and Unicode text survive, depth 0/-1 are below the authored minimum 0.1,
  depth 1/2/max-safe integer succeed, the next integer is refused, disabled preset
  stays typed, and density gaps remain Compact 4 / Standard 8. Swift 6.4.4 and
  Kotlin 2.2.10/JDK 21 use the existing Android Compose unit 1.7.7 dependency.
  The initial Kotlin QA command replaced the wrapper's standard-library classpath;
  the corrected direct compiler invocation passes without changing exports.
- Replacing the actual saved YAML minimum with 1.00000000000000000001 makes the
  CLI refuse with the named path, original precision cause and corrective next
  step. All 37 owned file/directory entries, bytes and modification times stay
  unchanged; throwaway compiler/project output is removed.

The toolbar foundation is accepted. Full exact-head local/remote gate evidence and
clean reviews belong to each precision layer's PR; upstream integration remains
required. These consumers do not prove
Android Activity rendering, macOS scene lifecycle, physical IME, assistive technology
or every platform/environment variation. No dependency, CI or snapshot-baseline
changes are included.
