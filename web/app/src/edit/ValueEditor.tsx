// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// A token value's typed controls: which token it uses, or a value of its
// own in the fields its type has (a number and unit, a curve, a duration,
// delay and easing). They edit the field's text, the DTCG JSON the file
// holds, so the raw text beside them (Show file syntax) and these always
// agree. A value they cannot show as fields, such as a calculation, is
// left to the raw text.

import { useId, useState } from "preact/hooks";

import { CurvePreview } from "./CurvePreview.tsx";
import { aliasOf, aliasText, cssCurve, cssMeasure, curveOf, decode, familiesOf, familiesText, measureOf, milliseconds, partsOf, TRANSITION_PARTS, UNITS, withPart } from "./dtcg.ts";
import type { Curve } from "./dtcg.ts";

/** What the controls ask of the project's other tokens. */
export interface AliasSource {
  /** The DTCG paths a value of type may alias. */
  paths(type: string): readonly string[];
  /** The CSS value the token at path resolves to, in the base context. */
  css(path: string): string | undefined;
  /** Whether the curve at path stands for a spring. */
  isSpring?(path: string): boolean;
  /** The CSS value this one has while it is empty, so inherited. */
  inherited?(): string | undefined;
  /** The text it inherits instead when the draft changes what that is. */
  inheritedText?: string | undefined;
}

interface Props {
  /** The token type whose value this is. */
  type: string;
  /** What the value is called, such as "Value" or "Dark value". */
  label: string;
  value: string;
  set(value: string): void;
  disabled: boolean;
  aliases: AliasSource;
  /** The alias menu's id, for the page around it to point at. */
  id?: string;
  /** It is one part of a larger value, named by its label alone. */
  isPart?: boolean;
}

/** The types with controls of their own beyond the alias menu; a colour's is its picker. */
const TYPED: ReadonlySet<string> = new Set(["dimension", "duration", "cubicBezier", "number", "fontWeight", "fontFamily", "transition"]);

/** The curves people reach for by name. */
const PRESETS: readonly { label: string; curve: Curve }[] = [
  { label: "Linear", curve: [0, 0, 1, 1] },
  { label: "Ease in", curve: [0.42, 0, 1, 1] },
  { label: "Ease out", curve: [0, 0, 0.58, 1] },
  { label: "Ease in and out", curve: [0.42, 0, 0.58, 1] },
];

/** isReadable reports whether the controls can show text of type, so the raw text need not be. An empty one is an inherited value. */
export function isReadable(type: string, text: string): boolean {
  if (text.trim() === "" || aliasOf(text) !== undefined) return true;
  switch (type) {
    case "color": {
      const value = decode(text);
      return typeof value === "object" && value !== null && !("from" in value);
    }
    case "dimension":
    case "duration":
      return measureOf(text) !== undefined;
    case "cubicBezier":
      return curveOf(text) !== undefined;
    case "number":
    case "fontWeight":
      return typeof decode(text) === "number";
    case "fontFamily":
      return familiesOf(text) !== undefined;
    case "transition":
      return partsOf(text) !== undefined;
    default:
      return false;
  }
}

/** ownValue is the text a value starts from once it no longer uses the token at path: that token's value, where the type has a literal for it. */
function ownValue(type: string, css: string | undefined): string | undefined {
  switch (type) {
    case "dimension":
    case "duration": {
      const measure = cssMeasure(css);
      return measure ? JSON.stringify(measure) : JSON.stringify({ value: 0, unit: UNITS[type]?.[0] ?? "px" });
    }
    case "cubicBezier":
      return JSON.stringify(cssCurve(css) ?? PRESETS[0]?.curve);
    case "number":
    case "fontWeight":
      return JSON.stringify(Number.isFinite(Number(css)) && css !== undefined ? Number(css) : type === "number" ? 1 : 400);
    case "fontFamily":
      return css === undefined ? undefined : familiesText(css.replaceAll('"', ""));
    case "transition": {
      // CSS writes a transition's duration first and its delay, if any, second.
      const [duration, delay] = (css ?? "").replace(/cubic-bezier\([^)]*\)/, " ").split(/\s+/).flatMap((part) => cssMeasure(part) ?? []);
      const none = { value: 0, unit: "ms" };
      return JSON.stringify({ duration: duration ?? none, delay: delay ?? none, timingFunction: cssCurve(css) ?? PRESETS[0]?.curve });
    }
    default:
      return undefined;
  }
}

/** startingValue is the text an inherited value starts from as one of its own: what it inherits, by the draft where that says. */
function startingValue(type: string, { css, inherited, inheritedText }: AliasSource): string | undefined {
  if (inheritedText === undefined) return ownValue(type, inherited?.());
  const alias = aliasOf(inheritedText);
  return alias === undefined ? inheritedText : ownValue(type, css(alias));
}

function NumberInput({ label, value, step, set, disabled }: { label: string; value: number; step: number; set(value: number): void; disabled: boolean }) {
  // Any number is valid; step is only how far an arrow key moves it, which as the field's own would refuse 0.42.
  const nudge = (by: number) => set(Number((value + by).toFixed(4)));
  return <input type="number" aria-label={label} step="any" value={value} disabled={disabled} onKeyDown={(event) => {
    if ((event.key !== "ArrowUp" && event.key !== "ArrowDown") || event.metaKey || event.ctrlKey || event.altKey) return;
    event.preventDefault();
    nudge(event.key === "ArrowUp" ? step : -step);
  }} onInput={(event) => {
    const raw = event.currentTarget.value;
    const next = Number(raw);
    // An emptied field is on its way to a number: keep the last one until there is one.
    if (raw !== "" && Number.isFinite(next)) set(next);
  }} />;
}

function Literal({ type, label, value, set, disabled, aliases }: Props) {
  switch (type) {
    case "dimension":
    case "duration": {
      const measure = measureOf(value);
      if (!measure) return null;
      const units = UNITS[type] ?? [];
      return <span class="value-editor__measure">
        <NumberInput label={`${label}: number`} value={measure.value} step={measure.unit === "px" || measure.unit === "ms" ? 1 : 0.05} disabled={disabled}
          set={(next) => set(JSON.stringify({ ...measure, value: next }))} />
        <select aria-label={`${label}: unit`} value={measure.unit} disabled={disabled} onChange={(event) => set(JSON.stringify({ ...measure, unit: event.currentTarget.value }))}>
          {[...new Set([...units, measure.unit])].map((unit) => <option key={unit} value={unit}>{unit}</option>)}
        </select>
      </span>;
    }
    case "number":
    case "fontWeight": {
      const number = decode(value);
      return typeof number === "number"
        ? <NumberInput label={`${label}: number`} value={number} step={type === "number" ? 0.05 : 100} disabled={disabled} set={(next) => set(JSON.stringify(next))} />
        : null;
    }
    case "fontFamily": {
      const line = familiesOf(value);
      return line === undefined ? null : <FamilyInput label={label} line={line} set={set} disabled={disabled} />;
    }
    case "cubicBezier": {
      const curve = curveOf(value);
      if (!curve) return null;
      const preset = PRESETS.find((candidate) => candidate.curve.every((n, i) => n === curve[i]));
      return <div class="value-editor__curve">
        <div class="value-editor__points">
          <label class="field"><span>Shape</span>
            <select value={preset?.label ?? ""} disabled={disabled} onChange={(event) => {
              const chosen = PRESETS.find((candidate) => candidate.label === event.currentTarget.value);
              if (chosen) set(JSON.stringify(chosen.curve));
            }}>
              <option value="">Custom</option>
              {PRESETS.map(({ label: name }) => <option key={name} value={name}>{name}</option>)}
            </select>
          </label>
          {(["Start time", "Start progress", "End time", "End progress"] as const).map((name, i) => <label key={name} class="field"><span>{name}</span>
            <NumberInput label={`${label}: ${name.toLowerCase()}`} value={curve[i] ?? 0} step={0.05} disabled={disabled}
              set={(next) => set(JSON.stringify(curve.map((n, at) => at === i ? next : n)))} />
          </label>)}
        </div>
      </div>;
    }
    case "transition": {
      const parts = partsOf(value);
      if (!parts) return null;
      const easing = aliasOf(parts["timingFunction"] ?? "");
      // A transition that takes no time is instant everywhere, spring or not.
      const isSpring = easing !== undefined && aliases.isSpring?.(easing) === true && timingOf("transition", value, aliases.css)?.duration !== 0;
      return <div class="value-editor__parts">
        {TRANSITION_PARTS.map((part) => <ValueEditor key={part.key} type={part.type} label={part.label} value={parts[part.key] ?? ""}
          set={(next) => set(withPart(value, part.key, next))} disabled={disabled} aliases={aliases} isPart />)}
        {isSpring ? <p class="field__hint value-editor__note">{easing} is a spring. iOS and Android play it by its mass, stiffness and damping, so Duration changes only the web and platforms without springs.</p> : null}
      </div>;
    }
    default:
      return null;
  }
}

/** FamilyInput keeps the comma being typed: the list alone would lose it. */
function FamilyInput({ label, line, set, disabled }: { label: string; line: string; set(value: string): void; disabled: boolean }) {
  const [typed, setTyped] = useState(line);
  // Text that no longer says what the value does was typed before it changed elsewhere.
  const shown = familiesText(typed) === familiesText(line) ? typed : line;
  return <input type="text" aria-label={`${label}: font names, comma separated`} spellcheck={false} value={shown} disabled={disabled}
    onInput={(event) => {
      setTyped(event.currentTarget.value);
      set(familiesText(event.currentTarget.value));
    }} />;
}

/** timingOf is what a value of type plays as: its curve and, for a transition, its times, each followed through one alias to what it resolves to. */
export function timingOf(type: string, text: string, css: AliasSource["css"]): { curve: Curve; duration: number; delay: number } | undefined {
  const alias = aliasOf(text);
  if (type === "cubicBezier") {
    const curve = alias === undefined ? curveOf(text) : cssCurve(css(alias));
    return curve ? { curve, duration: 0, delay: 0 } : undefined;
  }
  if (type !== "transition" || alias !== undefined) return undefined;
  const parts = partsOf(text);
  const time = (part: string | undefined) => {
    const from = aliasOf(part ?? "");
    return milliseconds(from === undefined ? measureOf(part ?? "") : cssMeasure(css(from)));
  };
  const easing = timingOf("cubicBezier", parts?.["timingFunction"] ?? "", css);
  return easing ? { curve: easing.curve, duration: time(parts?.["duration"]), delay: time(parts?.["delay"]) } : undefined;
}

export function ValueEditor({ id: givenId, type, label, value, set, disabled, aliases, isPart = false }: Props) {
  const ownId = useId();
  const id = givenId ?? ownId;
  const paths = aliases.paths(type);
  const alias = aliasOf(value);
  const known = alias !== undefined && paths.includes(alias);
  const timing = timingOf(type, value, aliases.css);
  return <div class="value-editor" role="group" aria-label={label}>
    {paths.length > 0 || alias !== undefined ? <label class="field" for={id}>
      <span>{isPart ? label : `Alias for ${label}`}</span>
      <select id={id} disabled={disabled} value={alias ?? ""} onChange={(event) => {
        const path = event.currentTarget.value;
        if (path !== "") set(aliasText(path));
        else {
          const own = ownValue(type, alias === undefined ? undefined : aliases.css(alias));
          if (own !== undefined) set(own);
        }
      }}>
        {/* A colour's own value comes from its picker, so an alias stays until one is picked. */}
        <option value="" disabled={alias !== undefined && !TYPED.has(type)}>{value.trim() === "" ? "Choose a token" : "A value of its own"}</option>
        {alias !== undefined && !known ? <option value={alias}>{`{${alias}}`}</option> : null}
        {paths.map((path) => <option key={path} value={path}>{path}</option>)}
      </select>
    </label> : <span class="value-editor__label">{label}</span>}
    {/* An inherited value has nothing to edit until it is given one of its own, which starts as what it inherits. */}
    {value.trim() === "" && !isPart && TYPED.has(type) ? <button type="button" class="button button--small" disabled={disabled}
      onClick={() => set(startingValue(type, aliases) ?? familiesText("sans-serif"))}>Give {label} its own value</button> : null}
    {alias === undefined ? <Literal type={type} label={label} value={value} set={set} disabled={disabled} aliases={aliases} /> : null}
    {timing && !isPart ? <CurvePreview {...timing} /> : null}
  </div>;
}
