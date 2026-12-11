# Extends: a pinned base project: design

- **Date:** 2026-11-30
- **Status:** draft, awaiting approval
- **First user:** reef-ui (the shared "Abyss" design system) as the base of
  Monti and Xenia

## 1 · Intent

Several apps share a single design system. Today each app copies its tokens,
and the copies drift. With `extends`, an app's `airframe.yaml` names
another Airframe project, pinned at a commit, as a **read-only base
layer**. The app's `lint`, `build` and invariants then run over the base
and the app's own tokens as one project. Nothing is copied, and the pin
can be verified.

Success (for an app that has adopted it, e.g. Monti in reef project 3):
the app's `airframe.yaml` pins reef-ui at a commit, its own copies of reef
names are gone, and `airframe build` emits its CSS with reef's tokens plus
its own. `airframe lint --strict` fails if the app restates a reef token
by name without a two-sided override, if a reef invariant breaks, or if a
reference reads a token reef no longer has. Moving the pin reports what
changed in reef and what in the app that change breaks. "Restates" means
the same **name**; the same value under a different name is not checked.

This project ends at a demo on a scratch copy of Monti (§12). Migrating
the real Monti, and deciding which reef tokens become `overridable`, is
reef project 3.

## 2 · Goals, non-goals, anti-goals

**Goals**

- One base per app, fetched by URL and pinned by full commit SHA, and
  read from git objects at that commit (verified by git's content
  addressing). Uncommitted edits can't leak in.
- An app reads base tokens and adds its own. It may **override** a base
  token's value only when **both** sides agree: the base marks the token
  `overridable`, *and* the app declares the override with a reason.
- Any other app token whose name matches a base token, primitive or
  semantic, is an **error**.
- The base's invariants always hold over the combined project. The app
  cannot disable them.
- Each app chooses its own platforms and filters which tokens each
  platform receives.
- Moving the pin: `airframe extends update` reports the base's changes and
  their impact on the app, and rewrites the pin. `airframe extends diff`
  gives the same report without writing. `airframe rename --base` makes
  the app follow a base rename.
- A local override, for developing a base and an app together, that is
  loud and fails `lint --strict`.

**Non-goals**

- More than one base, or a base that itself extends another (chains).
  Both are rejected with a clear error. Revisit when there's a second
  real base.
- Base components and Gantry cross-repo rulings (reef-ui project 5). Base
  `components/` are not loaded, and an app's components cite rulings in
  their own repo.
- `extends` in the WebAssembly core (VS Code extension, PWA, desktop app).
  It reports `extends-unsupported` there. Making the host supply the base
  files is a follow-up (§11).
- Publishing bases as packages, semver ranges, or floating refs (`main`).

**Anti-goals**

- An app can change an Abyss value without anyone, on either side,
  having decided to allow it.
- A green CI run that used a local override instead of the pin.
- `fmt`, `rename`, `retire` or `build` writing into the base.
- Findings the app can't fix (lint of the base's own files) cluttering
  the app's report. reef-ui's CI already lints reef-ui at that commit.

## 3 · Approaches considered

- **A. One merged project, with each token tagged by layer (chosen).**
  `project.Load` reads the base's token files from git objects and passes
  them to the existing `tokens.Parse` along with the app's files, under a
  virtual path. Each token records its layer. Collision and override checks
  go where the parser already merges declarations. Everything downstream
  (lint, emit, find, usages, invariants) keeps working over a single
  `tokens.Set`. Writers learn to skip base files.
- **B. A union filesystem** that mounts the base into the app's tree. It's
  the smallest change, but collisions and overrides become invisible, and
  writers could edit base files through the mount. Rejected.
- **C. Two linked projects.** The base loads and validates as its own
  project, and the app resolves against it. The layering is cleanest, but
  every emitter and rule would need to learn about two sets. That's a
  large rewrite to re-check what the base's own CI already checks.
  Rejected.

**Fetching** (decided): Airframe fetches the base itself into a shared
cache, rather than the app's pin script. This makes the native CLI and
MCP self-contained. A local override is available for co-development.

## 4 · Configuration

```yaml
# app airframe.yaml
extends:
  name: reef-ui                                   # [a-z0-9-]+; used in messages and virtual paths
  repo: https://github.com/dalbrecht/reef-ui.git  # any URL git can fetch (https, ssh, file://, a path)
  commit: 254d15f0c1e2...                         # full 40-hex SHA; anything shorter is an error
  overrides:
    - token: page-inset
      reason: Monti's narrow layout needs a smaller inset.
platforms:
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    tokens:                                       # new, optional, on any platform
      include: ["*"]                              # path.Match globs over token names; default all
      exclude: ["status-awaiting-you-*"]
```

```json
// base token, in reef-ui
"page-inset": {"$type": "dimension", "$value": "{space-6}",
  "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "overridable": true}}}
```

- `extends` is optional. Without it, Airframe behaves exactly as it does
  today. Every key is validated by `config.schema.json` and `config.Load`,
  which produce `schema-invalid` diagnostics like the rest of the file.
- `overridable` is a new boolean extension field in `metaKeys`, so only a
  token's first declaration may set it. `tokens.schema.json` allows it,
  and any project may carry it. In a project with no `extends` it does
  nothing, so reef-ui's own CI accepts it. The one place it is an error
  (`schema-invalid`) is on a token of a project that **has** `extends`,
  because nothing extends an app. *(My call.)*
- `tokens.include`/`exclude` apply after the existing per-token `emit`
  lists. A token reaches a platform when it passes both. Aliases still
  resolve through filtered-out tokens. Values are inlined, as they
  already are for a token missing from a format's output (the builder
  should confirm how each emitter handles an alias whose target isn't
  emitted, and match that).

## 5 · Fetching, cache and verification

- **Cache:** `$AIRFRAME_CACHE` if set, otherwise
  `os.UserCacheDir()/airframe/extends/<key>.git`, a bare repository.
  `<key>` is the repo URL made filesystem-safe plus a short hash of the
  URL, so two URLs never share a cache.
- **Fetch:** when the cache lacks `commit`, Airframe runs
  `git init --bare` (if needed), then
  `git fetch --depth=1 --no-tags <repo> <commit>`. Fetching has its own
  environment policy, separate from gitfs's read-only scrub: it keeps the
  user's git config and credential helpers (reef-ui is public and needs
  none, but a private base then works with whatever auth the machine or CI
  has set up, e.g. a `url.<base>.insteadOf` with a token), allows only the `https`, `ssh` and
  `file` protocols, and disables hooks and promisor lazy fetches. Reads
  from the cache use gitfs's scrubbed environment as today. *(My call.)*
  GitHub serves reachable SHAs this way. If the server refuses
  fetch-by-SHA, Airframe falls back to fetching all branches. Once the
  commit is present, it is never fetched again, and the cache works
  offline.
- **Verify:** `git cat-file -e <commit>^{commit}` in the cache, then read
  the tree through `gitfs` (which needs a bare-repo opener alongside
  `Open`). Git's object addressing is the verification: the SHA *is* the
  content. `AIRFRAME_OFFLINE=1` forbids fetching. A missing commit is then
  `extends-unavailable` instead of a network call.
- **Base layout:** the base's own `airframe.yaml` at the repo root, which
  gives its `content:` dir and modes. A base whose config has an
  `extends` of its own is rejected (no chains).
- **Local override:** `AIRFRAME_EXTENDS_DIR=<path to a base checkout>`
  reads that directory's **working tree** instead of the pin. Every
  command prints `extends-local` (warn, so `lint --strict` fails),
  naming the path and the pinned commit it replaces.
- **`airframe extends fetch`** pre-fills the cache (for CI images and
  offline work). `airframe extends status` prints the name, repo, pin,
  cache path, whether the commit is cached, and any local override.

Failures are diagnostics, not crashes. If git is missing, the fetch
fails, or the commit is absent, the result is `extends-unavailable`
(error) on `airframe.yaml`'s `extends` line, and the project doesn't
load, as with `config-missing`.

## 6 · Loading and the merge

`project.Load(fsys)` gains a base step after the config loads:

1. The base is resolved to an `fs.FS`: a gitfs tree at the pin, or the
   local override's `os.DirFS`. The resolver is an interface on `Load`'s
   options so tests (and later the WASM host) can supply a `MemFS`.
2. The base's `airframe.yaml` is loaded with `config.Load`. Its **modes
   must agree** with the app's: for every axis the base declares, the app
   declares an axis of the same name with the same values and the same
   `base` value. Otherwise it's `extends-mode-mismatch` (error). The
   app's selectors, attributes, binding and platforms are the app's own,
   and the base's are ignored. The app may add axes of its own. Base tiers
   must be the default tiers or match the app's. Otherwise it's
   `extends-mode-mismatch`'s sibling, `extends-tier-mismatch`. (as built)
   The agreement is strict equality: every tier the base has must exist in
   the app and be readable by exactly the same tiers (the app may add
   tiers of its own).
3. The base's token files (`<base content>/**/*.tokens.json`) are added to
   the parser input under the virtual path
   `extends/<name>/<path in base>`. Its `invariants.yaml` and
   `retired.yaml` load too. Its `components/` and platforms do not.
4. `tokens.Parse` gets each file's layer. A `Token` gains
   `Layer` (`"base"` or `""`) and `Overridable bool`, and the base's
   files are parsed **first**.
5. When an app declaration names a token that already exists from the
   base:
   - Base not `overridable` → **`token-base-collision`** (error),
     naming both files. The app declaration is dropped.
   - `overridable`, but not in `extends.overrides` → **`override-undeclared`**
     (error). Dropped.
   - `overridable` and declared → the declaration is an override. As with
     today's mode files, only `$value`, `modes` and `density` may appear
     (`overrideOnly`). **Each value the app gives replaces the base's value
     for that mode key.** Keys the app doesn't give keep the base's value.
     This replaces the usual `mode-override-conflict` for base→app pairs
     only, and the token's `Overridden` flag is set. *(Builder's call:
     the per-key replacement. Overriding only the dark value is a real
     need.)*
   - Mode files (`themes/dark.tokens.json`) in the app restating a base
     token follow the same three rules.
6. Each `extends.overrides` entry is checked after the merge:
   - The base has no such token → `override-unknown` (error).
   - The base token isn't `overridable` → `override-not-allowed` (error).
   - The app never restates it → `override-unused` (warn).
   - The reason is empty → the existing `exemption-without-reason` pattern,
     under `override-without-reason` (error).
7. Aliases resolve across layers in both directions. A base token
   aliasing an app token is impossible in practice, since the base never
   names app tokens, but nothing forbids it. Tier rules apply unchanged, so
   **app semantic tokens may alias base primitives** (build on the Abyss
   palette). App consumers still may not read primitives of either layer.
8. Invariants: the base's and the app's lists are concatenated, with the
   base's first. A duplicate `id` across the two is `schema-invalid` on the
   app's `invariants.yaml`, as a duplicate within one file is today.
   **Findings from base invariants are always `error`.** The app's `lint:`
   severity overrides don't apply to them. Invariants evaluate on the
   final, overridden values, so an override that breaks contrast fails.
9. Retired: base `retired.yaml` treatments and base tokens marked
   `retired` warn app readers through the existing `retired-used` rule.

`Project` gains `Base *Base` (name, repo, commit, local path if
overridden, the base config) and keeps the virtual paths in `TokenFiles`
and `Sources`, so diagnostics and `usages` can point at them. A helper
`p.IsBase(file)` is the single test for "this file is read-only".

## 7 · Commands

| Command | With `extends` |
|---|---|
| `lint` | Runs over the merged project. **Findings located in base files are dropped**, except the extends rules above and base-invariant findings, which point at the base's `invariants.yaml` (virtual path) and name the app-side cause where there is one. Base-file problems that stop loading (a base token file that doesn't parse) are reported as `extends-invalid` (error). The app can't fix them, so the message says to move the pin. |
| `build` | Emits the merged, filtered set to the app's outputs. The header names the base: `GENERATED by airframe from design-system/ + reef-ui@254d15f`. |
| `build` (lock) | Also writes **`airframe.lock.json`** at the project root (§7a). `build --check` reports it stale like any output. |
| `fmt` | Formats app files only. |
| `find`, `usages`, `show` | Include base tokens. The text output marks them with the base's name, `reef-ui`, **as a line suffix** (`  [reef-ui]`), not a new column (as built), and JSON gains `"layer"`. |
| `rename <old> <new>` | Refuses a base token: "`ink` belongs to reef-ui; rename it there, then `airframe extends update` and `airframe rename --base`". |
| `rename --base <old> <new>` | For following a base rename. Requires `<new>` to be a base token and `<old>` not to exist in the merged project. It rewrites `<old>` → `<new>` in **app files only**: token aliases, invariants, components, `overrides`, consumers and wrappers. (as built) when the base token is overridable and the app restates it, the app's restatement (its token declaration, in whichever app file) moves to `<new>` with its `extends.overrides` entry. It reuses the existing planner, with the token-file move step skipped. Supports `--dry-run`. |
| `retire` | Refuses base tokens, as `rename` does. |
| `diff <a> [<b>]` | Unchanged in shape. Each side loads with its own `airframe.yaml`, pin included, so a commit that moved the pin shows reef's changes as token changes. |
| `extends diff [<from>] <to>` | Compares the base alone at two commits, `<from>` defaulting to the pin. `<to>` may be any ref the repo has, resolved to a SHA by fetching it. The output is the existing `tokendiff` report (added, removed, possibly renamed, changed) **plus app impact**: for each removed or renamed token, its app readers (from `usages`). It also lists overrides whose token stopped being `overridable` or disappeared, and app tokens that would newly collide with an added base token. `--format text\|md\|json`, `--exit-code`. |
| `extends update [--to <ref>] [--dry-run]` | `<ref>` defaults to the remote's default branch. Prints the `extends diff` report, then rewrites `commit:` in `airframe.yaml`, preserving the file's formatting through the yaml node edit `rename` already uses, and suggests a `rename --base` line per likely rename. It doesn't rebuild. The user runs `build` and `lint`. |
| `extends fetch`, `extends status` | See §5. |

### 7a · `airframe.lock.json`

Sibling tools that read Airframe's files directly, Gantry first, can't
see base tokens. They check `@token:` references against the app's token
files. So `build` writes a generated lock file whenever `extends` is set,
and removes it when it isn't:

```json
{
  "generated": "GENERATED by airframe — do not edit. Regenerate with `airframe build`.",
  "version": 1,
  "extends": {"name": "reef-ui", "repo": "https://github.com/dalbrecht/reef-ui.git", "commit": "254d15f…"},
  "tokens": [
    {"name": "accent", "type": "color", "tier": "semantic"},
    {"name": "azure-500", "type": "color", "tier": "primitive", "retired": false}
  ]
}
```

- It holds **names, types and tiers only, with no values**. It's a lock,
  not a copy. Tokens are sorted by name, and every base token is listed,
  primitives included, along with flags `overridable` and `retired` when
  true.
- It is committed. `build --check` fails when it's stale, so a pin move
  without a rebuild is caught.
- Under `AIRFRAME_EXTENDS_DIR`, `extends.commit` is written as
  `"local"`. CI without the override then sees it as stale, which is a
  second guard on top of `extends-local`.
- Its schema is `internal/schema/lock.schema.json`, published like the
  other schemas so Gantry can validate it. Gantry reading it (treating
  those names as known tokens) is a separate change in the Gantry repo
  (§11). It also gives the WASM hosts base names before they can fetch.

MCP tools that load the project inherit all of this. Its write tools
refuse base files through `IsBase`.

## 8 · New diagnostics

Each gets a `docs/rules/<id>.md` page with `since: v0.16.0`
(`docs_test` enforces this):

| ID | Default | When |
|---|---|---|
| `extends-unavailable` | error | git missing, fetch failed, commit absent (or offline) |
| `extends-invalid` | error | base config or token files don't load; base has its own `extends` |
| `extends-local` | warn | `AIRFRAME_EXTENDS_DIR` is in use |
| `extends-mode-mismatch` | error | axes disagree (§6.2) |
| `extends-tier-mismatch` | error | tiers disagree (§6.2) |
| `extends-unsupported` | error | `extends` in the WASM core |
| `token-base-collision` | error | app token restates a base token that isn't overridable |
| `override-undeclared` | error | app restates an overridable base token without declaring it |
| `override-not-allowed` | error | declared override of a base token that isn't overridable |
| `override-unknown` | error | declared override of a token the base lacks |
| `override-unused` | warn | declared override the app never restates |
| `override-without-reason` | error | declared override with an empty reason |

The `lint:` severities in `airframe.yaml` may tune these like any rule,
except base-invariant findings (§6.8). *(Builder's call: whether
`token-base-collision` may be lowered. Proposed: no, since lowering it
would bypass the two-sided agreement. Treat it like the invariants.)*
(as built) none of the rules in this table is tunable: they are
reported while the project loads, like `schema-invalid`, so `lint.rules`
cannot change their severity. That includes `override-undeclared` and
`token-base-collision`, which are the two that matter to the two-sided
agreement; `extends-local` and `override-unused` are always warnings
(errors under `--strict`) and the rest always errors.

## 9 · Decided by the user

- Sibling tools see base tokens through a generated `airframe.lock.json`
  (option A), and Gantry learns to read it in its own repo.
- Airframe fetches the base (option A), with a local override for
  co-development.
- Collisions are errors. Overriding needs both the base's `overridable`
  and the app's declared override.
- Build `extends update`, `rename --base`, and diff across pins.
- Architecture A (one merged project, with tokens tagged by layer).

## 10 · Left to the builder

- Exact cache-key spelling, the bare-repo opener in `gitfs`, and the
  fetch fallback.
- The `Load` options shape for supplying a base resolver (tests use
  `MemFS`).
- How `tokendiff`'s rename heuristic is reused for `extends diff` (it
  already compares two `tokens.Set`s).
- Wording of messages and docs. A guide `docs/guides/extends.md` linked
  from the README and `app.md`.
- Whether `find` text marks layer as a column or a suffix.

## 11 · Follow-ups (not in this project)

- **Gantry reads `airframe.lock.json`** and treats its tokens as known for
  `@token:` checks (c65llc/gantry; must land before reef project 3).
- WASM hosts (VS Code, PWA, desktop) supply the base files through the
  scope protocol (`Scope.Named`/`Walk` naming a cache snapshot dir), so
  the editor sees base tokens.
  *Built in v0.21.0 as a vendored copy:* `airframe extends vendor`
  writes the base's files at the pin into `.airframe/base/<name>/`, the
  lock records their digest, scope walks that folder, and the core reads
  the base from it (`project.Vendored`), checked by
  `extends-vendor-stale`.
- Gantry cross-repo rulings and base components (reef project 5).
- Multiple bases or chains, if a second base appears.

## 12 · Verification

- Unit tests per rule, with `MemFS` bases: collision, each override
  combination, per-key replacement, mode/tier mismatch, invariant id
  collision, base invariants not downgradable, base findings dropped,
  writers refusing base files, platform filters.
- gitfs tests: bare opener, fetch-by-SHA into a temp cache from a local
  `file://` repo, offline refusal, a wrong or short SHA.
- CLI tests for `extends fetch|status|diff|update` and `rename --base`
  against a `gittest` fixture base with two commits (a rename and a
  removal between them).
- `make ci` in Airframe passes.
- **Demo:** a scratch copy of Monti with `extends` pointing at
  `file:///Users/…/reef-tools/reef-ui` at its HEAD, Monti's duplicate reef
  names deleted. `airframe lint` and `build` run, and `airframe.lock.json`
  is written. Before the deletion, lint shows the expected
  `token-base-collision` errors for the 35 shared names. The `file://`
  URL pins the local HEAD. reef-ui is public, so the demo also fetches the
  same commit over https into an empty `AIRFRAME_CACHE`, once it is on
  GitHub, to show the network path.
