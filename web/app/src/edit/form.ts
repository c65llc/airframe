// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The edit forms' logic. A form starts from the record's fields as the
// core reports them (values' set for a token, components for a component),
// and an edit sends tokenSet or componentSet only the fields the user
// changed: a field left alone is never rewritten, whatever its spelling in
// the file. The edit itself, its diff and its lint delta are the core's.

import type { Component, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";
import type { AliasSource } from "./ValueEditor.tsx";
import { duplicateContractNames, roundedContractNumber } from "./runtime-contract-draft.ts";

/**
 * json: DTCG JSON (an alias in quotes); text: a string; list: comma
 * separated; lines: one per line; bool: "true" or "false".
 */
export type FieldKind = "json" | "text" | "list" | "lines" | "bool";

/**
 * value: a token's value in each value of the main axis, side by side;
 * fields: what most edits touch; density and modes: its other variations;
 * details and names: what a token rarely changes, folded away; contract
 * and platforms: a component's runtime contract and its implementations.
 */
export type FieldGroup = "value" | "fields" | "density" | "modes" | "details" | "names" | "contract" | "platforms";

export interface Field {
  /** The set key: $value, modes.<key>, implementations.<platform> … */
  key: string;
  label: string;
  kind: FieldKind;
  /** The field's starting text. */
  initial: string;
  /** Where the form puts it. */
  group: FieldGroup;
  /** The token type of a value field, whose typed controls stand in for the raw text. */
  valueType?: string;
  /** The names a list field picks from, instead of a comma-separated line. */
  options?: string[];
  /** The value of the main axis a "value" field is for, such as "dark". */
  context?: string;
  /** Shown whatever its group's fold: the author asked for it. */
  added?: boolean;
  /** The names a text field takes, in a menu: any other text would be refused. */
  menu?: string[];
  /** What every name of a lines field starts with in the file, which the form leaves out and puts back. */
  prefix?: string;
  /** Emptying it removes the key; false for $value, which every token has. */
  removable: boolean;
  hint?: string;
  /** Preserve this draft but do not validate/send it while another field selects an alternate operation. */
  inactiveWhen?: { key: string; value: string };
  /** Owned token choices for component variant definition controls. */
  ownedTokens?: string[];
  /** A colour token's value field ($value, or a mode's): the form offers the colour picker for it. */
  color?: boolean;
  /** The token's resolved base value, as the core spells it (oklch()): where the picker starts when the field holds an alias. */
  resolved?: string;
  /** A lines field whose one line is sent as a string, not a list: a component's ruling. */
  oneAsString?: boolean;
  /** Values the form suggests for a text field (a tier, a component, a widget); any other text is still accepted. */
  choices?: string[];
  /** The tokens a value field may use, and what each resolves to in the field's context. */
  aliases?: AliasSource;
  /** The value of every axis where a value field applies: its own, and the base of the others. */
  applies?: Readonly<Record<string, string>>;
}

/** The tiers the core knows by name; a project may use others, which the form keeps. */
export const TIERS = ["primitive", "semantic", "component"] as const;

/** Choices for a token's form, drawn from the project's other tokens. */
export interface TokenChoices {
  components: string[];
  widgets: string[];
  /** DTCG paths of the tokens a value of each type may alias: that type, not the token itself. */
  aliases: Readonly<Record<string, readonly string[]>>;
}

/** readsOf is the DTCG paths a token's own values take, aliases anywhere in them. */
function readsOf(token: ValuesToken): string[] {
  const values = Object.entries(token.set).filter(([key]) => key === "$value" || key.startsWith("modes.")).map(([, value]) => value);
  return [...JSON.stringify(values).matchAll(/"\{([^{}"]+)\}"/g)].flatMap(([, path]) => path ?? []);
}

/** dependents is the paths of token and of every token that takes its value from it, however many aliases on: one it aliased would lead back to itself. */
function dependents(token: ValuesToken, tokens: readonly ValuesToken[]): Set<string> {
  const reads = new Map(tokens.map((t) => [t.path.join("."), readsOf(t)]));
  const found = new Set([token.path.join(".")]);
  // A set's iterator goes on to what is added during the walk.
  for (const path of found) for (const [reader, read] of reads) if (read.includes(path)) found.add(reader);
  return found;
}

/** isAbove reports whether tier sits over other: a primitive that read a component token would turn the tiers round. */
function isAbove(tier: string, other: string): boolean {
  const order: readonly string[] = TIERS;
  return order.includes(other) && order.indexOf(tier) > order.indexOf(other);
}

/** tokenChoices gathers the components and widgets the project's tokens name, and the tokens this one may alias, sorted. */
export function tokenChoices(token: ValuesToken, tokens: readonly ValuesToken[]): TokenChoices {
  const sorted = (values: Iterable<string>) => [...new Set(values)].filter((value) => value !== "").sort();
  const aliases: Record<string, string[]> = {};
  const readers = dependents(token, tokens);
  for (const t of tokens) {
    if (!readers.has(t.path.join(".")) && !t.retired && !isAbove(t.tier, token.tier)) (aliases[t.type] ??= []).push(t.path.join("."));
  }
  for (const paths of Object.values(aliases)) paths.sort();
  return {
    aliases,
    components: sorted(tokens.map((t) => t.component)),
    widgets: sorted(tokens.map((t) => t.set["widget"]).filter((w): w is string => typeof w === "string")),
  };
}

/** The axis whose values get a field each, whether or not the token has one yet. */
const DENSITY = "density";
/** The axis a colour is read across first: light beside dark. */
const APPEARANCE = "appearance";

/** The output formats a token can be limited to, as people call them. */
const FORMATS = [
  ["css", "CSS", false], ["swift", "Swift", true], ["kotlin", "Kotlin", true], ["xaml", "XAML", true],
  ["json", "JSON", false], ["colorsets", "Color sets", false], ["tokens-studio", "Tokens Studio", false], ["figma", "Figma", false],
  ["resolver", "Resolver", false],
  ["storybook", "Storybook", false],
  ["sketch", "Sketch", false],
] as const;

/** formatLabel is an output format as people call it. */
export function formatLabel(format: string): string {
  return FORMATS.find(([id]) => id === format)?.[1] ?? format;
}

/** The types whose value usually differs between light and dark. */
const BY_APPEARANCE: ReadonlySet<string> = new Set(["color", "shadow", "gradient"]);
/** The axis a movement is read across first: as designed beside reduced. */
const MOTION = "motion";
/** The types whose value usually differs where less motion is asked for, and never between light and dark. */
const BY_MOTION: ReadonlySet<string> = new Set(["transition", "duration", "cubicBezier"]);

/** mainAxisFor is the axis whose values a token's form shows side by side: the one its type is read across, or one it already differs on. */
function mainAxisFor(t: ValuesToken, axes: readonly ValuesAxis[]): ValuesAxis | undefined {
  const named = (name: string) => axes.find((a) => a.name === name);
  if (BY_MOTION.has(t.type)) return named(MOTION);
  const hasDark = Object.keys(t.set).some((key) => key.startsWith(`modes.${APPEARANCE}:`) && !key.includes("+"));
  return BY_APPEARANCE.has(t.type) || hasDark ? named(APPEARANCE) : undefined;
}

/** baseValue is the value of axis that $value is. */
export function baseValue(axis: ValuesAxis): string {
  return axis.base ?? axis.values[0] ?? "";
}

/** fieldContext is the context a value field's own value applies in, as values takes one: {} for the base. */
export function fieldContext(key: string): Record<string, string> {
  if (!key.startsWith("modes.")) return {};
  return Object.fromEntries(key.slice("modes.".length).split("+").map((part) => {
    const at = part.indexOf(":");
    return [part.slice(0, at), part.slice(at + 1)];
  }));
}

/** inheritedFrom is the value field an emptied one takes its value from, given each field's text: the most specific of the others that apply in its context, as the core picks one. */
export function inheritedFrom(fields: readonly Field[], field: Field, text: (field: Field) => string): Field | undefined {
  const pairs = (key: string) => Object.entries(fieldContext(key));
  return fields
    .filter((other) => other.key !== field.key && other.applies !== undefined && text(other).trim() !== ""
      && pairs(other.key).every(([axis, value]) => field.applies?.[axis] === value))
    .sort((a, b) => pairs(b.key).length - pairs(a.key).length || (a.key < b.key ? -1 : 1))[0];
}

const capital = (word: string): string => word.charAt(0).toUpperCase() + word.slice(1);

/** contextLabel is a mode key in words: "density:compact+platform:ios" as "Compact, ios". */
export function contextLabel(key: string): string {
  return capital(Object.values(fieldContext(key.startsWith("modes.") ? key : `modes.${key}`)).join(", "));
}

function toText(kind: FieldKind, v: unknown, indentation?: number): string {
  if (v === undefined || v === null) return kind === "bool" ? "false" : "";
  switch (kind) {
    case "json":
      return JSON.stringify(v, null, indentation);
    case "list":
      return (v as string[]).join(", ");
    case "lines":
      return (v as string[]).join("\n");
    case "bool":
      return v === true ? "true" : "false";
    case "text":
      return String(v);
  }
}

const JSON_HINT = 'DTCG JSON: an alias in quotes, such as "{gray.50}", or a literal object';

/** hasOwnControls reports whether a JSON field has controls of its own, so its text is the second way in, folded away. */
export function hasOwnControls(field: Pick<Field, "key" | "valueType">): boolean {
  return field.valueType !== undefined || field.key === "variants" || field.key.startsWith("contract.");
}

/** tokenFields offers writable metadata, native names and configured or added contexts. */
export function tokenFields(t: ValuesToken, axes: ValuesAxis[], addedModes: string[] = [], choices?: TokenChoices, css: (path: string, key: string) => string | undefined = () => undefined, isSpring: (path: string, key: string) => boolean = () => false): Field[] {
  const f = (key: string, label: string, kind: FieldKind, value: unknown, extra: Partial<Field> = {}): Field => ({
    key,
    label,
    kind,
    initial: toText(kind, value),
    group: "fields",
    removable: true,
    ...extra,
  });
  // A colour token's value fields get the colour picker, which starts from
  // the field's literal or, for an alias, the token's resolved base value.
  const value = (key: string): Partial<Field> => ({
    valueType: t.type,
    ...(t.type === "color" ? { color: true, ...(t.values[0]?.value ? { resolved: t.values[0].value } : {}) } : {}),
    aliases: { paths: (type) => choices?.aliases[type] ?? [], css: (path) => css(path, key), isSpring: (path) => isSpring(path, key), inherited: () => css(t.path.join("."), key) },
    applies: { ...Object.fromEntries(axes.map((axis) => [axis.name, baseValue(axis)])), ...fieldContext(key) },
  });
  const valueHint = t.type === "dimension"
    ? 'DTCG JSON: {"value":16,"unit":"px"} or an alias such as "{space.2}". Units: px or rem.'
    : JSON_HINT;
  const main = mainAxisFor(t, axes);
  const fields: Field[] = [
    f("$value", "Value", "json", t.set["$value"], { removable: false, group: "value", hint: valueHint, ...value("$value"), ...(main ? { context: baseValue(main) } : {}) }),
    f("$description", "Description", "text", t.set["$description"]),
    f("$type", "Type", "text", t.type, { group: "details" }),
    f("tier", "Tier", "text", t.tier, { group: "details", hint: "primitive, semantic or component", choices: [...TIERS] }),
    f("component", "Component", "text", t.set["component"], {
      group: "details",
      hint: "The component that owns it, for a component-tier token",
      ...(choices && choices.components.length > 0 ? { choices: choices.components } : {}),
    }),
    f("widget", "Widget", "text", t.set["widget"], {
      group: "details",
      hint: "The reusable layout widget that owns this token, if any",
      ...(choices && choices.widgets.length > 0 ? { choices: choices.widgets } : {}),
    }),
    f("emit", "Written for", "list", t.set["emit"], { group: "details", options: FORMATS.map(([id]) => id), hint: "Every format when none is ticked" }),
    f("retired", "Retired", "bool", t.set["retired"], { group: "details" }),
  ];
  // xaml is the XAML resource type of a dimension token, and the core
  // refuses it on any other, so only a dimension's form offers it.
  if (t.type === "dimension") {
    fields.push(f("xaml", "XAML", "text", t.set["xaml"], { group: "details", hint: "thickness or cornerRadius, for Padding or CornerRadius; empty for x:Double" }));
  }
  fields.push(f("figma.scopes", "Figma scopes", "json", t.set["figma.scopes"], {
    group: "details",
    hint: 'JSON array of canonical Figma scope names (for example ["GAP"] on a dimension). [] explicitly selects no scopes; clear the field to infer scopes.',
  }));
  for (const [format, label, customizable] of [...FORMATS].sort((a, b) => Number(b[2]) - Number(a[2]))) {
    fields.push(f(`names.${format}`, `${label} name`, "text", t.set[`names.${format}`], {
      group: "names",
      hint: customizable
        ? "Emitted name; leave empty to use the generated name"
        : "Only the generated spelling is supported for this format; leave empty to use it",
    }));
  }
  for (const v of main?.values ?? []) {
    if (!main || v === baseValue(main)) continue;
    const key = `modes.${main.name}:${v}`;
    fields.push(f(key, `${capital(v)} value`, "json", t.set[key], { group: "value", hint: valueHint, context: v, ...value(key) }));
  }
  const density = axes.find((a) => a.name === DENSITY);
  const modeKeys = Object.keys(t.set)
    .filter((k) => k.startsWith("modes."))
    .sort();
  if (density) {
    for (const v of density.values) {
      if (v === density.base) continue;
      const key = `modes.${DENSITY}:${v}`;
      fields.push(f(key, `${capital(v)} value`, "json", t.set[key], { group: "density", hint: valueHint, ...value(key) }));
    }
  }
  for (const axis of axes) {
    // A duration is the same in light and dark: only one that says otherwise shows it.
    if (axis.name === APPEARANCE && BY_MOTION.has(t.type)) continue;
    for (const value of axis.values) {
      if (value !== (axis.base ?? axis.values[0])) modeKeys.push(`modes.${axis.name}:${value}`);
    }
  }
  modeKeys.push(...addedModes.map((key) => `modes.${key}`));
  for (const key of [...new Set(modeKeys)].sort()) {
    if (fields.some((x) => x.key === key)) continue;
    fields.push(f(key, `${contextLabel(key)} value`, "json", t.set[key], { group: "modes", hint: valueHint, ...value(key), ...(addedModes.includes(key.slice("modes.".length)) ? { added: true } : {}) }));
  }
  return fields;
}


/** modeKey builds a legal, canonical context; omitted choices inherit; explicit base choices remain constraints. */
export function modeKey(axes: ValuesAxis[], choices: Record<string, string>): string | null {
  if (Object.keys(choices).some((name) => !axes.some((axis) => axis.name === name))) return null;
  const parts: string[] = [];
  for (const axis of axes) {
    const choice = choices[axis.name];
    if (!choice) continue;
    if (!axis.values.includes(choice)) return null;
    if (choice === (axis.base ?? axis.values[0]) && !axis.explicitBase) return null;
    parts.push(`${axis.name}:${choice}`);
  }
  return parts.length ? parts.sort().join("+") : null;
}

/** componentFields is a component's form: every field componentSet takes, and an implementation per configured platform. */
export function componentFields(c: Component, platforms: string[], tokenNames: readonly string[] = [], componentNames: readonly string[] = []): Field[] {
  const f = (key: string, label: string, kind: FieldKind, value: unknown, hint?: string): Field => ({
    key,
    label,
    kind,
    initial: toText(kind, value, 2),
    group: key.includes("ontract") ? "contract" : key.startsWith("implementations.") ? "platforms" : "fields",
    removable: true,
    ...(hint ? { hint } : {}),
  });
  return [
    f("noun", "Noun", "text", c.noun),
    f("description", "Description", "text", c.description),
    {
      ...f("ruling", "Gantry rulings", "lines", c.rulings.map((r) => r.ref.replace(/^@ruling:/, "")), "The ID of each ruling that governs it, one per line"),
      oneAsString: true,
      prefix: "@ruling:",
    },
    { ...f("tokens", "Tokens", "list", c.tokens.map((t) => t.name), "The tokens it owns"), ...(tokenNames.length > 0 ? { choices: [...tokenNames].sort() } : {}) },
    {...f("variants", "Variants", "json", c.variantDefinitions, "A list of id, optional description and owned tokens; clear to remove the local declaration"), ownedTokens: c.tokens.map(token => token.name)},
    ...(c.variantsIsOverride ? [f("_resetVariants", "Reset to shared variants", "bool", false)] : []),
    f("owners", "Owners", "lines", c.owners, "Globs of the files that may read its tokens, one per line"),
    { ...f("hostedBy", "Hosted by", "text", c.hostedBy, "The component that hosts it"), ...(componentNames.length > 0 ? { menu: componentNames.filter((id) => id !== c.id).sort() } : {}) },
    f("shared", "Shared", "bool", c.shared),
    f("contract.properties", "Runtime properties", "json", c.contract?.properties, "Map each property to type and default; enum supports values; integer supports minimum"),
    f("contract.states", "State presets", "json", c.contract?.states, "Named partial assignments to declared properties"),
    f("contract.events", "Events and payloads", "json", c.contract?.events, "Map each event to the property names its payload carries"),
    ...(c.contractIsOverride ? [f("_resetContract", "Reset to shared runtime contract", "bool", false)] : []),
    ...platforms.map((p) => f(`implementations.${p}`, `${capital(p)} implementation`, "text", c.implementations[p], 'A file, or "n/a: <reason>"')),
  ];
}

function parse(field: Field, text: string): { value: unknown } | { problem: string } {
  switch (field.kind) {
    case "json":
      try {
        if (field.key.startsWith("contract.") && duplicateContractNames(text)) return {problem: `${field.key}: duplicate ${field.key === "contract.properties" ? "property" : "contract"} names; give each member a unique name in its JSON field, then preview again`};
        if (field.key.startsWith("contract.")) {
          const rounded = roundedContractNumber(text);
          if (rounded !== undefined) return { problem: `${field.key}: ${rounded} loses numeric precision before native export; choose a number that round-trips unchanged and preview again` };
        }
        const value: unknown = JSON.parse(text);
        if (field.key === "figma.scopes" && value !== null &&
          (!Array.isArray(value) || value.some((scope: unknown) => typeof scope !== "string"))) {
          return { problem: "figma.scopes: give a JSON array of canonical scope name strings, [] for no scopes, or clear the field to infer scopes" };
        }
        return { value };
      } catch {
        if (field.key === "figma.scopes") return { problem: 'figma.scopes: give a JSON array of scope name strings, such as ["GAP"], then preview again' };
        return { problem: `${field.key}: not JSON; an alias is written in quotes, such as "{gray.50}"` };
      }
    case "list":
      return { value: text.split(",").map((s) => s.trim()).filter((s) => s !== "") };
    case "lines":
      return { value: text.split("\n").map((s) => s.trim()).filter((s) => s !== "").map((s) => field.prefix === undefined || s.startsWith(field.prefix) ? s : field.prefix + s) };
    case "bool":
      // Retirement is an optional token marker, unlike a component's
      // explicit shared flag which may override an inherited true value.
      return { value: field.key === "retired" && text === "false" ? null : text === "true" };
    case "text":
      return { value: text };
  }
}

/**
 * changedSet is the set an edit sends: each field whose text differs from
 * its initial text, parsed; an emptied removable field as null, which
 * removes the key. Any problem sends nothing.
 */
export function changedSet(fields: Field[], texts: Record<string, string>): { set: Record<string, unknown>; problems: string[] } {
  const set: Record<string, unknown> = {};
  const problems: string[] = [];
  for (const field of fields) {
    const text = texts[field.key];
    if (text === undefined || text === field.initial) continue;
    if (text.trim() === "" && field.kind !== "bool") {
      if (!field.removable) problems.push(`${field.key}: give a value; a token always has one`);
      else set[field.key] = null;
      continue;
    }
    const got = parse(field, text.trim());
    if ("problem" in got) problems.push(got.problem);
    else if (field.oneAsString && Array.isArray(got.value) && got.value.length === 1) set[field.key] = got.value[0];
    else set[field.key] = got.value;
  }
  return problems.length > 0 ? { set: {}, problems } : { set, problems };
}

export interface DiffLine {
  kind: "file" | "hunk" | "add" | "del" | "same";
  text: string;
}

/** diffLines marks each line of the core's unified diff by its first character, for styling; the text is shown as it is. */
export function diffLines(diff: string): DiffLine[] {
  const lines = diff.endsWith("\n") ? diff.slice(0, -1).split("\n") : diff.split("\n");
  return lines.map((text) => {
    if (text.startsWith("--- ") || text.startsWith("+++ ")) return { kind: "file", text };
    if (text.startsWith("@@")) return { kind: "hunk", text };
    if (text.startsWith("+")) return { kind: "add", text };
    if (text.startsWith("-")) return { kind: "del", text };
    return { kind: "same", text };
  });
}
