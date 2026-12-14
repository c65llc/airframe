# Scope source edit implementation

1. Write failing PlanTokenSet/PlanTokenBatch tests for setting, emptying and removing scopes, preserving sibling metadata and source versions.
2. Extend the exact supported dotted key, shared nested editor and empty-extension cleanup. Reuse canonical parser validation and existing preview/version/write controls.
3. Reject malformed arrays and invalid scope/type combinations. Update public tool/agent guidance, run scoped race checks and full gates before review.
