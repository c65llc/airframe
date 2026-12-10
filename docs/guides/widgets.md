# Widgets from Starboard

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
widget's ID, and writes them to `<content>/widgets/<id>.tokens.json`:

```json
{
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
- A list's `item` has no region name, so its picks take the list's name
  and `item`, such as `rows-item-surface`. A widget instance inside the
  widget is left out: its picks belong to its own widget.

Run `airframe build` afterwards to regenerate the outputs. The JSON
contract lists each of these tokens with `"widget": "<id>"`, so Starboard
can tell which tokens belong to which widget.

Airframe only reads Starboard's files. Starboard never writes into the
design system.

## With the MCP tools

`airframe_token_set` sets or removes a token's `widget` like any other
field.
