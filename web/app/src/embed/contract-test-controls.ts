// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
import type { ContractControlAction } from "../host/vscode-messages.ts";

/** Drive fixed labelled controls only while the test owns this connected form. */
export async function contractControls(form:HTMLFormElement,actions:ContractControlAction[],owns:()=>boolean):Promise<void> {
  for (const action of actions) {
    if (!owns() || !form.isConnected) return;
    const labelled=(label:string)=>[...form.querySelectorAll<HTMLInputElement|HTMLTextAreaElement|HTMLSelectElement>("input,textarea,select")]
      .find(input=>[...input.labels ?? []].some(item=>item.textContent?.trim()===label));
    const button=(label:string)=>[...form.querySelectorAll<HTMLButtonElement>("button")].find(item=>(item.getAttribute("aria-label") ?? item.textContent)===label);
    let control:HTMLInputElement|HTMLTextAreaElement|HTMLSelectElement|HTMLButtonElement|undefined;
    switch (action.kind) {
      case "add-state": control=button("Add state preset"); break;
      case "add-event": control=button("Add event"); break;
      case "remove-state": control=button(`Remove state preset ${action.name}`); break;
      case "remove-event": control=button(`Remove event ${action.name}`); break;
      case "rename-state": case "rename-event":
        control=[...form.querySelectorAll(action.kind==="rename-state" ? "[data-state-index]" : "[data-event-index]")].map(group=>group.querySelector<HTMLInputElement>("input")).find(input=>input?.value===action.name) ?? undefined; break;
      case "state-assign": control=labelled(`Assign ${action.property} in ${action.state}`); break;
      case "state-value": control=labelled(`Value for ${action.property} in ${action.state}`); break;
      case "add-payload": control=button(`Add payload property to ${action.event}`); break;
      case "payload": control=labelled(`Payload property ${action.index+1} for ${action.event}`); break;
      case "remove-payload": control=button(`Remove payload property ${action.index+1} from ${action.event}`); break;
      case "payload-up": case "payload-down": control=button(`Move payload property ${action.index+1} ${action.kind==="payload-up" ? "up" : "down"} in ${action.event}`); break;
    }
    if (!control || control.matches(":disabled")) throw new Error(`Contract control unavailable: ${JSON.stringify(action)}`);
    if (control instanceof HTMLButtonElement) control.click();
    else if (action.kind==="state-assign" || action.kind==="state-value" && typeof action.value==="boolean") {
      if (!(control instanceof HTMLInputElement) || control.type!=="checkbox") throw new Error("Choose a boolean contract control");
      const checked=action.kind==="state-assign" ? action.checked : action.value;
      if (control.checked!==checked) control.click();
    } else if ("value" in action && typeof action.value==="string") {
      if (control instanceof HTMLInputElement && control.type==="checkbox") throw new Error("Contract checkbox needs a boolean");
      if (control instanceof HTMLSelectElement) {
        const option=[...control.options].find(option=>action.kind==="payload" ? option.value===action.value : option.textContent===(action.value || "(empty string)"));
        if (!option || option.disabled) throw new Error("Choose a declared contract value");
        control.value=option.value; control.dispatchEvent(new Event("change",{bubbles:true}));
      } else {control.value=action.value;control.dispatchEvent(new Event("input",{bubbles:true}));}
    } else throw new Error("Contract action does not match its native control");
    await new Promise(resolve=>setTimeout(resolve,0));
  }
}
