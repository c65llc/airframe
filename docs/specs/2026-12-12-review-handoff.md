# Token review handoff

- **Status:** Implemented (draft PR stack)
- **Date:** 2026-12-12
- **Related:** #201

Diff offers a Review section once it has comparison evidence. Download review
notes exports counts, comparison provenance, resolved changes and a freshly
computed lint snapshot for the current open project. The notes distinguish that
snapshot from checks against the compared revisions. Missing/error values remain
visible; renamed tokens remain suggestions. Exporting notes sends no network request.

On desktop with a local coding agent selected, Prepare PR request opens an
unsent agent draft. Existing unsent text is preserved. The request asks the agent
to inspect actual Git changes, identify relevant files, run project gates and
prepare a concrete branch/PR proposal before publication approval. It does not
itself create commits, branches or PRs. API-only agents receive no Git action.

## Design pass

Below the comparison summary, a Review section has Download review notes and,
when supported, Prepare PR request. A short note explains that the latter adds
an unsent request. Both controls report preparing/error state, stay keyboard
accessible and disable during a comparison. The existing Agent panel provides
editing, Send and permission controls; no new modal is needed.

## State and data boundaries

Evidence preparation captures host and files, rejects a stale completion, and
cannot overwrite a newer request. Host changes clear queued requests and unsent
agent text. Source comparison/report strings are JSON-encoded inside an
untrusted-data fence, with angle brackets escaped so data cannot close it.
No external publication occurs from these controls.

Acceptance includes deterministic notes, full evidence/provenance, safe agent
data framing, project-bound queue behavior, preserved drafts, browser downloads,
axe and CSP checks. A real signed-in local agent and GitHub publication require
manual verification and must not be reported as tested by stand-ins.
