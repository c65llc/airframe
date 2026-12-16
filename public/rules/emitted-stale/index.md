---
title: "emitted-stale"
description: "A generated output differs from what airframe build would write, or is missing. A colorset in a catalog folder airframe wrote (its Contents.json says \"author\": \"airframe\") that no token makes any more, after a rename or removal, is stale too. So is airframe.lock.json, the lock of a project that extends a base, when its pin moved without a rebuild, or when the project no longer extends a base at all."
---

# emitted-stale

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A generated output differs from what `airframe build` would write, or is missing. A colorset in a catalog folder airframe wrote (its `Contents.json` says `"author": "airframe"`) that no token makes any more, after a rename or removal, is stale too. So is `airframe.lock.json`, the lock of a project that extends a base, when its pin moved without a rebuild, or when the project no longer extends a base at all.

## Why

Emitted files are committed so consumers need no build step, and so they can drift from the source. CI fails on drift; a build that fails is reported, never read as clean.

## Fix

Run `airframe build` and commit the result. Never edit a generated file by hand: the next build overwrites it. `airframe build` also removes a stale colorset folder, unless it holds files airframe did not write: it keeps that one whole and warns, and you delete it by hand. It removes a lock left behind once `extends` is dropped in the same way, keeping and warning about a file there that is not airframe's lock.

## Example

```sh
$ airframe build
$ git add design-system/generated
$ airframe build --check   # exits 0
```
