# State preset controls

Part of #310; depends on the lossless contract draft foundation in #346.

## Change and design

Named presets now have native name, include-assignment and typed value controls.
Strings use multiline fields, booleans checkboxes, integers exact text drafts and
enums declared choices. Omission inherits the live default; assigning false or an
empty string remains explicit. Unrecognized assignments stay visible/removable.
Raw JSON remains the repair path for malformed or ambiguous objects. Add/remove
returns focus to a name or the add action. Reset retains the authored draft and
late Preview results cannot authorize saving newer edits.

The existing Airframe inspector-form widget and field/group styling apply. No
new platform ruling applies to this form. The design gives up automatic reference
renaming: changing a property or preset never silently changes other references;
canonical Preview validates the complete proposal. There is no new schema syntax.

## Evidence

- First rendered controls run: three new failures, existing eleven tests passed.
- Incomplete integer default regression: failed before initialization stopped
  parsing a decoded partial number as a JSON literal. The same draft now remains
  usable, without coercion or loss.
- Final targeted controls: sixteen tests passed, including stale Preview, reset,
  omission, unknown references, exact unsafe literals and all four property kinds.
- Final full web lint/build/budgets/units passed: 707 app, 61 core and 82
  extension tests; plugin and resource lifecycle gates passed.
- First browser flow: fifteen existing cases passed; all three new cases reached
  saved exports, then failed an incorrect lowercase Kotlin name expectation.
  Assertions now use the actual Swift/Kotlin emitter syntax. All 18 cases then
  passed across Chromium/WebKit/Firefox, including Save/reopen, both exports,
  invalid-value refusal without writes, omission/removal, axe, CSP and narrow layout.
- Direct screenshot inspection found text-field styling stretching native
  checkboxes. A new rendered size assertion failed (515px width); placing them
  outside text-field styling with the existing radio layout fixed it. The final
  complete 18-case browser run passed and screenshots were inspected in all three
  engines. No local visual baseline was committed.
- Go vet/full tests, WASM vet/tests/build and design checks passed.
- Final full actual native regression: 57 cases across eight suites passed,
  without failures or skips, after the checkbox layout correction.

## Not yet verified

Bounded native state/event actions, event payload controls, inherited
native state editing, actual Corten regeneration and live propagation on macOS
and Android remain subsequent work. The foundation's #345 integration hold is
not removed by unit/browser evidence. This is not complete #310 or POC acceptance.
