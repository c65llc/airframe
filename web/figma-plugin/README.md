# UI Jig Figma plugin

The pure planning core for the offline suite plugin in Airframe #146. The
current layers read native mode files and plan collection modes and variable
identities, preserving IDs, retaining orphans and checking a declared mode
capacity before writes. The runnable Figma plugin, native adapters, bundled
manifest/UI, value and style push/pull, and CLI transport are still being
implemented.

Use Node 24 and the pnpm version pinned by the parent workspace. From `web/`:

```sh
pnpm install --frozen-lockfile
pnpm --filter @c65llc/uijig-figma-plugin typecheck
pnpm --filter @c65llc/uijig-figma-plugin build
pnpm --filter @c65llc/uijig-figma-plugin test
```

`planCollectionModes(source, current, capacity)` returns a write-free proposal.
New collections put their source base first, reusing the native automatic first
mode at apply time. Existing mode IDs remain stable across supported renames;
removed source modes are reported as retained orphans. The capacity check counts
these retained modes. Invalid/ambiguous identities, name collisions, changed
native defaults and over-capacity proposals throw `FigmaPlanningError` with a
recovery message. The function changes neither input snapshot.

`planVariableIdentities(collections, desired, existing)` consumes the collection
identity decisions and matches local variables by stored ID, then by an
unambiguous name within the selected collection. It returns create, identity
and inferred-name decisions for review, plus retained orphans in owned
collections. A wrong collection, stale ID, type change, duplicate claim or
conflicting rename is refused before values can be written.

`readNativeModes(files)` accepts selected native JSON files with their relative
collection paths. It derives the collection from the containing folder and the
mode from the root extension, flattens grouped names including `$root`, and
retains typed raw values, descriptions and extensions for projection. It rejects
duplicate JSON keys, ambiguous collection/mode or variable names, invalid
structure, overflowing numbers and oversized inventories before returning any
mode records. `projectNativeValues(modes, remBase)` validates the native scalar and easing
shapes, ensures every mode has the same variable inventory, and resolves local
and cross-collection aliases to source names without using published IDs.
Metadata remains available for the next planning layer.

No Figma or DOM globals, configuration file, credentials or runtime dependency
are needed by this domain layer. See the design, plan and ADR in `docs/` for the
remaining native API, review UI and verification requirements.

`planNativePush(input, snapshot)` combines these layers. The input contains the
native modes, an explicit base/mode choice for every collection, the file-scoped
identity mapping and declared mode capacity. The result identifies existing or
new collections, modes and variables, carries every value and alias cell, and
reports retained orphans. Existing ID mappings are refused unless the selected
file key agrees. No API writes occur in the aggregate planner.

`NativePushSession` owns the native-variable review and apply transaction. Its
port observes the file, including a revision that changes with current values
and metadata. A preview returns a detached copy and single-use approval ID.
Before applying the ID, the session observes the native file again and rejects
changed state. It allocates all collections, modes and variables before binding
alias values, reuses existing IDs and the automatic base mode, and reports the
completed operation prefix plus the first failed operation so a fresh read can
reconcile a partial write.
