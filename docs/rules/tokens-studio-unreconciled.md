---
severity: error
since: v0.28.0
---

# tokens-studio-unreconciled

Tokens Studio contains a designer change since its last accepted build.

## Why

The generated folder or single file may be edited by the designer between
builds. Its version-one lock receipt records the last generated file, token and
metadata hashes. Comparing that receipt, the current source projection and the
working export distinguishes a designer edit from a source-only rebuild. A
normal build refuses to replace an unreconciled designer change.

## Fix

Run `airframe reconcile tokens-studio --dry-run` to review the named changes.
Where a token changed in both the source and the designer export, resolve the
conflict before applying it. If the designer change was unintended, restore
the output from the last accepted commit and rebuild. A missing or unreadable
receipt must be investigated before accepting new designer changes.

## Example

A `gap` token was emitted as `4px`, then the designer changed it to `8px` in
the `primitive` set. If the source is still `4px`, lint names the designer
change. If the source independently moved to `6px`, lint names the conflict.

```json
{"primitive":{"gap":{"$type":"dimension","$value":"8px"}}}
```
