// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
// @vitest-environment jsdom
import {afterEach,expect,it} from "vitest";
import {contractControls} from "../../src/embed/contract-test-controls.ts";
afterEach(()=>document.body.replaceChildren());
function form() {
  const root=document.createElement("form");
  root.innerHTML='<fieldset data-state-index="0"><input value="editing"><label for="depth">Value for depth in editing</label><input id="depth" value="7"></fieldset>';
  document.body.append(root);return root;
}
it("never treats an assignment value as a preset name",async()=>{
  const root=form();
  await expect(contractControls(root,[{kind:"rename-state",name:"7",value:"wrong"}],()=>true)).rejects.toThrow("unavailable");
  expect(root.querySelector<HTMLInputElement>("#depth")?.value).toBe("7");
});
it("leaves disconnected, stale or disabled controls untouched",async()=>{
  const root=form();const action={kind:"state-value" as const,state:"editing",property:"depth",value:"8"};
  await contractControls(root,[action],()=>false);
  expect(root.querySelector<HTMLInputElement>("#depth")?.value).toBe("7");
  root.querySelector<HTMLInputElement>("#depth")?.setAttribute("disabled","");
  await expect(contractControls(root,[action],()=>true)).rejects.toThrow("unavailable");
  root.remove();await contractControls(root,[action],()=>true);
  expect(root.querySelector<HTMLInputElement>("#depth")?.value).toBe("7");
});
