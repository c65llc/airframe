# State/event control delivery

1. Test-first surgical JSON member edits and duplicate detection. Wire duplicate
   refusal before serialization for all contract fields; preserve existing errors.
2. Deliver states and events in separate focused PRs.
   Typed state/event controls share the current properties draft and Preview/Save.
   Verify focus/reset/stale replies, all types, add/remove and browser round trips.
3. Extend bounded native authoring actions and prove save/reopen/inherited reset
   plus actual Corten consumption on both hosts. Keep unverified environments open.

Each layer runs relevant complete builds/gates, records limits, opens a draft PR
and requires clean current-head review and all CI before protected bottom-up merge.
