// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// /app/?demo=<name>: the walkthroughs on uijig.com embed the app opened on
// one of their examples, which it reads from uijig.com/demos/<name>.json.
// The tests answer that address themselves, so nothing leaves the machine.

import { readTestdata } from "./helpers.ts";
import { expect, test } from "./test.ts";

test.describe("Live demos", () => {
  test("?demo= opens the example from uijig.com, on the route in the address", async ({ page }) => {
    let asked = "";
    await page.route("https://uijig.com/demos/**", (route) => {
      asked = route.request().url();
      return route.fulfill({ contentType: "application/json", headers: { "access-control-allow-origin": "*" }, body: JSON.stringify({ name: "calendar", files: readTestdata("minimal") }) });
    });
    await page.goto("./?demo=calendar#/contrast");
    await expect(page).toHaveURL(/#\/contrast$/, { timeout: 30_000 });
    await expect(page.getByText("calendar").first()).toBeVisible();
    expect(asked).toBe("https://uijig.com/demos/calendar.json");
  });

  test("an unknown demo leaves the Open screen with the reason", async ({ page }) => {
    await page.route("https://uijig.com/demos/**", (route) => route.fulfill({ status: 404, headers: { "access-control-allow-origin": "*" }, body: "" }));
    await page.goto("./?demo=nope");
    await expect(page.getByText(/There is no nope demo/)).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Airframe");
  });
});
