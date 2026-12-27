---
title: "extends-local"
description: "The base named under extends is read from a working tree instead of from its pinned commit: the one AIRFRAME_EXTENDS_DIR names, or, with repo: ., the app's own repository's, because the clone does not have the pinned commit."
---

# extends-local

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.16.0">Default severity: <strong>warn</strong> · since v0.16.0</p>

The base named under `extends` is read from a working tree instead of from its pinned commit: the one `AIRFRAME_EXTENDS_DIR` names, or, with `repo: .`, the app's own repository's, because the clone does not have the pinned commit.

## Why

`AIRFRAME_EXTENDS_DIR` is for developing a base and an app together: point it at a checkout of the base's repository (its root, even when `extends.path` puts the base in a folder of it, which is then read from that folder of the checkout), and the app lints and builds over the base's uncommitted changes. What that run checks is not what the pin says, so nothing it reports holds for the app as committed. Every command warns, naming the directory and the commit it replaces, so the override is never on by accident. It is a warning so local work is not blocked; `airframe lint --strict` makes it an error, so a CI run with the variable set fails. With `repo: .` the same holds when the clone lacks the pinned commit (a shallow checkout, or a pin a squash merge left behind): the working tree is the best Airframe can read, and the warning says which commit is missing. Under the override, `airframe build` also writes `"local"` as the commit in `airframe.lock.json`, which a CI run without it then reports stale.

## Fix

When the base change is ready, commit and push it in the base, run `airframe extends update` to move the pin to it, and unset `AIRFRAME_EXTENDS_DIR`. With `repo: .`, fetch the pinned commit (`fetch-depth: 0` in CI, or `git fetch origin <commit>`), or move the pin to a commit the branch has with `airframe extends update`.

## Example

```text
airframe.yaml:2: extends-local: base "reef-ui" is read from the working tree at /home/me/src/reef-ui (AIRFRAME_EXTENDS_DIR), not from the pinned commit 254d15f0123456789abcdef0123456789abcdef0 of https://github.com/dalbrecht/reef-ui.git
```
