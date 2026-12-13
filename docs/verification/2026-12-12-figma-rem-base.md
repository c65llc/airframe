# Figma remBase validation

Part of #144; fixes #223. Native Figma projection requires a finite positive remBase. The emitter previously ignored structured options and accepted NaN/infinity until JSON serialization failed. It now rejects present non-scalar, nonnumeric, nonpositive and nonfinite values at platforms.<name>.options.remBase with a corrective action.

Regression tests were run failing before implementation. Public emitter tests cover objects, lists, null, booleans, NaN/infinities, malformed strings, zero and negative numbers. The YAML loader already rejects these malformed option shapes; these new tests exercise the public emitter directly, which also serves programmatic callers. Finite positive numeric/string values remain accepted, and existing golden/default and custom-remBase tests remain unchanged.

No native UI re-test is required for rejected configuration; no native file is produced. This does not validate other platform options or complete #144's final audit. No dependencies, generated files, lockfiles or CI configuration changed.

Full local validation and tested commit are recorded in the PR evidence table.
