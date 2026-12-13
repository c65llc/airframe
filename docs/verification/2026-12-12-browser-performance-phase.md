# Browser performance phase verification

Part of #211, after #207. The red case was the full browser gate on scope commit b55d472: main-thread long task 240 ms against the existing 200 ms threshold, with 287 passing cases and 9 existing platform skips. It was not retried.

The performance scenario now has the @performance tag. The e2e script runs functional/accessibility cases first, then performance cases with one worker. No assertions, timing thresholds, retry policy or existing browser applicability are changed. The && preserves failure propagation from either phase.

The PR records test listing counts and actual full gate results. Performance isolation prevents contention with this suite’s own browser workers; it cannot guarantee arbitrary external host load is absent. No product performance optimization or exhaustive machine benchmark is claimed.
