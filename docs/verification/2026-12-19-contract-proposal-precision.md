# Raw contract proposal precision

Part of #362; depends on the original-source precision layer.

The raw tool path previously decoded contract JSON directly into float64 values.
The source guard then saw already-rounded YAML. Failing-first tests demonstrated
acceptance of rounded raw proposals in both preview and write requests, including
whole contracts, partial property maps and state assignments.

The proposal decoder retains json.Number until every nested number passes the
existing exact decimal round-trip predicate, then restores the existing ordinary
float64/map/list representation. Errors identify the contract path and next step;
range errors retain the original decoder cause. No new dependency or numeric type
is added to the public protocol.

A separate failing-first public-plan and preview/write regression demonstrated
that duplicate original numeric members could disappear before qualification.
A UseNumber token pass now rejects duplicate contract members and repeated
arguments before map/struct decoding, matching the typed decoder's existing
argument spellings. Single spellings retain compatibility. Malformed/trailing
JSON keeps its original cause and an explicit correction step. Preview tests
compare complete file snapshots; their path list describes proposed changes.

Focused tests pass for refused preview/write requests with unchanged complete
filesystem snapshots, ordinary fractional/exponent spellings, signed and huge
exponent zero, partial proposals, range causes and trailing-data rejection.
Full local and remote gate evidence belongs to this layer's PR; focused results
alone do not establish upstream integration.

Not verified: raw JSON form Preview/Save/reopen, native Swift/Kotlin consumption
of the final authored values, platform/environment UI variants, packaged UI or
assistive technology behavior. This layer does not complete #362 or #310.
