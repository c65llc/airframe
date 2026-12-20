# Figma REST native snapshot adapter verification

- **Related:** #147
- **Status:** Local recorded-shape REST response and native import proof

The failing-first regressions decode a representative Variables `meta` response
from the existing fake HTTP server and project its three local mode files. They
cover nested and root variables, exact native identities, Boolean, float,
string and sRGB/RGBA values, same- and cross-collection aliases, metadata,
remote/deleted exclusions, ownership selection, malformed identities/value
inventories, duplicate and Unicode-folded typed fields, invalid values and paths,
and cycles and bounded alias traversal. Repeating projection returns identical
bytes, with canonical group/leaf shape regardless of variable ordering.

A separate numeric and cross-collection alias fixture runs the generated mode
files through the actual existing Airframe native importer comparison against
its authored project. Both contextual values agree with the Airframe projection;
there are no differences. A valid JSON batch over the documented four MB ceiling
is rejected before the test server receives a request. The complete figmarest
package race suite, Go vet and changed-line static analysis pass.

The remote response fixture follows the published REST shape and is synthetic;
no Enterprise account or live network sync was used. CLI pull/push, config,
identity persistence, atomic batch planning, and actual Enterprise execution
remain subsequent work.
