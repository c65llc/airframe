---
title: "import-unsupported-value"
description: "A source value is not one the importer can turn into an Airframe token value."
---

# import-unsupported-value

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.2.0">Default severity: <strong>error</strong> · since v0.2.0</p>

A source value is not one the importer can turn into an Airframe token value.

## Why

A token's value must be something every platform can spell: a colour, a `px` or `rem` dimension, a number, an `ms` or `s` duration, a `cubic-bezier()`, a font family or weight, a shadow, or a `var()` alias. `calc()`, `clamp()`, other units, keywords and `!important` have no token equivalent. So does a `var()` to a property the imported CSS never declares, since the alias would dangle.

## Fix

Replace the value with a literal, or alias a token that holds it. Write a computed value out (`calc(2px * 2)` is `4px`). A bare word list is a font family only when the property name ends in `-font`, `-family` or `font-family`. Drop `!important`: Airframe never emits it. Import the file that declares an aliased property along with this one.

## Example

```css
:root {
  --gap: calc(2px * 2);
}
/* theme.css:2: error import-unsupported-value: --gap: unsupported value "calc(2px * 2)" */
```

For `import tokens-studio`, this finding also names unsupported token types,
extra composite properties, unresolved arithmetic or color modifiers, and
incompatible theme mappings. Review the named source token, export a supported
value or adjust its mapping, then retry with `--dry-run`. No files are written
when import validation fails. Malformed JSON is reported as `json-syntax`.
