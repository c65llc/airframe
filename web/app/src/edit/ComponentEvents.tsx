// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import { useId, useLayoutEffect, useRef } from "preact/hooks";
import { contractMembers, editContractMember } from "./runtime-contract-draft.ts";

function payloadReferences(literal:string):string[]|null {
  const value:unknown=JSON.parse(literal);
  return Array.isArray(value) && value.every(member=>typeof member==="string") ? value as string[] : null;
}

/** Ordered event references share the live contract draft and canonical Preview/Save. */
export function ComponentEvents({value,properties,set,disabled}:{value:string;properties:string;set(value:string):void;disabled:boolean}) {
  const prefix=useId();
  const root=useRef<HTMLFieldSetElement>(null);
  const add=useRef<HTMLButtonElement>(null);
  const focus=useRef<{event:number;payload?:number}|null>(null);
  const events=contractMembers(value);
  const names=contractMembers(properties)?.map(property=>property.name) ?? [];
  useLayoutEffect(()=>{
    const target=focus.current; focus.current=null;
    if (!target) return;
    if (target.event<0) {add.current?.focus();return;}
    const event=root.current?.querySelector(`[data-event-index="${target.event}"]`);
    if (target.payload===undefined) event?.querySelector<HTMLInputElement>("input")?.focus();
    else if (target.payload<0) {
      const addPayload=event?.querySelector<HTMLButtonElement>("[data-add-payload]");
      if (addPayload && !addPayload.disabled) addPayload.focus();
      else event?.querySelector<HTMLInputElement>("input")?.focus();
    }
    else event?.querySelector<HTMLSelectElement>(`[data-payload-index="${target.payload}"]`)?.focus();
  });
  function edit(name:string,action:Parameters<typeof editContractMember>[3]) {
    if (disabled) return;
    const next=editContractMember(value,[],name,action);
    if (next!==undefined) set(next);
  }
  function payload(name:string,event:number,references:string[],index:number) {
    focus.current={event,payload:index};
    edit(name,{kind:"set",literal:JSON.stringify(references)});
  }
  return <fieldset ref={root} class="edit__group" disabled={disabled}>
    <legend>Event payloads</legend>
    <p class="field__hint">Payloads reference declared properties in order. Unknown references are preserved until you replace or remove them. Preview validates the complete contract.</p>
    {events===null ? <p class="field__hint">Repair Runtime events JSON below to use these controls. Your draft is preserved.</p> : events.map((event,index)=>{
      const id=`${prefix}-${index}`;
      const references=payloadReferences(event.literal);
      return <fieldset key={index} data-event-index={index} class="edit__group">
        <legend>Event {index+1}</legend>
        <div class="field"><label for={`${id}-name`}>Name for event {index+1}</label>
          <input id={`${id}-name`} value={event.name} spellcheck={false} onInput={input=>edit(event.name,{kind:"rename",name:input.currentTarget.value})} /></div>
        {references===null ? <p class="field__hint">Repair this event's payload as an array of property names in Runtime events JSON below. Its original literal is preserved.</p> : <>
          {references.map((name,position)=><div key={position} class="field">
            <label for={`${id}-${position}`}>Payload property {position+1} for {event.name}</label>
            <select id={`${id}-${position}`} data-payload-index={position} value={name} onChange={input=>{
              const next=[...references]; next[position]=input.currentTarget.value; payload(event.name,index,next,position);
            }}>
              {!names.includes(name) ? <option value={name}>Unknown property: {name || "(empty string)"}</option> : null}
              {names.map(property=><option key={property} value={property}>{property || "(empty string)"}</option>)}
            </select>
            <div class="radio">
              <button type="button" class="button button--small" aria-label={`Move payload property ${position+1} up in ${event.name}`} disabled={position===0} onClick={()=>{
                const next=[...references]; next.splice(position-1,2,name,references[position-1] as string); payload(event.name,index,next,position-1);
              }}>Move up</button>
              <button type="button" class="button button--small" aria-label={`Move payload property ${position+1} down in ${event.name}`} disabled={position===references.length-1} onClick={()=>{
                const next=[...references]; next.splice(position,2,references[position+1] as string,name); payload(event.name,index,next,position+1);
              }}>Move down</button>
            </div>
            <button type="button" class="button button--small" aria-label={`Remove payload property ${position+1} from ${event.name}`} onClick={()=>payload(event.name,index,references.filter((_,i)=>i!==position),Math.min(position,references.length-2))}>Remove property</button>
          </div>)}
          <button data-add-payload aria-label={`Add payload property to ${event.name}`} type="button" class="button button--small" disabled={!names.some(name=>!references.includes(name))} onClick={()=>{
            const name=names.find(name=>!references.includes(name));
            if (name!==undefined) payload(event.name,index,[...references,name],references.length);
          }}>Add payload property</button>
        </>}
        <button type="button" class="button button--small" aria-label={`Remove event ${event.name}`} onClick={()=>{focus.current={event:Math.min(index,(events?.length ?? 0)-2)};edit(event.name,{kind:"remove"});}}>Remove event</button>
      </fieldset>;
    })}
    <button ref={add} type="button" class="button button--small" disabled={events===null} onClick={()=>{
      let name="event";let suffix=2;
      while(events?.some(event=>event.name===name)) name=`event-${suffix++}`;
      focus.current={event:events?.length ?? 0};edit(name,{kind:"set",literal:"[]"});
    }}>Add event</button>
  </fieldset>;
}
