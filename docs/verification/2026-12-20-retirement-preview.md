# Retire Treatment preview stability

- **Related:** #406, #403

PR #405's remote WebKit test timed out after Add Spelling, while the original
CLI parity assertion had passed locally. A failing-first browser assertion
records the control's vertical position before entering the first pattern,
then waits for the completed real preview. The centered dialog moves as the
preview expands. Anchor the dialog vertically and keep its contents scrollable
within the viewport so the asynchronous preview cannot relocate the form.
The same full end-to-end scenario, including CLI bytes, the second spelling,
accessibility, duplicate refusal and project switch, passes in Chromium,
WebKit and Firefox with the stability assertion.

The exact combined commit still requires the complete local and protected CI
gates. No preview algorithm, request timing, timeout or retry was changed.
