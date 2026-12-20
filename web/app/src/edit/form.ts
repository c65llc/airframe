// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The edit forms' logic. A form starts from the record's fields as the
// core reports them (values' set for a token, components for a component),
// and an edit sends tokenSet or componentSet only the fields the user
// changed: a field left alone is never rewritten, whatever its spelling in
// the file. The edit itself, its diff and its lint delta are the core's.

import type { Component, ValuesAxis, ValuesToken } from "@c65llc/airframe-core";
import { duplicateContractNames, roundedContractNumber } from "./runtime-contract-draft.ts";

/**
 * json: DTCG JSON (an alias in quotes); text: a string; list: comma
 * separated; lines: one per line; bool: "true" or "false".
 */
export type FieldKind = "json" | "text" | "list" | "lines" | "bool";

export interface Field {
  /** The set key: $value, modes.<key>, implementations.<platform> … */
  key: string;
  label: string;
  kind: FieldKind;
  /** The field's starting text. */
  initial: string;
  /** Where the form puts it: the record's own fields, its density values, or its other mode values. */
  group: "fields" | "density" | "modes";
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
  /** Tokens a value field may alias, by DTCG path ("space.2"): the form offers them in a picker that writes "{space.2}". */
  aliases?: string[];
}

/** The tiers the core knows by name; a project may use others, which the form keeps. */
export const TIERS = ["primitive", "semantic", "component"] as const;

/** Choices for a token's form, drawn from the project's other tokens. */
export interface TokenChoices {
  components: string[];
  widgets: string[];
  /** DTCG paths of the tokens this one may alias: same type, not itself. */
  aliases: string[];
}

/** tokenChoices gathers the components, widgets and alias targets the project's tokens name, sorted. */
export function tokenChoices(token: ValuesToken, tokens: readonly ValuesToken[]): TokenChoices {
  const sorted = (values: Iterable<string>) => [...new Set(values)].filter((value) => value !== "").sort();
  return {
    components: sorted(tokens.map((t) => t.component)),
    widgets: sorted(tokens.map((t) => t.set["widget"]).filter((w): w is string => typeof w === "string")),
    aliases: sorted(tokens.filter((t) => t.type === token.type && t.name !== token.name && !t.retired).map((t) => t.path.join("."))),
  };
}

/** The axis whose values get a field each, whether or not the token has one yet. */
const DENSITY = "density";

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

/** showsKey reports whether a field's label shows its key too: only where the key says more than the label ("Value $value", not "Noun noun"). */
export function showsKey(field: Pick<Field, "key" | "label">): boolean {
  return field.label.replace(/\s+/g, "").toLowerCase() !== field.key.toLowerCase();
}

/** tokenFields offers writable metadata, native names and configured or added contexts. */
export function tokenFields(t: ValuesToken, axes: ValuesAxis[], addedModes: string[] = [], choices?: TokenChoices): Field[] {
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
  const color: Partial<Field> = {
    ...(t.type === "color" ? { color: true, ...(t.values[0]?.value ? { resolved: t.values[0].value } : {}) } : {}),
    ...(choices && choices.aliases.length > 0 ? { aliases: choices.aliases } : {}),
  };
  const valueHint = t.type === "dimension"
    ? 'DTCG JSON: {"value":16,"unit":"px"} or an alias such as "{space.2}". Units: px or rem.'
    : JSON_HINT;
  const fields: Field[] = [
    f("$value", "Value", "json", t.set["$value"], { removable: false, hint: valueHint, ...color }),
    f("$type", "Type", "text", t.type),
    f("$description", "Description", "text", t.set["$description"]),
    f("tier", "Tier", "text", t.tier, { hint: "primitive, semantic or component", choices: [...TIERS] }),
    f("component", "Component", "text", t.set["component"], {
      hint: "The component that owns it, for a component-tier token",
      ...(choices && choices.components.length > 0 ? { choices: choices.components } : {}),
    }),
    f("widget", "Widget", "text", t.set["widget"], {
      hint: "The reusable layout widget that owns this token, if any",
      ...(choices && choices.widgets.length > 0 ? { choices: choices.widgets } : {}),
    }),
    f("emit", "Emit", "list", t.set["emit"], { hint: "Formats it is emitted in, comma separated; empty for all" }),
    f("retired", "Retired", "bool", t.set["retired"]),
  ];
  // xaml is the XAML resource type of a dimension token, and the core
  // refuses it on any other, so only a dimension's form offers it.
  if (t.type === "dimension") {
    fields.push(f("xaml", "XAML", "text", t.set["xaml"], { hint: "thickness or cornerRadius, for Padding or CornerRadius; empty for x:Double" }));
  }
  fields.push(f("figma.scopes", "Figma scopes", "json", t.set["figma.scopes"], {
    hint: 'JSON array of canonical Figma scope names (for example ["GAP"] on a dimension). [] explicitly selects no scopes; clear the field to infer scopes.',
  }));
  for (const [format, label, customizable] of [
    ["swift", "Swift", true], ["kotlin", "Kotlin", true], ["xaml", "XAML", true],
    ["css", "CSS", false], ["json", "JSON", false], ["colorsets", "Color sets", false],
    ["tokens-studio", "Tokens Studio", false], ["figma", "Figma", false], ["resolver", "Resolver", false],
  ] as const) {
    fields.push(f(`names.${format}`, `${label} name`, "text", t.set[`names.${format}`], {
      hint: customizable
        ? "Emitted name; leave empty to use the generated name"
        : "Only the generated spelling is supported for this format; leave empty to use it",
    }));
  }
  const density = axes.find((a) => a.name === DENSITY);
  const modeKeys = Object.keys(t.set)
    .filter((k) => k.startsWith("modes."))
    .sort();
  if (density) {
    for (const v of density.values) {
      if (v === density.base) continue;
      const key = `modes.${DENSITY}:${v}`;
      fields.push(f(key, v, "json", t.set[key], { group: "density", hint: valueHint, ...color }));
    }
  }
  for (const axis of axes) {
    for (const value of axis.values) {
      if (value !== (axis.base ?? axis.values[0])) modeKeys.push(`modes.${axis.name}:${value}`);
    }
  }
  modeKeys.push(...addedModes.map((key) => `modes.${key}`));
  for (const key of [...new Set(modeKeys)].sort()) {
    if (fields.some((x) => x.key === key)) continue;
    fields.push(f(key, key.slice("modes.".length), "json", t.set[key], { group: "modes", hint: valueHint, ...color }));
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
export function componentFields(c: Component, platforms: string[]): Field[] {
  const f = (key: string, label: string, kind: FieldKind, value: unknown, hint?: string): Field => ({
    key,
    label,
    kind,
    initial: toText(kind, value, 2),
    group: "fields",
    removable: true,
    ...(hint ? { hint } : {}),
  });
  return [
    f("noun", "Noun", "text", c.noun),
    f("description", "Description", "text", c.description),
    {
      ...f("ruling", "Ruling", "lines", c.rulings.map((r) => r.ref), "@ruling:<id>, a Gantry ruling; one per line when several govern it"),
      oneAsString: true,
    },
    f("tokens", "Tokens", "list", c.tokens.map((t) => t.name), "The tokens it owns, comma separated"),
    {...f("variants", "Variants", "json", c.variantDefinitions, "A list of id, optional description and owned tokens; clear to remove the local declaration"), ownedTokens: c.tokens.map(token => token.name)},
    ...(c.variantsIsOverride ? [f("_resetVariants", "Reset to shared variants", "bool", false)] : []),
    f("owners", "Owners", "lines", c.owners, "Globs of the files that may read its tokens, one per line"),
    f("hostedBy", "Hosted by", "text", c.hostedBy, "The component that hosts it"),
    f("shared", "Shared", "bool", c.shared),
    f("contract.properties", "Runtime properties", "json", c.contract?.properties, "Map each property to type and default; enum supports values; integer supports minimum"),
    f("contract.states", "State presets", "json", c.contract?.states, "Named partial assignments to declared properties"),
    f("contract.events", "Events and payloads", "json", c.contract?.events, "Map each event to the property names its payload carries"),
    ...(c.contractIsOverride ? [f("_resetContract", "Reset to shared runtime contract", "bool", false)] : []),
    ...platforms.map((p) => f(`implementations.${p}`, p, "text", c.implementations[p], 'A file, or "n/a: <reason>"')),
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
      return { value: text.split("\n").map((s) => s.trim()).filter((s) => s !== "") };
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
