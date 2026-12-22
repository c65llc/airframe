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
