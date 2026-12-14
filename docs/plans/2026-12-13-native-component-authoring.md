# Native component delivery

- **Status:** Live
- **Date:** 2026-12-13
- **Related:** #275

Three independently buildable layers, one worktree from accepted main:

1. Bounded component read/preview protocol and host forwarding. Failing-first
   consumer tests cover valid calls, malformed shapes, source injection and
   unrelated operations. Preview alone grants no write authorization.
2. Typed component/token edit ledger and same-operation revalidation. Test exact
   preview matching, replay, stale sources/projects, invalid paths and preserving
   existing token behavior. Authorize existing component files first; new inherited
   local-file permissions stay with the complete native fixture/UI proof in layer 3.
3. Embed navigation, existing component views and fixed test-only native control
   actions. Verify real VS Code buffer transactions and disposable Corten authoring;
   inspect captures, run complete web/browser/native gates and record limitations.

Each layer gets a focused draft PR. Link the stack; require a fresh exact-head
clean automated review, resolved threads and all original CI before protected
merge. The browser default controls in #274/#276 are independently mergeable.
