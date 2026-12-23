# Figma MCP workflow

- **Related:** #150, #145, #148
- **Extends:** [Native Figma MCP export](2026-12-13-figma-mcp-export.md)

The existing `airframe_figma_export` returns native mode files and projection
evidence. A new read-only `airframe_figma_diff` returns the same versioned
snapshot comparison as `airframe figma diff`. The optional project-relative
`snapshot` overrides `figma.snapshot`; `platform` overrides `figma.platform`.
Native files selected within the content directory retain the same exclusions
and authored-source checks as the CLI. The tool reads only the project root,
uses an offline base source, and fences all snapshot-controlled content.

A later write layer exposes `airframe_figma_import` with explicit native input,
mapping choices, `preview: true` and a reviewed `planVersion`. It reuses the
sealed import proof and conflict-checked writer. Desktop agent writes remain
proposals for user review. The read-only server omits the import tool. Errors
from native content retain the original cause for audit while the model gets
server-authored recovery instructions.

The skills and agent instructions explain native export and drift, the verified
import path, Figma plan limits, and explicit permission for Figma-side writes.
No Figma credential is required for these offline tools.
