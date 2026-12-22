// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import { afterEach, expect, it } from "vitest";

import { colourDraftKey, countDrafts, draftOf, editDraftKey, forgetDrafts, isUnsaved, keepDraft, moveTokenDrafts } from "../../src/drafts.ts";

afterEach(forgetDrafts);

it("takes what is typed on a token to its new name", () => {
  keepDraft(editDraftKey("token ink"), { $value: "1" });
  keepDraft(colourDraftKey("ink"), { colour: { value: "red" }, target: "ink" });
  keepDraft(colourDraftKey("title"), { colour: { value: "red" }, target: "ink" });
  keepDraft(colourDraftKey("page"), { colour: { value: "red" }, target: "surface" });
  keepDraft(editDraftKey("token link"), { $value: '"{color.ink}"', $description: "ink" });
  keepDraft(editDraftKey("component ink"), "of another record");
  moveTokenDrafts({ old: "ink", new: "ink-strong", oldPath: "color.ink", newPath: "color.ink-strong" });
  expect([isUnsaved("token ink"), isUnsaved("token ink-strong"), isUnsaved("component ink")]).toEqual([false, true, true]);
  expect(draftOf(editDraftKey("token ink-strong"))).toEqual({ $value: "1" });
  expect(draftOf(colourDraftKey("ink-strong"))).toEqual({ colour: { value: "red" }, target: "ink-strong" });
  expect(draftOf(colourDraftKey("title"))).toMatchObject({ target: "ink-strong" });
  expect(draftOf(colourDraftKey("page"))).toMatchObject({ target: "surface" });
  expect(draftOf(editDraftKey("token link"))).toEqual({ $value: '"{color.ink-strong}"', $description: "ink" });
  moveTokenDrafts({ old: "gone", new: "other" });
  expect(countDrafts()).toBe(6);
});

it("follows a rename in the fields that name tokens, and in no other", () => {
  const rule = editDraftKey("contrast rule new");
  const component = editDraftKey("component card");
  keepDraft(rule, { id: "ink", fg: "ink", bg: '["paper","ink","ink-soft"]' });
  keepDraft(component, { noun: "ink", tokens: "ink, ink-soft", variants: '[{"id":"ink","tokens":["ink","paper"]}]' });
  keepDraft(editDraftKey("component half"), { variants: '[{"id":' });
  keepDraft(editDraftKey("component other"), { variants: '[{"id":"ink"}]' });
  moveTokenDrafts({ old: "ink", new: "text" });
  expect(draftOf(rule)).toEqual({ id: "ink", fg: "text", bg: '["paper","text","ink-soft"]' });
  const moved = draftOf<{ variants: string }>(component);
  expect(moved).toMatchObject({ noun: "ink", tokens: "text, ink-soft" });
  expect(JSON.parse(moved?.variants ?? "")).toEqual([{ id: "ink", tokens: ["text", "paper"] }]);
  expect(draftOf(editDraftKey("component half"))).toEqual({ variants: '[{"id":' });
  expect(draftOf(editDraftKey("component other"))).toEqual({ variants: '[{"id":"ink"}]' });
});
