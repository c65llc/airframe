# Airframe read-observation qualification

Part of c65llc/corten#178; follows read-only native provider selection.

The recorder reuses the published Gantry version-1 operation semantics at commit
1ad8a45940f0b7b30b05e8601a01a0769604f199. The initial three implementation files were
unchanged and the 49 generic tests changed only their module import. Those tests
failed first because Airframe had no implementation, then passed with 100%
statement coverage. No dependency, lock, runner or workflow change is needed.

Owned-load integration then exposed an uncovered fs.Sub/stat route: generic SDK
subtrees opened the observed provider as a stream and refused valid vendored
metadata. A failing-first subtree regression reproduced this. The additional
SubFS adapter now delegates file/directory/stat operations to the original
observed root; streaming remains refused. Nested subtree, invalid operation,
mutation and original-root observations pass. The queued 381cc95e full lane was
explicitly superseded for this demonstrated source correction, not retried for
chance. Other queued runs and the shared resource owner were left intact.

A new consumer test runs the real Airframe project loader and component report
against the existing consumers fixture. It verifies that every loaded project
source and actual Swift/Kotlin consumers share one sealed view. Token mutation,
changed Kotlin bytes, a newly discovered Swift consumer and a newly discovered
Kotlin consumer each refuse sealing. An unchanged request succeeds. The five
subcases passed after the recorder port. Exact committed-source formatting,
full Go vet/build and complete affected-package checks are retained in the
local evidence before publication.

The borrowed provider stays owned by its caller. File/prefix capture closes
owned files and retains read and close causes together; optional absence cannot
hide another cause. Unsupported streaming or native/timestamp metadata makes
the view refuse. Budgets and assertions are unchanged from the published code.

Not verified here: public opt-in show argument/schema/output compatibility,
all project/base/provider ownership and same-load integration, complete ruling
or native-consumer discovery in Corten, actual Corten native contexts, Windows
symlink behavior, complete local Go/native compiler lane, required platform and
browser CI, current-head automated review, or generated UI adoption. Generic
100% recorder coverage does not certify those paths or the whole workspace.

The current-head automated review then found that directory listing limits were
checked after unbounded allocation. New failing-first virtual billion-entry
controls reject both unbounded APIs. Capture now requests only the remaining
entry budget plus one; sealing requests previous membership plus one. It stops
at overflow, rejects zero-progress and overproducing providers, closes each owned
directory and preserves simultaneous read/close causes. Six additional controls
cover initial/seal/aggregate quotas, no-progress, overproduction and observation
count refusal. Complete recorder/project tests pass and recorder coverage is
100%. The existing directory budget is enforced before collecting excess names;
the obsolete post-allocation check is removed rather than left unreachable.
The original upstream parity receipt remains evidence for the initial port,
not a byte-parity claim for these appended corrections. Provider internals are
not allocation-attested; they must honor the requested bounded SDK operation.
