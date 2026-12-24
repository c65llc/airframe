---
title: "Storybook mode toolbars"
---

# Storybook mode toolbars

Generate a Storybook 10 preview module from the Airframe project that owns the
mode axes and generated CSS.

```yaml
platforms:
  web:
    emit: [css, storybook]
    out:
      css: src/tokens.css
      storybook: .storybook/airframe-modes.ts
```

Run `airframe build`. Import the generated CSS and preview annotations in the
Storybook preview configuration, keeping the generated module separate from
hand-authored preview settings. For React with Vite, for example:

```ts
import type { Preview } from '@storybook/react-vite';
import '../src/tokens.css';
import { globalTypes, initialGlobals, withAirframeModes } from './airframe-modes';

const preview: Preview = {
  globalTypes,
  initialGlobals,
  decorators: [withAirframeModes],
};
export default preview;
```

Use the toolbar to change appearance, density or any other configured axis.
The decorator applies the chosen root data attributes or classes before
rendering the story. The toolbar owns every class and attribute value that a
configured mode uses, so a preview root that starts with `dark` follows the
toolbar too. It restores other attribute values it replaced and preserves
unrelated root state. Airframe's `web.also` fallback is
suppressed by an explicit selected attribute. A guarded base selector such as
`:root:not([data-theme='light'])` also receives its explicit base attribute,
so choosing light works even while the browser prefers dark.

The generated `limitations` array identifies choices that require browser
media emulation or unsupported selector shapes. A toolbar cannot change a
browser's media features such as pointer type or preferred color scheme by
setting a DOM attribute. Use a corresponding capture-browser emulation when
only media selectors are available. Keep each preview document in a single
selected context; the decorator owns the preview root, so simultaneously
rendered stories cannot choose independent root contexts. Conflicting axis
assignments report an error before altering the root.

The generated file is checked by `airframe lint` and `airframe build --check`.
See the [mapping specification](https://github.com/c65llc/airframe/blob/main/docs/specs/2026-12-19-storybook-modes.md) and
[Storybook toolbar documentation](https://storybook.js.org/docs/10/essentials/toolbars-and-globals).
