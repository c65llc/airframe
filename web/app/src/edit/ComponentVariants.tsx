// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import type { ComponentVariantDefinition } from "@c65llc/airframe-core";
import { useId, useLayoutEffect, useRef } from "preact/hooks";

function definitions(value: string): ComponentVariantDefinition[] | null {
  if (!value.trim()) return [];
  try {
    const parsed: unknown = JSON.parse(value);
    if (!Array.isArray(parsed) || parsed.some(item => item === null || typeof item !== "object" || Array.isArray(item)
      || typeof item.id !== "string" || (Object.hasOwn(item, "description") && typeof item.description !== "string")
      || (Object.hasOwn(item, "tokens") && (!Array.isArray(item.tokens) || item.tokens.some((token: unknown) => typeof token !== "string"))))) return null;
    return parsed as ComponentVariantDefinition[];
  } catch { return null; }
}

/** All controls edit the existing JSON draft; malformed text remains repairable. */
export function ComponentVariants({value, set, ownedTokens, disabled}: {value: string; set(value: string): void; ownedTokens: string[]; disabled: boolean}) {
  const prefix = useId();
  const root = useRef<HTMLFieldSetElement>(null);
  const add = useRef<HTMLButtonElement>(null);
  const focus = useRef<number | null>(null);
  useLayoutEffect(() => {
    if (focus.current === null) return;
    const target = focus.current;
    focus.current = null;
    if (target < 0) add.current?.focus();
    else root.current?.querySelector<HTMLInputElement>(`[data-variant-index="${target}"] input`)?.focus();
  });
  const variants = definitions(value);
  function replace(next: ComponentVariantDefinition[], index?: number) {
    if (disabled || variants === null) return;
    if (index !== undefined) focus.current = index;
    set(JSON.stringify(next, null, 2));
  }
  function change(index: number, key: "id" | "description" | "tokens", next: string | string[] | undefined) {
    if (!variants?.[index]) return;
    const record = {...variants[index]};
    if (next === undefined) {
      if (key === "description") delete record.description;
      if (key === "tokens") delete record.tokens;
    } else Object.assign(record, {[key]: next});
    replace(variants.map((item, position) => position === index ? record : item));
  }
  function move(index: number, offset: number) {
    if (!variants) return;
    const next = [...variants];
    const [record] = next.splice(index, 1);
    if (!record) return;
    next.splice(index + offset, 0, record);
    replace(next, index + offset);
  }
  return <fieldset ref={root} class="edit__group edit__variants" disabled={disabled}>
    <legend>Component variants</legend>
    <p class="field__hint">Variants name forms and the component tokens they read. Preview validates IDs and token ownership. An empty list replaces shared variants; reset restores inheritance.</p>
    {variants === null ? <p class="field__hint">Repair Variants JSON below to use these controls. Your draft is preserved.</p> : variants.map((variant, index) => {
      const number = index + 1;
      const id = `${prefix}-${index}`;
      const tokens = variant.tokens ?? [];
      return <fieldset key={index} data-variant-index={index} class="edit__group">
        <legend>Variant {number}</legend>
        <label class="field" for={`${id}-id`}><span>ID for variant {number}</span><input id={`${id}-id`} type="text" value={variant.id} spellcheck={false} onInput={event => change(index, "id", event.currentTarget.value)} /></label>
        <label class="field" for={`${id}-description`}><span>Description for variant {number}</span><textarea id={`${id}-description`} rows={Math.min(6, Math.max(2, (variant.description ?? "").split("\n").length))} value={variant.description ?? ""} onInput={event => change(index, "description", event.currentTarget.value)} /></label>
        <button type="button" class="button button--small" disabled={!Object.hasOwn(variant, "description")} onClick={() => change(index, "description", undefined)}>Omit description for variant {number}</button>
        <fieldset class="edit__group"><legend>Owned tokens for variant {number}</legend>
          {[...new Set([...ownedTokens, ...tokens])].map((token, tokenIndex) => <label class="radio" key={token} for={`${id}-token-${tokenIndex}`}>
            <input id={`${id}-token-${tokenIndex}`} type="checkbox" checked={tokens.includes(token)} onChange={event => change(index, "tokens", event.currentTarget.checked ? [...tokens, token] : tokens.filter(item => item !== token))} />
            {token} for variant {number}{ownedTokens.includes(token) ? "" : " (not owned)"}
          </label>)}
          <button type="button" class="button button--small" disabled={!Object.hasOwn(variant, "tokens")} onClick={() => change(index, "tokens", undefined)}>Omit token list for variant {number}</button>
        </fieldset>
        <div class="edit__actions">
          <button type="button" class="button button--small" disabled={index === 0} onClick={() => move(index, -1)}>Move variant {number} up</button>
          <button type="button" class="button button--small" disabled={index === variants.length - 1} onClick={() => move(index, 1)}>Move variant {number} down</button>
          <button type="button" class="button button--small" onClick={() => replace(variants.filter((_, position) => position !== index), Math.min(index, variants.length - 2))}>Remove variant {number}</button>
        </div>
      </fieldset>;
    })}
    <div class="edit__actions">
      <button ref={add} type="button" class="button button--small" disabled={variants === null} onClick={() => replace([...(variants ?? []), {id: ""}], variants?.length ?? 0)}>Add variant</button>
      <button type="button" class="button button--small" disabled={variants === null} onClick={() => replace([], -1)}>Use no variants</button>
    </div>
  </fieldset>;
}
