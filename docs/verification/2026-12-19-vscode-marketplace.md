# VS Code Marketplace publication verification

- **Related:** #47
- **Status:** Release tooling verified locally; publisher activation pending

The version and manifest tests failed first with no release helper. They pass
for stable and preview tags, duplicate numeric reservations, package publisher,
name, version and preview channel. `actionlint` passes on the modified release
workflow. Packaging `0.28.0-pre` and `0.28.1` produced both checked VSIX archives
with their original tag filenames, valid numeric manifest identities, preview
property only on the preview and the Airframe PNG icon included. The existing
GitHub `v0.27.0` VSIX was downloaded with its SHA-256 asset and passed checksum
and manifest validation unchanged.

A fresh frozen workspace install with lifecycle scripts disabled loaded the
pinned `@vscode/vsce` 4.1.1. Its command help confirms `--oidc`, `--packagePath`
and `--pre-release`. No dependency manifest versions or lockfiles changed.
The GitHub `vscode-marketplace` environment has a custom deployment policy
for branch `main` only. A successful tag release queues a workflow dispatch
on main without OIDC permissions. The main-only publishing job verifies the
selected release tag is on main before downloading the VSIX. Trusted Publishing is the approved
credential method; the `VSCODE_MARKETPLACE_ENABLED` variable is left unset while
the publisher account setup is paused. No Marketplace request or credential
exchange was made, and no extension was published. The issue remains open until
publisher activation, actual release dispatch and the public listing succeed.
