# Enterprise Figma CLI sync plan

- **Related:** #147
- **Spec:** [REST transport and synchronization](../specs/2026-12-19-figma-rest.md)

1. Implement bounded CLI-only request transport and recorded fake-server
   coverage for auth, redirects, batch read/write, failures and cancellation.
2. Validate and adapt local Variables metadata to the existing import
   representation, including remote and deleted references and alias IDs.
3. Create a deterministic ownership-aware changes plan with rename-by-ID,
   temporary IDs, type checks, aliases and stable dry-run output.
4. Wire CLI pull/push and optional config file key and collection ownership.
   Apply imports through existing preview and proof logic. Update an identity
   lock only after confirmed successful changes.
5. Exercise realistic fake-server create/update/rename/alias round trips and
   confirm secret-free CLI messages. Document the Enterprise requirement,
   CI use and rate-limit behavior in the Figma guide.
