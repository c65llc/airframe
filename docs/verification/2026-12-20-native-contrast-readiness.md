# Native contrast removal readiness

Related: #410. The actual merge-group macOS VS Code test timed out waiting for
navigation after the removal Apply. The test previously accepted any visible
preview after a new request, even if a delayed test-status message still showed
the preceding edit. It now calculates the exact intended removal diff through
the independent project core, waits for that diff in the actual webview, and
presses the real Apply control. Disk, selected-rule and unrelated-rule
assertions remain. A navigation failure reports the current webview status.

This change addresses the test's demonstrated ambiguous readiness condition.
The earlier runner did not capture the final status, so its precise underlying
cause remains unconfirmed pending the installed-host and protected CI results.
