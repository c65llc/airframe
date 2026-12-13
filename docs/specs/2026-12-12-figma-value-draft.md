# Native Figma value draft API

- **Status:** Application boundary for #145 after PR226.
- **Date:** 2026-12-12.
- **Related:** #145, #150; integration batch edit ADR.

Connect the bounded native reader, canonical mapping, type/unit normalization, real exporter projection and contextual authored-value planner. Partition relevant canonical cells before preservation comparison, retaining each existing context’s unit and independently preserving unchanged expressions within a broad native mode. Return deterministic source-editor requests and per-record mapping evidence without writing. Expose only the mapping/type choices the pipeline already supports. Identity inputs belong to one explicitly selected Figma file, never a merged index of several files.

Existing tokens stay at their source location. New tokens use flat canonical names in <content>/tokens/figma.tokens.json, matching the CSS importer. This represents a native variable and a group of the same name without a token/group collision; existing source nesting is preserved by the editor. New requests include their type, inferred/selected tier and base value. Encode derived guards with DerivedDTCG rather than flattening or dropping their arithmetic; aliases stay aliases. At most4096 edited tokens may enter the batch editor. Errors return no partial draft and preserve their source/cause.

This API plans values and essential new-token declarations. Metadata reconciliation, file-scoped lock persistence, final source placement validation, independent edited-project equivalence proof and write conflict control must compose before a CLI/app/MCP import can offer writes. No import command or write tool is exposed by this slice. Unchanged imported metadata remains available in private records for the next stages.
