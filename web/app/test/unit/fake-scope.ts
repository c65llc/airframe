// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Stand-ins for a folder (Tree) and for core.scope, for the host tests.

import type { ScopeResult } from "@c65llc/airframe-core";

import type { ScopeFn, Tree } from "../../src/host/host.ts";

/** tree serves texts as a folder would, recording what was walked, probed, sized and read. */
export function tree(texts: Record<string, string>): Tree & { walks: string[]; probes: string[]; reads: string[] } {
  const walks: string[] = [];
  const probes: string[] = [];
  const reads: string[] = [];
  return {
    walks,
    probes,
    reads,
    walk: (dir) => {
      walks.push(dir);
      return Promise.resolve(Object.keys(texts).filter((p) => dir === "." || p.startsWith(`${dir}/`)));
    },
    isFile: (path) => {
      probes.push(path);
      return Promise.resolve(path in texts);
    },
    size: (path) => Promise.resolve(new TextEncoder().encode(texts[path] ?? "").length),
    read: (path) => {
      reads.push(path);
      return Promise.resolve(texts[path] ?? "");
    },
  };
}

export const empty: ScopeResult = { content: "", walk: [], named: [], read: [], present: [], outputs: [] };

/**
 * scope stands in for core.scope on a project whose content root is ds/
 * and whose consumers are web/src/**: gantry.yaml is named, and once it is
 * read its rulings are walked; the button component, once read, names its
 * implementation; and an output, out/tokens.css, is named once the tokens
 * are read.
 */
export const fakeScope: ScopeFn = (files) => {
  const has = (p: string) => p in files;
  const s: ScopeResult = { ...empty, content: "ds", walk: ["ds", "web/src"], named: ["gantry.yaml"], read: [], present: [], outputs: [] };
  for (const p of Object.keys(files)) {
    if (p.startsWith("ds/") || p.startsWith("web/src/") || p === "gantry.yaml" || p.startsWith("docs/rulings/") || p.startsWith("out/")) s.read.push(p);
  }
  if ((files["gantry.yaml"] ?? "") !== "") s.walk.push("docs/rulings");
  if ((files["ds/a.tokens.json"] ?? "") !== "") {
    s.named.push("out/tokens.css", "out/big.css");
    s.outputs.push("out/tokens.css", "out/big.css");
  }
  if ((files["ds/components/button.yaml"] ?? "").includes("impl/Button.tsx")) {
    s.named.push("impl/Button.tsx", "impl/Gone.tsx");
    if (has("impl/Button.tsx")) s.present.push("impl/Button.tsx");
  }
  return Promise.resolve(s);
};

