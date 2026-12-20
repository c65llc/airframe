# Figma REST push batch planning

- **Related:** #147
- **Status:** Pure planning and local fake transport verification

The planner compares a validated native inventory and a desired local inventory.
Observed collection, mode and variable IDs take precedence over name matching.
It creates ordinary collections, renames the initial mode, creates missing modes
and variables, updates existing variable names and metadata, and compares typed
mode values before scheduling changes. Temporary IDs are deterministic and
unique within the batch, including alias targets. The wire representation
matches the documented [Variables REST endpoint](https://developers.figma.com/docs/rest-api/variables-endpoints/),
with the local identity maps omitted from the request.

The planner refuses missing or conflicting locks, remote and extended targets,
type changes and incompatible default modes. Explicit collection ownership
cannot move a bound collection outside the named selection. Existing unrelated
records are preserved. It sends no request itself, never emits deletion actions
and rejects over-limit batches before transport. Unchanged projections produce
an empty plan.

Failing-first tests cover creation, additional modes, rename by ID, aliases,
metadata clearance, stable encoding, no-op reconciliation and the refusal cases.
The actual computed JSON batch was sent once to the existing local fake REST
server, which confirmed the body and authentication boundary. The focused REST
race suite passes at 97.5% statement coverage, and Go vet passes.

The project projection and identity-lock integration, CLI entry points,
Markdown dry-run summaries and confirmed temporary-ID persistence remain
subsequent implementation layers. No Enterprise file was modified.

Two automated findings were reproduced with failing-first tests. Collection
publishing visibility now accompanies creation and independently updates in
both directions, including explicit `false`. The mode write path enforces the
documented 40-character limit for initial, created and renamed modes, including
a 40-character localized name. The full REST race suite and vet pass, with
97.5% statement coverage. No provider write was made during these corrections.
