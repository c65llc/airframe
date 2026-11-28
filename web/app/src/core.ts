// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The one AirframeCore the app uses, ported from Starboard's. Its worker
// starts on the first call; airframe.wasm and wasm_exec.js are served from
// <base>core/ (vite.config.ts copies them there and the service worker
// precaches them).

import { createCore } from "@c65llc/airframe-core";
import type { AirframeCore } from "@c65llc/airframe-core";

let core: AirframeCore | undefined;

export function getCore(): AirframeCore {
  core ??= createCore({ wasmUrl: new URL(`${import.meta.env.BASE_URL}core/airframe.wasm`, location.href) });
  return core;
}
