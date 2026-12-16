---
title: "Widgets"
---

# Widgets

A Starboard widget is a reusable piece of a screen: a region tree in
Starboard's `screens.yaml` whose regions pick design tokens for their
paint.

```yaml
# docs/flows/screens.yaml (Starboard)
widgets:
  price-card:
    title: Price card
    layout:
      - region: card
        kind: section
        style: {surface: surface, border: accent}
        children:
          - {region: price, kind: text, style: {text: accent-ink}}
```

`airframe widget declare <id>` makes those picks part of the design
system. It mints one semantic token per pick, named
`<widget>-<region>-<role>`, that aliases the token picked and carries the
widget's ID, and writes them to `<content>/widgets/<id>.tokens.json`,
whose root marks the file as the widget's:

```json
{
  "$extensions": {"com.c65llc.airframe": {"widget": "price-card"}},
  "price-card": {
    "card": {
      "border": {
        "$type": "color",
        "$value": "{accent}",
        "$description": "The border of region card in widget price-card.",
        "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "widget": "price-card"}}
      }
    }
  }
}
```

The widget's look can then be tuned in one place: point
`price-card-card-border` at another token, or give it its own modes, and
every screen that uses the widget follows once Starboard reads it.

## Running it

- `--from-starboard DIR` names the Starboard project. Without it, Airframe
  looks for `starboard.yaml` at its own project root.
- `--dry-run` prints the token file and writes nothing.
- Declaring again rewrites the file from the widget's current picks. A
  token already in the file keeps its description, modes and other
  fields, with its value pointed at the pick. Once the widget's styles
  read its own tokens (`surface: price-card-card-surface`), declaring
  again keeps the value each token has.
- A pick of a token the design system does not have is refused, and
  nothing is written.
- **A widget with no style picks** is declared too: its file holds the
  root marker and no tokens. The JSON contract lists every widget a file
  marks in a top-level `"widgets"` array, so a widget is declared whether
  or not it has tokens.
- **A pick of a component's token** (`button-bg`, tier `component`) mints
  a component token of that component rather than a semantic one, since
  a semantic token may not read a component's
  ([`tier-violation`](/rules/tier-violation/)), and lists it in the
  component's file: the app's `components/<id>.yaml`, with the name added
  to `tokens`, or, for a component of an
  [extended base](/guides/extends/#base-components) the app has no file for, a
  new file over the base's that lists it. A base component that is not
  shared is refused until the app gives it owners in a file of its own,
  as is a component no file declares. Such a token is read under the
  component's owners, like the component's own.
- **A widget with the id of a component** (`button`, say, and a base
  component `button`) is declared, with a note: its tokens are named
  `button-<region>-<role>` beside the component's. Rename the widget in
  Starboard if the two are not one thing.
- A list's `item` has no region name, so its picks take the list's name
  and `item`, such as `rows-item-surface`. A widget instance inside the
  widget is left out: its picks belong to its own widget.

Run `airframe build` afterwards to regenerate the outputs. The JSON
contract lists each of these tokens with `"widget": "<id>"`, so Starboard
can tell which tokens belong to which widget, and the widget in
`"widgets"`.

Airframe only reads Starboard's files. Starboard never writes into the
design system.

## With the MCP tools

`airframe_token_set` sets or removes a token's `widget` like any other
field.
