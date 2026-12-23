# Native read-only base selection

Part of c65llc/corten#178; follows the optional BaseReader contract.

The native adapter selects cached Git trees, explicit local directories and the
existing repo-dot working-tree fallback. It forces offline selection, retaining
actual provider mode, diagnostics, the selected root and returned error objects.
The ordinary Base interface uses the same selector and preserves its legacy
fetching and diagnostic behavior. No dependency, lock, runner or workflow changes.

Six consumer tests exercise cached pin bytes rather than current working-tree
bytes; missing-cache refusal without creating the cache; offline and Git-denial
causes; local path errors; repo-dot pins and explicit fallback; nested settings
mutation; provider-mode changes; a different cache holding the same pin; and
same-path directory replacement and exact restoration. The implementation was
preceded by failing consumers reporting the missing BaseReader implementation.
Existing native and project suites passed after the implementation. The last
cache/mode controls also passed separately; final committed-source validation
is recorded in the retained local evidence before publishing.

Revalidation checks selection, settings and directory identity. It does not
certify source bytes, Git binary contents, Git objects/configuration, complete
observations, or an atomic filesystem snapshot. Some existing gitfs failures
are already converted to text or RefError internally; this adapter preserves
what it receives and does not recover causes discarded below that boundary.

Not verified here: the complete local Go/native compiler lane, cross-platform
CI, browser/native hosts, public opt-in show provenance, bounded observation
tracking, native-consumer discovery or Corten generation/native adoption. Those
remain required; this adapter alone is not complete source authority. Existing
required CI and clean current-head automated review remain mandatory for merge.
