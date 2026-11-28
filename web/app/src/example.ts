// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// testdata/consumers, bundled at build time for "Explore the example".
// Loaded with a dynamic import, so it is its own chunk: the shell does not
// carry it, and the service worker precaches it for offline use.

import type { Files } from "@c65llc/airframe-core";

const PREFIX = "../../../testdata/consumers/";

const raw = import.meta.glob<string>(["../../../testdata/consumers/**/*", "!**/scan.golden.json"], {
  query: "?raw",
  import: "default",
  eager: true,
});

export const EXAMPLE_NAME = "consumers";

export const exampleFiles: Files = Object.fromEntries(
  Object.entries(raw).map(([path, text]) => [path.slice(PREFIX.length), text]),
);
