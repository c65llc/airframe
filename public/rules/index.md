---
title: "Rules"
description: "Every finding Airframe reports, by group, each with its default severity, the release it came in and a page of its own."
---

# Rules

Every finding Airframe reports links to its page here, at `https://airframe.uijig.com/rules/<id>/`. `airframe rules` lists the lint rules, and `airframe explain <rule>` prints a page offline.

## Loading the project

Reported while Airframe reads the project, before any check runs. Nothing else is checked until they are fixed.

| Rule | Default severity | Since | What it reports |
|---|---|---|---|
| [alias-cycle](/rules/alias-cycle/) | error | v0.1.0 | Tokens alias each other in a loop, so none of them has a value. A relative colour's `"from"` is a link in the loop as an alias is. |
| [alias-type-mismatch](/rules/alias-type-mismatch/) | error | v0.1.0 | A token aliases a token of a different `$type`, a composite's part aliases a token that is not the part's type (a `typography`'s `fontSize` must name a `dimension`), or a relative colour derives (`"from"`) from a token that is not a colour. |
| [alias-unresolved](/rules/alias-unresolved/) | error | v0.1.0 | A token aliases, or derives a colour from (`"from"`, a relative colour), a token that is not defined. |
| [config-missing](/rules/config-missing/) | error | v0.1.0 | There is no `airframe.yaml` at the project root. |
| [emit-failed](/rules/emit-failed/) | error | v0.1.0 | A platform's emitter could not write its output. |
| [extends-invalid](/rules/extends-invalid/) | error | v0.16.0 | The `extends` block is malformed, or the base it names cannot be used. The block itself: it is not a mapping, a key is missing or unknown, a value has the wrong type, `name` or `commit` does not match its pattern (`commit` is the full 40-character hash), `extends.path` is not a clean relative slash path, or an `exempt` entry names no `hue-reserved` or `min-dimension` invariant of the base or has a malformed glob. The base: its config, token or component files do not load, `extends.path` names a folder the base's repository does not have or one without an `airframe.yaml`, it extends a project of its own, or it is this project. |
| [extends-local](/rules/extends-local/) | warn | v0.16.0 | The base named under `extends` is read from a working tree instead of from its pinned commit: the one `AIRFRAME_EXTENDS_DIR` names, or, with `repo: .`, the app's own repository's, because the clone does not have the pinned commit. |
| [extends-mode-mismatch](/rules/extends-mode-mismatch/) | error | v0.16.0 | A mode axis the base declares is declared differently in this project's `modes:` (different values, in a different order, or a different base value), or is missing when the base's takes its values from a file. |
| [extends-tier-mismatch](/rules/extends-tier-mismatch/) | error | v0.16.0 | A tier the base declares is missing from this project's `tiers:`, or may be read by different tiers. |
| [extends-unavailable](/rules/extends-unavailable/) | error | v0.16.0 | The base named under `extends` could not be had at its pinned commit: git is missing, the fetch failed, the repository has no such commit, or the commit is not cached and fetching is off. |
| [extends-unsupported](/rules/extends-unsupported/) | error | v0.16.0 | The project's `airframe.yaml` has an `extends` block, this build of Airframe cannot fetch a base, and the app has no vendored copy of it. |
| [extends-vendor-stale](/rules/extends-vendor-stale/) | error | v0.21.0 | The app's vendored copy of its base, in `.airframe/base/<name>/`, is not the base at the pin `airframe.yaml` names. |
| [json-syntax](/rules/json-syntax/) | error | v0.1.0 | A token file is not valid JSON. |
| [mode-ambiguous](/rules/mode-ambiguous/) | error | v0.1.0 | Two of a token's mode keys both match some context and give different values. |
| [mode-base-value](/rules/mode-base-value/) | error | v0.1.0 | A mode key names an axis's base value, the one that `$value` already is. |
| [mode-override-conflict](/rules/mode-override-conflict/) | error | v0.1.0 | A token defines the same mode key twice: once in its own `modes`, and once in a mode file. |
| [mode-unknown](/rules/mode-unknown/) | error | v0.1.0 | A mode key names an axis or a value that `airframe.yaml` does not declare. |
| [no-tokens](/rules/no-tokens/) | error | v0.1.0 | The content directory holds no `*.tokens.json` files. |
| [override-not-allowed](/rules/override-not-allowed/) | error | v0.16.0 | An `extends.overrides` entry names a base token that the base does not mark `overridable`. |
| [override-undeclared](/rules/override-undeclared/) | error | v0.16.0 | An app token file restates an `overridable` base token that the app does not list under `extends.overrides`. |
| [override-unknown](/rules/override-unknown/) | error | v0.16.0 | An `extends.overrides` entry names a token the base does not have. |
| [override-unused](/rules/override-unused/) | warn | v0.16.0 | An `extends.overrides` entry names an overridable base token that no app token file restates. |
| [override-without-reason](/rules/override-without-reason/) | error | v0.16.0 | An `extends.overrides` entry gives no reason, or a blank one. |
| [schema-invalid](/rules/schema-invalid/) | error | v0.1.0 | A file does not match its schema: an unknown key, a missing field, or a value of the wrong shape. A shape error inside `airframe.yaml`'s `extends` block is `extends-invalid` instead, with the same message and path. |
| [token-base-collision](/rules/token-base-collision/) | error | v0.16.0 | An app token file declares a token the extended base already declares, and the base does not mark it `overridable`. |
| [token-duplicate](/rules/token-duplicate/) | error | v0.17.0 | Two token declarations in files with no `mode` join to the same name. |
| [token-name-invalid](/rules/token-name-invalid/) | error | v0.1.0 | A token or group name is not lowercase words joined by `-`. |
| [transition-unknown](/rules/transition-unknown/) | error | v0.28.0 | A component contract transition refers to an undeclared state or a token that is not a component-owned transition. |
| [type-unsupported](/rules/type-unsupported/) | error | v0.1.0 | A token's `$type` is not one Airframe supports. |
| [yaml-syntax](/rules/yaml-syntax/) | error | v0.1.0 | `airframe.yaml`, `invariants.yaml` or a `components/<id>.yaml` is not valid YAML. |

## Checks

Lint checks of the loaded project: tiers, modes, invariants, consumers and components.

| Rule | Default severity | Since | What it reports |
|---|---|---|---|
| [accent-flip](/rules/accent-flip/) | error | v0.1.0 | A token's hue moves more than 1° between appearances, which a `same-hue-across-appearances` invariant forbids. |
| [accent-group-partial](/rules/accent-group-partial/) | error | v0.1.0 | An accent mode value sets some of the roles `accentGroups.required` lists, but not all. |
| [chroma-above](/rules/chroma-above/) | error | v0.17.0 | A colour that a `max-chroma` invariant selects resolves above its maximum OKLCH chroma in some context, the base one included. |
| [color-hex-mismatch](/rules/color-hex-mismatch/) | warn | v0.21.0 | A colour's `hex` fallback does not say the colour its components give, rounded to 8 bits per channel. |
| [comp-pattern-unmodelled](/rules/comp-pattern-unmodelled/) | warn | v0.17.0 | A design comp repeats a chip, pill, button, nav item, toolbar or other component-shaped pattern that no component models. |
| [component-incomplete](/rules/component-incomplete/) | error | v0.7.0 | A component's implementations or hostedBy is not complete and true: an unknown or missing platform, a file that does not exist, an n/a with no reason, an unknown host or a host cycle. |
| [component-unruled](/rules/component-unruled/) | error | v0.7.0 | A component, or a retired treatment's ruling, does not answer to a ruled Gantry ruling: it is missing, malformed, unknown or not ruled. |
| [contrast-below](/rules/contrast-below/) | error | v0.1.0 | A contrast invariant's foreground on its background falls below the minimum ratio in some context, or its background has nothing opaque to measure on there. Axes the invariant does not iterate sit at their base value, so the render with no attribute set is always checked. |
| [density-missing](/rules/density-missing/) | error | v0.1.0 | A component dimension lacks a value for every density and gives no `densityReason`. |
| [dimension-below](/rules/dimension-below/) | error | v0.1.0 | A dimension that a `min-dimension` invariant matches resolves below its minimum in some context. The contexts include the base one, the render with no attribute set, where the token is its `$value`. An invariant with `densities` (a list of the `density` axis's values, or one value) is checked only in those densities' contexts; `all`, or no `densities`, is every context. A listed value the `density` axis does not have is reported here too. |
| [duration-above](/rules/duration-above/) | warn | v0.27.0 | A semantic or component duration, or a transition's duration, is longer than 500 ms in some mode its value or an alias it reads varies by. |
| [emitted-stale](/rules/emitted-stale/) | error | v0.1.0 | A generated output differs from what `airframe build` would write, or is missing. A colorset in a catalog folder airframe wrote (its `Contents.json` says `"author": "airframe"`) that no token makes any more, after a rename or removal, is stale too. So is `airframe.lock.json`, when a base pin or Tokens Studio output receipt changed without a rebuild, or when the project has neither a base nor a Tokens Studio output. |
| [exemption-without-reason](/rules/exemption-without-reason/) | error | v0.1.0 | A token is exempt from a rule but gives no reason. |
| [fallback-literal](/rules/fallback-literal/) | warn | v0.6.0 | A consumer `var()` has a literal fallback, which hides a missing token. |
| [figma-drift](/rules/figma-drift/) | warn | v0.28.0 | A committed Figma variable snapshot differs from Airframe's exported variables in a mode context, or the snapshot cannot be checked. |
| [hue-reserved](/rules/hue-reserved/) | error | v0.1.0 | A colour within a reserved hue's tolerance belongs to a token the invariant does not allow. |
| [literal-in-semantic](/rules/literal-in-semantic/) | error | v0.1.0 | A semantic token, or one of its mode values, is a literal instead of an alias to a primitive. A composite (`typography`, `border`) is checked part by part: each part that is a literal is a finding. |
| [motion-literal](/rules/motion-literal/) | warn | v0.27.0 | Consumer code writes a duration or easing curve as a literal (200ms, cubic-bezier(…), .easeInOut(duration:), tween(200)) while a motion token consumers may read exists. |
| [motion-reduced-missing](/rules/motion-reduced-missing/) | warn | v0.27.0 | With a motion axis declared, a semantic or component transition that moves is the same under motion:reduced, in some mode of the other axes. |
| [not-formatted](/rules/not-formatted/) | error | v0.1.0 | A token, config, invariants or component file differs from what `airframe fmt` would write. |
| [prefix-multiple-hues](/rules/prefix-multiple-hues/) | error | v0.1.0 | Colour tokens that share a first name segment span more than 8° of hue. |
| [primitive-read-by-consumer](/rules/primitive-read-by-consumer/) | error | v0.6.0 | A consumer file reads a token whose tier consumers may not read, such as a primitive. |
| [reference-undeclared](/rules/reference-undeclared/) | error | v0.6.0 | A consumer file reads a token name that does not exist, or a platform's consumers glob matches no file. |
| [retired-used](/rules/retired-used/) | error | v0.7.0 | Consumer code reads a retired token or spells a retired treatment, or a token aliases a retired token. |
| [spring-fallback-drift](/rules/spring-fallback-drift/) | warn | v0.27.0 | A `cubicBezier` or `transition` token's `spring` and its `$value` curve, the fallback for platforms with no spring, part by more than 20% of the travel. |
| [tier-violation](/rules/tier-violation/) | error | v0.1.0 | A token aliases, or derives a colour from, a token its tier may not read. A composite's part aliases (`typography`, `border`) are read with the composite's tier. |
| [token-owner-violation](/rules/token-owner-violation/) | error | v0.6.0 | A consumer file reads a component token but matches none of the component's owners globs. |
| [token-unclassified](/rules/token-unclassified/) | error | v0.1.0 | A token has no tier, or is a component token that names no component. |
| [wrapper-unmapped](/rules/wrapper-unmapped/) | error | v0.6.0 | A read through a declared wrapper root maps to no token or supported native context property. |

## Building

Reported by `airframe build` and by lint when an output cannot be written.

| Rule | Default severity | Since | What it reports |
|---|---|---|---|
| [emit-axis-fixed](/rules/emit-axis-fixed/) | warn | v0.3.0 | A native platform emits a token that varies on a build-bound axis it does not fan out over, so it uses the axis's base value. On a `tokens-studio` platform, a mode set no theme can enable: the values under a combined key such as `appearance:dark+density:touch`. |
| [emit-type-unsupported](/rules/emit-type-unsupported/) | warn | v0.23.0 | A platform's format has no type for a token it would write, so it leaves the token out: a `border` on Swift, Kotlin or XAML; a `duration`, `cubicBezier`, `strokeStyle` or `transition` in `tokens-studio`, and a `border` there too with the `penpot` profile; a `shadow`, `typography`, `border`, `strokeStyle`, `cubicBezier` or `transition` in `figma`, whose variables hold single values only. XAML also reports a curve it had to change: a `cubicBezier` (or a `transition`'s curve) whose y overshoots 0..1 is written as a `KeySpline` clamped to 0..1, and a curve with a `spring` is written as its fallback curve, since WinUI has no spring easing. |

## Import findings

Reported by `airframe import css`, not by lint, so `airframe rules` does not list them.

| Rule | Default severity | Since | What it reports |
|---|---|---|---|
| [import-css-syntax](/rules/import-css-syntax/) | error | v0.2.0 | A stylesheet given to `airframe import css` is not well-formed CSS, or uses syntax the importer does not read. |
| [import-duplicate](/rules/import-duplicate/) | warn | v0.2.0 | The same custom property is declared twice for the same mode; the later declaration wins. |
| [import-fallback-dropped](/rules/import-fallback-dropped/) | warn | v0.2.0 | A `var()` alias has a fallback value, which the importer drops. |
| [import-name-invalid](/rules/import-name-invalid/) | error | v0.2.0 | A custom property's name, without the leading `--`, is not a valid token name. |
| [import-no-base](/rules/import-no-base/) | error | v0.2.0 | A custom property is set only under some mode, never on bare `:root`, so its token would have no `$value`. |
| [import-not-equivalent](/rules/import-not-equivalent/) | error | v0.2.0 | The CSS Airframe would generate from the imported tokens resolves a custom property differently from the original stylesheet in some environment. |
| [import-nothing](/rules/import-nothing/) | error | v0.2.0 | The import found nothing to import, or nothing it could check. |
| [import-too-many-environments](/rules/import-too-many-environments/) | error | v0.2.0 | The stylesheets mention so many attributes and media features that the equivalence check would compare more than 200,000 environments. |
| [import-type-conflict](/rules/import-type-conflict/) | error | v0.2.0 | One custom property holds values of different types in different modes. |
| [import-unmapped-scope](/rules/import-unmapped-scope/) | error | v0.2.0 | A rule's selector and media conditions are well-formed, but no mode key in `airframe.yaml` is spelled that way on the web. |
| [import-unsupported-at-rule](/rules/import-unsupported-at-rule/) | error | v0.2.0 | A stylesheet uses an at-rule other than `@media`, which the importer does not read. |
| [import-unsupported-media](/rules/import-unsupported-media/) | error | v0.2.0 | A rule sits inside an `@media` condition the importer does not read. |
| [import-unsupported-selector](/rules/import-unsupported-selector/) | error | v0.2.0 | A rule's selector is not `:root` with attribute conditions, so the importer cannot tell which mode it sets. |
| [import-unsupported-value](/rules/import-unsupported-value/) | error | v0.2.0 | A source value is not one the importer can turn into an Airframe token value. |

## Retired

No release reports these any more. Each keeps its page, because rule IDs are addresses.

| Rule | Default severity | Since | Retired in | What it reported |
|---|---|---|---|---|
| [emit-unsupported](/rules/emit-unsupported/) | warn | v0.1.0 | v0.5.0 | A platform emitted a format that release of Airframe did not build yet. |
