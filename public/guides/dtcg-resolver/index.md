---
title: "DTCG Resolver Module"
---

# DTCG Resolver Module

Use the [2025.10 Resolver Module](https://www.designtokens.org/TR/2025.10/resolver/)
for interoperable token sets and mode selection.

```yaml
platforms:
  design:
    emit: resolver
    out: design-system/export/design.resolver.json
```

Run `airframe build --platform design`. The default document path is
`<content>/generated/resolver/<platform>.resolver.json`. Its named sibling
`<name>.sets/` contains referenced DTCG token files. Commit the document
and its referenced files together. Use `airframe build --check` to detect
changes to either.

Each loaded multi-value axis is a modifier with its configured default;
single-value axes are fixed sets. Primitives, semantic and widget tokens
appear before overrides. References to included tokens retain their source
paths. Calculations and references to excluded tokens are emitted as resolved
values in all affected contexts. Airframe token ownership is stored in a
vendor extension.

If combined mode overrides exist, the resolver includes a final
`airframe-combined` modifier (when more than one complete input is possible).
Select its canonical value by joining the independently selected
`axis:value` pairs in alphabetic axis order with `+`, for example
`appearance:dark+density:touch`. DTCG consumers must select this matching
value explicitly. With only one possible input, the combined sets appear
directly in the resolution order.

Airframe validates the document against the published schema and compares
resolved values for every valid input with its own token graph in tests.

## Import resolver documents

Place the exported resolver and its referenced set files under the target
project root. Preview the proposed source before writing it.

```sh
airframe import resolver export/design.resolver.json --dry-run
airframe import resolver export/design.resolver.json
```

In a new directory, the import creates an Airframe configuration with a
neutral JSON output. In an existing standalone project, the mode axes, values
and defaults must match the resolver. Without a modifier default, import uses
the first context in alphabetical order. The command lists inferred tiers
when a token lacks Airframe ownership metadata.

Inline token documents, local JSON files and internal set references are
merged in the declared order. Each complete mode selection is independently
resolved and compared with the proposed source before any write. Aliases and
Airframe's tier, component and widget ownership are retained where expressed
in the resolver. Remote references, symlinks, group inheritance, unsupported
token values, and inconsistent token inventories or combined selections are
reported as errors. Review any existing import file with
`--force --dry-run` before replacing the listed files with `--force`.
