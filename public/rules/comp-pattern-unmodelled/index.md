---
title: "comp-pattern-unmodelled"
description: "A design comp repeats a chip, pill, button, nav item, toolbar or other component-shaped pattern that no component models."
---

# comp-pattern-unmodelled

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.17.0">Default severity: <strong>warn</strong> · since v0.17.0</p>

A design comp repeats a chip, pill, button, nav item, toolbar or other component-shaped pattern that no component models.

## Why

The parts a comp repeats are what give it its look: its chips, pills, buttons, nav rows and toolbars. When no component models one, each screen that needs it styles it by hand, or leaves the browser's default (an underlined link, a boxy button), and the build drifts from the comp one pull request at a time while every token check passes. Modelling the part first, with its tokens, gives every screen the same one.

The rule reads the HTML boards that `comps` in `airframe.yaml` matches. A pattern is a class that two or more elements carry and that the board's styles (its `<style>` blocks and the project stylesheets it links) give a look (background, border, radius, padding, size, type). Its kind comes from the class name: `chip`, `filter-pill`, `btn-primary` and `nav-item` are a chip, a pill, a button and a nav item. A component models a kind when its `id` or `noun` names it: `components/filter-chip.yaml`, or a `noun` of "Filter chip", models chips. Image comps are not read; boards exported as HTML are.

## Fix

Add the component the comp needs, before the screens that use it: run `airframe extract <board>` for the properties the comp gives the pattern and the tokens each reads, add the tokens that are missing, and write `components/<id>.yaml` naming them. If a class only looks like a component (a `tag-line` heading), rename it in the board.

## Example

```yaml
# airframe.yaml
comps: [docs/design/comps/*.html]
```

```html
<!-- docs/design/comps/inbox.html -->
<style>.chip { padding: 4px 10px; border-radius: var(--radius-pill) }</style>
<span class="chip">Unread</span>  <!-- comp-pattern-unmodelled: no component models a chip -->
<span class="chip">Flagged</span>
```

```yaml
# design-system/components/filter-chip.yaml: now a component models chips
id: filter-chip
noun: Filter chip
tokens: [filter-chip-bg, filter-chip-radius]
owners: [web/src/components/FilterChip.tsx]
```
