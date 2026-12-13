# Native value comparison for final import proof

- **Status:** Internal proof primitive for #145; no write command.
- **Date:** 2026-12-12.
- **Related:** Figma import and value draft specs, PR #228.

Compare the incoming native record with a fresh actual exporter record from the proposed project, reading their raw source values rather than their canonical normalized values. Dimensions compare in px and durations in ms; a lossy canonical unit conversion must not validate itself. Alias records compare mapped canonical targets before looking at their fallback literal. Source type compatibility remains mandatory.

For changed literals require native numerical equality within relative float64 arithmetic noise. For unchanged authored values only, allow the observed float32 number representation and nonnegative integer-ms timing rounding in the direction proposed export to incoming native value. Never apply those lossy allowances to changed values. Color comparisons use the documented per-channel 0.5/255 and alpha 0.001 native tolerance. Font names compare exactly. Fail with the source/cause and no successful comparison on malformed input.

This primitive does not establish project equivalence by itself. A subsequent bounded contextual proof must enumerate all relevant old/new/source/export contexts, verify selected literal/alias intent, retain unchanged and unselected own authored definitions, validate types/source placement and run the full proposed graph/build/lint checks. Metadata and identity locks remain separate obligations before write exposure.

Read alpha from validated raw native JSON before canonical six-place rounding. Explicit alpha wins over hex; hex alpha applies only to sRGB without components; otherwise use the validated opaque default. Preserve raw precision on both sides of the inclusive tolerance comparison and retain only the existing arithmetic-noise allowance.
