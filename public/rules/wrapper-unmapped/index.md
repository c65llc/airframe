---
title: "wrapper-unmapped"
description: "A read through a declared wrapper root maps to no token or supported native context property."
---

# wrapper-unmapped

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.6.0">Default severity: <strong>error</strong> · since v0.6.0</p>

A read through a declared wrapper root maps to no token or supported native context property.

## Why

A hand-written wrapper (`AppTheme.spacing.small`, `theme.space.large`) hides which token a read stands for. Airframe checks those reads only because `platforms.<p>.wrappers` declares the mapping: reads are always declared, never inferred. A member the wrapper's `map` and `patterns` do not cover, a mapping to a name that is not a token, or a `generated: true` member the platform does not generate would otherwise be a read no rule can check. A `map` entry whose token does not exist is reported at `airframe.yaml` (`platforms.<p>.wrappers.<i>.map.<member>`) whether or not anything reads it; a pattern's token depends on its captures, so it is checked when read.

A `generated: true` Swift or Kotlin wrapper can read a stored context property
that the platform actually emits, such as `tokens.density` or Kotlin's
`tokens.colors`, when constructing another context. These complete context reads
are metadata; token members must still be read directly from the generated
wrapper. A misspelled property, a nested type, or member selection on context
metadata remains a finding.

## Fix

Add the member to the wrapper's `map`, or a pattern that covers it; correct a mapping whose token was renamed; or read the token directly. For generated native wrappers, use a complete context property when reconstructing a context and the generated token member when reading a token.

## Example

```yaml
wrappers:
  - root: AppTheme.spacing
    map: { small: space-2 }
    patterns: [ { match: '^space(\d+)$', token: 'space-{1}' } ]
```

```swift
AppTheme.spacing.large   // wrapper-unmapped: no map entry, no pattern matches
```
