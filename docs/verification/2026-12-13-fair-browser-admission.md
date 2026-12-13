# Fair admission integration verification

- **Related:** c65llc/starboard#171; #256
- **Status:** Focused controls pass; full gates and platform CI pending

The owning foundation now preserves live registrations after ECONNRESET during
observation and reports the original cause. A deterministic regression first
failed, then passed; the older-waiter FIFO assertion and timeout remain unchanged.
The earlier Starboard integration run's 22 passes and one reset failure are
retained separately. The corrected shared integration has 24 process controls
and four CI governance checks, with a 95% line floor on the actual queue module.

The user explicitly approved the process check in existing macOS/Linux/Windows
jobs and matching local Make targets; no runner jobs are added. No dependencies,
locks, test retries, deadlines, capability guards or baselines are changed.
Shared coordinator sources and manifest entries match the sibling integrations.

Fresh full production/browser/native gates, current-head CI, Windows behavior and
a clean automated review remain pending. Mixed legacy gates remain exclusive;
only updated registrations participate in ordered admission.
