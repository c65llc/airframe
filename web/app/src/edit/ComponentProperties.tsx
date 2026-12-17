// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { useId, useLayoutEffect, useRef } from "preact/hooks";
import { RUNTIME_PROPERTY_TYPES } from "./runtime-property-defaults.ts";
import { propertyDefinitions, editPropertyDefinition } from "./runtime-property-definitions.ts";

/** Definition controls share the raw properties draft and canonical Preview/Save. */
export function ComponentProperties({value, set, disabled}: {value: string; set(value: string): void; disabled: boolean}) {
  const prefix = useId();
  const root = useRef<HTMLFieldSetElement>(null);
  const add = useRef<HTMLButtonElement>(null);
  const focus = useRef<number | null>(null);
  useLayoutEffect(() => {
    const index = focus.current; focus.current = null;
    if (index === null) return;
    if (index < 0) add.current?.focus();
    else root.current?.querySelector<HTMLInputElement>(`[data-property-index="${index}"] input`)?.focus();
  });
  const definitions = propertyDefinitions(value);
  function change(index: number, action: Parameters<typeof editPropertyDefinition>[2], input?: string) {
    if (disabled) return;
    const next = editPropertyDefinition(value, index, action, input);
    if (next === undefined) return;
    if (action === "add") focus.current = definitions?.length ?? 0;
    if (action === "remove") focus.current = Math.min(index, (definitions?.length ?? 0) - 2);
    set(next);
  }
  return <fieldset ref={root} class="edit__group edit__properties" disabled={disabled}>
    <legend>Property definitions</legend>
    <p class="field__hint">Changing names or types preserves defaults, constraints, state assignments and event references. Review them before Preview validates the complete contract.</p>
    {definitions === null ? <p class="field__hint">Repair Runtime properties JSON below to use these controls. Your draft is preserved.</p> : definitions.map((definition, index) => {
      const id = `${prefix}-${index}`;
      return <fieldset key={index} data-property-index={index} class="edit__group">
        <legend>Property {index + 1}</legend>
        <div class="field"><label for={`${id}-name`}>Name for property {index + 1}</label><input id={`${id}-name`} spellcheck={false} value={definition.name} onInput={event => change(index,"name",event.currentTarget.value)} /></div>
        <div class="field"><label for={`${id}-type`}>Type for {definition.name}</label><select id={`${id}-type`} value={definition.type} onChange={event => change(index,"type",event.currentTarget.value)}>
          {RUNTIME_PROPERTY_TYPES.map(type => <option key={type} value={type}>{type}</option>)}
        </select></div>
        {definition.type === "enum" ? <div class="field"><label for={`${id}-values`}>Enum members for {definition.name}</label><textarea id={`${id}-values`} rows={Math.min(8,Math.max(2,definition.values.length))} value={definition.values.join("\n")} aria-describedby={`${id}-hint`} spellcheck={false} onInput={event => change(index,"values",event.currentTarget.value)} /><small id={`${id}-hint`} class="field__hint">One member per line. Preview validates spelling, uniqueness and the default.</small></div> : null}
        <button type="button" class="button button--small" onClick={() => change(index,"remove")}>Remove property {definition.name}</button>
      </fieldset>;
    })}
    <button ref={add} type="button" class="button button--small" disabled={definitions === null} onClick={() => change(0,"add")}>Add property</button>
  </fieldset>;
}
