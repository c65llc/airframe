// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The e2e tests run against `vite preview` of the production build (run
// `pnpm build` first), served under /app/ as it will be deployed, with the
// build's Content-Security-Policy meta tag in force (ported from
// Starboard's). Chromium edits in place; WebKit and Firefox are the
// view-only path. Every browser runs every spec.

import { defineConfig, devices } from "@playwright/test";

// Not vite preview's default 4173, so a Starboard preview left running on
// this machine is never taken for Airframe's (reuseExistingServer).
// AIRFRAME_E2E_PORT moves it, so two checkouts' runs on one machine do not
// share (and stop) one server.
const port = Number(process.env["AIRFRAME_E2E_PORT"] ?? 4183);

export default defineConfig({
  testDir: "e2e",
  forbidOnly: !!process.env["CI"],
  reporter: process.env["CI"] ? [["list"], ["html", { open: "never" }]] : "list",
  use: {
    baseURL: `http://localhost:${port}/app/`,
    trace: "retain-on-failure",
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "webkit", use: { ...devices["Desktop Safari"] } },
    {
      name: "firefox",
      use: { ...devices["Desktop Firefox"] },
    },
  ],
  webServer: {
    command: `pnpm exec vite preview --port ${port} --strictPort`,
    url: `http://localhost:${port}/app/`,
    reuseExistingServer: !process.env["CI"],
  },
});
