# Native Figma import

- **Status:** Reader slice of #145; token writing is not available yet.
- **Date:** 2026-12-12.
- **Related:** #142, #145, [mapping spec](2026-12-12-figma.md), exporter PR #185.

## Contract

The native route consumes unzipped DTCG mode files. A collection is the
folder containing its mode files; a mode is the root extension
`com.figma.modeName`. Inputs are project-relative files or folders. The
reader returns ordered source records and never writes or calls Figma.
An explicit mapping will be required by the planner when a collection or
mode cannot map uniquely onto configured axes; the reader invents none.

Nested groups form the variable's slash path. The reader retains the raw
DTCG value and type, description, local variable ID, alias identity,
scopes, code syntax and hidden-from-publishing flag. Types inherited from
groups are supported, including group-root variables and variables that
share a path prefix with a child group. Cross-collection aliasData takes precedence over a
resolved fallback literal; a same-collection DTCG alias uses the current
collection and converts dots to slash separators. Value/type conversion,
tier assignment and alias graph validation belong to the next slice.
Unknown scalar types stay visible for that slice to report.

Invalid JSON, duplicate object keys, malformed metadata, missing types,
missing mode names, repeated collection/mode pairs and ambiguous variable
paths are errors. Errors name the source file and variable when known,
preserve their parser/I/O cause, and give a next step. Input traversal
rejects symlinks, including a symlink in an explicit input's parent path.
Read only regular JSON files; ignore non-JSON notes such as IMPORT.md.

The reader bounds files at 16 MiB, the whole import at 64 MiB, and source
files at 1,024. Group depth is limited to 64 and total variable/mode
records to 100,000. Exceeding a bound fails the read without partial output.
These limits apply to actual bytes read, not just file stat sizes.

## Later slices

The planner matches lock IDs, WEB syntax, then names. It uses the existing
token type/unit when Figma has exported a dimension as a unitless number.
It preserves authored colours within the mapping spec's gamut tolerance,
assigns explicit or reported inferred tiers, and prepares canonical token
files plus figma.lock.json. The proof checker loads that proposed project
in memory and compares every imported value and alias in every context.
No writes are offered if mapping or proof fails.

The CLI will follow `import css` confinement, dry-run and force behavior.
App and MCP operations will use the existing preview/version/conflict
flow. Plugin and REST payload adapters follow their producers' contracts;
they are not guessed by this native reader. ZIP input is outside this
slice: unzip each native collection into its named folder first.

## Acceptance for the reader

Read all eight app-design mode files as 224 records in five collections;
read an independently authored native export with IDs and aliases;
preserve aliasData over a differing literal; reject malformed input,
ambiguous identity and unsafe or oversized filesystem inputs. Tests and
remaining manual limits are recorded with the reader PR.
