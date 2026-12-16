# Extending a base project

Several apps often share one design system. Without help, each app copies
the shared tokens and the copies drift. With `extends`, an app's
`airframe.yaml` names another Airframe project, the **base**, pinned at one
commit, and reads its tokens, invariants and retired treatments as a
read-only layer under its own. Nothing is copied. `lint`, `build` and the
invariants run over the base and the app's tokens as one project, and the
pin can be verified.

This guide builds a small base, an app on top of it, and then moves the
base forward. Every file and command in it is run by the test suite
(`internal/cli/guide_extends_test.go`), apart from the ones that need git
and a network, which are marked.

- [The base](#the-base)
- [The app](#the-app)
- [Reading and adding tokens](#reading-and-adding-tokens)
- [Overriding a base token](#overriding-a-base-token)
- [The base's invariants hold](#the-bases-invariants-hold)
- [Base components](#base-components)
- [Which tokens a platform gets](#which-tokens-a-platform-gets)
- [What build writes: the lock file](#what-build-writes-the-lock-file)
- [Finding base tokens](#finding-base-tokens)
- [Moving the pin](#moving-the-pin)
- [Base in a subfolder](#base-in-a-subfolder)
- [A base in the same repository](#a-base-in-the-same-repository)
- [Developing the base and an app together](#developing-the-base-and-an-app-together)
- [Fetching, the cache and CI](#fetching-the-cache-and-ci)
- [In the web, desktop and VS Code apps](#in-the-web-desktop-and-vs-code-apps)
- [What lint reports](#what-lint-reports)
- [Limits](#limits)

## The base

A base is an ordinary Airframe project (`airframe init --profile base`
writes a starter one: the modes, primitive and semantic tokens, a dark
theme, an `invariants.yaml`, a css platform with no consumers and a README
on how apps extend it): an `airframe.yaml` at the root of a
git repository (or in a folder of one: see
[Base in a subfolder](#base-in-a-subfolder)), token files under its `content` directory (default
`design-system/`) and, if it has them, an `invariants.yaml` and a
`retired.yaml`. It needs nothing to be extended, and it is linted and
built by its own CI as any project is. Two things matter to the apps that
extend it:

- Its `modes`: an app inherits them, and may restate one only to spell
  it for the web its own way. Its `tiers`, if it declares any: the app
  has to declare the same ones. See
  [`extends-mode-mismatch`](../rules/extends-mode-mismatch.md).
- Which tokens it lets an app change. A token is **locked** unless its
  first declaration marks it `overridable: true` in the Airframe extension
  block.

**Base: `airframe.yaml`**

```yaml
version: 1
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {light: ":root", dark: [":root[data-theme='dark']"]}}
```

**Base: `design-system/primitive.tokens.json`**

```json
{
  "gray": {
    "50": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.98, 0.004, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "900": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.2, 0.012, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  },
  "space": {
    "4": {"$type": "dimension", "$value": {"value": 16, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}},
    "6": {"$type": "dimension", "$value": {"value": 24, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "primitive"}}}
  }
}
```

**Base: `design-system/semantic.tokens.json`**

```json
{
  "ink": {"$type": "color", "$value": "{gray.900}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "surface": {"$type": "color", "$value": "{gray.50}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "overridable": true}}},
  "page-inset": {"$type": "dimension", "$value": "{space.6}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "overridable": true}}}
}
```

**Base: `design-system/invariants.yaml`**

```yaml
- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5, forEach: [appearance]}
```

`overridable` does nothing in a project that does not extend anything, so
the base's own CI accepts it. It is an error (`schema-invalid`) on a token
of a project that does extend a base, since nothing extends an app.

## The app

The app names the base, the repository to fetch it from and the **full
40-character commit** it is built against. A short SHA, a branch and a tag
are all errors: the pin is a content address, so what the app reads is
exactly what that commit holds, and uncommitted edits in the base cannot
leak in.

**`airframe.yaml`**

```yaml
version: 1
extends:
  name: reef-ui
  repo: https://github.com/example/reef-ui.git
  commit: 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6
  overrides:
    - token: page-inset
      reason: The narrow layout needs a smaller inset.
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {light: ":root", dark: [":root[data-theme='dark']"]}}
platforms:
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    consumers: ["web/src/**/*.tsx"]
    tokens:
      exclude: ["gray-*"]
```

- **`name`** is lowercase letters, digits and `-`. It labels the base in
  messages, in the generated files' headers and in the base's virtual
  paths (`extends/<name>/…`).
- **`repo`** is anything git can fetch over `https`, `ssh` or `file`: a URL
  or a local path. `repo: .` is the repository the app is in; see
  [A base in the same repository](#a-base-in-the-same-repository).
- **`commit`** is the pin.
- **`path`** (optional) is the folder of the repository that holds the
  base's `airframe.yaml`, when it is not the root. See
  [Base in a subfolder](#base-in-a-subfolder).
- **`overrides`** lists the base tokens the app changes, each with a
  reason. See [Overriding a base token](#overriding-a-base-token).
- **`exempt`** (optional) relaxes a base invariant for some of the app's
  own tokens, each with a reason. See
  [The app's own tokens under the base's rules](#the-apps-own-tokens-under-the-bases-rules).

**The base's mode axes are the app's.** An axis the app's `modes:` leaves
out is the base's, as the base declares it: values, `base`, binding and
web spellings. The app may restate an axis to spell it for the web its
own way (other selectors, an attribute, `also` conditions), but its
values (in the same order) and `base` must be the base's; anything else
is [`extends-mode-mismatch`](../rules/extends-mode-mismatch.md). It may
add axes of its own. An axis the base reads from a file (`values: from
<file>`) is not inherited, since the file is the base's: the app declares
it. A `fanOut` in the app's `platforms` must name an axis the app itself
declares, because platforms are read before the base is. The app above
restates `appearance` as the base has it, which is allowed; it could
leave `modes:` out. Platforms are the app's own: the base's are ignored.

## Reading and adding tokens

The base's tokens are the app's to read. The app adds its own, and an app
semantic token may alias a base primitive:

**`design-system/app.tokens.json`**

```json
{
  "page-inset": {
    "$value": "{space.4}"
  },
  "card-pad": {
    "$type": "dimension",
    "$value": "{space.4}",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic"
      }
    }
  }
}
```

(`page-inset` is the override; `card-pad` is new.) Tier rules apply across
the two layers unchanged: an app consumer may not read a primitive of
either layer, so the app's code reads `ink`, `surface`, `page-inset` and
`card-pad`.

**`web/src/Card.tsx`**

```tsx
export const Card = () => <div style={{ color: "var(--ink)", background: "var(--surface)", padding: "var(--card-pad)", margin: "var(--page-inset)" }} />;
```

Build, then lint. The first `build` writes the app's outputs and its lock
file:

```text
$ airframe build
wrote airframe.lock.json
wrote web/src/generated/tokens.css
```

`airframe lint --strict` now exits 0: nothing the app reads is missing,
and the base's invariant holds over the final values.

Which files hold which tokens is the app's own business. If an app
declares a token with the name of a base token, that is not a new token:
it is either an [override](#overriding-a-base-token) or an error. An
`ink` of the app's own, say, locked in the base:

```text
design-system/app.tokens.json:2: error token-base-collision: token "ink" is declared in the base at extends/reef-ui/design-system/semantic.tokens.json:2 and may not be declared again in design-system/app.tokens.json (the base does not mark it overridable) (ink)
```

"Restates" means the same **name**. The same value under a different name
is not checked.

## Overriding a base token

An app may change a base token's value only when **both** sides have
agreed:

1. the base marks the token `overridable: true`, and
2. the app lists it under `extends.overrides` **with a reason**, and
   declares it in one of its token files (or mode files) with only
   `$value`, `modes` and `density`.

Either side missing is an error. The app's declaration is dropped, so the
base's value stands while you fix it:

| What is wrong | Rule |
| --- | --- |
| The app restates a locked token | [`token-base-collision`](../rules/token-base-collision.md) |
| The app restates an overridable token it did not list | [`override-undeclared`](../rules/override-undeclared.md) |
| The app lists a token the base does not have | [`override-unknown`](../rules/override-unknown.md) |
| The app lists a locked token | [`override-not-allowed`](../rules/override-not-allowed.md) |
| The app lists a token and never restates it (a warning) | [`override-unused`](../rules/override-unused.md) |
| An entry has no reason | [`override-without-reason`](../rules/override-without-reason.md) |

```text
design-system/app.tokens.json:2: error override-undeclared: token "page-inset" overrides the base's (extends/reef-ui/design-system/semantic.tokens.json:4) without being listed in extends.overrides (page-inset)
```

**Each value the app gives replaces the base's value for that mode key**,
and the keys it does not give keep the base's. Overriding only the dark
value of `surface` is a real need and is written as

```json
{"surface": {"$extensions": {"com.c65llc.airframe": {"modes": {"appearance:dark": "{gray.900}"}}}}}
```

with no `$value`, which leaves `surface`'s light value (and its default)
as the base has it. An override can also give its default and its other
mode values together, instead of putting the other values in a theme file:

```json
{"accent": {"$value": "{ember.500}", "$extensions": {"com.c65llc.airframe": {"modes": {"appearance:light": "{rust.600}"}}}}}
```

The token's other fields (type, tier, description) are the base's: an
override carries values and nothing else.

None of these rules is tunable: they are reported while the project
loads, so `lint.rules` in `airframe.yaml` cannot lower or turn them off.
Lowering `token-base-collision` or `override-undeclared` in particular
would bypass the two-sided agreement.

## The base's invariants hold

The base's `invariants.yaml` (and `retired.yaml`) are read too. The app's
invariants are added after them, and a duplicate `id` is `schema-invalid`.
The base's retired treatments are searched in the **app's** consumer
files, by the app's lint. The base's own lint cannot search them: a base
declares no consumers, so its `retired-used` tally notes `retired.yaml
spellings n/a (no platform declares consumers)`, and a clean base run
says nothing about whether a retired spelling is back in an app.
The invariants are evaluated on the **final** values, so an override that
breaks one fails. Say `surface` were overridden (listed, and declared in
`design-system/app.tokens.json`) to `{gray.900}`, the colour of `ink`:

```text
extends/reef-ui/design-system/invariants.yaml:1: error contrast-below: ink-on-surface: ink on surface is 1.00:1 (min 4.5); app side: surface is overridden at design-system/app.tokens.json:2 (ink-on-surface)
```

The finding points at the invariant in the base's `invariants.yaml`, under
its virtual path, and names the app-side cause. Findings from a base's
invariants are **always errors**: the app's `lint.rules` cannot lower or
turn them off. The way out is a value that holds the invariant, or a
change to the base.

### The app's own tokens under the base's rules

A base invariant that picks its tokens by name (`hue-reserved`'s `only`,
`min-dimension`'s `match`) covers the app's tokens too, which is mostly
the point: a base with no colour accent keeps its apps from adding one.
Two things keep that from getting in the way.

**An alias of an allowed token is allowed.** `hue-reserved` lets a token
through when, in the context checked, it aliases (directly or through
other aliases) a token its `only` list names. With
`only: [status-error, status-warn]`, an app's `color-error: {status-error}`
passes: it is `status-error`'s colour.

**The app can exempt its own tokens, with a reason.** A deliberate
exception, such as a brand colour on a start screen under a base with no
colour, is listed in `extends.exempt`:

```yaml
extends:
  name: reef-ui
  repo: https://github.com/example/reef-ui.git
  commit: 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6
  exempt:
    - invariant: chrome-no-hue
      tokens: [brand-*]
      reason: The start screen's brand mark is the only colour in the app.
```

- **`invariant`** is the id of one of the base's invariants of kind
  `hue-reserved` or `min-dimension`. Another kind names its tokens, which
  are the base's, so there is nothing of the app's to exempt; an id the
  base does not have, or a malformed glob, is
  [`extends-invalid`](../rules/extends-invalid.md) at the entry.
- **`tokens`** are `path.Match` globs over token names. They match the
  **app's own tokens only**: a base token, overridden or not, is held to
  the base's invariants whatever the globs say.
- **`reason`** is required. Each finding an exemption escapes is listed
  in the gate JSON's `exemptions` with its rule, the token's file and
  line, the reason, and `extends.exempt` as the marker, so it is visible
  in review.

An app's own invariants need no exemption: the app edits them.

Lint does not report the base's own findings at all: the base's CI lints
the base, and the app cannot fix them. A base file that does not load is
[`extends-invalid`](../rules/extends-invalid.md), with the message to move
the pin.

## Base components

The base's `components/` are read too, as the app's **defaults**: every
component the base declares is a component of the app, with the base's
tokens, noun, description, rulings, variants, `hostedBy` and `shared`. An app does not declare a
component again just to read its tokens.

- **A shared base component needs nothing in the app.** Its tokens are
  readable by any consumer, as `shared: true` says.
- **A base component that is not shared** is read only by files the app
  names: the base's `owners` and `implementations` name files in the
  base's repository, so they are dropped. Until the app gives it owners,
  every read of its tokens is
  [`token-owner-violation`](../rules/token-owner-violation.md), saying
  where to declare them.
**An app file over a base component** is a
`<content>/components/<id>.yaml` of the app with the base component's
id. It is merged over the base's:

| Field | In the merged component |
| --- | --- |
| `tokens` | The base's, then any the app lists that the base does not. List the app's own component tokens of that component here. |
| `owners`, `implementations` | The app's only. |
| `noun`, `description`, `ruling`, `variants`, `hostedBy` | The app's when it sets them, otherwise the base's. An app's `ruling` or `variants` replaces the base's whole list; a variant the app sets may read the app's own tokens of the component. |
| `shared` | The app's when it sets it, otherwise the base's: `shared: false` takes a shared base component back to its owners. |

`owners` is required in an app file only when the merged component is
not shared. A file that adds owners to the base's `sidebar` and one
  token of the app's own:

```yaml
# design-system/components/sidebar.yaml
id: sidebar
tokens: [sidebar-edge]
owners: [web/src/sidebar/**]
implementations:
  web: web/src/sidebar/Sidebar.tsx
```

The base's own CI lints its components, so findings about what the app
takes from the base unchanged are not the app's: a component the app
does not lay a file over is not held to `implementations`, and a ruling
it inherits is resolved, and reported, as the base's (dropped, as every
rule finding in a base file is). An app component token that names a
base component the app has no file for is `schema-invalid` at the token:
list it in the component's app file. A base component file that does not
load is [`extends-invalid`](../rules/extends-invalid.md).

## Which tokens a platform gets

A platform may filter what it emits with `tokens: {include, exclude}`,
globs matched with `path.Match` over token names, and `tiers`, the tiers
whose tokens it emits. The default is every token. A token is emitted
when its tier is listed (or `tiers` is left out), it matches `include`
(or `include` is left out) and it matches no `exclude`. The filter
applies **after** a token's own `emit` list, so a token reaches a
platform only when it passes both. Aliases still resolve through a
filtered-out token, and the value is inlined where a format needs one.

`tiers` keeps a whole layer out without listing its names. An app that
ships only the roles, and never the base's raw ramps, writes:

```yaml
platforms:
  web:
    emit: css
    out: web/src/generated/tokens.css
    tokens: {tiers: [semantic, component]}
```

Every semantic token that reads a primitive is then written with the
primitive's value in place of a `var()`. A tier `tiers` names must be one
the `tiers` block defines.

In the app above, `exclude: ["gray-*"]` keeps the base's primitives out of
the CSS. The app's CSS carries the base's tokens and its own:

**Written: `web/src/generated/tokens.css`**

```css
/* GENERATED by airframe from design-system/ + reef-ui@254d15f — do not edit. Regenerate with `airframe build`. */

:root {
  --card-pad: var(--space-4);
  --ink: oklch(20% 0.012 250);
  --page-inset: var(--space-4);
  --space-4: 16px;
  --space-6: 24px;
  --surface: oklch(98% 0.004 250);
}
```

The header names the base and the short pin.

## What build writes: the lock file

Other tools that read Airframe's files directly, Gantry first, check
`@token:` and `@component:` references against the app's files and cannot
see the base's. So whenever `extends` is set, `airframe build` also writes
`airframe.lock.json` at the project root, and removes it when `extends` is
dropped (it keeps a file there that is not Airframe's lock, and says so):

**Written: `airframe.lock.json`**

```json
{
  "generated": "GENERATED by airframe — do not edit. Regenerate with `airframe build`.",
  "version": 1,
  "extends": {
    "name": "reef-ui",
    "repo": "https://github.com/example/reef-ui.git",
    "commit": "254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6",
    "digest": "sha256:fb843e419f89847b64281df757e26e8afe148cc5bc1d7f84da73c7df86b10fc9"
  },
  "tokens": [
    {
      "name": "gray-50",
      "type": "color",
      "tier": "primitive"
    },
    {
      "name": "gray-900",
      "type": "color",
      "tier": "primitive"
    },
    {
      "name": "ink",
      "type": "color",
      "tier": "semantic"
    },
    {
      "name": "page-inset",
      "type": "dimension",
      "tier": "semantic",
      "overridable": true
    },
    {
      "name": "space-4",
      "type": "dimension",
      "tier": "primitive"
    },
    {
      "name": "space-6",
      "type": "dimension",
      "tier": "primitive"
    },
    {
      "name": "surface",
      "type": "color",
      "tier": "semantic",
      "overridable": true
    }
  ]
}
```

It holds the base's tokens: names, types and tiers, sorted by name, with
`overridable` and `retired` only when true. When the base declares
components, a `components` list follows with each one's ID, sorted, also
those the app lays a file over (`"components": ["button", "card"]`); the
base above has none, so its lock has no such key. It holds **no values**:
it is a lock, not a copy. `digest` is the SHA-256 of the base's files as build read
them, which a vendored copy of the base is checked against
([In the web, desktop and VS Code apps](#in-the-web-desktop-and-vs-code-apps)).
Commit it. `airframe build --check` and `lint` report it
stale (`emitted-stale`) when the pin moved without a rebuild, so that is
caught in CI. Its schema is `airframe schema lock`.

## Finding base tokens

`find`, `usages` and `show` include base tokens and mark them with the
base's name:

```text
$ airframe find inset
page-inset  semantic  dimension  var(--space-4)  [reef-ui]
```

`usages` and `show` print the marker after the token's name. In JSON
output (`--json`) each token has `"layer": "reef-ui"`; an app token has
none. The value shown is the final one, so an overridden token shows the
app's value.

```text
$ airframe usages page-inset
page-inset  [reef-ui]
tier: semantic
component: -
references:
  web  web/src/Card.tsx:1:133  --page-inset
```

The writers leave the base alone. `fmt` formats the app's files only.
`rename` and `retire` refuse a base token:

```text
airframe rename: ink belongs to reef-ui; rename it there, then airframe extends update and airframe rename --base ink text
```

## Moving the pin

The base moves on. Moving the pin takes four commands, and the first two
read and print only. They need git and the base's repository, so they are
not run by the guide's test; their output is what the CLI printed for this
guide's project, after the base renamed `ink` to `text`.

```console
$ airframe extends diff
reef-ui@254d15f0c1e2 (pin) → reef-ui@fabd5f17c897 (HEAD): 1 added, 1 removed, 1 possibly renamed, 0 changed

added (1):
  text  color  semantic  #12171b oklch(20% 0.012 250)

removed (1):
  ink  color  semantic  #12171b oklch(20% 0.012 250)

possibly renamed (1):
  ink → text

app impact:
  removed tokens the app reads (1):
    ink  (renamed? → text)
      web/src/Card.tsx:1
```

`airframe extends diff [<from>] <to>` compares **the base alone** at two
commits, `<from>` defaulting to the pin and `<to>` to the base's `HEAD`
(or give `--to`). Each may be a full SHA, a branch or a tag of the base's
repository: it is resolved to a SHA by fetching. The report is
`airframe diff`'s (added, removed, possibly renamed, changed) plus the
**app impact**: each removed or renamed token with the app files that read
it, the overrides whose token stopped being overridable or disappeared,
and the app's own tokens that would newly collide with an added base
token. It takes `--format text|md|json` (`md` is for a pull request's job
summary; the JSON schema is `airframe schema extends-diff`) and
`--exit-code`, which exits 1 when the base's tokens changed or the app is
affected.

```console
$ airframe extends update
```

`airframe extends update [--to <ref>] [--dry-run]` prints the same report
and then rewrites `commit:` in `airframe.yaml`, keeping the file's
formatting and comments. `--to` defaults to the remote's `HEAD`.
`--dry-run` writes nothing. It takes `--format` and `--exit-code` as
`extends diff` does; with `--format json` the lines after the report go
to stderr, so stdout stays one JSON document. Update does not rebuild; it suggests a
`rename --base` line for each possible rename:

```console
airframe.yaml: extends.commit 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6 → fabd5f17c897d17d04ca1e0ef425dce83ed76d57
run airframe build and airframe lint next.

the base possibly renamed 1 token(s); to follow, review and run:
airframe rename --base ink text
```

If the project does not load with the base at the new commit, update
reports why, writes nothing and exits 1: the pin stays where it was.

**When the base moves to another folder** of its repository, a commit
with no `airframe.yaml` at the old `path` no longer loads. `--path P`
moves the pin there with the commit: `airframe extends update --to <ref>
--path ui` compares the base at the pin in its old folder with the base
at `<ref>` in `ui/`, prints the same report (each side names its folder:
`reef-ui@254d15f0c1e2 (pin) in app-design → reef-ui@fabd5f17c897 (main)
in ui`), and rewrites both `commit:` and `path:`, adding `path:` after
`commit:` when the base was at the root. `--path .` moves it to the
root and removes the key. The path is checked as `airframe.yaml` checks
it before anything is fetched, and refused with exit 2. `extends diff
--path P` previews the same comparison, and the JSON report's `from` and
`to` then each carry their `path`.

Now `lint` reports every place the app reads the removed name:

```text
web/src/Card.tsx:1:53: error reference-undeclared: --ink is not a token, and no web consumer file defines it
```

**`airframe rename --base <old> <new>`** makes the app follow a base
rename. The new name must be a base token, and the old name must no longer
exist in the merged project. It rewrites `<old>` to `<new>` in the **app's
files only**: aliases in its token files, invariants, components,
consumers and wrappers, and the app's own restatement of the token if the
base token was overridable (an override of a renamed token is moved with
it, in `extends.overrides` as well). It takes `--dry-run`; it does not
take `--path`, since the new token's path is the base's. Then it rebuilds.

The guide's test runs this part with the base at its new commit:

```text
$ airframe rename --base ink text --dry-run
would rename ink to text in this project's references, following base reef-ui (path text)
web/src/Card.tsx:1:53  --ink → --text
```

```text
$ airframe rename --base ink text
renaming ink to text in this project's references, following base reef-ui (path text)
web/src/Card.tsx:1:53  --ink → --text
wrote web/src/Card.tsx
wrote airframe.lock.json
wrote web/src/generated/tokens.css
```

The base was renamed with `airframe rename` in its own repository, which
moves its consumers there. Pin it, `rename --base`, `build`, `lint`.

## Base in a subfolder

A repository's root project is often its own: the website's tokens, say.
A design system several apps share can then live beside it, in a folder of
the same repository, and the apps name that folder with `path`:

```yaml
extends:
  name: reef-ui
  repo: https://github.com/example/reef-ui.git
  commit: 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6
  path: app-design
```

The base is then the project whose `airframe.yaml` is
`app-design/airframe.yaml` at the pinned commit, and nothing outside that
folder is read: the root project is not the base, and is not merged in.

- **`path` is a clean, relative slash path**: no leading `/`, no `.` or
  `..` segments, no trailing slash, no backslash. Leave it out (or empty)
  for the root; `path: .` is refused, so there is one way to write the
  root. A path that is not clean is
  [`extends-invalid`](../rules/extends-invalid.md) on `extends.path`.
- **Everything in the base resolves inside the folder.** Its `content`
  directory, its `invariants.yaml` and its `retired.yaml` are found under
  `app-design/`, as they would be if the folder were a repository of its
  own, and its files keep those paths under `extends/<name>/` in messages
  (`extends/reef-ui/design-system/semantic.tokens.json`, not
  `extends/reef-ui/app-design/…`).
- **The pin is still the repository's commit.** Fetching, the cache,
  `extends status`, `extends diff` and `extends update` work as for a base
  at the root, and compare the folder at both commits; `--path` moves the
  base to another folder ([Moving the pin](#moving-the-pin)). `extends status`
  prints a `path:` line, and the `extends diff --format json` report has
  a `path` key.
- **The lock records it.** `airframe.lock.json` gains `"path":
  "app-design"` in its `extends` object, after `commit`, so moving the
  base to another folder makes the lock stale, as moving the pin does. A
  base at the root has no `path` key.
- **Messages name it.** Findings about the base as a whole say
  `base "reef-ui" (path app-design)`, so a repository with two projects
  says which one is meant.
- **`AIRFRAME_EXTENDS_DIR` names the repository's working tree**, not the
  folder: `path` is applied under it, as it is to the pinned commit. One
  variable, set to one checkout, serves an app on a root base and an app
  on a subfolder base alike.

A folder the repository does not have at the pin, or one without an
`airframe.yaml`, is [`extends-invalid`](../rules/extends-invalid.md),
naming the path, the repository and the commit. With a misspelt path:

```text
airframe.yaml:2: error extends-invalid: base "reef-ui" (path app-desing): no directory app-desing in https://github.com/example/reef-ui.git at commit 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6 (extends)
```

## A base in the same repository

When the base and the app live in one repository (the base in a folder
beside the app, named with `path`), write `repo: .`:

```yaml
extends:
  name: app-design
  repo: .
  commit: 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6
  path: app-design
```

`.` is the git repository holding the app's `airframe.yaml`, whichever
folder of it the app is in; it is not a path relative to the app. The
base is read from that repository's own objects at the pinned commit:
nothing is fetched, the cache is not used, and the pin is still the
commit, so the app moves to a new base deliberately, with
`airframe extends update`, as with any other repo. The base's folder may
not be the app's own (`extends-invalid`).

**A clone without the commit** (a shallow CI checkout, or a pin on a
branch that a squash merge left behind) cannot read the pin. Airframe
then reads the repository's **working tree** instead and says so with an
[`extends-local`](../rules/extends-local.md) warning naming the commit,
just as `AIRFRAME_EXTENDS_DIR` does: `lint --strict` fails, and `build`
writes `local` as the commit in the lock. In CI, check out enough
history to hold the pin (`fetch-depth: 0` with `actions/checkout`, or
`git fetch origin <commit>` before the first Airframe command), and pin
commits that are on the default branch: after a squash merge, move the
pin to the merged commit with `airframe extends update`.

`extends status`, `extends diff` and `extends update` take `.` as the
repository's root on disk, and `--to` defaults to its `HEAD`.

## Developing the base and an app together

To change the base and see the app over the change before the base is
committed, point `AIRFRAME_EXTENDS_DIR` at a checkout of the base:

```sh
AIRFRAME_EXTENDS_DIR=../reef-ui airframe lint
```

Airframe then reads that directory's **working tree** instead of the pin,
uncommitted edits included. The variable names a checkout of the base's
repository: with [`path`](#base-in-a-subfolder) set, the base is read from
that folder of the checkout. It is loud on purpose:

- every command prints [`extends-local`](../rules/extends-local.md), a
  warning naming the directory and the commit it replaces, and
  `airframe lint --strict` makes it an error, so CI with the variable set
  fails;
- `airframe build` writes `"local"` as the commit in `airframe.lock.json`
  and `<name>@local` in the generated headers, so CI without the variable
  sees the outputs and the lock as stale;
- `extends diff` and `extends update` refuse to run, since the pin is not
  in use.

When the base's change is ready, commit and push it, run
`airframe extends update`, unset the variable and rebuild.

## Fetching, the cache and CI

Airframe fetches the base itself, so the CLI and `airframe mcp` need no
pin script. It keeps each base in a bare git repository in a cache:
`$AIRFRAME_CACHE` if it is set, otherwise `airframe/extends/` in the
user's cache directory, one repository per URL. Once the commit is in the
cache it is never fetched again, and the project loads offline.

`airframe extends status` prints what is configured and whether the pin is
cached; `airframe extends fetch` fills the cache, for CI images and for
working offline. Both take no arguments.

```console
$ airframe extends status
name: reef-ui
repo: https://github.com/example/reef-ui.git
commit: 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6
cache: /home/ci/.cache/airframe/extends/https-github.com-example-reef-ui.git-1a2b3c4d5e6f.git
cached: no
local: none
```

| Variable | Does |
| --- | --- |
| `AIRFRAME_CACHE` | The directory of the bare caches, in place of the user cache directory |
| `AIRFRAME_OFFLINE=1` | Forbids fetching: a commit not in the cache is [`extends-unavailable`](../rules/extends-unavailable.md), not a network call |
| `UIJIG_DENY_GIT=1` | Runs no git at all (what the desktop app sets when Git access is off in Settings): fetching and comparing refs fail, saying so |
| `AIRFRAME_EXTENDS_DIR` | Reads the base from this directory's working tree. See [above](#developing-the-base-and-an-app-together) |

How a fetch behaves:

- Only the `https`, `ssh` and `file` protocols are allowed. Hooks are off.
- It keeps **your** git configuration and credential helpers, so a base
  that is private is fetched with whatever authentication the machine
  already has.
- It asks for the commit by SHA. When the server refuses that, it fetches
  every branch. **Tags are not fetched**, so a commit reachable only from
  a tag is not found: pin a commit on a branch.
- Reads from the cache use the same read-only, scrubbed git as every other
  Airframe command.

**A private base in CI.** Give git the credential with an `insteadOf`
rewrite before the first Airframe command, from a secret. With GitHub
Actions:

```yaml
- name: Let git read the private base
  run: git config --global url."https://x-access-token:${{ secrets.BASE_TOKEN }}@github.com/".insteadOf "https://github.com/"
- run: airframe extends fetch
- run: airframe build --check
- run: airframe lint --strict
```

`airframe.yaml` keeps the plain URL: the token lives in the job's git
configuration, never in the repository. Fetching in its own step gives a
failed fetch its own line in the log, and `lint --strict` fails a job
that has `AIRFRAME_EXTENDS_DIR` set by mistake.

For a pull request that moves the pin, the job summary that shows
what the base changed is `airframe extends diff --format md`, as
[`airframe diff`'s](reference.md#in-ci-a-job-summary-on-every-pull-request)
is for the project's own changes.

## In the web, desktop and VS Code apps

The web app, the desktop app and the VS Code extension run Airframe as
WebAssembly, which has no git, so they cannot fetch a base. They read it
from a **vendored copy** in the app instead, which the CLI writes:

```console
$ airframe extends vendor
wrote airframe.lock.json
vendored reef-ui at 254d15f0c1e2a9b8d7c6e5f4a3b2c1d0e9f8a7b6 into .airframe/base/reef-ui/ (4 files, sha256:fb843e419f89847b64281df757e26e8afe148cc5bc1d7f84da73c7df86b10fc9); commit it with airframe.lock.json
```

It writes the base's files, exactly as the CLI reads them at the pin (its
`airframe.yaml`, token files, `invariants.yaml`, `retired.yaml` and
components, from the base's folder when it has a [`path`](#base-in-a-subfolder)),
into `.airframe/base/<name>/`, removes any other file there, and writes
`airframe.lock.json`, whose `digest` is theirs. Commit both. Nothing else
in the folder is read, and the copy is never the app's to edit: the apps
refuse to write there.

- **The apps read the base from the copy.** Base tokens show in the
  token table marked with the base's name, read-only, as `find` marks
  them; the base's invariants and components hold as in the CLI. With no
  copy, the project does not load in them, and
  [`extends-unsupported`](../rules/extends-unsupported.md) says to run
  `airframe extends vendor`.
- **The copy is checked against the pin.** In the apps, the lock must name
  the base, repository, commit and path `airframe.yaml` does, and record
  the copy's digest. The CLI, which reads the base from git, compares the
  copy with the files at the pin. Either way a copy that drifted is
  [`extends-vendor-stale`](../rules/extends-vendor-stale.md), an error;
  the apps still open the project from it and show the finding.
- **`extends update` refreshes it.** When the app has a copy, moving the
  pin rewrites it and the lock at the new commit, so the two never part.
  Run `airframe extends vendor` again after anything else that changes
  what the CLI reads at the pin.

The digest is the SHA-256 of `sha256sum`'s lines for the copy's files,
sorted by path from the folder, CRLF line endings counted as LF, so a
shell can check it:

```sh
cd .airframe/base/reef-ui && find . -type f | sed 's|^\./||' | LC_ALL=C sort | xargs sha256sum | sha256sum
```

A copy is optional. An app only the CLI and CI read needs none, and a
base read from a working tree (`AIRFRAME_EXTENDS_DIR`, or `repo: .` without
the pinned commit) cannot be vendored: `extends vendor` refuses it.

## What lint reports

`airframe lint` runs over the merged project. **Rule findings located in
the base's files are dropped**, since the app cannot fix them: the base's
CI lints the base at that commit. What is kept is the rules below, the
findings from the base's invariants (which point at the base's
`invariants.yaml` and name the app-side cause where there is one), the
problems found while loading, even when they are filed on a base file (an
alias cycle the app's override closes through a base token, say), and
everything about the app's own files.

| Rule | Severity | When |
| --- | --- | --- |
| [`extends-unavailable`](../rules/extends-unavailable.md) | error | git is missing, the fetch failed, the commit is absent, or fetching is off and it is not cached |
| [`extends-invalid`](../rules/extends-invalid.md) | error | the `extends` block is malformed (not a mapping, a missing or unknown key, a value of the wrong type, a short `commit`, a `path` that is not clean, an `exempt` entry naming no hue-reserved or min-dimension base invariant or with a bad glob), the base's config or token files do not load, `path` names no folder with an `airframe.yaml`, it has an `extends` of its own, or it is the app |
| [`extends-local`](../rules/extends-local.md) | warn | `AIRFRAME_EXTENDS_DIR` is in use, or `repo: .` and the clone lacks the pinned commit |
| [`extends-mode-mismatch`](../rules/extends-mode-mismatch.md) | error | an axis the app restates has other values or another base, or a base axis read from a file is missing |
| [`extends-tier-mismatch`](../rules/extends-tier-mismatch.md) | error | a tier of the base is missing from the app or may be read by different tiers (they must be equal, not merely compatible) |
| [`extends-unsupported`](../rules/extends-unsupported.md) | error | `extends` in a host with no git, and the app has no vendored copy of the base |
| [`extends-vendor-stale`](../rules/extends-vendor-stale.md) | error | the vendored copy in `.airframe/base/<name>/` is not the base at the pin |
| [`token-base-collision`](../rules/token-base-collision.md) | error | the app restates a locked base token |
| [`override-undeclared`](../rules/override-undeclared.md) | error | the app restates an overridable token it did not list |
| [`override-not-allowed`](../rules/override-not-allowed.md) | error | the app lists a locked token |
| [`override-unknown`](../rules/override-unknown.md) | error | the app lists a token the base lacks |
| [`override-unused`](../rules/override-unused.md) | warn | the app lists a token and never restates it |
| [`override-without-reason`](../rules/override-without-reason.md) | error | an entry has no reason |

All of them are reported while the project loads, at the severity in the
table: `lint.rules` cannot lower or turn them off, though `--strict` makes
the warnings errors. The same holds for a finding from a base invariant
([`contrast-below`](../rules/contrast-below.md),
[`hue-reserved`](../rules/hue-reserved.md),
[`accent-flip`](../rules/accent-flip.md),
[`dimension-below`](../rules/dimension-below.md)): it is always an error.

`airframe diff <ref>` is unchanged in shape: each side loads with its own
`airframe.yaml`, pin included, so a commit that moves the pin shows the
base's changes as token changes.

## Limits

- **One base**, and a base cannot itself extend another. Both are
  [`extends-invalid`](../rules/extends-invalid.md).
- **The base's platforms are not loaded.** Its components are, as
  [defaults](#base-components); its owners and implementations are not.
  So a css platform's `options.declarations` (plain declarations such as
  `color-scheme: dark` per mode key) is not inherited either: an app
  that wants them declares them on its own css platform. Its mode keys
  may name an axis only the base declares (`appearance:dark` with no
  `modes:` of the app's own): the key is checked once the base's axes are
  inherited, and one that still names no axis is
  [`schema-invalid`](../rules/schema-invalid.md).
- **The WebAssembly hosts need a vendored copy.** The VS Code extension,
  the web app and the desktop app run the core without git, so they read
  the base from `.airframe/base/<name>/`, which `airframe extends vendor`
  writes ([In the web, desktop and VS Code apps](#in-the-web-desktop-and-vs-code-apps)).
  Without one, a project with `extends` reports
  [`extends-unsupported`](../rules/extends-unsupported.md) in them and does
  not load.
- **Pins are full commit SHAs**, not ranges, branches or tags.
- **Nothing is written into the base.** `fmt`, `rename`, `retire` and
  `build` leave it alone, and so do the MCP server's edit tools.
