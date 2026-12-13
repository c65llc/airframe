# Native watcher delivery verification

Fix #243, blocking Figma integration CI. The Windows run produced all three expected paths in two valid delivery batches. The native watcher integration test must verify every expected path, root ID, truncation flag and exclusion of out-of-scope/own writes across actual OS batches. Wait up to the existing ten-second bound for all expected paths after filesystem writes finish. Exact300ms debounce and maximum-wait behavior remain covered by existing clock-controlled unit tests. Do not change production watcher behavior or add retry/skip/quarantine.
