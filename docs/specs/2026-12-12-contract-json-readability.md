# Readable component contract JSON

- **Status:** Active
- **Related:** #222

Corten exposed runtime properties, states and events reopening as compact JSON in
short textareas. The editor must reopen structured component contract values with
indentation and enough visible lines to review a small contract without scrolling
inside the field. Larger values retain native vertical scrolling/resizing and a
bounded initial height; multiline prose keeps its existing sizing.

This is a presentation change. Opening or previewing an unchanged form must not
rewrite component source, defaults, overrides or generated outputs. Preview/save/
reopen of an actual property edit must preserve its values and other contract
sections through the real WASM/host boundary. Token/axis serialization remains
unchanged. Existing native textareas, keyboard behavior and accessible labels stay
in use; no new dependencies or custom text editor are needed.

Specialized typed property controls and environment-variant authoring are outside
this small fix and remain separate work. No normative project ruling changes.

## Observed environment-focus race (#232)

The real outliner variant flow exposed a delayed animation-frame focus request
redirecting Kotlin-name input into a context value. This authoring slice also
consumes/cancels pending variation focus when the user chooses a newer field or
context, navigates away or opens another project. Initial focus still moves to
the added field when it remains the current action. Existing core validation and
deadlines stay intact; deterministic focus scheduling and real save/reopen/target
generation verify the fix.

## Native verification prerequisite (#235)

The full browser run passed 285 cases before VS Code's native driver failed
with ENOTSOCK: its user-data directory is inside the deep checkout and exceeds
macOS's 103-byte socket path limit. Use a short unique temporary profile for
each suite, preserving the complete profile in the existing artifacts directory
in finally. If collection fails, retain the temporary profile and report the
original cause. Keep all seven suites, their version, assertions and deadlines.
Add filesystem regressions first, then verify the complete native lane. This
changes only test infrastructure; product code and source grammar are unaffected.
