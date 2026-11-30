---
severity: error
since: v0.16.0
---

# extends-unsupported

The project's `airframe.yaml` has an `extends` block, and this build of Airframe cannot fetch a base.

## Why

A base is fetched with git and read from a git cache. The WebAssembly core, which runs Airframe in the browser and in the editor extension, links no git, so it cannot read the base an app builds on. Linting or building the app without its base would report every alias to a base token as unresolved and every base invariant as unchecked, so loading stops instead.

## Fix

Run the `airframe` command-line tool, which fetches the base, over this project.

## Example

```text
airframe.yaml:2: extends-unsupported: extends needs git, which this build of Airframe does not have; run the airframe CLI
```
