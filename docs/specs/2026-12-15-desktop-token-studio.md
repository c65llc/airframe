# Airframe desktop token editing

Part of [UIJIG #37](https://github.com/c65llc/ui-jig/issues/37).

The desktop token matrix keeps the active tier or search filter visible and collapses extra mode columns when no visible token varies on them. Token rows retain keyboard activation and open the inspector from a click on a swatch or cell. The matrix shows actual consumer reads and the least favourable result among each foreground token's declared contrast checks.

The inspector shows the active mode, resolved alias chain, emitted names and available Git revisions. Inherited tokens remain read-only. Editing a colour stages a typed OKLCH edit. Editing an aliased colour requires an explicit target update or detachment. The value bridge scans consumer files once for the matrix and the contrast bridge uses the same compositing and gamut conversion as lint. A repair evaluates both directions from the current lightness in steps of 0.1 percentage points. Airframe verifies the selected repair against the candidate project before enabling Save and again before writing.

The editor sends the source and rebuilt outputs through the existing guarded edit transaction. It opens a diff on request and supports saving by keyboard. The bundled demo's ink-faint token provides two reproducible contrast failures to test.

In the desktop matrix, C toggles failed contrast checks and D toggles otherwise empty mode columns while focus is in the matrix. The inspector uses U for its token’s usages and Shift+F to stage a suggested fix. Cmd/Ctrl+C copies the focused emitted name while ordinary text selection keeps its normal copy behavior. Printable shortcuts never take input from a text field or editor.
