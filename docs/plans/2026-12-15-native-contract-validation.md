# Native assignment delivery

- **Status:** Live
- **Date:** 2026-12-15
- **Related:** #297

One focused stack, created from main:

1. Add shared native assignment/value/failure models and executable consumer tests.
2. Add the Swift resolver and valid/refused fixture execution, tests first.
3. Add Kotlin parity against the same cases and executable JVM proof, tests first.

Each layer builds independently. Run Go build/vet/tests, wasm verification and the
existing CI gates; require clean current-head automated review and green CI before
protected merging. Then pin the accepted export in Corten and implement actual
native component registration. Keep UI authoring and macOS/Android app verification
explicitly outstanding until observed; collaboration and cloud are excluded.
