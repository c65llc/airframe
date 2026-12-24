---
title: "extends-unsupported"
description: "The project's airframe.yaml has an extends block, this build of Airframe cannot fetch a base, and the app has no vendored copy of it."
---

# extends-unsupported

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.16.0">Default severity: <strong>error</strong> · since v0.16.0</p>

The project's `airframe.yaml` has an `extends` block, this build of Airframe cannot fetch a base, and the app has no vendored copy of it.

## Why

A base is fetched with git and read from a git cache. The WebAssembly core, which runs Airframe in the web app, the desktop app and the VS Code extension, links no git, so it reads the base from the app's vendored copy in `.airframe/base/<name>/` instead, checked against `airframe.lock.json` ([`extends-vendor-stale`](/rules/extends-vendor-stale/)). With no copy there, it cannot read the base an app builds on. Linting or building the app without its base would report every alias to a base token as unresolved and every base invariant as unchecked, so loading stops instead.

## Fix

Run `airframe extends vendor` with the `airframe` command-line tool, which fetches the base and writes the copy and the lock, and commit `.airframe/base/<name>/` and `airframe.lock.json`. Or run the CLI itself over the project.

## Example

```text
airframe.yaml:2: extends-unsupported: base "reef-ui" has no vendored copy in .airframe/base/reef-ui/, and this build of Airframe has no git to fetch it; run airframe extends vendor with the airframe CLI and commit .airframe/base/reef-ui/ and airframe.lock.json
```
