// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Review Focus 4: a token's description is project text, which a hostile
// repository writes. In the hover it renders inert: the card is
// untrusted Markdown with no HTML, and the description, like every other
// project string, goes in escaped, so a command link, a tag or an image
// with an onerror is shown as text. The one command link, Usages, is a
// separate string the extension writes, trusted for that command alone.
// And the card's values are the core's, cell for cell.

import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { join } from "node:path";

import { card, escape, links, SHOW_TOKENS_COMMAND, swatch, USAGES_COMMAND } from "../../src/card.ts";
import { gridFor, rowsOf } from "../../src/model.ts";
import type { Model } from "../../src/model.ts";

import { HOSTILE_DESCRIPTION } from "../fixtures/fixtures.ts";
import { core, read, repo } from "./wasm.ts";

afterAll(() => core.close());

let model: Model;

beforeAll(async () => {
  const files = read(join(repo, "testdata", "demo"));
  const semantic = JSON.parse(files["design-system/tokens/semantic.tokens.json"] ?? "") as Record<string, { $description?: string }>;
  if (!semantic["accent"]) throw new Error("no accent");
  semantic["accent"].$description = HOSTILE_DESCRIPTION;
  files["design-system/tokens/semantic.tokens.json"] = JSON.stringify(semantic);
  const { axes } = await core.values(files, { contexts: [] });
  const grid = gridFor(axes);
  const values = await core.values(files, { contexts: grid.contexts });
  const components = await core.components(files);
  model = {
    files,
    grid,
    tokens: new Map(values.tokens.map((t) => [t.name, t])),
    components: new Map(components.components.map((c) => [c.id, c])),
  };
});

const token = (name: string) => {
  const t = model.tokens.get(name);
  if (!t) throw new Error(`no ${name}`);
  return t;
};

describe("the hover card (Review Focus 4)", () => {
  it("is untrusted Markdown with no HTML", () => {
    const md = card(model, token("accent"), []);
    expect(md.isTrusted).toBe(false);
    expect(md.supportHtml).toBe(false);
  });

  it("shows a hostile description as text: no live link, tag or image", () => {
    const md = card(model, token("accent"), []).value;
    expect(md).not.toContain("](command:");
    // Every "<" is escaped, so none opens a tag.
    expect(md).not.toMatch(/(^|[^\\])</);
    expect(md).not.toMatch(/(^|[^\\])\[run\]/);
    expect(md).toContain("\\[run\\]\\(command\\:workbench\\.action\\.closeWindow\\)");
    expect(md).toContain("\\<img src=x onerror=alert\\(1\\)\\>");
    expect(md).toContain("\\*star\\*");
  });

  it("escapes every Markdown and HTML special, and keeps text on one line", () => {
    expect(escape("a|b\n<i>[x](y) `c` *d* _e_ &amp; http://x")).toBe(
      "a\\|b \\<i\\>\\[x\\]\\(y\\) \\`c\\` \\*d\\* \\_e\\_ \\&amp; http\\://x",
    );
  });

  it("links Usages and the token panel in a separate string trusted for those commands only, the token name encoded", () => {
    const md = links('evil](command:x) "');
    expect(md.isTrusted).toEqual({ enabledCommands: [USAGES_COMMAND, SHOW_TOKENS_COMMAND] });
    const arg = encodeURIComponent(JSON.stringify(['evil](command:x) "']));
    expect(md.value).toBe(`[Usages](command:${USAGES_COMMAND}?${arg}) · [Open in the token panel](command:${SHOW_TOKENS_COMMAND}?${arg})`);
    expect(md.value.match(/\]\(/g)).toHaveLength(2);
    expect(SHOW_TOKENS_COMMAND).toBe("airframe.showTokens");
  });

  it("draws a swatch from a hex only", () => {
    expect(swatch("#1a2b3c")).toMatch(/^!\[\]\(data:image\/svg\+xml;base64,[A-Za-z0-9+/=]+\) $/);
    const svg = Buffer.from(/base64,([^)]+)/.exec(swatch("#1a2b3c80"))?.[1] ?? "", "base64").toString();
    expect(svg).toContain('fill="#1a2b3c80"');
    for (const bad of ['#fff" onload="x', "red", "#12345", "", undefined]) expect(swatch(bad)).toBe("");
  });
});

describe("the hover card's values", () => {
  it("are the core's, a row per appearance, and density columns only for a token that varies on it", async () => {
    const surface = rowsOf(model, token("surface"));
    expect(surface.columns).toEqual([""]);
    expect(surface.rows.map((r) => r.row)).toEqual(["light", "dark"]);
    const gap = rowsOf(model, token("gap"));
    expect(gap.columns).toEqual(["density=compact", "density=standard"]);

    // Each cell is the core's value in that cell's context.
    for (const name of ["surface", "gap", "button-bg"]) {
      const t = token(name);
      const { rows } = rowsOf(model, t);
      for (const r of rows) {
        for (const c of r.cells) {
          const ctx: Record<string, string> = { appearance: r.row };
          if (c.column !== "") {
            const [axis, value] = c.column.split("=");
            ctx[axis ?? ""] = value ?? "";
          }
          const one = await core.values(model.files, { contexts: [ctx] });
          const want = one.tokens.find((x) => x.name === name)?.values[0];
          expect(c.value).toBe(want?.value);
          expect(c.hex).toBe(want?.hex);
        }
      }
    }
  });

  it("names the owner, its ruling and the ruling's status, and links a finding's rule page", () => {
    const md = card(model, token("button-bg"), [
      { rule: "token-owner-violation", docs: "https://airframe.uijig.com/rules/token-owner-violation/" },
      { rule: "elsewhere", docs: "https://example.com/x" },
    ]).value;
    expect(md).toContain("Owner: Button (button), ruling @ruling\\:button (ruled)");
    expect(md).toContain("[token\\-owner\\-violation](https://airframe.uijig.com/rules/token-owner-violation/)");
    expect(md).not.toContain("example.com");
    expect(md).toMatch(/!\[\]\(data:image\/svg\+xml;base64,/);
  });
});
