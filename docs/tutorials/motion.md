---
title: Work with motion tokens
description: Read a design system's durations, curves and springs, see what a transition token resolves to in each motion mode, and give a transition its reduced-motion value.
sidebar:
  order: 9
art:
  image: /tutorials/motion/token.webp
  tools: [airframe]
  alt: "The sheet-enter transition in the inspector: 280 ms on a spring by default, 100 ms with reduced motion, and the name each platform writes."
---

Motion in Airframe is tokens. Durations and curves are primitives, and a `transition` token bundles a duration, a delay and a curve into one decision, such as "a sheet rises" or "a row reveals Delete". This tutorial uses Lull, a breathing timer with nine transitions and a reduced-motion mode. [Download it from uijig.com](https://uijig.com/lull-example.tar.gz), unpack it, and open the folder from the app's start screen. The [motion guide](../guides/motion.md) explains every field.

## See the motion scale

In **Tokens**, choose **motion** in the sidebar. You'll see six durations, from `none` (0 ms, the reduced value of anything that travels) to `breath` (four seconds), and five curves. `settle` and `pop` carry springs. Their curves are the fallback for platforms with no springs, such as WinUI and Figma variables.

<figure class="shot">
  <a href="/tutorials/motion/tokens.webp"><img src="/tutorials/motion/tokens.webp" width="1400" height="880" alt="The Tokens view filtered to the motion group: six durations and five cubic-bezier curves, each with its description." loading="lazy" decoding="async"></a>
  <figcaption>The table has a column for each mode axis. Motion primitives have no reduced value of their own; the transitions that use them do.</figcaption>
</figure>

## Read a transition

Choose **sheet-enter**. The inspector's **Mode keys** table shows what it resolves to by default and under `motion:reduced`: 280 ms on the `settle` spring, or a 100 ms fade when motion is reduced. **Emitted names** lists what each platform calls it: `--sheet-enter` and its three parts in CSS, and `sheetEnter` in Swift and Kotlin.

<figure class="shot">
  <a href="/tutorials/motion/token.webp"><img src="/tutorials/motion/token.webp" width="1400" height="880" alt="sheet-enter in the inspector: type transition, tier semantic, a default and a motion:reduced row in Mode keys, and the emitted names for CSS, Swift and Kotlin." loading="lazy" decoding="async"></a>
  <figcaption>The reduced row comes from themes/reduced.tokens.json, which sets the motion:reduced value of every transition that moves.</figcaption>
</figure>

`breath-in` has only a default row. The orb paces each breath, so the token is exempt from `duration-above` and `motion-reduced-missing`, with a reason for each in its `exempt` extension. Lint accepts an exemption only with a reason.

<figure class="shot">
  <a href="/tutorials/motion/exempt.webp"><img src="/tutorials/motion/exempt.webp" width="1400" height="880" alt="breath-in in the inspector: 4000 ms on an ease-in-out curve, with only a default mode key." loading="lazy" decoding="async"></a>
  <figcaption>A four-second transition passes lint because it says why it needs to be that long.</figcaption>
</figure>

## The motion axis

Open **Modes** and choose **Edit** beside **motion**. Its values are `standard` (the base) and `reduced`, chosen while the app runs. On the web, `prefers-reduced-motion` selects `reduced`, and so does `data-motion="reduced"` on the page's root element, so Lull's own Settings switch can turn motion down too.

<figure class="shot">
  <a href="/tutorials/motion/axis.webp"><img src="/tutorials/motion/axis.webp" width="1400" height="880" alt="The motion axis: values standard and reduced, base standard, chosen while the app runs." loading="lazy" decoding="async"></a>
  <figcaption>New projects get this axis from airframe init.</figcaption>
</figure>

## Edit a transition

**Edit** opens the token's fields. A transition has three, **Duration**, **Delay** and **Easing**, each a primitive chosen from a list, with the curve drawn under them: **Play** runs it at the duration chosen. To change how fast the sheet rises, choose another duration, such as `motion.duration.slow`, then **Preview** the CSS, Swift and Kotlin it will write before you **Save**. `sheet-enter`'s curve, `settle`, carries a spring, as the note under **Easing** says, and SwiftUI and Compose play a spring by its mass, stiffness and damping, not its duration. So a new duration retimes the web's sheet, and the plain curve that platforms without springs, such as WinUI, fall back to, but not SwiftUI or Compose. Retuning the feel takes two edits: change the `spring` extension on `motion.ease.settle` for SwiftUI and Compose, and the transition's duration for the web and the fallback, since CSS plays the spring's shape over that duration. Durations on transitions without a spring, such as `fade`, apply everywhere.

<figure class="shot">
  <a href="/tutorials/motion/edit.webp"><img src="/tutorials/motion/edit.webp" width="1400" height="880" alt="Edit token sheet-enter: menus for its duration, delay and easing, a note that settle is a spring, and the curve with a Play button." loading="lazy" decoding="async"></a>
  <figcaption>Value as written in the file, folded under the curve, shows the same parts as JSON.</figcaption>
</figure>

## Set the reduced value

Under **Platform and environment variation**, set **Variation motion** to **reduced**. That previews the token's saved value for reduced motion but doesn't change which field you edit. Choose **Edit this variation** to jump to the `motion:reduced` field and change the value there, not in **Value**, which is the default. `sheet-enter`'s is 100 ms on `standard`, which is a quick fade in place. Use a zero duration for anything that travels, or a fade under 200 ms where a change would otherwise be missed. **Use inherited value** removes a reduced value. Lint then warns that the transition moves for people who asked it not to ([`motion-reduced-missing`](../rules/motion-reduced-missing.md)).

<figure class="shot">
  <a href="/tutorials/motion/reduced.webp"><img src="/tutorials/motion/reduced.webp" width="1400" height="880" alt="Platform and environment variation on sheet-enter, with Variation motion set to reduced: the saved effective value is 100ms cubic-bezier(0.2, 0, 0, 1) 0ms." loading="lazy" decoding="async"></a>
  <figcaption>The preview shows the reduced value. Edit this variation moves to its own field, so the default stays as it was.</figcaption>
</figure>

## From the command line

```sh
airframe show sheet-enter        # its value in every mode, aliases resolved
airframe lint --strict           # motion-reduced-missing, duration-above, spring-fallback-drift, motion-literal
airframe build                   # CSS, Swift, Kotlin and the JSON contract
```

Transitions live in `design-system/tokens/semantic.tokens.json`, and their reduced values in `design-system/themes/reduced.tokens.json`. To see the motion running, open [Lull](https://uijig.com/example/lull/) and turn on Reduce motion in its Settings. Then follow [the walkthrough](https://uijig.com/walkthroughs/motion/) as Starboard and Gantry pick up the same tokens.
