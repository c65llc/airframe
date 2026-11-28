// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// A view that throws shows what went wrong, not a blank page; the next
// view (a new key) starts afresh.

import { h, render } from "preact";
import { act } from "preact/test-utils";
import { afterEach, describe, expect, it, vi } from "vitest";

import { ViewBoundary } from "../../src/components/ViewBoundary.tsx";

function Thrower(): never {
  throw new Error("the report has no changes");
}

const host = () => document.body.appendChild(document.createElement("div"));

afterEach(() => {
  document.body.innerHTML = "";
  vi.restoreAllMocks();
});

describe("ViewBoundary", () => {
  it("shows the error in an alert, with a way home, instead of nothing", () => {
    vi.spyOn(console, "error").mockImplementation(() => undefined);
    const el = host();
    act(() => render(h(ViewBoundary, { name: "diff" }, h(Thrower, null)), el));
    const alert = el.querySelector('[role="alert"]');
    expect(alert?.textContent).toContain("This view stopped: the report has no changes");
    expect(el.querySelector("h1")?.textContent).toBe("Something went wrong");
    expect(el.querySelector('a[href="#/"]')).not.toBeNull();
  });

  it("renders its view when nothing throws", () => {
    const el = host();
    act(() => render(h(ViewBoundary, { name: "tokens" }, h("p", null, "fine")), el));
    expect(el.textContent).toBe("fine");
  });
});
