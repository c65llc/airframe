# Figma identity lock reader

Part of #145. Public tests failed on the missing reader before implementation. Identical local IDs in app/library files remain separate; only the selected file's IDs enter the result. Known published keys use the native VariableID:<key>/-1:-1 alias spelling, including library targets. Collisions across either namespace fail without a partial index. Shared publish keys for the same canonical token remain valid.

Tests distinguish absent from corrupt empty input, preserve parser causes, reject duplicate JSON keys, bad versions/shapes/names/IDs/keys and conflicting claims, and enforce16MiB/1024-file/100000-variable/1024-byte-ID bounds. Unknown fields, styles and collection data are ignored without mutation. Lock failures use identity-specific next steps; native reader errors retain their existing guidance. Scoped race tests pass in11.470s with100% coverage of both new identity functions and96.3% whole importer coverage in this independent reader branch.

This does not write locks, infer missing IDs/keys, authenticate remote identity, validate canonical target existence or complete native CLI/app/MCP integration. The mapper still checks stale target names. Full gate and tested SHA belong in the PR evidence table. No dependencies, generated files, lockfiles or CI configuration changed.
