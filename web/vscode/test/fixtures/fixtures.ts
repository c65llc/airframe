// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The integration tests' workspaces, built from the repository's
// testdata/demo into a temporary folder for each run, so they never drift
// from the demo and a test's edits never touch the repository. The perf
// workspace (about 600 tokens and 2,000 consumer files) is generated here,
// never committed.

import { createHash } from "node:crypto";
import { cpSync, mkdirSync, readFileSync, symlinkSync, writeFileSync } from "node:fs";
import { join } from "node:path";

/** The token file the tests edit, and the consumer files that read its tokens. */
export const SEMANTIC = "design-system/tokens/semantic.tokens.json";
export const APP_CSS = "web/src/app.css";
export const BUTTON_TSX = "web/src/button/Button.tsx";
export const CONTENT_SWIFT = "apple/Sources/ContentView.swift";

/** A description no hover may render live: a command link, an image that runs script, raw HTML. */
export const HOSTILE_DESCRIPTION =
  "Danger [run](command:workbench.action.closeWindow) <img src=x onerror=alert(1)> <b>bold</b> *star* `tick`";

/** The token the hostile workspace gives HOSTILE_DESCRIPTION. */
export const HOSTILE_TOKEN = "accent";

export interface Fixtures {
  /** Isolated contrast policies for the native authoring suite. */
  contrast: string;
  /** The native Figma drift self-test project, isolated for editor diagnostics. */
  figma: string;
  /** A clean copy of testdata/demo, for the diagnostics suite. */
  single: string;
  /** Inherited contracts and local cross-platform tokens, isolated from the token panel suite. */
  components: string;
  /** Another, for the token features suite. */
  tokens: string;
  /** A copy of testdata/demo opened in Restricted Mode. */
  restricted: string;
  /** testdata/demo with HOSTILE_DESCRIPTION on HOSTILE_TOKEN. */
  hostile: string;
  /** PERF_TOKENS tokens and PERF_FILES consumer files. */
  perf: string;
  /**
   * A folder of three copies of testdata/demo, PANEL_PROJECTS, for the
   * token panel suite: b's accent has another description, so an edit
   * previewed in a is not b's, gone's airframe.yaml is deleted by the
   * suite, evil's config writes its outputs to EVIL_OUTPUTS, and
   * linked's to LINKED_OUTPUT, under a link into its .git (made where the
   * system lets symbolic links be made): the panel must never write
   * either.
   */
  panel: string;
  /**
   * A .code-workspace of two roots, MULTI_FOLDERS: one/ is a copy of
   * testdata/demo, two/ holds another in app/ (a project in a subfolder,
   * with an undeclared reference on disk, MULTI_BROKEN)
   * and loose/, under no project, holding MULTI_STRAY. three/, a third
   * copy beside them, is no root until the suite adds it. Each project's
   * accent and gap have its own description, MULTI_DESCRIPTIONS, so a
   * hover or a completion shows which project answered.
   */
  multiroot: string;
}

/** The panel workspace's projects, by folder. */
export const PANEL_PROJECTS = ["a", "b", "gone", "evil", "linked", "dangling", "names"] as const;
/**
 * names's extra consumer files: one whose name holds a ZWNJ (U+200C, as
 * Persian and Indic names do) and one in a folder named like an NTFS
 * short name. The panel refuses to write such paths, but must read them.
 */
/** The description names's accent has, so the panel shows that it read names. */
export const NAMES_DESCRIPTION = "The accent of the project with odd file names.";
export const NAMES_FILES = ["web/src/\u0645\u06cc\u200c\u0634\u0648\u062f.css", "web/src/git~1/x.css"] as const;
/**
 * dangling's outputs: a file that is a link to its own .git/hooks/pre-commit,
 * and a file under a folder that is a link to .git/hooks/missing, both
 * targets absent, as in a fresh clone.
 */
export const DANGLING_OUTPUTS = ["out.css", "hooks/DesignTokens.swift"] as const;
/** Where linked's config puts its css output: through LINKED_DIR, a symbolic link to its own .git/hooks. */
export const LINKED_OUTPUT = "out/pre-commit";
export const LINKED_DIR = "out";
/** Where evil's config puts its outputs: a git hook and the editor's own folder. */
export const EVIL_OUTPUTS = [".git/hooks/pre-commit", ".vscode/DesignTokens.swift"] as const;
/** The description b's accent has instead of the demo's. */
export const PANEL_B_DESCRIPTION = "Project b's accent.";

/** The multi-root workspace's roots, as its .code-workspace lists them, and the folder the suite adds. */
export const MULTI_FOLDERS = ["one", "two"] as const;
export const MULTI_ADDED = "three";
/** Each multi-root project's description of accent and gap, by the project's folder name. */
export const MULTI_DESCRIPTIONS = {
  one: "Project one's accent.",
  app: "The accent of the project in a subfolder.",
  three: "The accent of the folder added later.",
} as const;
/** The reference two/app's APP_CSS ends with on disk: no project declares it. */
export const MULTI_BROKEN = ".broken { color: var(--inky); }\n";
/** A file under no project, two/loose's, holding MULTI_BROKEN too. */
export const MULTI_STRAY = "two/loose/stray.css";

export const PERF_TOKENS = 600;
export const PERF_FILES = 2000;
/** The perf workspace's file the latency test hovers in. */
export const PERF_FILE = "web/src/f0999.css";

/** buildFixtures copies testdata/demo under out and returns the folders to open. */
export function buildFixtures(testdata: string, out: string): Fixtures {
  const demo = join(testdata, "demo");
  const single = join(out, "single");
  cpSync(demo, single, { recursive: true });
  const figma = join(out, "figma");
  cpSync(join(testdata, "..", "internal", "selftest", "fixtures", "flag", "figma-drift"), figma, { recursive: true });
  const contrast = join(out, "contrast");
  cpSync(demo, contrast, { recursive: true });
  const tokens = join(out, "tokens");
  cpSync(demo, tokens, { recursive: true });
  const restricted = join(out, "restricted");
  cpSync(demo, restricted, { recursive: true });

  const hostile = join(out, "hostile");
  cpSync(demo, hostile, { recursive: true });
  const semantic = JSON.parse(readFileSync(join(hostile, SEMANTIC), "utf8")) as Record<string, { $description?: string }>;
  const accent = semantic[HOSTILE_TOKEN];
  if (!accent) throw new Error(`${SEMANTIC} has no ${HOSTILE_TOKEN}`);
  accent.$description = HOSTILE_DESCRIPTION;
  writeFileSync(join(hostile, SEMANTIC), `${JSON.stringify(semantic, null, 2)}\n`);

  const perf = join(out, "perf");
  buildPerf(perf);

  const panel = join(out, "panel");
  for (const name of PANEL_PROJECTS) cpSync(demo, join(panel, name), { recursive: true });
  const b = JSON.parse(readFileSync(join(panel, "b", SEMANTIC), "utf8")) as Record<string, { $description?: string }>;
  const bAccent = b["accent"];
  if (!bAccent) throw new Error(`${SEMANTIC} has no accent`);
  bAccent.$description = PANEL_B_DESCRIPTION;
  writeFileSync(join(panel, "b", SEMANTIC), `${JSON.stringify(b, null, 2)}\n`);
  const evil = join(panel, "evil", "airframe.yaml");
  const config = readFileSync(evil, "utf8")
    .replace("out: {css: web/src/generated/tokens.css}", `out: {css: ${EVIL_OUTPUTS[0]}}`)
    .replace("swift: apple/Generated/DesignTokens.swift", `swift: ${EVIL_OUTPUTS[1]}`);
  if (!EVIL_OUTPUTS.every((o) => config.includes(o))) throw new Error("the demo's airframe.yaml no longer names the outputs evil moves");
  writeFileSync(evil, config);
  const linked = join(panel, "linked");
  const linkedConfig = join(linked, "airframe.yaml");
  writeFileSync(
    linkedConfig,
    readFileSync(linkedConfig, "utf8").replace("out: {css: web/src/generated/tokens.css}", `out: {css: ${LINKED_OUTPUT}}`),
  );
  mkdirSync(join(linked, ".git", "hooks"), { recursive: true });
  try {
    symlinkSync(join(linked, ".git", "hooks"), join(linked, LINKED_DIR), "dir");
  } catch {
    // Windows without the privilege to make links: the suite skips that test.
  }
  const n = JSON.parse(readFileSync(join(panel, "names", SEMANTIC), "utf8")) as Record<string, { $description?: string }>;
  const nAccent = n["accent"];
  if (!nAccent) throw new Error(`${SEMANTIC} has no accent`);
  nAccent.$description = NAMES_DESCRIPTION;
  writeFileSync(join(panel, "names", SEMANTIC), `${JSON.stringify(n, null, 2)}\n`);
  for (const rel of NAMES_FILES) {
    mkdirSync(join(panel, "names", rel, ".."), { recursive: true });
    writeFileSync(join(panel, "names", rel), ".n { color: var(--accent); }\n");
  }
  const dangling = join(panel, "dangling");
  const danglingConfig = join(dangling, "airframe.yaml");
  writeFileSync(
    danglingConfig,
    readFileSync(danglingConfig, "utf8")
      .replace("out: {css: web/src/generated/tokens.css}", `out: {css: ${DANGLING_OUTPUTS[0]}}`)
      .replace("swift: apple/Generated/DesignTokens.swift", `swift: ${DANGLING_OUTPUTS[1]}`),
  );
  mkdirSync(join(dangling, ".git", "hooks"), { recursive: true });
  try {
    symlinkSync(join(".git", "hooks", "pre-commit"), join(dangling, "out.css"), "file");
    symlinkSync(join(".git", "hooks", "missing"), join(dangling, "hooks"), "dir");
  } catch {
    // As above: the suite skips that test.
  }

  const multi = join(out, "multi");
  for (const [dir, description] of [
    ["one", MULTI_DESCRIPTIONS.one],
    ["two/app", MULTI_DESCRIPTIONS.app],
    [MULTI_ADDED, MULTI_DESCRIPTIONS.three],
  ] as const) {
    const root = join(multi, dir);
    cpSync(demo, root, { recursive: true });
    redescribe(root, description);
  }
  const app = join(multi, "two", "app");
  writeFileSync(join(app, APP_CSS), `${readFileSync(join(app, APP_CSS), "utf8")}${MULTI_BROKEN}`);
  mkdirSync(join(multi, MULTI_STRAY, ".."), { recursive: true });
  writeFileSync(join(multi, MULTI_STRAY), MULTI_BROKEN);
  const multiroot = join(multi, "multi.code-workspace");
  writeFileSync(multiroot, `${JSON.stringify({ folders: MULTI_FOLDERS.map((path) => ({ path })) }, null, 2)}\n`);

  const components = join(out, "components");
  buildComponents(components);
  return { single, tokens, restricted, hostile, perf, panel, multiroot, components, contrast, figma };
}

/** redescribe gives accent and gap, in the project at root, another description. */
function redescribe(root: string, description: string): void {
  const semantic = JSON.parse(readFileSync(join(root, SEMANTIC), "utf8")) as Record<string, { $description?: string }>;
  for (const name of ["accent", "gap"]) {
    const token = semantic[name];
    if (!token) throw new Error(`${SEMANTIC} has no ${name}`);
    token.$description = description;
  }
  writeFileSync(join(root, SEMANTIC), `${JSON.stringify(semantic, null, 2)}\n`);
}

/**
 * buildPerf writes a project of PERF_TOKENS tokens (primitives, semantic
 * colours and dimensions varying on appearance and density, and component
 * tokens over 20 components) and PERF_FILES consumer stylesheets, each
 * reading a handful of them.
 */
export function buildPerf(dir: string): void {
  const put = (rel: string, text: string) => {
    mkdirSync(join(dir, rel, ".."), { recursive: true });
    writeFileSync(join(dir, rel), text);
  };
  put(
    "airframe.yaml",
    `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web:
    emit: [css]
    out: {css: web/generated/tokens.css}
    consumers: ["web/src/**/*.css"]
`,
  );
  const ext = (tier: string, more: Record<string, unknown> = {}) => ({ "com.c65llc.airframe": { tier, ...more } });
  // 100 grey and 100 blue primitives, 40 space primitives.
  const primitive: Record<string, Record<string, unknown>> = { gray: { $type: "color" }, blue: { $type: "color" }, space: { $type: "dimension" } };
  for (let i = 0; i < 100; i++) {
    const l = (0.2 + (0.78 * i) / 99).toFixed(3);
    (primitive["gray"] as Record<string, unknown>)[`${i}`] = { $value: { colorSpace: "oklch", components: [Number(l), 0.004, 250] }, $extensions: ext("primitive") };
    (primitive["blue"] as Record<string, unknown>)[`${i}`] = { $value: { colorSpace: "oklch", components: [Number(l), 0.15, 260] }, $extensions: ext("primitive") };
  }
  for (let i = 0; i < 40; i++) {
    (primitive["space"] as Record<string, unknown>)[`${i}`] = { $value: { value: i * 2, unit: "px" }, $extensions: ext("primitive") };
  }
  // 200 semantic colours on appearance, 60 dimensions on density.
  const semantic: Record<string, unknown> = {};
  for (let i = 0; i < 200; i++) {
    semantic[`role${i}`] = {
      $type: "color",
      $value: `{gray.${i % 100}}`,
      $description: `Semantic colour ${i}.`,
      $extensions: ext("semantic", { modes: { "appearance:dark": `{blue.${99 - (i % 100)}}` } }),
    };
  }
  for (let i = 0; i < 60; i++) {
    semantic[`gap${i}`] = {
      $type: "dimension",
      $value: `{space.${(i % 39) + 1}}`,
      $description: `Gap ${i}.`,
      $extensions: ext("semantic", { modes: { "density:compact": `{space.${i % 39}}` } }),
    };
  }
  // 100 component tokens over 20 components.
  const component: Record<string, unknown> = {};
  for (let c = 0; c < 20; c++) {
    const own: Record<string, unknown> = {};
    for (let k = 0; k < 5; k++) {
      own[`part${k}`] = { $type: "color", $value: `{role${(c * 5 + k) % 200}}`, $extensions: ext("component", { component: `comp${c}` }) };
    }
    component[`comp${c}`] = own;
    put(`design-system/components/comp${c}.yaml`, `id: comp${c}\nnoun: Component ${c}\ntokens: [${[0, 1, 2, 3, 4].map((k) => `comp${c}-part${k}`).join(", ")}]\nowners:\n  - web/src/comp${c}/**\n`);
  }
  put("design-system/tokens/primitive.tokens.json", `${JSON.stringify(primitive, null, 2)}\n`);
  put("design-system/tokens/semantic.tokens.json", `${JSON.stringify(semantic, null, 2)}\n`);
  put("design-system/tokens/component.tokens.json", `${JSON.stringify(component, null, 2)}\n`);
  for (let f = 0; f < PERF_FILES; f++) {
    const c = f % 20;
    const rel = f < 100 ? `web/src/comp${c}/c${f}.css` : `web/src/f${String(f).padStart(4, "0")}.css`;
    const lines = [`.f${f} {`];
    for (let k = 0; k < 8; k++) lines.push(`  --x${k}: var(--role${(f + k * 7) % 200});`);
    lines.push(`  padding: var(--gap${f % 60});`);
    if (f < 100) lines.push(`  color: var(--comp${c}-part${f % 5});`);
    lines.push("}", "");
    put(rel, lines.join("\n"));
  }
}

/** buildComponents creates owned test sources, never real widget implementations. */
function buildComponents(root: string): void {
  const contract = `shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
    depth: {type: integer, default: 0, minimum: 0}
    appearance: {type: enum, default: plain, values: [plain, accent]}
  states:
    disabled: {enabled: false}
  events:
    commit: [text]
`;
  const base: Record<string, string> = {
    "airframe.yaml": "version: 1\ncontent: design-system\n",
    "design-system/components/outline-row.yaml": `id: outline-row\nnoun: Outline row\nvariants: [{id: plain}, {id: accent, description: "", tokens: []}]\n${contract}`,
    "design-system/components/inherited-row.yaml": `id: inherited-row\nnoun: Inherited row\n${contract}`,
    "design-system/components/variant-row.yaml": "id: variant-row\nshared: true\nvariants: [{id: plain}, {id: accent}]\n",
  };
  const sha256 = (text: string) => createHash("sha256").update(text).digest("hex");
  const digest = `sha256:${sha256(Object.keys(base).sort().map(path => `${sha256(base[path] ?? "")}  ${path}\n`).join(""))}`;
  const pin = { name: "foundation", repo: "https://github.com/c65llc/airframe", commit: "a".repeat(40) };
  const files: Record<string, string> = {
    "airframe.yaml": `version: 1
content: design-system
extends:
  name: ${pin.name}
  repo: ${pin.repo}
  commit: ${pin.commit}
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [standard, compact], base: standard, binding: runtime}
  platform: {values: [shared, macos, android], base: shared, binding: runtime}
platforms:
  macos: {emit: [swift], out: {swift: generated/Tokens.swift}}
  android: {emit: [kotlin], out: {kotlin: generated/Colors.kt}, options: {package: example.components, sharedOut: generated/Tokens.kt}}
`,
    "airframe.lock.json": JSON.stringify({ version: 1, extends: { ...pin, digest }, tokens: [] }) + "\n",
    "design-system/components/outline-row.yaml": "id: outline-row\nnoun: Local outline row\nshared: true\ntokens: [gap]\n",
    "design-system/tokens/gap.tokens.json": JSON.stringify({gap: {$type: "dimension", $value: {value: 8, unit: "px"}, $extensions: {"com.c65llc.airframe": {tier: "component", component: "outline-row"}}}}) + "\n",
  };
  for (const [path, text] of Object.entries(base)) files[`.airframe/base/foundation/${path}`] = text;
  for (const [path, text] of Object.entries(files)) {
    mkdirSync(join(root, path, ".."), { recursive: true });
    writeFileSync(join(root, path), text);
  }
}
