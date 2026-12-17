# Runtime property definition verification

Part of #310. The helper suite first failed for its missing module; rendered
form tests then failed for the missing Add/name/type/enum controls. A subsequent
regression reproduced JSON duplicate-name collapse; Preview now refuses duplicates
before serialization. Surgical edits preserve unknown metadata, Unicode, neighbour
bytes and exact numeric literals. Incompatible defaults and references are retained
for canonical validation. Malformed/duplicate JSON remains editable in raw fields.

The focused suite passes 15 tests. The full web build/lint/unit gate passes,
including 696 app tests. The first browser probe assumed input order before the
core sorted/reopened the records; corrected tests wait for the named property's
actual control. All 12 browser flows then passed with no skips, retries or failures,
including real Save/reopen, enum removal, both native exports, refusal without
writes, add/remove focus, axe, console and strict CSP checks. Screenshot inspection
found enum members clipped by global single-line styling. The new height assertion
failed first; final checks and rendered evidence after the sizing correction are
recorded in the PR evidence table.

Not verified by this slice: embedded native property-control actions, inherited
contract creation/reset through these new actions, state/event controls, actual
Corten runtime propagation or the full environment/assistive-technology matrix.
No schema, generated source, dependency, lockfile, runner or CI policy changes.
#310 remains open until the broader acceptance is verified.
