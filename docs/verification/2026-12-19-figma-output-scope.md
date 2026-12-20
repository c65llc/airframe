# Figma output scope during token context reset

- **Related:** #106
- **Status:** Reproduced using the installed macOS desktop app

The rebuilt native Airframe QA application from #391 saved a combined dark
appearance and compact density override, a custom Kotlin name and Figma scope
metadata, then reopened the project and retained all three values. Invalid
Figma scopes and a nonstandard fixed CSS spelling were refused without
altering any project bytes. The native editor also saved explicit empty
Figma scopes.

Resetting the combined override repeatedly refused the write even after a
fresh reopen. The token moved from the single-mode Tokens collection to an
Appearance × Density collection, so the original generated Tokens file was
still on disk but fell outside the host's current named-output scope. That
made the ordinary stamp check interpret a planned regeneration as an
unobserved disk change.

A failing-first bridge regression reproduces the complete export → combined
mode → fresh host read → reset sequence with an output folder outside the
content root. The fix lists the configured Figma output folder and includes
only the emitter's collection/mode document paths and import note in the
output read and size budget. Arbitrary notes, nested unrelated entries and
files outside that configured folder stay out of this scope. The existing
stamp and write checks remain in force. The focused scope suite passes.

The full gate and actual packaged desktop reset replay are required before
the acceptance record is complete.
