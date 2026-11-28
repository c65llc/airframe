// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A large project, generated at test time and never committed (Review
// Focus 2): 600 tokens over three tiers, 20 components, and 2,000 consumer
// files that read them, under one web platform with appearance and density
// axes. Deterministic, so a slow run can be reproduced.

import type { Files } from "./helpers.ts";

const RAMPS = ["gray", "blue", "teal", "violet", "green", "amber", "red", "pink", "cyan", "lime"];
const STEPS = 30; // 10 ramps × 30 steps: 300 primitives
const SEMANTIC = 200;
const COMPONENTS = 20;
const PER_COMPONENT = 5; // 100 component tokens
const CONSUMERS = 2000;

const ext = (fields: Record<string, unknown>) => ({ "com.c65llc.airframe": fields });

export function largeProject(): { files: Files; tokens: number; consumers: number } {
  const primitive: Record<string, unknown> = {};
  RAMPS.forEach((ramp, r) => {
    const group: Record<string, unknown> = { $type: "color" };
    for (let i = 1; i <= STEPS; i++) {
      group[String(i * 10)] = {
        $value: { colorSpace: "oklch", components: [Number((0.98 - i * 0.03).toFixed(3)), 0.1, r * 36] },
        $extensions: ext({ tier: "primitive" }),
      };
    }
    primitive[ramp] = group;
  });

  const semantic: Record<string, unknown> = {};
  for (let i = 0; i < SEMANTIC; i++) {
    const ramp = RAMPS[i % RAMPS.length] as string;
    const light = ((i % STEPS) + 1) * 10;
    const dark = (STEPS - (i % STEPS)) * 10;
    semantic[`role${i}`] = {
      $type: "color",
      $value: `{${ramp}.${light}}`,
      $description: `Role ${i}, for the large-project test.`,
      $extensions: ext({ tier: "semantic", modes: { "appearance:dark": `{${ramp}.${dark}}` } }),
    };
  }
  semantic["gap"] = {
    $type: "dimension",
    $value: { value: 8, unit: "px" },
    $extensions: ext({ tier: "semantic", modes: { "density:compact": { value: 4, unit: "px" } } }),
  };

  const component: Record<string, unknown> = {};
  const files: Files = {};
  for (let c = 0; c < COMPONENTS; c++) {
    const id = `widget${c}`;
    const group: Record<string, unknown> = {};
    const owned: string[] = [];
    for (let t = 0; t < PER_COMPONENT; t++) {
      group[`part${t}`] = {
        $type: "color",
        $value: `{role${(c * PER_COMPONENT + t) % SEMANTIC}}`,
        $extensions: ext({ tier: "component", component: id }),
      };
      owned.push(`${id}-part${t}`);
    }
    component[id] = group;
    files[`ds/components/${id}.yaml`] = `id: ${id}\nnoun: Widget ${c}\ntokens: [${owned.join(", ")}]\nowners:\n  - web/src/${id}/**\n`;
  }

  files["airframe.yaml"] = `version: 1
content: ds
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web:
    emit: [css]
    out: {css: web/generated/tokens.css}
    consumers: ["web/src/**/*.css"]
`;
  files["ds/tokens/primitive.tokens.json"] = JSON.stringify(primitive, null, 2) + "\n";
  files["ds/tokens/semantic.tokens.json"] = JSON.stringify(semantic, null, 2) + "\n";
  files["ds/tokens/component.tokens.json"] = JSON.stringify(component, null, 2) + "\n";

  for (let f = 0; f < CONSUMERS; f++) {
    const c = f % COMPONENTS;
    const dir = f % 4 === 0 ? `widget${c}` : `pages/p${f % 50}`;
    const reads = [`var(--role${f % SEMANTIC})`, `var(--role${(f * 7) % SEMANTIC})`, "var(--gap)"];
    if (f % 4 === 0) reads.push(`var(--widget${c}-part${f % PER_COMPONENT})`);
    files[`web/src/${dir}/file${f}.css`] =
      `.c${f} {\n${reads.map((r, i) => `  --x${i}: ${r};`).join("\n")}\n  padding: var(--gap);\n}\n`;
  }
  return { files, tokens: RAMPS.length * STEPS + SEMANTIC + 1 + COMPONENTS * PER_COMPONENT, consumers: CONSUMERS };
}
