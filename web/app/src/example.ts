// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// testdata/demo, bundled at build time for "Explore the example": a small
// project that lints clean but for one contrast pair it fails on purpose,
// so a newcomer sees each view working (Go's TestDemoProject keeps it so).
// Loaded with a dynamic import, so it is its own chunk: the shell does not
// carry it, and the service worker precaches it for offline use.

import type { Files } from "@c65llc/airframe-core";

const PREFIX = "../../../testdata/demo/";

const raw = import.meta.glob<string>(["../../../testdata/demo/**/*"], {
  query: "?raw",
  import: "default",
  eager: true,
});

export const EXAMPLE_NAME = "demo";

export const exampleFiles: Files = Object.fromEntries(
  Object.entries(raw).map(([path, text]) => [path.slice(PREFIX.length), text]),
);
