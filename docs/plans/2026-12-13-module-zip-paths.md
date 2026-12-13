# Module-safe fixture delivery

1. Reproduce the current committed fixture paths failing real Go ZIP validation.
2. Rename storage paths without changing file bytes; map the known fixture
   collection directory in both golden reads and update writes.
3. Verify the module regression and unchanged Figma golden/mapping assertions.
4. Run complete Go/WASM/design checks and current-head CI/review, publish a draft
   fix PR, then merge normally. Prepare the exact fixed release for approval.

Use the standard library and existing Go executable rather than adding x/mod
as a dependency or maintaining a hand-written approximation of ZIP filename
rules. This also avoids a network-dependent test of a published version.
