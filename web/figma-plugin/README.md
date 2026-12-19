# UI Jig Figma plugin

The pure planning core for the offline suite plugin in Airframe #146. The
current layer plans collection modes and variable identities, preserving IDs,
retaining orphans and checking a declared mode capacity before writes. It is not yet a runnable Figma
plugin: native adapters, the bundled manifest/UI, variable and style push/pull,
and the CLI transport are still being implemented.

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

No Figma or DOM globals, configuration file, credentials or runtime dependency
are needed by this domain layer. See the design, plan and ADR in `docs/` for the
remaining native API, review UI and verification requirements.
