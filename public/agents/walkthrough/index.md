---
title: "Walkthrough: add a token with an agent"
description: "A whole session with a coding agent and Airframe, from an empty folder to a new danger colour that passes contrast in light and dark, including the dark-mode failure the agent meets and how it fixes it. Every command's output is shown."
---

# Walkthrough: add a token with an agent

This walkthrough follows one session with a coding agent, step by step. A
notes app needs a colour for its Delete button. You ask the agent for a
danger colour that is readable in light and dark; its first dark value fails
the contrast check, it fixes it, and the button is styled with the token, not
a hex value.

Each step shows what you ask, what the agent runs and the output it gets.
The agent here is Claude Code with the skills, the hook and the MCP server
from [get started](/agents/get-started/); any agent with the skills does the same
with the commands.

## Set up

In a new folder:

```console
$ git init
$ mkdir .claude
$ airframe init
airframe.yaml
design-system/invariants.yaml
design-system/themes/dark.tokens.json
design-system/tokens/component.tokens.json
design-system/tokens/primitive.tokens.json
design-system/tokens/semantic.tokens.json
wrote design-system/generated/css/tokens.css
wrote design-system/generated/json/tokens.json
$ airframe skills install
agents: claude-code (detected)
wrote .claude/skills/airframe-add-token/SKILL.md
wrote .claude/skills/airframe-adopt/SKILL.md
wrote .claude/skills/airframe-component/SKILL.md
wrote .claude/skills/airframe/SKILL.md
4 written, 0 unchanged, 0 staged
```

Save `airframe skills mcp claude-code` as `.mcp.json` and merge
`airframe skills hooks claude-code` into `.claude/settings.json`, commit,
then start Claude Code in the folder.

## 1. Ask for the colour

> Add a danger colour for destructive actions like Delete. It must be
> readable on the surface colour in light and dark.

The `airframe-add-token` skill starts by checking that no token already plays
the role, so the agent does not add a second red:

```console
$ airframe find danger
airframe find: no token matches "danger"
$ airframe find red destructive
airframe find: no token matches "red destructive"
```

Both exit 1: there is no such token. It reads how the existing text colour is
built, to match it:

```console
$ airframe show ink
ink
tier: semantic
component: -
type: color
description: -
values:
  default: var(--gray-900)
    chain: ink → gray-900 → oklch(20% 0.012 250)
  appearance:dark: var(--gray-50)
    chain: ink → gray-50 → oklch(98% 0.004 250)
```

`ink` is a semantic token that aliases a primitive, with a dark value in the
dark theme. The new colour follows the same pattern.

## 2. Add the tokens

Raw values go in the primitive tier. The agent adds a red with two steps to
`design-system/tokens/primitive.tokens.json`:

```json
"red": {
  "$type": "color",
  "700": {
    "$value": { "colorSpace": "oklch", "components": [0.5, 0.19, 27] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } }
  },
  "300": {
    "$value": { "colorSpace": "oklch", "components": [0.8, 0.1, 22] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } }
  }
}
```

App code reads roles, not primitives, so the role goes in the semantic tier,
in `design-system/tokens/semantic.tokens.json`, with a description that
`airframe find` will match next time:

```json
"danger": {
  "$type": "color",
  "$value": "{red.700}",
  "$description": "Text and icons for actions that destroy data, such as Delete.",
  "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } }
}
```

"Readable on the surface colour in light and dark" is a rule lint can hold,
so the agent writes it down in `design-system/invariants.yaml` rather than
checking it once by eye:

```yaml
- id: danger-on-surface
  kind: contrast
  fg: danger
  bg: surface
  min: 4.5
  forEach: [appearance]
```

## 3. Lint catches dark mode

The agent formats, builds and lints, as the skill says after every edit:

```console
$ airframe fmt
design-system/tokens/primitive.tokens.json
design-system/tokens/semantic.tokens.json
hint: 2 generated outputs are out of date; run airframe build
$ airframe build
wrote design-system/generated/css/tokens.css
wrote design-system/generated/json/tokens.json
$ airframe lint
design-system/tokens/semantic.tokens.json:146: error contrast-below: danger-on-surface: danger on surface is 2.73:1 at appearance:dark (min 4.5) (danger)
…
```

(Lint also prints a tally of what each rule checked; it is cut here.) The
agent forgot the dark value, so `danger` is the same dark red on the dark
surface. `airframe contrast` shows the whole matrix:

```console
$ airframe contrast
ink-on-surface: ink on surface (min 4.5:1)
  appearance:light  17.09:1  pass
  appearance:dark   17.09:1  pass

danger-on-surface: danger on surface (min 4.5:1)
  appearance:light  6.25:1  pass
  appearance:dark   2.73:1  FAIL

4 cells, 1 failing
```

## 4. Fix it

The [contrast-below](/rules/contrast-below/) page says to change the
lightness until the pair passes in every context, and that lowering `min` is
a design decision, not a fix. The agent gives `danger` the lighter red in
`design-system/themes/dark.tokens.json`:

```json
"danger": {
  "$value": "{red.300}"
}
```

and runs the checks again:

```console
$ airframe fmt
design-system/themes/dark.tokens.json
hint: 2 generated outputs are out of date; run airframe build
$ airframe build
wrote design-system/generated/css/tokens.css
wrote design-system/generated/json/tokens.json
$ airframe contrast
ink-on-surface: ink on surface (min 4.5:1)
  appearance:light  17.09:1  pass
  appearance:dark   17.09:1  pass

danger-on-surface: danger on surface (min 4.5:1)
  appearance:light  6.25:1  pass
  appearance:dark   9.30:1  pass

4 cells, 0 failing
$ airframe lint --json
{
  "version": 1,
  "errors": [],
  "warnings": []
}
```

The new token, in both appearances:

```console
$ airframe show danger
danger
tier: semantic
component: -
type: color
description: Text and icons for actions that destroy data, such as Delete.
values:
  default: var(--red-700)
    chain: danger → red-700 → oklch(50% 0.19 27)
  appearance:dark: var(--red-300)
    chain: danger → red-300 → oklch(80% 0.1 22)
```

## 5. Use it

> Style the Delete button in the note list with it.

The `airframe` skill has the agent write the token, never the value it
resolves to:

```css
.note-delete {
  color: var(--danger);
  border: 1px solid var(--border);
}
```

The generated `tokens.css` sets `--danger` to `--red-700` at the root and to
`--red-300` in dark mode, so the button follows the appearance with no extra
code:

<figure class="shot">
  <a href="/agents/danger.webp"><img src="/agents/danger.webp" width="1600" height="400" alt="A note row with a Delete button in red, on a light surface and on a dark surface, where the red is lighter." loading="lazy" decoding="async"></a>
  <figcaption>The Delete button in light and dark, from the built <code>tokens.css</code>.</figcaption>
</figure>

## 6. Summarise the change

Before you commit, the agent summarises what changed in the design system:

```console
$ airframe diff HEAD
HEAD → working tree: 3 added, 0 removed, 0 possibly renamed, 0 changed

added (3):
  danger   color  semantic   #b7191c oklch(50% 0.19 27)
  red-300  color  primitive  #f8a4a1 oklch(80% 0.1 22)
  red-700  color  primitive  #b7191c oklch(50% 0.19 27)
```

That list, with the contrast matrix, is what a reviewer needs in the pull
request.

## What the session left behind

- A semantic `danger` token with its own dark value, built for every
  platform the project emits.
- A contrast invariant, so a later retint that makes Delete unreadable in
  either appearance fails lint, in the agent's session and in CI.
- A button that reads the token, not a hex value.

## Next

- [Install and use the skills](/agents/skills/#airframe-component-declare-a-component):
  declare the destructive button as a component that owns its tokens.
- [UI Jig with agents](https://uijig.com/walkthroughs/agents-end-to-end/):
  the same kind of session across Airframe, Starboard and Gantry.
