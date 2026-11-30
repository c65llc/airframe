// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Review Focus 4, in VS Code: a token whose description holds a command
// link, an <img onerror> and HTML hovers with all of it as text. The card
// reaches the editor untrusted, every "<" and link bracket escaped, and
// the only command link on the hover is the extension's own Usages.

import * as assert from "node:assert/strict";

import { APP_CSS, HOSTILE_TOKEN } from "../../fixtures/fixtures.ts";
import { api, fileIn, hoverMarkdown, inside, open } from "./helpers.ts";

const workspace = process.env["AIRFRAME_WORKSPACE"] ?? "";

describe("a hostile description (Review Focus 4)", () => {
  before(async () => {
    await api();
  });

  it("renders inert in the hover", async () => {
    const doc = await open(fileIn(workspace, APP_CSS));
    const all = await hoverMarkdown(doc.uri, inside(doc, `--${HOSTILE_TOKEN})`, 3));
    const cardMd = all.find((m) => m.value.includes("Airframe token"));
    assert.ok(cardMd, "the card");
    assert.equal(cardMd.isTrusted, false);
    assert.notEqual(cardMd.supportHtml, true);
    assert.ok(cardMd.value.includes("Danger \\[run\\]\\(command\\:workbench"), cardMd.value);
    assert.doesNotMatch(cardMd.value, /(^|[^\\])</, "no unescaped <");
    assert.ok(!cardMd.value.includes("](command:"), "no command link in the card");

    // The rest of the hover: only the Usages and token panel links, trusted for those two commands.
    const commandLinks = all.flatMap((m) => [...m.value.matchAll(/\]\((command:[^?)]+)/g)].map((x) => x[1]));
    assert.deepEqual(commandLinks, ["command:airframe.usages", "command:airframe.showTokens"]);
    const usages = all.find((m) => m.value.includes("command:airframe.usages"));
    assert.deepEqual(usages?.isTrusted, { enabledCommands: ["airframe.usages", "airframe.showTokens"] });
  });
});
