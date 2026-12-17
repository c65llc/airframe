# Focused project config lifecycle watchers

Related: #345. Preserve broad workspace discovery, but own one native directory watcher for
airframe.yaml per registered local project. Config deletion must remove the
session, dispose its watcher, clear the panel and revoke held writes even when
recursive workspace events are excluded. Repeated refreshes reuse watchers;
removed/disposed projects release callbacks and handles. Late events create no
new sessions. Monitoring failures remain isolated and retain their original cause.

The original intermittent native failure was not traced at event time. This fix
addresses the demonstrated dependency on broad recursive delivery, not a claim
about why that one notification was missed. The pinned SDK also discarded focused-watcher deletes as “not included” in a
real trace. Verify native events while the broad SDK watcher is silent and the actual unchanged native deletion/assertion path
under a startup watcherExclude for the owned gone fixture. No polling, private
API, deadline relaxation or runner changes.
