# Native component delivery

- **Status:** Live
- **Date:** 2026-12-13
- **Related:** #275

Four independently buildable layers, one worktree from accepted main:

1. Bounded component read/preview protocol and host forwarding. Failing-first
   consumer tests cover valid calls, malformed shapes, source injection and
   unrelated operations. Preview alone grants no write authorization.
2. Typed component/token edit ledger and same-operation revalidation. Test exact
   preview matching, replay, stale sources/projects, invalid paths and preserving
   existing token behavior. Authorize existing component files first; new inherited
   local-file permissions stay with the complete native fixture/UI proof in layer 3.
3. Native component fixtures and inherited local-source authorization, with real
   source/output scope and base-preservation tests before enabling new file writes.
4. Embed navigation, existing component views and fixed test-only native control
   actions. Verify real VS Code control transactions, platform/environment token
   variations and disposable Corten authoring; inspect captures and run full gates.

The fixture/source authorization and UI acceptance are separate layers so each
remains independently reviewable without widening file permissions ahead of proof.

Each layer gets a focused draft PR. Link the stack; require a fresh exact-head
clean automated review, resolved threads and all original CI before protected
merge. The browser default controls in #274/#276 are independently mergeable.
