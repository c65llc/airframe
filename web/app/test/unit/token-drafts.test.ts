// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import { afterEach, expect, it } from "vitest";

import { colourDraftKey, countDrafts, draftOf, editDraftKey, forgetDrafts, isUnsaved, keepDraft, moveTokenDrafts } from "../../src/drafts.ts";

afterEach(forgetDrafts);

it("takes what is typed on a token to its new name", () => {
  keepDraft(editDraftKey("token ink"), { $value: "1" });
  keepDraft(colourDraftKey("ink"), "red");
  keepDraft(editDraftKey("component ink"), "of another record");
  moveTokenDrafts("ink", "ink-strong");
  expect([isUnsaved("token ink"), isUnsaved("token ink-strong"), isUnsaved("component ink")]).toEqual([false, true, true]);
  expect(draftOf(editDraftKey("token ink-strong"))).toEqual({ $value: "1" });
  expect(draftOf(colourDraftKey("ink-strong"))).toBe("red");
  moveTokenDrafts("surface", "page");
  expect(countDrafts()).toBe(3);
});
