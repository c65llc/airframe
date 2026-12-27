---
title: "contrast-below"
description: "A contrast invariant's foreground on its background falls below the minimum ratio in some context, or its background has nothing opaque to measure on there. Axes the invariant does not iterate sit at their base value, so the render with no attribute set is always checked."
---

# contrast-below

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A contrast invariant's foreground on its background falls below the minimum ratio in some context, or its background has nothing opaque to measure on there. Axes the invariant does not iterate sit at their base value, so the render with no attribute set is always checked.

## Why

Contrast is declared once, as a pair, and checked in every context it applies to (each appearance, each accent group), so a retint cannot quietly break a pair that passed in one theme. The finding names the invariant, the pair, the context and the measured ratio.

Native chrome often draws a translucent layer over another surface: a selected source-list row is a grey at some alpha over the sidebar. `bg` can list those layers, bottom first (`bg: [bg-sidebar, fill-selected]`; a single token is a stack of one). Each layer is resolved in the context, mapped into sRGB and composited over the one below it with the source-over operator in gamma-encoded sRGB, as CSS and browsers composite by default (not in linear light or OKLCH). The foreground, which may be translucent too, is composited over the result, and the WCAG 2 ratio is measured between the two. An opaque layer hides everything under it. The finding names the stack from the top layer down and the colour it composites to, as in `label-on-selection: label on selection over paper is 3.18:1, composited to #808080 (min 4.5)` (black at 60% on black at 50% over white).

The bottom layer must be opaque. A translucent colour over nothing has no contrast to measure: what shows through depends on what the app draws under it, which the invariant must name. So where the bottom layer, or a single `bg`, is translucent, the context is a finding that says so instead of a ratio. (Before stacks, a translucent `bg` was measured as if it were opaque.) `fg` and `bg` name tokens exactly, with no globs: to check one text colour over several stacks, declare an invariant per stack. [`airframe contrast`](/guides/reference/#8-airframe-contrast) shows each stack and its composite colour.

A finding from a base's invariants (a project that `extends` a base reads the base's `invariants.yaml` too) is always an error: `lint.rules` in the app's `airframe.yaml` cannot lower it or turn it off. See [Extending a base project](/guides/extends/#the-bases-invariants-hold).

## Fix

Change the lightness of the foreground or the background until the pair meets the minimum in every context listed; in a stack, a layer's alpha moves the composite too. Lowering `min` is a design decision, not a fix. For a translucent bottom layer, list the opaque surface it is drawn over first in `bg`, with an invariant per surface if there are several.

## Example

```yaml
- id: selection-text-contrast
  kind: contrast
  fg: accent-ink
  bg: accent-soft
  min: 4.5
  forEach: [accentGroup, appearance]
- id: label-on-selected-row
  kind: contrast
  fg: label-primary
  bg: [bg-sidebar, fill-selected]   # bottom first: the selection over the sidebar
  min: 4.5
  forEach: [appearance]
```
