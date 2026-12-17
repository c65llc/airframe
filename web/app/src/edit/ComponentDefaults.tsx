// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { useId } from "preact/hooks";
import { runtimeDefaultFields, setRuntimeDefault } from "./runtime-property-defaults.ts";
import { runtimeMinimumFields, setRuntimeMinimum } from "./runtime-property-minimum.ts";

/** Native default controls share the schema editor's draft and Preview/Save. */
export function ComponentDefaults({ value, set, disabled }: { value: string; set(value: string): void; disabled: boolean }) {
  const prefix = useId();
  const fields = runtimeDefaultFields(value);
  const minimums = runtimeMinimumFields(value);
  if (!fields.length) return null;
  function change(name: string, input: string | boolean) {
    const next = setRuntimeDefault(value, name, input);
    if (next !== undefined) set(next);
  }
  return (
    <fieldset class="edit__group edit__defaults" disabled={disabled}>
      <legend>Property defaults and constraints</legend>
      <p class="field__hint">State presets and runtime values can override these defaults. Property definitions above and Runtime properties JSON below edit the same draft.</p>
      {fields.map((field, index) => {
        const id = `${prefix}-${index}`;
        if (field.type === "boolean") return (
          <label class="radio" for={id} key={field.name}>
            <input id={id} type="checkbox" checked={field.default === true} onChange={event => change(field.name, event.currentTarget.checked)} />
            Default for {field.name}
          </label>
        );
        return (
          <div class="field" key={field.name}>
            <label for={id}>Default for {field.name}</label>
            {field.type === "enum" ? (
              <select id={id} value={String(field.values?.indexOf(String(field.default)) ?? -1)} onChange={event => {
                const choice = field.values?.[Number(event.currentTarget.value)];
                if (choice !== undefined) change(field.name, choice);
              }}>
                <option value="-1" disabled>Choose a declared value</option>
                {(field.values ?? []).map((choice, choiceIndex) => <option key={choiceIndex} value={String(choiceIndex)}>{choice || "(empty string)"}</option>)}
              </select>
            ) : field.type === "string" ? (
              <textarea id={id} rows={Math.min(6, Math.max(2, field.text.split("\n").length))} value={field.text} onInput={event => change(field.name, event.currentTarget.value)} />
            ) : (
              <>
                <input id={id} type="text" inputMode="numeric" spellcheck={false} value={field.text} aria-describedby={`${id}-hint`} onInput={event => change(field.name, event.currentTarget.value)} />
                <small id={`${id}-hint`} class="field__hint">Whole safe integer. Preview validates the value before saving.</small>
                <label for={`${id}-minimum`}>Minimum for {field.name}</label>
                <input id={`${id}-minimum`} type="text" inputMode="decimal" spellcheck={false}
                  value={minimums.find(minimum => minimum.name === field.name)?.text ?? ""}
                  aria-describedby={`${id}-minimum-hint`} onInput={event => {
                    const next = setRuntimeMinimum(value, field.name, event.currentTarget.value);
                    if (next !== undefined) set(next);
                  }} />
                <small id={`${id}-minimum-hint`} class="field__hint">Finite number; Preview rejects incomplete or rounded values. Leave empty to remove the constraint.</small>
              </>
            )}
          </div>
        );
      })}
    </fieldset>
  );
}
