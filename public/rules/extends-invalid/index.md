---
title: "extends-invalid"
description: "The extends block is malformed, or the base it names cannot be used. The block itself: it is not a mapping, a key is missing or unknown, a value has the wrong type, name or commit does not match its pattern (commit is the full 40-character hash), extends.path is not a clean relative slash path, or an exempt entry names no hue-reserved or min-dimension invariant of the base or has a malformed glob. The base: its config, token or component files do not load, extends.path names a folder the base's repository does not have or one without an airframe.yaml, it extends a project of its own, or it is this project."
---

# extends-invalid

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

The `extends` block is malformed, or the base it names cannot be used. The block itself: it is not a mapping, a key is missing or unknown, a value has the wrong type, `name` or `commit` does not match its pattern (`commit` is the full 40-character hash), `extends.path` is not a clean relative slash path, or an `exempt` entry names no `hue-reserved` or `min-dimension` invariant of the base or has a malformed glob. The base: its config, token or component files do not load, `extends.path` names a folder the base's repository does not have or one without an `airframe.yaml`, it extends a project of its own, or it is this project.

## Why

Everything wrong with the `extends` block, its shape included, is reported under the `extends-` rules, so one block has one family of findings; the same shape errors anywhere else in `airframe.yaml` are [`schema-invalid`](/rules/schema-invalid/). A block of the wrong shape is refused before anything is fetched, at the key's own path and line.

An app that `extends` a base reads the base's tokens, invariants and retired treatments as a read-only layer under it. A base that does not load leaves nothing sound to build on, and linting the app over half a base would report findings the app cannot fix. So loading stops, and the finding sits on the app's `extends` line, naming the base file and line and the problem the base's own linter would report there. A base may not extend another project: one layer keeps it clear which project owns a token. And a base that is the app itself, as when `AIRFRAME_EXTENDS_DIR` names the app's own directory, is refused.

## Fix

If the block is malformed, read the message and path: they name the key and what was expected, as for `schema-invalid`; `airframe schema config` prints the schema. Pin `commit` to the full hash (`git rev-parse <ref>`), and write `path` as the folder's path from the repository's root, such as `app-design`, or leave it out for a base at the root. An `exempt` entry names a base invariant of kind `hue-reserved` or `min-dimension`.

If `extends.path` names no folder, or one with no `airframe.yaml`, at the pinned commit, correct the path (it is relative to the repository's root) or pin a commit that has the folder. If the base's files are broken at the pinned commit, fix them in the base, let its CI pass, and pin the commit that does. If the base extends another project, extend that project directly, or ask the base to stop extending. If `AIRFRAME_EXTENDS_DIR` is set, point it at the base repository's working tree, not the app's; with `extends.path` set, the base is read from that folder of it.

## Example

```text
airframe.yaml:4: extends-invalid: base "reef-ui": extends/reef-ui/design-system/tokens/semantic.tokens.json:3: invalid character ',' (json-syntax)
airframe.yaml:5: extends-invalid: '254d15f' does not match pattern '^[0-9a-f]{40}$' (extends.commit)
```
