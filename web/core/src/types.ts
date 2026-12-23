// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The values the bridge returns, field for field as the Go packages marshal
// them: internal/diag, internal/report, internal/find, internal/lint,
// internal/tokendiff, internal/mcp and internal/wasmbridge. Their JSON tags
// are the source of truth; keep this file in step with them (test/keys.ts
// and the drift test in core.test.ts catch a field one side lacks). Lists
// and maps are never null; a field Go tags omitempty is optional here.

/** A project: file contents keyed by slash path from the project root. */
export type Files = Record<string, string>;

/** diag.Severity. "off" never appears in results. */
export type Severity = "error" | "warn" | "off";

/** diag.Edit: one line a fix replaces. */
export interface Edit {
  file: string;
  line: number;
  old: string;
  new: string;
}

/** diag.Fix: how to clear a finding. */
export interface Fix {
  description: string;
  edits?: Edit[];
}

/** diag.Diagnostic: one finding. */
export interface Diagnostic {
  rule: string;
  severity: Severity;
  file: string;
  /** Where in the file, such as a token's JSON path, or "". */
  path: string;
  /** 1-based; absent when the finding is about the whole file. */
  line?: number;
  col?: number;
  message: string;
  fix?: Fix;
  /** The rule's page, https://airframe.uijig.com/rules/<rule>/; absent on some build findings. */
  docs?: string;
  /** The component the finding is about, for one in its components/<id>.yaml. */
  component?: string;
  /** The token the finding is about, for one at its declaration in a token file. */
  token?: string;
  /** The literal text the finding is about, starting at line:col: a fallback-literal finding's fallback. */
  literal?: string;
}

/** The report `airframe lint --json` prints (diag.WriteJSON). */
export interface LintReport {
  version: 1;
  errors: Diagnostic[];
  warnings: Diagnostic[];
}

/** format: the files `airframe fmt` would rewrite, formatted; errors, when any did not parse, says why. */
export interface FormatResult {
  files: Files;
  errors?: Record<string, string>;
}

/** build: the outputs `airframe build` would write (those that differ), and its findings. */
export interface BuildResult {
  files: Files;
  diagnostics: LintReport;
}

/**
 * exportFigma: the folder Figma's variables import reads, whole: dir is
 * where it goes from the project root, configured whether a platform of
 * airframe.yaml emits figma (else the defaults were used). A project that
 * does not build gives no files, and its findings.
 */
export interface ExportFigmaResult {
  dir: string;
  configured: boolean;
  files: Files;
  diagnostics: LintReport;
}

/**
 * exportSpecimen: every sheet `airframe specimen` writes (colors, type and
 * spacing, one set per fan-out value), at dir, <content>/generated/specimen
 * from the project root. A project that does not load cleanly gives no
 * files, and its findings.
 */
export interface ExportSpecimenResult {
  dir: string;
  files: Files;
  diagnostics: LintReport;
}

/**
 * declareWidget: needs, when set, is the Starboard file to read next and
 * pass back in starboard (starboard.yaml, then its screens.yaml); widgets
 * lists the widgets. With an id, file is the widget's token file, files
 * every file the declaration writes (the token file and the components
 * that list its tokens), minted its tokens, and refused whether the project
 * would have errors with them written, which diagnostics says.
 */
export interface DeclareWidgetResult {
  needs?: string[];
  widgets: { id: string; title: string }[];
  file?: string;
  files?: Files;
  minted?: { name: string; target: string; component?: string }[];
  diagnostics?: LintReport;
  refused?: boolean;
}

/** A treatment to retire, as `airframe retire --treatment` takes it. */
export interface RetireTreatmentRequest {
  /** Kebab-case, as retired.yaml's schema requires. */
  id: string;
  /** Patterns (RE2) consumer files of each adapter (css, swift, kotlin, xaml, cs) must no longer use. */
  spellings: { adapter: string; pattern: string }[];
  ruling?: string;
  marker?: string;
}

/**
 * retireTreatment: `airframe retire --treatment` planned: retired.yaml
 * (file) with the treatment added, in files, and the uses retired-used
 * will then report. A refused retirement has refused (the CLI's message,
 * empty when the project would no longer load and diagnostics says why)
 * and no files.
 */
export interface RetireTreatmentResult {
  file: string;
  files: Files;
  uses: { platform: string; file: string; line: number; col: number; raw: string }[];
  refused?: string;
  diagnostics: LintReport;
}

/** extract: one property a pattern's rules set, as written last. */
export interface ExtractProp {
  name: string;
  value: string;
  /** The Airframe tokens the value reads through var(), by token name. */
  tokens?: string[];
  /** Custom properties it reads that are not tokens, without "--". */
  unknown?: string[];
}

/** extract: one class the board repeats; kind is "" when its name says none. */
export interface ExtractPattern {
  class: string;
  kind: string;
  uses: number;
  line: number;
  props: ExtractProp[];
  /** Whether a component models the pattern's kind. */
  modelled: boolean;
}

/** extract: what airframe extract --json prints for one board. */
export interface ExtractReport {
  board: string;
  patterns: ExtractPattern[];
  problems: string[];
}

/**
 * extract: boards are the HTML boards the comps globs match; report, when a
 * board was named, is what airframe extract --json prints for it.
 */
export interface ExtractResult {
  boards: string[];
  report?: ExtractReport;
}

/**
 * importCSS: `airframe import css` planned. files are the token files it
 * writes (none when failed); existing the targets the project already has,
 * which the CLI overwrites only with --force; stale those of them it does
 * not write, which --force removes. summary is the CLI's last line, and
 * diagnostics its findings (parse, import, then the equivalence check).
 */
export interface ImportCSSResult {
  files: Files;
  existing: string[];
  stale: string[];
  summary: string;
  failed: boolean;
  diagnostics: LintReport;
}

/**
 * rename: `airframe rename old new [--path]`'s plan (no --base) and every
 * file it would write: the changed sources, the edited consumer files and
 * the rebuilt outputs that differ. stale is the colorset folders it leaves
 * stale that hold only what airframe wrote, which the CLI removes and an
 * app host cannot. A refused rename
 * has refused (the CLI's message), its diagnostics and no files; manual
 * items are references left to finish by hand, which the CLI writes only
 * with --allow-manual.
 */
export interface RenameResult {
  old: string;
  new: string;
  oldPath?: string;
  newPath?: string;
  edits: { file: string; line: number; col: number; old: string; new: string }[];
  moves: { file: string; line: number; from: string; to: string; reordered: boolean }[];
  manual: { file: string; line: number; message: string }[];
  files: Files;
  stale: string[];
  /** Stale colorsets the CLI keeps: they hold files airframe did not write (foreign), so they are the user's to look at, not to delete. */
  kept: { dir: string; foreign: string[] }[];
  refused?: string;
  diagnostics: LintReport;
}

/** report.Value: one of a token's values, per mode key ("default" for $value). */
export interface ShownValue {
  key: string;
  /** The value in CSS spelling: var(--target) for an alias, oklch(from var(--source) …) for a derived (relative) colour. */
  value: string;
  /** The alias chain, from the token to the literal; a derived colour's source is on it as an alias target is. */
  chain: string[];
  resolved?: string;
  /** Why the chain stops short. */
  problem?: string;
}

/** report.Token: a token as `airframe show --json` prints it. */
export interface ShownToken {
  name: string;
  tier: string;
  component: string;
  type: string;
  description: string;
  /** The base it is declared in, by name, when airframe.yaml extends one. Absent for the app's own. */
  layer?: string;
  values: ShownValue[];
}

/** report.Ruling: a component's ruling and its status. */
export interface Ruling {
  ref: string;
  status: string;
  supersededBy?: string;
  /** What the ruling rules on, when its record says. */
  noun?: string;
  /** For a missing ruling, the reference with the closest name, if any is close. */
  nearest?: string;
}

/** report.Variant: one of a component's named forms and the owned tokens it reads. */
export interface ComponentVariant {
  id: string;
  description: string;
  tokens: string[];
}

/** Authored variant fields retain omission versus explicit empty values. */
export interface ComponentVariantDefinition { id: string; description?: string; tokens?: string[]; }

/** report.ComponentToken: a token a component owns. */
export interface ComponentToken {
  name: string;
  tier: string;
}

/** report.ConsumerFile: a consumer file that reads a component's tokens. */
export interface ConsumerFile {
  file: string;
  references: number;
}

/** report.Component: a component as `airframe show --component --json` prints it. */
export interface RuntimeProperty { type: "string" | "boolean" | "integer" | "enum"; default: string | boolean | number; values?: string[]; minimum?: number; }
export interface RuntimeContract { properties: Record<string, RuntimeProperty>; states?: Record<string, Record<string, string | boolean | number>>; events?: Record<string, string[]>; transitions?: Record<string, string>; }
export interface Component {
  /** Effective component source; inherited paths are read-only. */
  file?: string;
  /** No local component file exists yet. The first edit creates one. */
  inherited?: boolean;
  /** Shared base that supplies a runtime contract. */
  contractInheritedFrom?: string;
  contractIsOverride?: boolean;
  contract?: RuntimeContract;
  id: string;
  noun: string;
  description: string;
  /** Effective HTTPS Figma component or component-set node URL, when mapped. */
  figma?: string;
  /** Local story mapping when the component opts into Storybook generation. */
  storybook?: { framework: "react" | "web-components" | "vue3" | "svelte"; component: string; stories: string };
  /** The first of rulings (an empty ref when there are none), for readers of one ruling. */
  ruling: Ruling;
  /** Every ruling the component answers to, in file order. */
  rulings: Ruling[];
  variants: ComponentVariant[];
  /** Shared base with an explicit variants declaration, including an empty one. */
  variantsInheritedFrom?: string;
  variantsIsOverride?: boolean;
  /** Authored order and field omissions; absent when no variants key exists. */
  variantDefinitions?: ComponentVariantDefinition[];
  shared: boolean;
  hostedBy: string;
  hosts: string[];
  tokens: ComponentToken[];
  owners: string[];
  /** Platform to implementation file, or "n/a: reason". */
  implementations: Record<string, string>;
  /** Platform to the files that read the component's tokens. */
  consumers: Record<string, ConsumerFile[]>;
}

/** components: every component as show --component prints it, and the configured platforms in config order. */
export interface ComponentsResult {
  platforms: string[];
  components: Component[];
}

/** show's result, as MCP's airframe_show: the record, then its recordVersion. */
export type Shown = (ShownToken | Component) & { recordVersion: string };

/** find.Hit: one ranked token. */
export interface Hit {
  name: string;
  tier: string;
  type: string;
  value: string;
  description: string;
  score: number;
  /** With file: why the file may read it. */
  why?: string;
}

/** report.UsageRef: one consumer read of a token. */
export interface UsageRef {
  platform: string;
  file: string;
  line: number;
  col: number;
  raw: string;
  via: string;
  /** For a component token that is not shared: whether file is one of its owners. */
  owner?: boolean;
  /** For a shared component's token. */
  shared?: boolean;
}

/** report.UsageAlias: a token whose value aliases this one directly. */
export interface UsageAlias {
  name: string;
  key: string;
  /** The composite part (fontSize, color …) that aliases it; absent when the whole value does. */
  part?: string;
  file: string;
  line: number;
}

/** report.Usages: `airframe usages --json`. */
export interface Usages {
  name: string;
  tier: string;
  component: string;
  references: UsageRef[];
  aliasedBy: UsageAlias[];
  /** Present when requested: active downstream dependencies by effective context. */
  impact?: UsageImpact[];
}

/** One context's downstream dependencies; values may change when the selected token changes. */
export interface UsageImpact {
  context: string;
  tokens: {
    name: string;
    tier: string;
    component: string;
    /** One deterministic shortest chain, starting at the selected token. */
    chain: string[];
    references: UsageRef[];
  }[];
}

/** canRead: whether a consumer file may read a token, and why. */
export interface CanReadResult {
  allowed: boolean;
  why: string;
}

/** A contrast policy record, including policies that produce no matrix cells. */
export interface ContrastRule {
  id: string;
  /** Its source path; inherited records are read-only. */
  file: string;
  inherited: boolean;
  /** Version of this record, independent of unrelated rules in its source. */
  recordVersion: string;
  /** Original schema fields, retaining scalar/list background and axis forms. */
  set: Record<string, unknown>;
}

/** A planned local contrast edit; the caller applies its source/output transaction. */
export interface ContrastRuleSetArgs {
  id: string;
  /** Changed id, fg, bg, min or forEach fields; null removes a field. */
  set?: Record<string, unknown>;
  /** Create requires a new ID and cannot include baseVersion. */
  create?: boolean;
  /** Remove cannot include create or set. */
  remove?: boolean;
  /** Refuse an edit when this rule has changed since it was read. */
  baseVersion?: string;
}

/** lint.ContrastCell: one declared contrast pair in one context. */
export interface ContrastCell {
  invariant: string;
  fg: string;
  /** The layer fg sits on: the invariant's only bg token, or the top of its stack. */
  bg: string;
  /** For a stacked bg, every layer, bottom first, as invariants.yaml lists them. */
  stack?: string[];
  /** For a stacked bg, the colour its layers composite to in sRGB, as #rrggbb. */
  composite?: string;
  /** The mode key of the invariant's forEach axes, such as "appearance:dark"; "" for none. */
  context: string;
  ratio: number;
  /** The ratio as contrast-below's finding writes it, such as "2.04:1". */
  ratioText: string;
  min: number;
  pass: boolean;
  /** Why the cell has no ratio (its bottom layer is translucent there); such a cell has ratio 0 and does not pass. */
  problem?: string;
  /** Every token the pair's colours come from in this context, through their aliases. Given with repairs only. */
  reads?: string[];
  /** The nearest passing lightness at the editor's 0.001 increment, or, where none passes, the colour of alias. */
  repair?: {
    modeKey: string;
    aliasChain: string[];
    target?: string;
    lightness: number;
    chroma: number;
    hue: number;
    alpha: number;
    ratio: number;
    ratioText: string;
    /** The nearest passing token to alias instead (path is dotted), for a foreground whose tier reads others: a literal there is a lint error. */
    alias?: { token: string; path: string; ratio: number; ratioText: string };
  };
}

/** tokendiff.Side: a git ref, or (always, from the bridge) a working tree. */
export type DiffSide = { workingTree: true } | { ref: string; commit: string; missing?: boolean };

/** tokendiff.Value: a token's resolved value in one context, or why it has none. */
export interface DiffValue {
  value?: string;
  /** A colour's sRGB hex. */
  hex?: string;
  error?: string;
}

/** tokendiff.Token: an added or removed token with its base value. */
export interface DiffToken {
  name: string;
  type: string;
  tier?: string;
  component?: string;
  value: DiffValue;
}

/** tokendiff.Rename: a guess that a removed token became an added one. */
export interface DiffRename {
  from: string;
  to: string;
}

/** tokendiff.Change as it marshals: by kind. */
export type DiffChange =
  | { kind: "value"; context: string; before: DiffValue; after: DiffValue }
  | { kind: "retired"; before: boolean; after: boolean }
  | { kind: "type" | "tier" | "component" | "xaml" | "description"; before: string; after: string };

/** tokendiff.Changed: a token both sides have, with its changes. */
export interface DiffChanged {
  name: string;
  changes: DiffChange[];
  propagatedFrom?: string;
}

/** tokendiff.Report: `airframe diff --format json`. */
export interface DiffReport {
  version: 1;
  from: DiffSide;
  to: DiffSide;
  added: DiffToken[];
  removed: DiffToken[];
  renamed: DiffRename[];
  changed: DiffChanged[];
}

/** A specimen sheet. */
export type Sheet = "colors" | "type" | "spacing";

/**
 * tokenSet's and componentSet's result: what the edit would write, never
 * written. files are the changed sources and generated the outputs build
 * would regenerate, each whole; lint is the report of the project they
 * leave; refused says why a write would be refused (generated is then
 * empty).
 */
export interface EditResult {
  /** The sources the edit changes, whole. */
  files: Files;
  /** The outputs build would regenerate, whole. */
  generated: Files;
  /** The core's unified diff of each file in files and generated, from what is there now (from /dev/null for a new file). */
  diffs: Files;
  lint: LintReport;
  /** How the edit changes lint's findings. */
  lintDelta: LintDelta;
  refused?: string;
}

/** The findings an edit would add, and those it would remove (a finding is the same by rule, severity, file, path and message). */
export interface LintDelta {
  added: Diagnostic[];
  removed: Diagnostic[];
}

/** A token edit, as airframe_token_set takes it without preview, format and baseVersion. */
export interface TokenSetArgs {
  /** The token name, with - or the DTCG path's . */
  name: string;
  /** Each key to its new value; null removes it ($value, $type, $description, tier, component, emit, retired, xaml, density.<v>, modes.<key>, names.<format>). */
  set: Record<string, unknown>;
  create?: boolean;
  /** With create: the DTCG path, dotted. */
  path?: string;
  /** With create: the base token file. */
  file?: string;
}

/** A component edit, as airframe_component_set takes it without preview, format and baseVersion. */
export interface ComponentSetArgs {
  id: string;
  /** Each key to its new value; null removes it (noun, description, ruling, tokens, variants, owners, implementations[.<platform>], hostedBy, shared). */
  set: Record<string, unknown>;
  create?: boolean;
}

/**
 * wasmbridge.Scope: which of a folder's files the project reaches, asked
 * with airframe.yaml in full and every other listed path (read, or ""). A
 * host lists walk's directories, looks for named, reads read in full (an
 * output of outputs may be skipped when large), gives present as "", and
 * asks again until nothing new comes.
 */
export interface ScopeResult {
  /** The content root, cleaned; "" when airframe.yaml is not there or does not load. */
  content: string;
  walk: string[];
  named: string[];
  read: string[];
  present: string[];
  outputs: string[];
}

/** A mode context: one value per axis it names; an axis left out is at its base. */
export type Context = Record<string, string>;

/** One configured axis, as values reports it. */
export interface ValuesAxis {
  /** File-backed base axes require a declaration in the local project. */
  requiresLocalDefinition?: boolean;
  /** Base defining this axis, including axes with a local override. */
  inheritedFrom?: string;
  /** A local definition overrides the inherited axis. */
  isOverride?: boolean;
  /** Authored axis definition, including selectors and file-backed values. */
  definition?: Record<string, unknown>;
  /** Native-only axes can constrain a base value independently of shared inheritance. */
  explicitBase?: boolean;
  name: string;
  values: string[];
  /** The value $value is; the config defaults it to the first value. */
  base?: string;
  /** "runtime" or "build". */
  binding: string;
  /** "accent" for an accent axis. */
  group?: string;
  /** A platform fans its outputs out over this axis. */
  fanOut?: boolean;
}

/** One name an emitter writes for a token; key is "" for its base name, else the variant (density=compact, layer1 …). */
export interface EmitName {
  platform: string;
  format: string;
  key: string;
  name: string;
}

/** One token as values reports it: its value in each requested context, in order. */
export interface ValuesToken {
  name: string;
  /** The DTCG path. */
  path: string[];
  tier: string;
  component: string;
  type: string;
  description: string;
  retired: boolean;
  /** The base it is declared in, by name, when airframe.yaml extends one: read-only to the app. Absent for the app's own. */
  layer?: string;
  /** The file of its base declaration (a base's under extends/<name>/). */
  file: string;
  /** The 1-based line of its base declaration in file. */
  line: number;
  /** Its own fields as tokenSet's set takes them ($value and modes.<key> as DTCG JSON, $description, component, emit, retired, figma.scopes, names.<format>); $type and tier, which may be inherited, are left out. */
  set: Record<string, unknown>;
  /** The axes a mode key it can reach names, in config order. */
  varies: string[];
  values: DiffValue[];
  /** The authored value selected for each requested context, when origins were requested. */
  origins?: { mode: string; file: string; line: number }[];
  names: EmitName[];
  /** Whether values' file may read it, as canRead says; set only when a file was given. */
  readable?: CanReadResult;
  /** Whether its curve stands for a spring in each requested context: SwiftUI and Compose play it by its own physics there, whatever the transition's duration. Absent when it never does. */
  springs?: boolean[];
}

/**
 * values: every token resolved in each requested context, with the axes,
 * the specimen sheet sets (the variant specimen takes; "" when the project
 * does not fan out) and, for a file, whether it may read each token.
 */
export interface ValuesResult {
  axes: ValuesAxis[];
  sheets: string[];
  tokens: ValuesToken[];
  usageCounts?: Record<string, number>;
  usageError?: string;
}

/** values' options. */
export interface ValuesOptions {
  /** Count direct consumer reads in one project scan. */
  usageCounts?: boolean;
  /** Include which authored value supplies each requested context, before following an alias. */
  origins?: boolean;
  /** The contexts to resolve each token in. */
  contexts?: Context[];
  /** A consumer file, from the project root: say whether it may read each token. */
  file?: string;
}

/** find's options, as airframe_find takes them. */
export interface FindOptions {
  /** A consumer file, from the project root: keep only the tokens it may read. */
  file?: string;
  type?: string;
  limit?: number;
  retired?: boolean;
}

/**
 * refs: one token reference in a consumer file, as the consumer scanner
 * finds it. line is 1-based; col and endCol are 1-based UTF-16 columns (an
 * editor's unit), endCol just past raw. token is "" when the reference
 * resolves to none; via is "direct" or "wrapper:<root>".
 */
export interface Ref {
  line: number;
  col: number;
  endCol: number;
  /** The text as written: --accent, DesignTokens.accent, DesignAccent, theme.space.small. */
  raw: string;
  token: string;
  via: string;
  platform: string;
}

/**
 * complete: a token the file may read (canRead), written as the file's
 * adapter reads it. spelling is the whole reference (var(--x),
 * DesignTokens.x, {ThemeResource X}, Resources["X"], root.member) and
 * stems the text that opens one, which a completion follows.
 */
export interface Completion {
  token: string;
  spelling: string;
  stems: string[];
  /** "direct", or "wrapper:<root>" for a read through a wrapper root. */
  via: string;
  tier: string;
  type: string;
  description: string;
  /** Its base value, in CSS spelling, as values gives it. */
  value: string;
  /** A colour's sRGB hex. */
  hex?: string;
}

/**
 * triggers: where one adapter's references open. extensions are the file
 * extensions it reads; opens the text that opens a reference (after the
 * naming template's type part for swift and kotlin), with which every stem
 * complete gives for it ends; triggers the characters that start
 * completion, the last of each open.
 */
export interface AdapterOpener {
  adapter: string;
  extensions: string[];
  opens: string[];
  triggers: string[];
}

/** triggers: where a read through a wrapper root opens (after the root), in a file of any type. */
export interface WrapperOpener {
  opens: string[];
  triggers: string[];
}

/**
 * triggers: where references open, for an editor's completion, from the
 * adapters' own definitions, so an adapter added to the core is completed
 * without the editor knowing its syntax. The same for every project.
 */
export interface TriggersResult {
  adapters: AdapterOpener[];
  wrapper: WrapperOpener;
}

/**
 * literals: a token whose base value equals the literal asked about (by
 * the equality fallback-literal uses), with the reference that would
 * replace it in the file; those the file may read come first.
 */
export interface Literal {
  token: string;
  spelling: string;
  tier: string;
  value: string;
  hex?: string;
  readable: CanReadResult;
}

/**
 * gamut: what one format of one platform writes for a colour. written is
 * exactly what lands in the output (oklch() for css; the P3 components for
 * colorsets, as "red … green … blue … alpha …"; Color(…) for kotlin;
 * #AARRGGBB for xaml). gamut is the gamut option that maps it ("" for css,
 * where the browser maps it). clipped is true when the colour lies outside
 * the space the format writes, so it had to be mapped; deltaE is then the
 * OKLab difference (deltaEOK) between the colour and what is written.
 */
export interface GamutRow {
  platform: string;
  format: string;
  gamut: string;
  written: string;
  clipped: boolean;
  deltaE?: number;
}

/**
 * gamut: one colour, rounded as the emitters write it: its OKLCH spelling
 * (as the CSS emitter writes it), its DTCG $value (an oklch colour object,
 * what a token holding it has), whether it lies in sRGB and in Display P3,
 * and each platform's row.
 */
export interface GamutResult {
  oklch: string;
  /** Its nearest sRGB colour as #rrggbb, alpha aside: what a system colour picker takes. */
  hex: string;
  value: { colorSpace: "oklch"; components: [number, number, number]; alpha?: number };
  inSRGB: boolean;
  inP3: boolean;
  platforms: GamutRow[];
}

/** A colour gamut reads: a DTCG colour $value object (oklch, or srgb by components or by hex alone), or a CSS colour string (hex, rgb(), hsl(), oklch() …). */
export type ColorInput = string | { colorSpace: string; components?: number[]; alpha?: number; hex?: string };

/** One tool the agent chat panel offers a model (internal/mcp AgentTool): the MCP server's own. */
export interface AgentTool {
  name: string;
  title: string;
  description: string;
  /** The JSON Schema of the tool's arguments. */
  inputSchema: Record<string, unknown>;
  /** The tool changes files; its changes are proposals the user applies. */
  writes: boolean;
}

/** What the panel tells a model: the server's instructions, the fence rule and the tools. */
export interface AgentCatalog {
  instructions: string;
  fenceRule: string;
  tools: AgentTool[];
}

/** One item of an MCP tool result: text, or an image as base64 data. */
export interface AgentContent {
  type: "text" | "image";
  text?: string;
  data?: string;
  mimeType?: string;
}

/**
 * One tool call run on the files the page holds: the MCP result the model
 * sees and the files the call would change (null: removed). Nothing is
 * written; the panel shows the changes for the user to apply.
 */
export interface AgentResult {
  content: AgentContent[];
  isError: boolean;
  changes: Record<string, string | null>;
  /** The changed files that are build outputs an edit rebuilt, not sources. */
  generated?: string[];
  /** The call's audit line, as the MCP server logs one. */
  audit?: string;
}
