# Owned read-only project/report load

Part of c65llc/corten#178; follows read-only provider selection and the bounded
observer. ReadWith loads one observed app, selects bases through BaseReader
without legacy fetch behavior, runs the report consumer, validates provider
settings, seals every scope, and closes owned providers. The app is borrowed.
An error returns no input set, including a close failure after a successful
report. Original read, provider, consumer, validation and close causes survive.

Eleven consumers were added, with initial failing-first probes reporting the
missing ReadWith API. They cover provider lifetime through sealing, late report
reads and optional absence, independent base identity, nil/typed-nil/unsupported
providers, invalid identity, missing validation callbacks, original diagnostic
objects, app/base/directory/settings mutation, vendored aliases, nil consumers,
original app read failures and a real native component report. Stale vendored
copies still return the legacy partial project; the new qualified path refuses
them and retains the original findings. All new owned-load functions reached
100% statement coverage in focused tests; that is not workspace acceptance.

The real component report consumes Swift and Kotlin files through the same
owned view. A vendored test exposed the observer's fs.Sub/stat fallback gap;
that correction belongs to the preceding observer layer, not to an untracked
streaming exception. The alias's physical reads stay on the app's observed root.
Native base observations are relative to the selected repo root, so Root is
`.` even when extends.path causes the loader to descend into a subfolder.

The callback only builds an answer; callers must discard it on failure and
publish only after ReadWith succeeds. Validation is optimistic rather than a
transaction or executable/Git-content attestation. Original Git causes already
discarded inside existing gitfs internals are not recovered by this boundary.

Not verified here: opt-in show arguments/schema/context/output, response-size
qualification, real Corten platform inputs and base controls, Starboard closure,
complete local Go/native compiler lane, required browser/platform CI, clean
current-head automated review, or generated UI adoption. No dependency, lock,
workflow, runner, source-byte budget or assertion change is introduced.

The first full Go/native run at f8779ff6 failed the existing emitted-rule
inventory test: its generic ID-field regex mistook ReadSource.ID project for a
diagnostic rule. Preserve that failed receipt. The gate now recognizes local
and imported lint.Rule registrations through Go AST type context, including
elided collection literals. It keeps the existing diagnostic constructors,
Rule fields, constants, documentation references and all inventory assertions.
A failing-first regression retains both real registered and unknown diagnostic
IDs while rejecting ordinary record IDs; the complete lint suite then passed.
No project source ID was renamed or hidden to evade the gate.
