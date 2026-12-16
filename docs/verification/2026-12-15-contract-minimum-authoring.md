# Integer minimum authoring

Part of #310. The first new unit suite failed because the helper did not exist.
The new and existing default suites then passed 44 cases through the shared browser
resource gate. A pure Node regression also first demonstrated that converting
-9007199254740993 would lose a digit. Decimal normalization now preserves equivalent
numeric spelling while keeping precision-losing and underflow inputs as strings for
canonical Preview refusal. No browser process was used by that pure data check.
The actual workspace typecheck passed. No dependency or job was added.

Full web build/test and rendered edit/Preview/Save/reopen/removal checks are required
before PR review. Their exact tested SHA, three-browser results and screenshots
belong in the PR evidence. This document alone does not claim rendered acceptance.
Use labeled native inputs and the existing disabled fieldset/transaction; the control
does not write source until Preview and Save accept the complete draft.

Not verified here: packaged desktop interaction, real Corten shared/platform/context
transactions and both live outliner hosts, property/type creation, enum choice,
preset or event-payload controls. Those remaining #310/#297 acceptance items are not
closed by this integer-constraint slice.
