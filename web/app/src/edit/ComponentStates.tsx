// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { useId, useLayoutEffect, useRef } from "preact/hooks";
import { contractMembers, editContractMember } from "./runtime-contract-draft.ts";
import { runtimeDefaultFields, runtimeInputLiteral } from "./runtime-property-defaults.ts";

/** State assignments share live property definitions and the canonical Preview/Save draft. */
export function ComponentStates({value, properties, set, disabled}: {value:string; properties:string; set(value:string):void; disabled:boolean}) {
  const prefix = useId();
  const root = useRef<HTMLFieldSetElement>(null);
  const add = useRef<HTMLButtonElement>(null);
  const focus = useRef<number | null>(null);
  const states = contractMembers(value);
  const fields = contractMembers(properties) === null ? [] : runtimeDefaultFields(properties);
  useLayoutEffect(() => {
    const index = focus.current; focus.current = null;
    if (index === null) return;
    if (index < 0) add.current?.focus();
    else root.current?.querySelector<HTMLInputElement>(`[data-state-index="${index}"] input`)?.focus();
  });
  function edit(path:string[], name:string, action:Parameters<typeof editContractMember>[3]) {
    if (disabled) return;
    const next = editContractMember(value,path,name,action);
    if (next !== undefined) set(next);
  }
  return <fieldset ref={root} class="edit__group edit__states" disabled={disabled}>
    <legend>State presets</legend>
    <p class="field__hint">Unassigned properties inherit their defaults. Preview validates assignments against the current property definitions before saving.</p>
    {states === null ? <p class="field__hint">Repair Runtime states JSON below to use these controls. Your draft is preserved.</p> : states.map((state,index) => {
      const id = `${prefix}-${index}`;
      const assignments = contractMembers(state.literal);
      return <fieldset key={index} data-state-index={index} class="edit__group">
        <legend>State preset {index+1}</legend>
        <div class="field"><label for={`${id}-name`}>Name for state preset {index+1}</label>
        <input id={`${id}-name`} value={state.name} spellcheck={false} onInput={event=>edit([],state.name,{kind:"rename",name:event.currentTarget.value})} /></div>
        {assignments === null ? <p class="field__hint">Repair this preset's object in Runtime states JSON below. Its value is preserved.</p> : <>
          {fields.map((field,fieldIndex) => {
            const assignment = assignments.find(member=>member.name===field.name);
            const literal = assignment?.literal ?? (field.type === "integer" && typeof field.default === "number" ? field.text : JSON.stringify(field.default));
            const current:unknown = JSON.parse(literal);
            const text = typeof current === "string" ? current : literal;
            const inputId = `${id}-${fieldIndex}`;
            const isValid = field.type === "boolean" ? typeof current === "boolean" : field.type === "integer" ? typeof current === "number" && Number.isSafeInteger(current) && (field.minimum === undefined || current >= field.minimum) : typeof current === "string" && (field.type !== "enum" || !!field.values?.includes(current));
            function change(input:string|boolean) {
              const updated = runtimeInputLiteral(field,input);
              if (updated !== undefined) edit([state.name],field.name,{kind:"set",literal:updated});
            }
            return <div key={field.name}>
              <label class="radio" for={`${inputId}-assign`}>
              <input id={`${inputId}-assign`} type="checkbox" checked={!!assignment} onChange={event=>edit([state.name],field.name,event.currentTarget.checked ? {kind:"set",literal} : {kind:"remove"})} />Assign {field.name} in {state.name}</label>
              {field.type === "boolean" ? <label class="radio" for={inputId}><input id={inputId} type="checkbox" disabled={!assignment} checked={current===true} onChange={event=>change(event.currentTarget.checked)} />Value for {field.name} in {state.name}</label>
                : <div class="field"><label for={inputId}>Value for {field.name} in {state.name}</label>{field.type === "enum" ? <select id={inputId} disabled={!assignment} value={String(typeof current === "string" ? field.values?.indexOf(current) ?? -1 : -1)} onChange={event=>{
                  const choice = field.values?.[Number(event.currentTarget.value)]; if (choice !== undefined) change(choice);
                }}><option value="-1" disabled>Choose a declared value</option>{field.values?.map((choice,choiceIndex)=><option key={choiceIndex} value={String(choiceIndex)}>{choice || "(empty string)"}</option>)}</select>
                : field.type === "string" ? <textarea id={inputId} disabled={!assignment} rows={Math.min(6,Math.max(2,text.split("\n").length))} value={text} onInput={event=>change(event.currentTarget.value)} />
                : <input id={inputId} disabled={!assignment} type="text" inputMode="numeric" spellcheck={false} value={text} onInput={event=>change(event.currentTarget.value)} />}</div>}
              {!isValid ? <small class="field__hint">This value does not match the property definition. Edit it or repair Runtime states JSON before Preview.</small> : null}
            </div>;
          })}
          {assignments.filter(member=>!fields.some(field=>field.name===member.name)).map(member=><div key={member.name}>
            <p>Unknown assignment {member.name}: <code>{member.literal}</code></p>
            <button type="button" class="button button--small" onClick={()=>edit([state.name],member.name,{kind:"remove"})}>Remove unknown assignment {member.name} in {state.name}</button>
          </div>)}
        </>}
        <button type="button" class="button button--small" onClick={()=>{focus.current=Math.min(index,(states?.length ?? 0)-2);edit([],state.name,{kind:"remove"});}}>Remove state preset {state.name}</button>
      </fieldset>;
    })}
    <button ref={add} type="button" class="button button--small" disabled={states===null} onClick={()=>{
      let name="state"; let suffix=2;
      while (states?.some(state=>state.name===name)) name=`state-${suffix++}`;
      focus.current=states?.length ?? 0; edit([],name,{kind:"set",literal:"{}"});
    }}>Add state preset</button>
  </fieldset>;
}
