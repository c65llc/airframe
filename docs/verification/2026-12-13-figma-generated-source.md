# Generated native mode source discovery

Fixes #238; part of #144. Tests first reproduced all four build→reload duplicate-token failures (default/custom outputs, content subfolder/root), an authored source overwrite, and inherited native files changing a base's token set and digest. All now pass with full affected-package race tests.

Figma output path and both classification helpers have100% statement coverage. Public build/reload/lint tests verify the actual native emitter; boundary tests retain malformed JSON, wrong metadata shapes, canonical facts, unconfigured exports and output prefix lookalikes. An output folder containing only generated modes still produces no-tokens. The base excludes generated outputs from source maps and digests. Authored source paths remain visible and block colliding Figma output.

Legacy whole-package statement coverage is project78.7%, emit88.1%, config96.5%; this does not claim a repository-wide95% floor. No dependencies, lock files, CI configuration or generated fixtures changed. Full gate results and tested SHA belong in the PR evidence table. Native Figma UI reimport and OS-specific permission failures are not verified by this source-discovery fix.
