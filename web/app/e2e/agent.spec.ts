// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The agent chat panel on testdata/consumers, against a stand-in for the
// provider's API (page.route): set up, chat, see the proposed change as a
// diff, apply it, undo it. The page reaches the provider under the CSP.

import type { Page, Route } from "@playwright/test";

import { expect, test } from "./test.ts";
import { cspViolations, expectNoAxeViolations, hostFiles, openConsumers } from "./helpers.ts";

const SEMANTIC = "design-system/tokens/semantic.tokens.json";

/** fakeAnthropic answers /v1/messages with turns in order, keeping each request's body and headers. */
async function fakeAnthropic(page: Page, turns: unknown[]): Promise<{ bodies: Record<string, unknown>[]; keys: string[] }> {
  const bodies: Record<string, unknown>[] = [];
  const keys: string[] = [];
  await page.route("https://api.anthropic.com/v1/messages", async (route: Route) => {
    const req = route.request();
    if (req.method() === "OPTIONS") {
      await route.fulfill({ status: 204, headers: cors() });
      return;
    }
    bodies.push(req.postDataJSON() as Record<string, unknown>);
    keys.push((await req.allHeaders())["x-api-key"] ?? "");
    await route.fulfill({ status: 200, headers: { ...cors(), "content-type": "application/json" }, body: JSON.stringify(turns.shift()) });
  });
  return { bodies, keys };
}

function cors(): Record<string, string> {
  return { "access-control-allow-origin": "*", "access-control-allow-headers": "*", "access-control-allow-methods": "POST" };
}

test("the agent proposes a token change, the user applies it, and undo takes it back", async ({ page }) => {
  const csp = cspViolations(page);
  const api = await fakeAnthropic(page, [
    {
      content: [
        { type: "text", text: "Describing surface." },
        { type: "tool_use", id: "u1", name: "airframe_token_set", input: { name: "surface", set: { $description: "The page behind everything." } } },
      ],
      stop_reason: "tool_use",
    },
    { content: [{ type: "text", text: "Described surface." }], stop_reason: "end_turn" },
  ]);
  await openConsumers(page);
  const before = (await hostFiles(page))[SEMANTIC] ?? "";

  await page.getByRole("button", { name: "Agent" }).click();
  const panel = page.getByRole("complementary", { name: "Agent" });
  await expect(panel.getByRole("heading", { name: "Agent settings" })).toBeVisible();
  await expectNoAxeViolations(page);
  await panel.getByLabel("API key").fill("test-key");
  await panel.getByRole("button", { name: "Save", exact: true }).click();

  await panel.getByLabel("Message the agent").fill("Describe the surface token");
  await panel.getByRole("button", { name: "Send" }).click();
  await expect(panel.getByRole("log")).toContainText("Described surface.");
  await expect(panel.getByRole("heading", { name: /^Proposed changes \(\d+ files?\)$/ })).toBeVisible();
  expect((await hostFiles(page))[SEMANTIC]).toBe(before);
  await panel.getByText(SEMANTIC, { exact: true }).click();
  await expect(panel.locator(".agent-diff__line--add").filter({ hasText: "The page behind everything." })).toBeVisible();
  await expectNoAxeViolations(page);

  await panel.getByRole("button", { name: "Apply" }).click();
  await expect(panel.getByText("Changes applied.")).toBeVisible();
  expect((await hostFiles(page))[SEMANTIC]).toContain("The page behind everything.");

  await panel.getByRole("button", { name: "Undo" }).click();
  await expect(panel.getByRole("log")).toContainText("Undid the agent's last applied changes.");
  expect((await hostFiles(page))[SEMANTIC]).toBe(before);

  expect(api.keys).toEqual(["test-key", "test-key"]);
  const system = String(api.bodies[0]?.["system"]);
  expect(system).toContain("consumers");
  expect(system).toContain("untrusted-data");
  expect(csp).toEqual([]);
});

for (const scheme of ["light", "dark"] as const) {
  test(`a deleted line in the agent's diff reads in the label colour with a red edge, and axe finds nothing, in ${scheme}`, async ({ page }) => {
    const DELETED = '"$value": "{gray.50}"';
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    await fakeAnthropic(page, [
      {
        content: [{ type: "tool_use", id: "u1", name: "airframe_token_set", input: { name: "surface", set: { $value: "{gray.900}" } } }],
        stop_reason: "tool_use",
      },
      { content: [{ type: "text", text: "Darkened it." }], stop_reason: "end_turn" },
    ]);
    await openConsumers(page);
    await page.getByRole("button", { name: "Agent" }).click();
    const panel = page.getByRole("complementary", { name: "Agent" });
    await panel.getByLabel("API key").fill("test-key");
    await panel.getByRole("button", { name: "Save", exact: true }).click();
    await panel.getByLabel("Message the agent").fill("Darken the surface");
    await panel.getByRole("button", { name: "Send" }).click();
    await expect(panel.getByRole("log")).toContainText("Darkened it.");
    await panel.getByText(SEMANTIC, { exact: true }).click();
    // The change also touches the generated file: the line is the token's.
    const del = panel.locator(".agent-diff__line--del").filter({ hasText: DELETED }).first();
    await expect(del).toBeVisible();
    const [colour, primary, edge] = await del.evaluate((n) => {
      const s = getComputedStyle(n);
      const probe = document.createElement("span");
      probe.style.color = "var(--label-primary)";
      n.append(probe);
      const p = getComputedStyle(probe).color;
      probe.remove();
      return [s.color, p, s.boxShadow];
    });
    expect(colour).toBe(primary);
    expect(edge).toContain("inset");
    await expectNoAxeViolations(page);
  });
}
