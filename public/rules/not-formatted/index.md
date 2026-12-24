---
title: "not-formatted"
description: "A token, config, invariants or component file differs from what airframe fmt would write."
---

# not-formatted

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.1.0">Default severity: <strong>error</strong> · since v0.1.0</p>

A token, config, invariants or component file differs from what `airframe fmt` would write.

## Why

One canonical layout keeps diffs about meaning, not whitespace or key order, which matters when reviewers read token changes. CRLF-only differences do not count.

## Fix

Run `airframe fmt` and commit the result.

## Example

```sh
$ airframe fmt
$ airframe fmt --check   # exits 0
```
