// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The colour picker in a colour token's edit form, in the PWA and the
// desktop app alike. The user sets OKLCH's lightness, chroma, hue and
// alpha, or picks an sRGB colour from the system picker; every colour
// question is the core's gamut function (the sRGB pick's conversion, the
// canonical OKLCH, whether it fits sRGB and Display P3, and what each of
// the project's platforms writes for it). Nothing here converts a colour.
// "Use this colour" writes the core's DTCG $value, OKLCH, into the field,
// and a row for each platform warns where the colour had to be mapped
// into gamut, with the value written and its ΔE.

import type { ComponentChildren } from "preact";
import { useEffect, useRef, useState } from "preact/hooks";
import type { ColorInput, Files, GamutResult } from "@c65llc/airframe-core";

import { getCore } from "../core.ts";

/** The OKLCH the sliders hold: lightness 0–1, chroma 0–0.4, hue 0–360, alpha 0–1. */
interface Lcha {
  l: number;
  c: number;
  h: number;
  a: number;
}

/** The colour the picker starts from when the field holds none it can read. */
const FALLBACK = "oklch(60% 0.1 250)";

/** The DTCG colour spaces a token's literal may be written in; gamut reads each as the token parser does. */
const SPACES = new Set<unknown>(["oklch", "srgb"]);

/**
 * startColor is what the field's text gives the picker to start from: a DTCG colour literal (OKLCH or sRGB, which the core converts), else the token's resolved value, else FALLBACK.
 * A relative colour (one with from) is no literal: the picker starts from what it resolves to.
 */
export function startColor(text: string, resolved: string | undefined): ColorInput {
  try {
    const v = JSON.parse(text) as unknown;
    if (typeof v === "object" && v !== null && !Array.isArray(v) && SPACES.has((v as Record<string, unknown>)["colorSpace"]) && !("from" in v)) {
      return v as ColorInput;
    }
  } catch {
    // not JSON yet: the user is typing
  }
  return resolved ?? FALLBACK;
}

function lcha(r: GamutResult): Lcha {
  const [l, c, h] = r.value.components;
  return { l, c, h, a: r.value.alpha ?? 1 };
}

/** asInput is the sliders' colour as gamut takes it: a DTCG OKLCH object, no conversion. */
function asInput(v: Lcha): ColorInput {
  return { colorSpace: "oklch", components: [v.l, v.c, v.h], ...(v.a === 1 ? {} : { alpha: v.a }) };
}

function Slider({ id, label, min, max, step, value, set }: { id: string; label: string; min: number; max: number; step: number; value: number; set(v: number): void }) {
  // While the exact field has focus it shows what was typed, not the
  // channel: a re-render mid-typing (the core answering an earlier change)
  // would otherwise put the old value back under the user's cursor.
  const [draft, setDraft] = useState<string | null>(null);
  return (
    <div class="picker__channel">
      <label for={id}>{label}</label>
      <input id={id} class="picker__range" type="range" min={min} max={max} step={step} value={value} onInput={(e) => set(Number(e.currentTarget.value))} />
      <input
        type="number"
        aria-label={`${label}, exactly`}
        min={min}
        max={max}
        step={step}
        value={draft ?? value}
        onFocus={(e) => setDraft(e.currentTarget.value)}
        onBlur={() => setDraft(null)}
        onInput={(e) => {
          const raw = e.currentTarget.value;
          setDraft(raw);
          const n = Number(raw);
          if (raw !== "" && Number.isFinite(n)) set(Math.min(max, Math.max(min, n)));
        }}
      />
    </div>
  );
}

/** Rows is the per-platform table: what each format writes, and a warning where it had to map the colour. */
function Rows({ result }: { result: GamutResult }) {
  if (result.platforms.length === 0) return <p class="view__note">No platform of this project writes colours.</p>;
  return (
    <div class="picker__scroll" tabIndex={0} role="group" aria-label="What each platform writes for this colour">
      <table class="picker__rows">
        <caption class="visually-hidden">What each platform writes for this colour</caption>
        <thead>
          <tr>
            <th scope="col">Platform</th>
            <th scope="col">Format</th>
            <th scope="col">Gamut</th>
            <th scope="col">Written</th>
            <th scope="col">Status</th>
          </tr>
        </thead>
        <tbody>
          {result.platforms.map((r) => (
            <tr key={`${r.platform}.${r.format}`} class={r.clipped ? "picker__row--clipped" : undefined}>
              <th scope="row">{r.platform}</th>
              <td>{r.format}</td>
              <td>{r.gamut === "" ? "Browser display" : <code>{r.gamut}</code>}</td>
              <td>
                <code>{r.written}</code>
              </td>
              <td>
                {r.clipped ? (
                  <span class="picker__warn">
                    <span aria-hidden="true">⚠ </span>Out of gamut: mapped, ΔE {r.deltaE?.toFixed(4)}
                  </span>
                ) : (
                  r.gamut === "" ? "CSS preserved · display dependent" : "In gamut"
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function ColorPicker({ id, text, resolved, files, use, onDraft, onTry, note }: {
  id: string; text: string; resolved: string | undefined; files: Files;
  use?(text: string): void; onDraft?(value: ColorInput): void;
  /** The colour shown, as "Use this colour" would write it, each time one is chosen. */
  onTry?(text: string): void;
  /** What the colour shown does, under it: the contrast it would have. */
  note?: ComponentChildren;
}) {
  const [color, setColor] = useState<ColorInput>(() => startColor(text, resolved));
  const [result, setResult] = useState<GamutResult | null>(null);
  const [problem, setProblem] = useState<string | null>(null);

  const hasChosen = useRef(false);
  useEffect(() => {
    let live = true;
    getCore()
      .gamut(files, color)
      .then(
        (r) => {
          if (!live) return;
          setResult(r);
          setProblem(null);
          // The colour it opened on is what the form already holds: nothing is being tried.
          if (hasChosen.current) onTry?.(JSON.stringify(r.value));
        },
        (err: unknown) => live && setProblem(err instanceof Error ? err.message : String(err)),
      );
    return () => {
      live = false;
    };
  }, [files, color]);

  // The channels as last set, so a second change made before the core has
  // answered the first builds on the first, not on the stale answer.
  // Reading the components back is no conversion: they are the input's own.
  const asked = useRef<Lcha | null>(null);
  const v = asked.current ?? (result ? lcha(result) : null);
  const set = (patch: Partial<Lcha>) => {
    const base = asked.current ?? (result ? lcha(result) : null);
    if (!base) return;
    const next = { ...base, ...patch };
    asked.current = next;
    hasChosen.current = true;
    const input = asInput(next);
    setColor(input);
    onDraft?.(input);
  };
  // A colour from anywhere but the channels (the start, the system picker)
  // is the core's to convert: the channels follow its answer again.
  const take = (c: ColorInput) => {
    asked.current = null;
    hasChosen.current = true;
    setColor(c);
  };
  const clipped = result?.platforms.filter((r) => r.clipped) ?? [];
  return (
    <div class="picker" role="group" aria-labelledby={`${id}-title`}>
      <p id={`${id}-title`} class="picker__title">
        {onDraft ? "OKLCH values" : "Colour picker"}
      </p>
      {problem ? (
        <p class="alert" role="alert">
          {problem}
        </p>
      ) : null}
      {result && v ? (
        <>
          <div class="picker__top">
            {/* The swatch is set through the CSSOM (Preact's style object), which style-src 'self' allows. */}
            <span class="picker__swatch" aria-hidden="true" style={{ backgroundColor: result.oklch }} />
            <div class="picker__summary">
              <code class="picker__oklch">{result.oklch}</code>
              <span>
                {result.inSRGB ? "In sRGB" : result.inP3 ? "Outside sRGB, in Display P3" : "Outside sRGB and Display P3"}
              </span>
              {!onDraft && <label class="picker__system">
                From the system picker (sRGB){" "}
                {/* It opens on the colour being edited; the core gives its nearest sRGB. */}
                <input type="color" value={result.hex} onChange={(e) => take(e.currentTarget.value)} />
              </label>}
              {note}
            </div>
          </div>
          <Slider id={`${id}-l`} label="Lightness" min={0} max={1} step={0.001} value={v.l} set={(l) => set({ l })} />
          <Slider id={`${id}-c`} label="Chroma" min={0} max={0.4} step={0.001} value={v.c} set={(c) => set({ c })} />
          <Slider id={`${id}-h`} label="Hue" min={0} max={360} step={0.1} value={v.h} set={(h) => set({ h })} />
          <Slider id={`${id}-a`} label="Alpha" min={0} max={1} step={0.01} value={v.a} set={(a) => set({ a })} />
          <p role="status" class={clipped.length > 0 ? "picker__status picker__warn" : "picker__status"}>
            {clipped.length === 0
              ? "Every platform writes this colour as it is."
              : `Out of gamut on ${clipped.map((r) => `${r.platform} (${r.format})`).join(", ")}: mapped into gamut there.`}
          </p>
          {onDraft ? <details><summary>Platform outputs</summary><Rows result={result} /></details> : <Rows result={result} />}
          {use && <button type="button" class="button button--small" onClick={() => use(JSON.stringify(result.value))}>
            Use this colour
          </button>}
        </>
      ) : !problem ? (
        <p class="view__note">Reading the colour…</p>
      ) : null}
    </div>
  );
}
