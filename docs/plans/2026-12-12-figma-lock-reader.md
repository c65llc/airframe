# Figma identity read implementation

1. Write failing tests for identical local IDs in different files, published library aliases, missing versus empty input, malformed/duplicate/conflicting identifiers and bounds.
2. Decode strictly with original parser causes; return only the selected file's local IDs plus explicitly encoded publish-key aliases. Add actionable lock-specific error guidance.
3. Verify no input mutation, unknown metadata tolerance and independent native identity shapes. Run scoped race/coverage and full gates before review. Lock serialization and native mapping composition follow separately.
