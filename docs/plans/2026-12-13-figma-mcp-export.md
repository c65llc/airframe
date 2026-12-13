# Read-only Figma agent export plan

1. Add failing wire/agent tests proving native output, skip warnings, fencing,
   audit, platform selection/filter isolation and unchanged project files.
2. Add a thin read tool over the existing emitter that selects one platform
   without discarding the original platform metadata context. No new dependencies or generated fixtures.
3. Run focused races, complete Go gate and current-head automated review before
   merge. Record native Figma verification as not covered by this adapter test.
