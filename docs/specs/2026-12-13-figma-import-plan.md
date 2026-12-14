# Native import proposal composition

Part of #145. Expose a shared read-only proposal to CLI, app/WASM and agent adapters. Load the canonical project, select its Figma projection policy (or a transient default when none is configured), map native values, apply a provisional source batch, plan metadata, apply the combined batch to the original sources, and check the final project against both sealed proofs. Build and lint the final proposal, including no-op imports. Reject errors without a partial proposal. Preserve the input filesystem and return mapping evidence, metadata findings, generated outputs and lint.

This layer has no identity-lock persistence, write authorization or conflict guard. Native identities supplied in mapping options belong to one selected file; a subsequent lock adapter must establish ownership. An explicit platform must exist and emit Figma. When several configured Figma platforms exist, require an explicit choice. No dependency changes.

Portable output protection: actual failing consumer regressions reproduced generated paths `DS/TOKENS/MAIN.TOKENS.JSON` and `AIRFRAME.YAML` aliasing unchanged source/configuration files. The shared planner compares proposed output paths against every original source with portable case folding before returning a proposal, refusing collisions with a named path and recovery action. Source files remain unchanged. Corrective full gates and propagation to the import adapters remain required.

Portable source/output collision comparisons include Unicode canonical normalization and case variants (#271); diagnostics retain original path spellings.

Protect proposed canonical source paths as well as existing paths before accepting generated outputs (PR #241 automated review); retain failing-first new-source alias coverage.
