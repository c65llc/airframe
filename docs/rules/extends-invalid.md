---
severity: error
since: v0.16.0
---

# extends-invalid

The base named under `extends` cannot be used: its config or token files do not load, it extends a project of its own, or it is this project.

## Why

An app that `extends` a base reads the base's tokens, invariants and retired treatments as a read-only layer under it. A base that does not load leaves nothing sound to build on, and linting the app over half a base would report findings the app cannot fix. So loading stops, and the finding sits on the app's `extends` line, naming the base file and line and the problem the base's own linter would report there. A base may not extend another project: one layer keeps it clear which project owns a token. And a base that is the app itself, as when `AIRFRAME_EXTENDS_DIR` names the app's own directory, is refused.

## Fix

If the base's files are broken at the pinned commit, fix them in the base, let its CI pass, and pin the commit that does. If the base extends another project, extend that project directly, or ask the base to stop extending. If `AIRFRAME_EXTENDS_DIR` is set, point it at the base's working tree, not the app's.

## Example

```text
airframe.yaml:4: extends-invalid: base "reef-ui": extends/reef-ui/design-system/tokens/semantic.tokens.json:3: invalid character ',' (json-syntax)
```
