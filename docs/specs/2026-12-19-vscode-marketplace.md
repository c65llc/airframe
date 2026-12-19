# Marketplace publishing

- **Related:** #47

Publish Airframe's existing VS Code extension, `c65llc.airframe-vscode`, through
Visual Studio Marketplace Trusted Publishing. Microsoft is retiring global
personal access tokens on 2027-01-27. GitHub's short-lived OIDC credential is
scoped to the release workflow and a dedicated `vscode-marketplace` environment.
The environment allows only the protected main branch and carries no personal
access token or other long-lived publishing secret. A successful tag release
dispatches publication on main. The publication verifies the selected tag is
an ancestor of the checked-out protected main commit. The repository variable
`VSCODE_MARKETPLACE_ENABLED` is set to `true` when the publisher has configured its
policy; until then GitHub release creation continues and the Marketplace job is skipped.

The GitHub release remains the source of the exact VSIX. Publish only after the
release is public, download the two attached extension assets from that release,
verify the exact checksum and manifest, and pass that unchanged archive to the
pinned release tool. The isolated publishing job has read access to GitHub
contents and the OIDC token entitlement; it installs locked tooling without
lifecycle scripts and does not build or repackage the extension.

Marketplace accepts numeric `major.minor.patch` extension versions and requires
separate numbers for stable and preview releases. A `vX.Y.Z-pre` tag packages a
preview extension with manifest version `X.Y.Z`, while its asset name retains the
full tag. A stable release must use a different numeric tag, even following a
preview. Release validation rejects a numeric version already reserved by
another release tag. This policy preserves the numeric identity without
renumbering existing stable versions. A protected-main workflow dispatch can
publish or retry an already released VSIX without recreating a GitHub release.
