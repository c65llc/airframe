# Identity lock plan implementation

1. Write failures for safe creation/update/no-op, immutable input, preservation of foreign/style/unknown numeric data, conflicts and bounds.
2. Read with the strict identity decoder, preserve generic JSON numbers, apply sorted observed updates and validate the final complete index.
3. Bound compact and indented output before formatting; verify escaped-string/depth/expansion cases. Run scoped race/coverage and full local gates before review. Native file-ownership/key-learning composition follows separately.
