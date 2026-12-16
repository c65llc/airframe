---
title: "extends-vendor-stale"
description: "The app's vendored copy of its base, in .airframe/base/<name>/, is not the base at the pin airframe.yaml names."
---

# extends-vendor-stale

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.21.0">Default severity: <strong>error</strong> · since v0.21.0</p>

The app's vendored copy of its base, in `.airframe/base/<name>/`, is not the base at the pin `airframe.yaml` names.

## Why

The web, desktop and VS Code apps run Airframe as WebAssembly, which has no git, so they cannot fetch a base. `airframe extends vendor` writes the base's files, as the CLI reads them at the pinned commit, into `.airframe/base/<name>/` in the app, and records their digest in `airframe.lock.json`. The apps read the base from that copy. A copy that drifted from the pin would show and check the app against a base it does not build on, so it is checked everywhere the base is loaded:

- The CLI reads the base from git and compares the copy, when the app has one, with the files it read at the pin.
- The apps compare the copy with `airframe.lock.json`: the lock must name the same base, repository, commit and path as `airframe.yaml`, and record the copy's digest. A copy with no lock, or a lock with no digest, cannot be checked, and is reported too.

The digest is the SHA-256 of `sha256sum`'s lines for the copy's files, sorted by path, with CRLF line endings counted as LF. Every file in the folder counts, so an edited, added or removed file is found. The project still loads from the copy, so the apps show it and this finding beside it. A copy read at another commit (`extends diff`, `extends update`) or a base read from a working tree (`extends-local`) is not compared.

## Fix

Run `airframe extends vendor` with the CLI and commit `.airframe/base/<name>/` and `airframe.lock.json`. Never edit the copy by hand: change the base in its repository and move the pin with `airframe extends update`, which refreshes a vendored copy as it moves.

## Example

```text
airframe.yaml:9: extends-vendor-stale: base "app-design" (path app-design): the vendored copy in .airframe/base/app-design/ (sha256:3f…) is not the base at the pin airframe.lock.json records (sha256:9a…): a file there was edited, added or removed; run airframe extends vendor and commit .airframe/base/app-design/ and airframe.lock.json
```
