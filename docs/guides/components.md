---
art:
  image: /tutorials/components/component.webp
  tools: [airframe]
  alt: "A component’s page in the Airframe app: ruling, tokens, owners and implementations."
---

# Components and retired treatments

A design system is more than its tokens. It is also the list of things
it agreed to build, and the list of things it agreed to stop doing.
Airframe keeps both as files beside the tokens and lints them:

- **The component inventory.** Each component has a file under
  `<content>/components/` naming the ruling it answers to, the tokens it
  owns, the files allowed to read them, and where each platform builds
  it. A component with no ruling is not in the system.
- **Retired tokens and treatments.** A token marked `retired: true` is
  still emitted, so code keeps compiling while it migrates, but nothing
  may read it. A treatment with no token to delete (a 3px inset bar, a
  hand-drawn shadow) is held in `<content>/retired.yaml` by its spellings
  on every platform, so it cannot quietly come back.

Three lint rules hold them:
[`component-unruled`](../rules/component-unruled.md),
[`component-incomplete`](../rules/component-incomplete.md) and
[`retired-used`](../rules/retired-used.md). They run in every lint output
format, the gate included, and each reports what it checked.

This guide uses the token set from the repository's
`internal/selftest/fixtures/clean-consumers` fixture: semantic `surface`,
`ink`, `accent`, `gap`, `hairline` and the retired `legacy-ink`;
primitives `gray-50`, `gray-900`, `blue-500`, `space-2`, `space-4` and
`line-1`; and the `button` component's `button-bg` and `button-ink`. The
consumer rules themselves (declaring `consumers`, wrappers, owners) are in
[Consumers: checking where tokens are read](consumers.md).

## 1. The project

Two platforms declare consumer files:

```yaml
# airframe.yaml
version: 1
content: design-system
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web:
    emit: [css]
    out: {css: web/src/generated/tokens.css}
    consumers: ["web/src/**/*.{css,tsx}"]
  apple:
    emit: [swift, colorsets]
    out: {swift: apple/Generated/DesignTokens.swift, colorsets: apple/Generated/Assets.xcassets/Tokens/}
    consumers: ["apple/Sources/**/*.swift"]
```

## 2. Component files

A component is `<content>/components/<id>.yaml`:

```yaml
# design-system/components/button.yaml
id: button
noun: Button
description: The app's push button; one filled primary per screen.
ruling: "@ruling:button"
tokens: [button-bg, button-ink]
variants:
  - id: primary
    description: Filled with button-bg, the label in button-ink.
    tokens: [button-bg, button-ink]
  - id: plain
    description: Borderless; the label in button-ink on the surface.
    tokens: [button-ink]
owners:
  - web/src/button/**
  - apple/Sources/Button*.swift
implementations:
  web: web/src/button/Button.tsx
  apple: apple/Sources/ButtonStyle.swift
```

| Field | Required | What it says |
| --- | --- | --- |
| `id` | yes | The component's id, kebab-case; it equals the file's basename. |
| `noun` | no | What people call it, for `show` and the inventory. |
| `description` | no | What it is and when to use it, for `show` and the inventory. |
| `ruling` | yes | `"@ruling:<id>"`: the Gantry ruling it answers to (§3), or a list of them when more than one ruling governs it. |
| `tokens` | no | The component tokens it owns. Each must exist, be tier `component` and say `component: <id>`; every token that names the component must be listed. |
| `variants` | no | Its named forms: each an `id` (kebab-case, unique in the component), an optional `description`, and the `tokens` it reads, each one the component lists in `tokens`. |
| `owners` | unless `shared` | Repo-relative globs: the files allowed to read its tokens. Declared, never inferred. |
| `shared` | no | `true` lets any consumer read its tokens. Default `false`. |
| `hostedBy` | no | The container component that hosts this one (§5), or `null`. |
| `contract` | no | Typed runtime properties, named partial state presets, and event payload property names (below). |
| `implementations` | for each platform with consumers | Platform name to the file that builds it there, or `"n/a: <reason>"` (§4). |

Any other key is `schema-invalid`, and `airframe fmt` rewrites the file
in canonical form. In a project that
[extends a base](extends.md#base-components), the base's components are
loaded too, and a file of the same id is laid over the base's. Both files the button names exist:

```tsx
// web/src/button/Button.tsx
export const Button = () => <button style={{ background: "var(--button-bg)", color: "var(--button-ink)" }} />;
```

```swift
// apple/Sources/ButtonStyle.swift
import SwiftUI

struct PrimaryButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(DesignTokens.buttonBg)
            .foregroundStyle(DesignTokens.buttonInk)
    }
}
```

### Runtime contracts

A component can also declare toolkit-independent values and event names:

```text
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
    depth: {type: integer, default: 0, minimum: 0}
    mode: {type: enum, default: edit, values: [edit, read-only]}
  states:
    disabled: {enabled: false}
  events:
    commit: [text]
    select: []
```

Property names use lower camel case; `state` and `self` are reserved for native
resolution. Component, state, event and enum-value IDs use lowercase kebab case
without empty segments. Integers share the exact JSON range ±9007199254740991.
Defaults and state assignments must match their declared type and minimum; events
may reference only declared properties. Invalid contracts are refused before saving.
Contracts are optional and existing component files keep their behavior.

Swift and Kotlin output includes `ComponentContracts.<PascalComponentID>` value
records with typed defaults, nested property enums, and State/Event enums. When
states exist, `.resolved(state: ..., ...)` applies defaults, a state preset, then
explicit values. `.applying(...)` applies a preset to an existing value. Events name
payload properties; the host supplies those values to its own event handler. These
records do not replace native text input or implement document commands.


A component can also name transition tokens it owns. This fragment belongs in
the component record.

```text
contract:
  transitions:
    "* -> editing": "@token:row-enter"
    "editing -> disabled": "@token:row-exit"
```

Both named endpoints must appear in the same contract's states. Exact state
pairs have priority, followed by a wildcard origin, a wildcard destination
and finally the all-wildcard rule. An explicit same-state pair may animate;
wildcards do not animate an unchanged state.

Pass the selected token instance so the result follows the platform's
current appearance, density and motion modes:

```swift
let transition = ComponentContracts.OutlineRow.transition(
    from: .editing, to: .disabled, tokens: designTokens
)
```

```kotlin
val transition = ComponentContracts.OutlineRow.transition(
    from = ComponentContracts.OutlineRow.State.Editing,
    to = ComponentContracts.OutlineRow.State.Disabled,
    tokens = designTokens,
)
```

Use nil or null for the component's default state. A missing rule or a
transition token excluded by the platform filter returns nil or null.
The helper is generated when the native platform emits motion transition
values and the component declares states and transition rules. Use the
result's SwiftUI animation or Compose spec to animate the host's actual
state change.

To overlay trusted shell values on an already resolved record, use Swift's instance
`row.updating(enabled: false, text: "Draft")` or Kotlin's
`row.copy(text = "Draft", enabled = false)`. Both return a new record and retain
all omitted properties, including properties added to the contract later. Swift
nil means retain; false, empty strings, zero and enum values are explicit
replacements. This API exists with or without presets. Static `.resolved(...)`
starts from defaults instead, so it is unsuitable for preserving an existing row.

Typed constructors, Swift `updating` and Kotlin `copy` do not validate authored
constraints such as integer minima. Use them only for trusted typed values.

For assignments received from a runtime, use the throwing `resolveAssignments`
API before mutating views. It starts from generated defaults, applies an optional
typed `state`, then validates the complete explicit assignment list. An empty list
restores defaults. Keep the list in the host to distinguish explicit defaults from
omission. Do not reuse the unchecked typed constructor for untrusted assignments.

```swift
let row = try ComponentContracts.OutlineRow.resolveAssignments([
    .init(name: "depth", value: .integer(2)),
    .init(name: "text", value: .string("Hello"))
])
```

```kotlin
val row = ComponentContracts.OutlineRow.resolveAssignments(listOf(
    ComponentContracts.State.Assignment("depth", ComponentContracts.State.Value.Integer(2L)),
    ComponentContracts.State.Assignment("text", ComponentContracts.State.Value.Text("Hello"))
))
```

Use the generated component type for your component ID. Shared input and error
models live in `ComponentContracts.State`; each component's nested `State` remains
its preset enum. Enum assignments have their own tag (`.enumeration` on Swift,
`Value.Enumeration` on Kotlin). Unknown/duplicate properties, wrong tags, enum
nonmembers, unsafe integers and authored minimum violations throw a typed
`ComponentContracts.State.Failure` naming `component`, `property` and `code`.
Swift uses `code.rawValue`; Kotlin uses `code.value`. Correct the named assignment
against the authored contract and retry. The failed call returns no partial record.
Environment-dependent token references must be resolved by the host before this
API; they do not add contract property types.

The native consumer tests require `swiftc`, `kotlinc` and `kotlin` on macOS `PATH`;
they compile and execute exports from Go tests. Airframe's existing macOS CI image
provides these tools. Other OS jobs retain portable emission assertions and execute
consumers when compilers are present. No new native runtime dependency is needed.

## 3. Rulings and Gantry

`ruling` is always checked for its shape: `@ruling:` followed by an id of
`a-z`, `0-9` and `-`, starting with a letter or digit. A missing or
misspelt ruling is [`component-unruled`](../rules/component-unruled.md).

A component that more than one ruling governs lists them all, and each is
checked on its own, as `ruling: ["@ruling:chrome-toolbar",
"@ruling:chrome-buttons"]`; a finding names the one at fault by its index
(`ruling.1`).

When the repository is also a Gantry
project, the reference is resolved against Gantry's records. Airframe
reads the files only; Gantry is not run and not a dependency.

- **Which Gantry project.** A `gantry.yaml` next to `airframe.yaml` is
  used when one exists. To use another, set the top-level key
  `gantry: tools/gantry/gantry.yaml` (a repo-relative path to the file)
  in `airframe.yaml`. A configured file that does not exist is
  `schema-invalid`; with no key and no file, resolution is syntax only.
- **Where the rulings are.** Gantry's `content` (default `docs/design`)
  is relative to the folder holding `gantry.yaml`, and must stay inside
  it. Each ruling is `<content>/rulings/<id>.md`, and, as to Gantry,
  every `.md` file directly in `rulings/` is a ruling: a `README.md` there
  without ruling front matter is a `component-unruled` finding, so keep
  notes about the rulings elsewhere.
- **What is read.** The front matter, between `---` lines at the top of
  the file: `id` (equal to the file name), `status` (`proposed`, `ruled`,
  `superseded` or `retired`) and, for a superseded ruling, `supersededBy`.
  Its `noun`, if it has one, is shown beside the reference.
  Anchors, aliases, merge keys and duplicate keys are refused. A record
  that does not read (no closing `---`, invalid YAML, an id that does not
  match its file name) is a `component-unruled` finding at the record,
  never a crash.
- **Symlinks are refused at every level:** `gantry.yaml`, the content
  and `rulings` folders (`schema-invalid`), and each ruling file
  (`component-unruled` at the record). A link could lead the resolver out
  of the repository.

```yaml
# gantry.yaml
version: 1
content: docs/design
```

**`docs/design/rulings/button.md`**

```markdown
---
id: button
status: ruled
---
Buttons are drawn by the app: one filled shape, the accent behind the ink.
```

**`docs/design/rulings/old-menu.md`**

```markdown
---
id: old-menu
status: superseded
supersededBy: menu
---
The first menu ruling, before menus could nest.
```

**`docs/design/rulings/menu.md`**

```markdown
---
id: menu
status: ruled
---
Menus nest, and open on press.
```

**`docs/design/rulings/toast.md`**

```markdown
---
id: toast
status: proposed
---
Toasts are still being argued.
```

**`docs/design/rulings/selection-treatment.md`**

```markdown
---
id: selection-treatment
status: ruled
---
A selected row is filled with accent-soft, never marked by a bar.
```

Only `ruled` passes. A `proposed` ruling is not yet ruled; a `superseded`
one names its replacement; a `retired` one is no longer in force. Two
components that answer to the wrong rulings:

```yaml
# design-system/components/menu.yaml
id: menu
noun: Menu
ruling: "@ruling:old-menu"
owners: [web/src/menu/**]
implementations:
  web: web/src/menu/Menu.tsx
  apple: n/a
```

```yaml
# design-system/components/toast.yaml
id: toast
ruling: "@ruling:toast"
owners: [web/src/toast/**]
implementations:
  web: "n/a: the web app shows inline banners instead"
```

```text
design-system/components/menu.yaml:4: error component-unruled: component menu: ruling old-menu is superseded by menu; point ruling at @ruling:menu (ruling)
design-system/components/toast.yaml:3: error component-unruled: component toast: ruling toast is proposed, not yet ruled; a component answers to a ruled ruling (ruling)
```

A ruling the Gantry project has no record of is reported too, naming the
`gantry.yaml` it looked in. With no Gantry project, all three components
above would pass this rule: the check is syntax only. Lint then notes it
on the rule's tally line, `(note: rulings checked for syntax only: no
gantry.yaml to resolve them against)`, and in the gate's `checks`.

## 4. Implementations and `n/a`

`implementations` says where each platform builds the component, and
[`component-incomplete`](../rules/component-incomplete.md) holds it to
being complete and true:

- every platform that declares `consumers` needs an entry;
- every key must be a configured platform;
- every value is a repo-relative file that exists (not a folder, and not
  a symlink or a path through one), or `n/a: <reason>` saying why that
  platform does not build it. A bare `n/a`, or `n/a:` with nothing after
  it, says nothing and is reported.

`menu.yaml` above names a file that does not exist and gives apple no
reason; `toast.yaml` has no apple entry at all:

```text
design-system/components/menu.yaml:7: error component-incomplete: component menu: implementations.web: web/src/menu/Menu.tsx does not exist; implementations are checked, so name the file that builds the component (implementations.web)
design-system/components/menu.yaml:8: error component-incomplete: component menu: implementations.apple: n/a needs a reason: "n/a: <why this platform does not build it>" (implementations.apple)
design-system/components/toast.yaml:5: error component-incomplete: component toast: platform apple declares consumers, but implementations has no apple entry; name the file that builds the component there, or "n/a: <reason>" (implementations)
```

The check is that the file exists, not that it builds the component.

## 5. `hostedBy`

`hostedBy` names the container a component lives in: a split button's
menu half is hosted by the button.

```yaml
# design-system/components/split-button.yaml
id: split-button
noun: Split button
ruling: "@ruling:button"
hostedBy: button
owners: [web/src/button/**]
implementations:
  web: web/src/button/Button.tsx
  apple: "n/a: the Mac app uses a pull-down button"
```

A `hostedBy` that names no component is `component-incomplete`. So is a
chain of hosts that never ends: if `button` also said `hostedBy:
split-button`, the cycle is reported once, at its first member in id
order, naming every member (`hostedBy cycles: button → split-button →
button`), rather than once per component.

## 6. `airframe show <component>`

`show` prints a component's inventory, its ruling resolved against
Gantry, and who reads its tokens, from the same consumer scan lint runs:

```text
$ airframe show button
button
noun: Button
description: The app's push button; one filled primary per screen.
ruling: @ruling:button (ruled)
shared: false
hostedBy: -
hosts: split-button
tokens:
  button-bg: component
  button-ink: component
variants:
  primary: Filled with button-bg, the label in button-ink.
    tokens: button-bg, button-ink
  plain: Borderless; the label in button-ink on the surface.
    tokens: button-ink
owners:
  apple/Sources/Button*.swift
  web/src/button/**
implementations:
  apple: apple/Sources/ButtonStyle.swift
  web: web/src/button/Button.tsx
consumers:
  apple:
    apple/Sources/ButtonStyle.swift: 2 references
  web:
    web/src/button/Button.tsx: 2 references
```

A component with several rulings lists each with its status on the
`ruling:` line, comma separated. `--json` prints the same fields with
stable keys: `file` identifies the effective component declaration, `rulings` holds every ruling, and `ruling` repeats the first
for readers of the one-ruling form. A superseded ruling carries its
replacement in `supersededBy`, which is omitted otherwise. `noun` is what
the ruling's record says it rules on, and `nearest`, on a missing ruling, is
the reference with the closest name; each is omitted when there is none:

```text
$ airframe show menu --json
{
  "file": "design-system/components/menu.yaml",
  "id": "menu",
  "noun": "Menu",
  "description": "",
  "ruling": {
    "ref": "@ruling:old-menu",
    "status": "superseded",
    "supersededBy": "menu"
  },
  "rulings": [
    {
      "ref": "@ruling:old-menu",
      "status": "superseded",
      "supersededBy": "menu"
    }
  ],
  "variants": [],
  "shared": false,
  "hostedBy": "",
  "hosts": [],
  "tokens": [],
  "owners": [
    "web/src/menu/**"
  ],
  "implementations": {
    "apple": "n/a",
    "web": "web/src/menu/Menu.tsx"
  },
  "consumers": {}
}
```

A ruling's status is `ruled`, `proposed`, `superseded` or `retired` from
Gantry; `unchecked` with no Gantry project; `missing` when Gantry has no
such ruling; `unreadable` when its record did not read; and `malformed`
when the reference is not `@ruling:<id>`.

A name is looked up as a token first, then as a component. When it is
both, `show` prints the token and says on stderr how to get the
component: `airframe show --component <name>` forces component mode.
`show` exits 1 when there is no such token or component.

## 7. Retired tokens

A token is retired in its own file, with `retired: true` in its Airframe
extensions. It is **still emitted**, on every platform, so code that
reads it keeps compiling while it migrates. What
[`retired-used`](../rules/retired-used.md) reports is reading it:

- a consumer reference to it, direct (`var(--legacy-ink)`,
  `DesignTokens.legacyInk`) or through a declared wrapper;
- a non-retired token that aliases it **directly**, at that token. Only
  the first hop counts: a token that aliases a token that aliases a
  retired one is fixed by fixing the middle token, which is reported.

```css
/* web/src/app.css */
.app {
  color: var(--legacy-ink);
  background: var(--surface);
}
```

```text
web/src/app.css:3:14: error retired-used: platform web: --legacy-ink is token legacy-ink, which is retired; it is still emitted so code compiles while it migrates, but nothing may read it: read what replaced it
```

## 8. Retired treatments: `retired.yaml`

A treatment with no token to delete is held by how it is spelt. The file
is optional, a list of entries:

```yaml
# design-system/retired.yaml
- id: flush-left-selection-bar
  ruling: "@ruling:selection-treatment"
  spellings:
    css: ["inset 3px 0 0"]
    swift: ["\\.frame\\(width: 3\\)"]
  marker: audited-selection-bar
```

- **`id`** (required) is kebab-case and unique in the file.
- **`ruling`** (optional) is checked like a component's: its shape
  always, and against Gantry when there is a Gantry project.
- **`spellings`** (required) maps an adapter name (`css`, `swift`,
  `kotlin`, `xaml` or `cs`, the consumer adapters of the
  [consumers guide](consumers.md#2-what-each-adapter-matches)) to a
  non-empty list of RE2 patterns. Each pattern is matched against the
  consumer files that adapter reads, so a `css` spelling is looked for in
  stylesheets and in `.tsx`, `.html` and the other web files. An entry
  for an adapter that reads none of the consumer files (a `kotlin`
  spelling in a project with no Android consumers) is never searched, and
  `retired-used` reports it at its key.
  - Spellings are RE2 regexes, not literals: escape `. ( ) [ ] { } * + ? | ^ $ \`
    with `\`, so the Swift `.frame(width: 3)` is the pattern `\.frame\(width: 3\)`.
  - Single-quoted YAML keeps `\` as typed: `swift: ['\.frame\(width: 3\)']`.
  - Double quotes need `\\` for each `\`: `swift: ["\\.frame\\(width: 3\\)"]`, as above.
- **`marker`** (optional) is the treatment's own escape word (§9).

Spellings are searched only in consumer files. A project that declares no
consumers, such as a base that apps [extend](extends.md), searches none:
its `retired-used` tally notes `retired.yaml spellings n/a (no platform
declares consumers)`, and each app that extends it searches its own
consumers for the base's treatments.

`airframe schema retired` prints the file's JSON Schema, and `airframe
fmt` formats it. A spelling in a component's code is a finding, naming
the treatment and its ruling:

```tsx
// web/src/row.tsx
export const Row = () => <li style={{ boxShadow: "inset 3px 0 0 var(--accent)" }} />;
```

```text
web/src/row.tsx:2:51: error retired-used: platform web: "inset 3px 0 0" is a spelling of retired treatment flush-left-selection-bar (@ruling:selection-treatment), matched by css pattern "inset 3px 0 0"; it must not come back: use what replaced it, or mark an audited use with audited-selection-bar: <reason> (or airframe-exempt retired-used: <reason>)
```

## 9. Treatment markers

An audited use is escaped by the treatment's marker followed by a
reason, `audited-selection-bar: <reason>`, or by the generic
`airframe-exempt retired-used: <reason>`:

```css
/* web/src/mail.css */
.mail-row {
  /* was: box-shadow: inset 3px 0 0 var(--accent); */
  box-shadow: inset 3px 0 0 red; /* audited-selection-bar: email clients ignore custom properties, see #42 */
}
```

- **A marker works only inside a comment,** on the matched line or alone
  on the comment-only line above it, as `airframe-exempt` markers are
  placed. The same word in code or in a string marks nothing.
- **It needs a reason.** A marker with none escapes nothing, and the
  finding says so.
- **Every escape is listed** in the gate JSON's `exemptions`, with its
  file, line and reason, the `rule` (`retired-used`) and the `marker`
  word that escaped it, so an audited use is visible in review.
- **Stylesheet comments are blanked** before spellings are matched, so
  the commented-out `was:` line above does not fire.

## 10. The rules

| Rule | Default | Fires on |
| --- | --- | --- |
| [`component-unruled`](../rules/component-unruled.md) | error | a component with no ruling, or one not `@ruling:<id>`; with Gantry, a ruling that does not exist or is not `ruled`; the same for a `retired.yaml` entry's ruling; a ruling record that does not read |
| [`component-incomplete`](../rules/component-incomplete.md) | error | an `implementations` key that is no configured platform; a platform with consumers and no entry; a value that is neither an existing file nor `n/a: <reason>`; an unknown `hostedBy`; a `hostedBy` cycle, once |
| [`retired-used`](../rules/retired-used.md) | error | a consumer read of a retired token, direct or through a wrapper; a token that aliases a retired token directly; a `retired.yaml` spelling in a consumer file |
| [`comp-pattern-unmodelled`](../rules/comp-pattern-unmodelled.md) | warn | a chip, pill, button, nav item, toolbar or other component-shaped class that an HTML design comp in `comps` repeats, when no component's `id` or `noun` names its kind |

Each reports what it checked: in text output a tally line such as
`component-unruled  5 components and retired treatments`, and in `--format
gate` a check with a `scanned` count. A rule with nothing to check says
why (`n/a (no components declared)`), and the gate's self-test checks
that each still fires on a fixture built to trip it and stays silent on
a clean one.

### Comps

List the design comps in `airframe.yaml` as globs, `comps:
[docs/design/comps/*.html]`, and lint reads every HTML board they match
for the parts it repeats that no component models yet
([`comp-pattern-unmodelled`](../rules/comp-pattern-unmodelled.md)).
`airframe extract <board>` prints each repeated pattern with the
properties the board gives it and the token each reads (`hardcoded` when
it reads none), and whether a component models it; `--json` prints the
same as an object. Model those parts before the screens that need them.
Image comps are not read: export the board as HTML. A board's styles are
its `<style>` blocks and the stylesheets its `<link rel="stylesheet">`
tags name, read from the project beside the board (a root-relative
`/assets/site.css` too, as in a built site's folder). A remote sheet is
not read, and extract says so; a sheet for `print` or another media only
is left out, as `@media` rules are.

## Limits

- **Spellings match one line at a time.** A treatment written across two
  lines (`box-shadow:` on one, `inset 3px 0 0` on the next) is not seen.
  Write patterns for the form your code is formatted in.
- **Code-file comments are not blanked.** Only stylesheets have their
  comments blanked, so `// was: inset 3px 0 0` in a `.tsx` file is a
  match. A marker comment that repeats the spelling in a code file is
  itself a match, so it does not exempt the line below it: put the marker
  on the matched line.
- **Rulings are read, not judged.** Airframe checks that the ruling exists
  and is ruled, not that it says anything about the component.
- **Implementations are checked to exist,** not to build the component.

## Upgrading from v0.6.0

v0.6.0 accepted `ruling` and `implementations` without checking them, so
a v0.6.0 project with components fails lint after the upgrade until each
component file has:

- a **`ruling`**, `"@ruling:<id>"` (resolved against Gantry when a
  `gantry.yaml` is present; syntax only otherwise), or it is
  `component-unruled`;
- an **`implementations`** entry for every platform that declares
  `consumers`: the file that builds the component there, or
  `"n/a: <reason>"`, or it is `component-incomplete`.

A token already marked `retired: true` (v0.6.0 parsed the flag and did
nothing with it) is now `retired-used` wherever consumer code reads it or
a token aliases it directly. Nothing else changes: owners, `shared` and
the consumer rules behave as in v0.6.0.

## In CI

`airframe lint --format gate` (the `c65llc/airframe@v0` Action with
`args: lint --format gate`) runs these rules with every other rule: a
finding fails the gate, and the JSON lists each rule's scanned count and
every honoured exemption, treatment markers included.

When a local component inherits its runtime contract from the base, its first
field edit copies the complete effective contract before applying the change.
Changing a property default therefore preserves inherited state presets and events;
editing states or events retains their property definitions. Base files remain
read-only. A local contract continues to replace the base contract as a whole;
removing the local contract restores inheritance.


### Shared runtime contracts in the editor

The component editor identifies the base supplying an inherited runtime contract.
Its first edit creates a local override, including when no local component file
exists yet. Unedited properties, state presets and event payloads remain intact.
A local contract override offers **Reset to shared runtime contract** through the
normal Preview and Save transaction; unrelated inventory edits remain local.

The JSON report includes `inherited: true` when the whole component has no local
file, `contractInheritedFrom` when a base supplies a runtime contract, and
`contractIsOverride: true` when a local contract replaces it. These flags are
omitted otherwise. Source paths for inherited components identify read-only base
files; editing creates a local file rather than modifying that base.

## Storybook mapping

A component that has a web implementation may declare its Storybook mapping.
`framework` identifies the integration (`react`, `web-components`, `vue3` or
`svelte`), `component` identifies its export or custom-element tag, and
`stories` is the local CSF source path. The component page and `airframe show`
display the mapping. For example, this mapping fragment belongs in a component
record.

```text
storybook:
  framework: react
  component: Button
  stories: src/button/Button.stories.tsx
```

An extending app declares the mapping to its own implementation and story file.
It can still use its inherited runtime contract. The shared base's local source
paths do not become paths in the app.
