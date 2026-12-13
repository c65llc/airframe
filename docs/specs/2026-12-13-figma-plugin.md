# Offline UI Jig Figma plugin (#146)

- **Status:** Design before implementation; not a delivered plugin.
- **Date:** 2026-12-13
- **Related:** #142, #143, #144, #145, #146; c65llc/starboard#107
- **Extends:** [Figma mapping spec](2026-12-12-figma.md)

## Deliverable and boundaries

Ship one suite plugin under `web/figma-plugin/`, built by the existing pnpm
workspace. Its offline UI reads selected or pasted Airframe JSON contracts or native
Figma mode files, previews creates/updates/orphans, applies an approved current
plan, and exports the file's variables and effect/text styles with observed IDs.
Starboard drawing support will extend this package rather than create another
suite plugin. Initially deliver a development plugin. Community publication is
a separate outward step requiring the account owner's explicit sign-off.

The manifest sets `networkAccess.allowedDomains` to `["none"]`, with no development
network exceptions. Bundle the UI's scripts/styles locally. No REST client,
token input, telemetry, dynamic remote dependency or network font is introduced.

## Input and portable pull document

Validate parsed JSON before building domain objects. Support the existing
neutral `emit: json` contract and one or more #144 native collection/mode files.
The neutral contract resolves root aliases; report that limitation rather than
inventing alias relationships from equal values. Native files retain authored
alias metadata and code bindings. When both inputs are provided, validate their
projected values agree before using native metadata and contract-only styles.
Conflicts are located errors, not last-file-wins behavior.

Pull uses a versioned `format: "uijig.figma"`, `version: 1` document with an
explicit nullable `fileKey`, file name, collections, variables, effect styles and
text styles. Store observed IDs, collection/default-mode IDs, modes and values;
variable type, descriptions, scopes, code syntax, publishing visibility and
alias target IDs remain explicit. Convert platform objects into plain validated
data before serialization. Preserve supported style bindings and contextual
style variants. The #145 adapter must read this transport and prove the resulting
canonical values; a plugin export that the CLI cannot read is incomplete.

Bound JSON and selected native input before expansion: the existing native
1024-file, 16 MiB per-file, 64 MiB aggregate, 4096-byte name/path and 100000-variable
limits remain ceilings. Bound expanded variable/mode cells and style arrays,
reject duplicates, non-finite numbers, invalid aliases, unsupported versions,
and ambiguous names before generating any write operation. Keep aliases as IDs
or explicit source references, never concatenated collection/name map keys.

## Domain, planning and identity

Keep validated inputs, value conversion and operation planning pure TypeScript.
Application code owns a private reviewed plan; a thin infrastructure port reads
and writes the Figma API. UI messages cannot supply a mutable replacement plan.
Keep Figma and DOM APIs out of the domain layer.

Match collections, modes, variables and styles by IDs in the selected file's
`figma.lock.json` entry, then by an unambiguous name when no usable identity is
available. Validate object kind, collection membership and file scope. Explain
stale identities and every inferred match in the preview. Never borrow a local
ID from a different file. Persist new observed identities in the lock artifact,
not token files or hidden plugin data. Existing variable/style IDs survive value
updates and renames, so existing bindings survive. Report removed source items
as orphans; never delete them or their modes silently.

Public plugins cannot assume `figma.fileKey` is readable. If unavailable, an
explicit file-key assertion is required to use or update file-scoped identities;
otherwise return unscoped observed IDs without claiming verified provenance.
Do not enable private plugin APIs to make a public development workflow work.

## Figma mappings and preflight

Follow the existing mapping spec for collections, combined axes, base modes,
colour gamut/precision, rem conversion, scopes, descriptions and code syntax.
Support current Plugin API COLOR/FLOAT/STRING/TIMING/EASING values and aliases;
report BOOLEAN values that have no Airframe canonical type. Shadows become
effect styles; typography becomes text styles, with supported variable bindings.
A mode-dependent style gets stable contextual variants rather than silently
keeping only its base value. Report unsupported border/stroke-style composites.
Discover and load every required font before any write. Missing fonts are named
preflight errors; never silently substitute another family.

The current API exposes addMode failure at the file's pricing limit, not a
readable plan-limit property. Require an explicit maximum modes per collection
for preflight; do not guess a plan table or probe by mutating a scratch collection.
Count retained existing modes plus planned new modes. Report the exact collection,
required count and declared capacity before any write. An unexpected authority
error at apply still reports the original cause and every completed operation.
Do not recreate collections merely to change a default mode or variable type;
refuse unsupported destructive transitions with recovery guidance.

## UI design pass

The source view offers a file/folder picker and a clearly labelled paste field,
then a read-only collection/mode summary and explicit identity/capacity inputs.
Validation errors name the input and recovery action beside the relevant field.
Switching source clears the previous review immediately.

Preview opens a searchable, bounded review table grouped into creates, updates
and orphans, plus readable warnings for inferred matches, clipping, unsupported
items and fonts. Show the actual value/metadata changes, not only counts. Keep
Apply disabled until this exact review is current and the person explicitly
approves it. Busy actions announce status and reject repeated submission; closing
or returning to source restores focus and invalidates approval.

The result view names completed objects, partial failures and the next action,
and offers the portable pull/identity download. Pull is also available as a
separate read-only action. All controls use visible labels, keyboard focus and
text error/status announcements; narrow windows scroll their content while the
current action and cancellation remain reachable. Native plugin UI verification
must check these states independently from the mocked port tests.

## Approval, freshness and failure behavior

Choosing different input, mapping, capacity or identity scope invalidates review.
A preview lists changes, inference, clipping, unsupported items and orphans, with
search and bounded rendering. Applying requires an explicit affirmative action.
Re-read the file immediately before apply and reject changed snapshots. Tag
asynchronous UI and sandbox requests; late responses cannot replace newer input
or approval. Reject repeated apply while a commit is active.

Perform validated collection/mode creation, variable creation, values/aliases,
metadata and styles in dependency order, preserving existing object identities.
Never promise an atomic multi-object Figma transaction. On failure report the
original cause and exact completed IDs/operations; offer undo/review/retry guidance.
Export the observed identity result after a successful apply. A failed secondary
export must not claim the primary write failed or hide its committed objects.
Render all file-derived strings as text, never as HTML or executable code.

## Required evidence

Use TDD for parser, mapping, aliases, styles, stable ID renames, declared mode
limits, duplicate/type conflicts, orphan handling, stale approval and partial
failures with a mocked Figma port. Run workspace lint, all production builds and
tests; register the package in the existing locked build and CI lane rather than
leaving it outside verification. No new dependency is selected until its purpose,
alternatives and publication age are checked.

Record a real Figma run: push app-design into a blank test file, bind an instance,
push changed values and a rename, verify IDs and binding retention, pull and import
through #145, compare the neutral contract (only documented projections may differ).
Include effect/text styles and at least one style variable binding. Separately test
the actual packaged development plugin UI; a remote Plugin API script alone does
not verify loading the plugin, file picking, preview approval or network denial.

## API sources checked 2026-12-13

- [Plugin manifest and network restrictions](https://developers.figma.com/docs/plugins/manifest/)
- [Variable types, including TIMING and EASING](https://developers.figma.com/docs/plugins/api/VariableResolvedDataType/)
- [Variable collections and mode-limit failures](https://developers.figma.com/docs/plugins/api/VariableCollection/)
- [fileKey availability](https://developers.figma.com/docs/plugins/api/figma/)
- [Code syntax platforms](https://developers.figma.com/docs/plugins/api/properties/Variable-setvariablecodesyntax/)
