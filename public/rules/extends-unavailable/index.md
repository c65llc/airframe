---
title: "extends-unavailable"
description: "The base named under extends could not be had at its pinned commit: git is missing, the fetch failed, the repository has no such commit, or the commit is not cached and fetching is off."
---

# extends-unavailable

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

The base named under `extends` could not be had at its pinned commit: git is missing, the fetch failed, the repository has no such commit, or the commit is not cached and fetching is off.

## Why

An app that `extends` a base is only meaningful over that exact base: its tokens, invariants and retired treatments at the pinned `commit`. Airframe keeps fetched bases in a bare cache (`$AIRFRAME_CACHE`, or the user cache directory) and reads the pin from there, offline, once it has it. When the commit is not there and cannot be fetched, there is nothing sound to load, so loading stops, as it does for `config-missing`. The finding sits on the app's `extends` line and names the repository, the commit, the cache path and the cause.

Airframe fetches the commit by its SHA, and when the server refuses that, every branch. Tags are not fetched, so a commit reachable only from a tag is not found that way. `AIRFRAME_OFFLINE=1` refuses fetching altogether: a commit not already cached is then this finding instead of a network call. The Claude Code hook (`airframe hook claude-code`), which runs on every edit, never fetches either: until the base is cached, it reports this finding after each edit to a project file, with the `airframe extends fetch` that fixes it. A fetch or ref lookup that takes more than two minutes is stopped and reported as timed out. A `repo` given as a relative path is the project root's, not the working directory's. With `extends.path` set, the whole repository is fetched and the message names the path too; a commit that is had but lacks that folder is `extends-invalid`, not this.

## Fix

Install git if it is missing. Check that `repo` is right and that this machine (or CI) can read it: a private base uses whatever credentials git already has. Check that `commit` is a full SHA the repository has on a branch; if it is only on a tag, push a branch that contains it, or pin a commit that is on one. To work offline, run `airframe extends fetch` while online to fill the cache first. If `AIRFRAME_EXTENDS_DIR` is set, point it at a directory that exists.

## Example

```text
airframe.yaml:2: extends-unavailable: base "reef-ui" (https://github.com/dalbrecht/reef-ui.git at commit 254d15f0123456789abcdef0123456789abcdef0) is unavailable: AIRFRAME_OFFLINE=1 forbids fetching, and the commit is not in the cache (cache /home/ci/.cache/airframe/extends/https-github.com-dalbrecht-reef-ui.git-1a2b3c4d5e6f.git)
```
