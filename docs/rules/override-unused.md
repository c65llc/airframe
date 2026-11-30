---
severity: warn
since: v0.16.0
---

# override-unused

An `extends.overrides` entry names an overridable base token that no app token file restates.

## Why

The overrides list is the record of what the app changes about its base. An entry the app never acts on says the app changes a token when it uses the base's value unchanged, so a reader auditing the app is misled. It is usually left behind after the app's restatement was deleted, or written before it. It is a warning, since nothing renders differently.

## Fix

Delete the entry, or add the override it declares: a declaration of the token in an app token file (or a mode file), with only `$value`, `modes` and `density`.

## Example

```yaml
# airframe.yaml
extends:
  name: reef-ui
  overrides:
    - token: page-inset         # override-unused: no app file sets page-inset
      reason: The narrow layout needs a smaller inset.
```
