// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

/** The release the app was built from (`vX.Y.Z`, or `dev`): vite.config.ts defines it, from AIRFRAME_VERSION or the newest release tag. */
declare const __APP_VERSION__: string;

/** Whether the build carries the e2e hook (src/e2e-hook.ts): true but in the desktop app's build, which ships no test code. */
declare const __E2E_HOOK__: boolean;
