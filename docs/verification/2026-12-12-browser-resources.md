# Cooperative local browser resources

Part of c65llc/starboard#139.

Public web, browser, website and VS Code integration test commands acquire the
same cooperative loopback resource (127.0.0.1:43897) as Starboard. Nested commands
verify inherited ownership; independent checkouts wait without stopping another
process. Both scripts are byte-identical across all three apps and checked by
the existing shared-shell manifest. No dependency, lockfile, assertion, timeout,
capability guard, retry or test catalog changes.

The native-entry regression failed before the wrapper existed. All eight
subprocess tests pass on Node 24/macOS. At `b51c3e9`, the CI-equivalent
Go gate (`go vet`, full-tree gofmt check, `go test ./...`) and full
`make web-e2e` passed: lint/type checks, CLI/WASM/production/embed builds,
53 core + 395 app + 72 extension units, 285 browser passes and nine existing
capability skips. All three shared-shell manifests are byte-identical.
The website and native VS Code integration gates were not run locally;
current-head Codex review and all required cloud CI remain required.
Windows whole-tree cleanup and native desktop interaction are not locally
verified. Old checkouts and commands that bypass these entry points do not
cooperate. SIGKILL orphan supervision is outside this protocol.

Codex found an interrupted Make/pnpm child could exit before its descendants.
A regression reproduced the next gate entering during a grandchild's delayed
SIGTERM cleanup. The coordinator now retains the lease until the interrupted
Unix process group exits. All nine subprocess tests and 19 shared-shell hash
checks pass after this fix; the same files and hashes are applied in all apps.
The application builds/browser evidence above precedes this signal-only fix.

The subsequent Linux review reproduced a container PID 1 retaining an exited
zombie, so kill(group, 0) alone could wait forever. Linux now reads /proc state
and ignores Z/X members while retaining live descendants. Parser regressions
cover live/stopped/sleeping processes, zombies, unrelated groups and command
names containing parentheses. All ten subprocess/state tests and 21 manifest
checks pass locally; actual Linux /proc behavior awaits cloud verification.
No system command or third-party dependency is added.

Current-main integration evidence (2026-12-13): at a1dddc0 the full Go gate,
wasm-vet, web-e2e and native VS Code gate passed: 53 core + 397 app + 72 extension
units, 287 correctness + one serial performance case, nine existing capability
skips, and 43 native cases across seven suites. At a351fbc the full Go gate,
wasm-vet and workspace lint/build/unit gate passed again (53/397/72 units).
Those product/browser/native results remain qualified by their tested commits.

At e042013b9e8690548f6e749e92513e4dbdf2015e, Node 24.18.0 passed all ten
coordinator subprocess/state tests and all 21 shared-shell manifest checks.
Subsequent merge 1f018fe inherits upstream main 5129fd3; the coordinator scripts,
Make wrappers, package entry points and hash manifest are byte-identical to that
Node24-tested head. The final diff against main remains eleven harness/docs files;
upstream token-impact and typed-shadow changes are preserved. These focused
checks do not claim a fresh full product/browser/native run on the merged head.
Every current-head cloud check and a fresh exact-head Codex review are required.

The coordinator blobs match merged Starboard and Gantry main:
browser-gate.mjs 1c22d89129deb31851465865c9d9f95445b4b71f;
browser-processes.mjs dcb52589a7ad265fedfaafbc09b41c0da5b2dd7d.
Website/native desktop UI and Windows whole-tree cancellation remain outside the
local evidence above. No deadline, retry, capability guard or assertion changed.
