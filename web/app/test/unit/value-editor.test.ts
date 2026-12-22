// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom

// A token value's typed controls: they read and write the same DTCG JSON
// the file holds, for each type, and leave what they cannot show alone.

import { h, render } from "preact";
import { useState } from "preact/hooks";
import { act } from "preact/test-utils";
import { afterEach, describe, expect, it } from "vitest";
import type { ContrastCell } from "@c65llc/airframe-core";

import { aliasOf, aliasText, cssCurve, cssMeasure, familiesOf, familiesText, measureOf, milliseconds, partsOf, withPart } from "../../src/edit/dtcg.ts";
import { relevantCells } from "../../src/edit/TokenContrast.tsx";
import { isReadable, timingOf, ValueEditor } from "../../src/edit/ValueEditor.tsx";
import { rankedRows } from "../../src/tokens/browse.ts";

const css: Record<string, string> = { "space.2": "8px", "duration.fast": "120ms", "ease.out": "cubic-bezier(0.2, 0, 0, 1)", "ease.settle": "cubic-bezier(0.3, 1.4, 0.6, 1)", "font.body": '"Inter", sans-serif', "weight.bold": "700", "motion.enter": "0.2s cubic-bezier(0.2, 0, 0, 1) 40ms" };
const paths: Record<string, string[]> = { dimension: ["space.2"], duration: ["duration.fast"], cubicBezier: ["ease.out", "ease.settle"], fontFamily: ["font.body"], fontWeight: ["weight.bold"], color: ["gray.50"], transition: ["motion.enter", "motion.gone"] };
const aliases = { paths: (type: string) => paths[type] ?? [], css: (path: string) => css[path], isSpring: (path: string) => path === "ease.settle" };

let container: HTMLDivElement;
let text = "";
afterEach(async () => {
  await act(async () => render(null, container));
  container.remove();
});

async function draw(type: string, initial: string, inherited?: string) {
  text = initial;
  container = document.body.appendChild(document.createElement("div"));
  const Held = () => {
    const [value, set] = useState(initial);
    return h(ValueEditor, { type, label: "Value", value, disabled: false, aliases: { ...aliases, inherited: () => inherited }, set: (next: string) => { text = next; set(next); } });
  };
  await act(async () => render(h(Held, {}), container));
}
const byName = <T extends HTMLElement>(name: string): T => {
  const found = [...container.querySelectorAll<HTMLInputElement | HTMLSelectElement>("input, select")].find((el) => (el.getAttribute("aria-label") ?? el.labels?.[0]?.textContent ?? "").startsWith(name));
  if (!found) throw new Error(`No control called ${name}`);
  return found as unknown as T;
};
const type = async (name: string, value: string) => act(async () => {
  const el = byName<HTMLInputElement>(name);
  el.value = value;
  el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
});

it("edits a length as a number and a unit, and starts from the token it stops using", async () => {
  await draw("dimension", '"{space.2}"');
  await type("Alias for Value", "");
  expect(JSON.parse(text)).toEqual({ value: 8, unit: "px" });
  await type("Value: number", "12");
  await type("Value: unit", "rem");
  expect(JSON.parse(text)).toEqual({ value: 12, unit: "rem" });
  await type("Value: number", "");
  expect(JSON.parse(text)).toEqual({ value: 12, unit: "rem" });
  await type("Alias for Value", "space.2");
  expect(text).toBe('"{space.2}"');
});

it("starts an inherited value's own from what it inherits, for every type with fields", async () => {
  const start = async (kind: string, inherited?: string) => {
    await draw(kind, "", inherited);
    const button = [...container.querySelectorAll("button")].find((el) => el.textContent === "Give Value its own value");
    await act(async () => button?.click());
    expect(container.querySelector("button")).toBeNull();
    const started: unknown = JSON.parse(text);
    await act(async () => render(null, container));
    container.remove();
    return started;
  };
  expect(await start("dimension", "12px")).toEqual({ value: 12, unit: "px" });
  expect(await start("duration", "120ms")).toEqual({ value: 120, unit: "ms" });
  expect(await start("number", "1.5")).toBe(1.5);
  expect(await start("cubicBezier", "cubic-bezier(0.2, 0, 0, 1)")).toEqual([0.2, 0, 0, 1]);
  expect(await start("fontFamily")).toEqual("sans-serif");
  // A colour's own value comes from its picker.
  await draw("color", "");
  expect(container.querySelector("button")).toBeNull();
});

it("takes any fraction, and steps by a useful amount with the arrow keys", async () => {
  await draw("number", "0.42");
  const input = byName<HTMLInputElement>("Value: number");
  expect(input.checkValidity()).toBe(true);
  for (const key of ["ArrowUp", "ArrowUp", "ArrowDown"]) await act(async () => void input.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true })));
  expect(JSON.parse(text)).toBe(0.47);
  await act(async () => void input.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowUp", ctrlKey: true, bubbles: true })));
  expect(JSON.parse(text)).toBe(0.47);
});

it("edits a curve by name or by its points, and draws it", async () => {
  await draw("cubicBezier", "[0.2,0,0,1]");
  expect(container.querySelector("svg")?.getAttribute("aria-label")).toBe("Easing curve 0.2, 0, 0, 1");
  await type("Shape", "Ease out");
  expect(JSON.parse(text)).toEqual([0, 0, 0.58, 1]);
  await type("Value: end progress", "1.4");
  expect(JSON.parse(text)).toEqual([0, 0, 0.58, 1.4]);
  await type("Alias for Value", "ease.out");
  await type("Alias for Value", "");
  expect(JSON.parse(text)).toEqual([0.2, 0, 0, 1]);
});

it("edits a transition's duration, delay and easing one at a time, keeping what it does not know", async () => {
  await draw("transition", '{"duration":"{duration.fast}","delay":{"value":0,"unit":"ms"},"timingFunction":"{ease.out}","note":1}');
  expect(container.querySelector(".curve__play")?.textContent).toContain("120 ms");
  await type("Delay: number", "40");
  await type("Duration", "");
  expect(JSON.parse(text)).toEqual({ duration: { value: 120, unit: "ms" }, delay: { value: 40, unit: "ms" }, timingFunction: "{ease.out}", note: 1 });
  expect(container.querySelector(".curve__play")?.textContent).toContain("after 40 ms");
});

it("gives a transition the parts of the one it was an alias of", async () => {
  await draw("transition", '"{motion.enter}"');
  await type("Alias for Value", "");
  expect(JSON.parse(text)).toEqual({ duration: { value: 0.2, unit: "s" }, delay: { value: 40, unit: "ms" }, timingFunction: [0.2, 0, 0, 1] });
  expect(byName<HTMLInputElement>("Duration: number").value).toBe("0.2");
  await type("Alias for Value", "motion.gone");
  await type("Alias for Value", "");
  expect(JSON.parse(text)).toEqual({ duration: { value: 0, unit: "ms" }, delay: { value: 0, unit: "ms" }, timingFunction: [0, 0, 1, 1] });
});

it("edits a font family and a weight", async () => {
  await draw("fontFamily", '"{font.body}"');
  await type("Alias for Value", "");
  expect(JSON.parse(text)).toEqual(["Inter", "sans-serif"]);
  await type("Value: font names", "Inter,");
  expect(byName<HTMLInputElement>("Value: font names").value).toBe("Inter,");
  expect(JSON.parse(text)).toBe("Inter");
  await act(async () => render(null, container));
  container.remove();
  await draw("fontWeight", '"{weight.bold}"');
  await type("Alias for Value", "");
  expect(text).toBe("700");
  await type("Value: number", "500");
  expect(text).toBe("500");
});

describe("the values' text", () => {
  it("reads aliases, measures and curves, and nothing it cannot be sure of", () => {
    expect(aliasOf(aliasText("gray.50"))).toBe("gray.50");
    expect(aliasOf("not json")).toBeUndefined();
    expect(measureOf('{"value":1}')).toBeUndefined();
    expect(cssMeasure("calc(1px + 2px)")).toBeUndefined();
    expect(milliseconds({ value: 0.2, unit: "s" })).toBe(200);
    expect(milliseconds(undefined)).toBe(0);
    expect(cssCurve("ease")).toBeUndefined();
    expect(familiesOf("{}")).toBeUndefined();
    expect(familiesText("A, B")).toBe('["A","B"]');
    expect(partsOf("[]")).toBeUndefined();
    expect(withPart("[]", "duration", "1")).toBe('{"duration":1}');
    expect(timingOf("transition", "{}", () => undefined)).toBeUndefined();
    expect(timingOf("dimension", "{}", () => undefined)).toBeUndefined();
  });
  it("says when a value has no controls, so its text shows", () => {
    expect(isReadable("color", '{"colorSpace":"oklch","components":[0,0,0]}')).toBe(true);
    expect(isReadable("color", '{"from":"{a}"}')).toBe(false);
    expect(isReadable("shadow", "{}")).toBe(false);
    expect(isReadable("number", "1")).toBe(true);
    expect(isReadable("dimension", "")).toBe(true);
    for (const kind of ["duration", "cubicBezier", "fontWeight", "fontFamily", "transition"]) expect(isReadable(kind, "tru")).toBe(false);
  });
});

it("shows the checks a colour is in or changes, failing ones first", () => {
  const cell = (fg: string, bg: string, ratioText: string, pass: boolean): ContrastCell => ({ invariant: "body", fg, bg, context: "", ratio: 1, ratioText, min: 4.5, pass });
  const before = [cell("ink", "paper", "9:1", true), cell("muted", "paper", "5:1", true), cell("other", "wall", "6:1", true)];
  const next = [cell("ink", "paper", "9:1", true), cell("muted", "paper", "3:1", false), cell("other", "wall", "6:1", true)];
  expect(relevantCells("ink", before, next).map(({ cell: c, was }) => [c.fg, was?.ratioText])).toEqual([["muted", "5:1"], ["ink", "9:1"]]);
});

it("lists what a search found in the search's order", () => {
  const token = (name: string) => ({ name }) as never;
  expect(rankedRows([token("a"), token("b"), token("c")], ["c", "a"]).map((t) => t.name)).toEqual(["c", "a", "b"]);
});

it("says where a duration has no effect once the easing is a spring", async () => {
  await draw("transition", '{"duration":"{duration.fast}","delay":{"value":0,"unit":"ms"},"timingFunction":"{ease.out}"}');
  expect(container.textContent).not.toContain("is a spring");
  await type("Easing", "ease.settle");
  expect(container.textContent).toContain("ease.settle is a spring. iOS and Android play it by its mass, stiffness and damping");
  // At no length it is instant, spring or not.
  await type("Duration", "");
  await type("Duration: number", "0");
  expect(container.textContent).not.toContain("is a spring");
});

it("starts an inherited value's own from the draft it inherits", async () => {
  const start = async (kind: string, inheritedText: string) => {
    let started = "";
    container = document.body.appendChild(document.createElement("div"));
    await act(async () => render(h(ValueEditor, { type: kind, label: "Value", value: "", disabled: false, aliases: { ...aliases, inherited: () => "1px", inheritedText }, set: (next: string) => { started = next; } }), container));
    await act(async () => container.querySelector("button")?.click());
    return JSON.parse(started) as unknown;
  };
  expect(await start("dimension", '"{space.2}"')).toEqual({ value: 8, unit: "px" });
  container.remove();
  expect(await start("dimension", '{"value":3,"unit":"rem"}')).toEqual({ value: 3, unit: "rem" });
});
