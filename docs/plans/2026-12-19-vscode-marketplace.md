# Marketplace delivery plan

- **Related:** #47
- **Spec:** [Marketplace publishing](../specs/2026-12-19-vscode-marketplace.md)

1. Write failing-first tests for numeric/preview version mapping, distinct tag
   reservation and manifest verification. Package stable and preview VSIX assets
   and check their identity, channel and checksum.
2. Add the isolated OIDC publish job to the release workflow and a main-only
   dispatch for existing releases. Have the successful tag release queue the same
   main-only dispatch. Validate workflow syntax, package inspection,
   and the locked publishing tool. Add Marketplace metadata and installation
   documentation.
3. Configure the dedicated GitHub environment and Trusted Publishing policy for
   c65llc/airframe and enable the publishing variable, merge through protected CI, dispatch the verified latest
   stable VSIX, and verify the public Marketplace listing and version. Close #47
   only after the publication succeeds.
