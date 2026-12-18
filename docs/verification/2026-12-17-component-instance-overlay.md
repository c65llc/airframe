# Native instance overlay verification

Part of #351. Shared vectors initially failed compiling the absent Swift
`updating` operation; Kotlin copy compiled and executed as the control. Final
emitted Swift and Kotlin consumers pass both with and without presets. They cover
omission, nil retention, explicit false/empty/zero/enum values, Unicode, immutable
receivers, chained overlays, escaped identifiers, a property named `updating`,
and a subsequently authored property with a non-default resolved value. Zero
below the authored minimum deliberately verifies the documented unchecked typed
copy semantics; the existing throwing assignment resolver remains the boundary.

An isolated archive of Corten commit
`b0c89b115bf5277f76ef205a20dc649e22411240` was regenerated with the changed CLI.
Its complete emitted Swift file compiled and executed an actual OutlineRow
editing/enabled/text overlay, retaining depth/editable/expanded/hasChildren/selected
and the original Unicode record. The disposable archive was removed; Corten's
pin, generated sources and running app were not modified by this probe.

Web lint/build/unit and size gates passed: 716 app, 61 core and 87 extension tests.
All functional browser tests passed on Chromium/WebKit/Firefox: 444 passes and 15
existing platform-specific skips. No assertions, retries, skips, deadlines or
runner policies were changed. Broader build/gate evidence belongs in the PR table.

Not verified by this slice: Corten pin adoption, running editor propagation,
actual shared/platform/environment authoring/save/reopen or the full native
accessibility/environment matrix. #351 remains open for Corten adoption; #310
retains the broader authoring acceptance. No schema, dependency, lockfile,
committed generated output or CI configuration changes.
