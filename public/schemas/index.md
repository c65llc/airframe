---
title: "JSON Schemas"
description: "The JSON Schemas Airframe validates its documents and reports against, published byte for byte as the binary embeds them."
---

# JSON Schemas

Airframe embeds a JSON Schema for each document it reads and each JSON report it writes. Each is published here at `/schema/v1/<name>.json`, byte for byte the file the binary embeds, and `airframe schema <name>` prints the same bytes offline.

| Schema | Describes | Offline |
|---|---|---|
| [`component`](/schema/v1/component.json) | components/<id>.yaml | `airframe schema component` |
| [`config`](/schema/v1/config.json) | airframe.yaml | `airframe schema config` |
| [`diff`](/schema/v1/diff.json) | airframe diff --format json | `airframe schema diff` |
| [`extends-diff`](/schema/v1/extends-diff.json) | airframe extends diff --format json | `airframe schema extends-diff` |
| [`find`](/schema/v1/find.json) | airframe find --json | `airframe schema find` |
| [`invariants`](/schema/v1/invariants.json) | invariants.yaml | `airframe schema invariants` |
| [`lock`](/schema/v1/lock.json) | airframe.lock.json | `airframe schema lock` |
| [`retired`](/schema/v1/retired.json) | retired.yaml | `airframe schema retired` |
| [`tokens`](/schema/v1/tokens.json) | *.tokens.json | `airframe schema tokens` |
| [`usages`](/schema/v1/usages.json) | airframe usages --json | `airframe schema usages` |
