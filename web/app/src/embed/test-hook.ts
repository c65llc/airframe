// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The panel's test hook, ported in spirit from Gantry's useTestReport and
// test-apply: under the extension's integration tests alone (the page's
// config says test, which the panel sets only when AIRFRAME_PANEL_TEST is
// set), the page reports what it shows each time that changes, and lets
// the extension fill the token edit form, preview it and press Apply,
// through the form's own controls, so a test drives what a user would.
// embed.tsx starts it only when the config says test; otherwise nothing
// here runs and the extension's test-preview and test-apply are ignored.
// Each fill starts from the saved record: a draft an earlier one left is dropped.

import { effect } from "@preact/signals";
import type { ReadonlySignal } from "@preact/signals";

import type { Channel } from "./channel.ts";
import { contractControls } from "./contract-test-controls.ts";
import { MAX_TEST_TEXT } from "../host/vscode-messages.ts";
import type { ContrastTestFields, TestStatus, VariantControlAction, PropertyControlAction, ContractControlAction } from "../host/vscode-messages.ts";
import { forgetDrafts } from "../drafts.ts";
import { hrefFor, navigate, route } from "../router.ts";
import { app } from "../store.ts";

/** How long the hook waits for the form to appear or to be ready. */
const WAIT_MS = 30_000;

/** until resolves with get's value once it is not null, polling, or rejects after WAIT_MS. */
async function until<T>(what: string, get: () => T | null): Promise<T> {
  const start = Date.now();
  for (;;) {
    const v = get();
    if (v !== null) return v;
    if (Date.now() - start > WAIT_MS) throw new Error(`the test hook timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 25));
  }
}

/** status is what the page shows now. */
function status(project: string): TestStatus {
  const main = document.getElementById("main");
  return {
    project,
    route: hrefFor(route.value),
    status: document.querySelector(".edit__status")?.textContent ?? "",
    notice: app.notice.value ?? "",
    text: (main?.innerText ?? "").slice(0, MAX_TEST_TEXT),
    preview: document.querySelector(".edit__preview") !== null,
    canApply: document.querySelector<HTMLButtonElement>(".edit__actions .button--primary")?.disabled === false,
    defaults: Object.fromEntries([...document.querySelectorAll<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>("form.edit__form input,form.edit__form textarea,form.edit__form select")].flatMap(input => {
      const label = [...input.labels ?? []].map(label => label.textContent?.trim() ?? "").find(label => label.startsWith("Default for "));
      if (!label) return [];
      const value = input instanceof HTMLInputElement && input.type === "checkbox" ? input.checked
        : input instanceof HTMLSelectElement ? input.selectedOptions[0]?.textContent ?? "" : input.value;
      return [[label.slice("Default for ".length), value]];
    })),
  };
}

/**
 * preview opens token's edit form, types each of fields (by its key) into
 * its input as a user would, and submits the form, which previews.
 */
async function preview(token: string, fields: Record<string, string>, isCurrent: () => boolean, variation?: Record<string, string>): Promise<void> {
  const host = await until("the project", () => isCurrent() ? app.host.value : false);
  if (!host) return;
  const owns = () => isCurrent() && app.host.value === host;
  try {
    // Fixture restoration changes editor buffers before the panel's reload message
    // necessarily arrives. Read those buffers before creating the next draft.
    await app.reload();
    if (!owns()) return;
    forgetDrafts();
    navigate({ name: "tokenEdit", token });
    const form = await until("the edit form", () => {
      if (!owns()) return false;
      return [...document.querySelectorAll<HTMLFormElement>("form.edit__form")]
        .find((candidate) => candidate.getAttribute("aria-label") === `Edit token ${token}`) ?? null;
    });
    if (!form) return;
    if (variation) {
      for (const [axis, value] of Object.entries(variation)) {
        if (!owns()) return;
        const select = [...document.querySelectorAll<HTMLSelectElement>("select")].find(select =>
          [...select.labels ?? []].some(label => label.querySelector("span")?.textContent?.trim() === `Variation ${axis}`));
        if (!select || ![...select.options].some(option => option.value === value)) throw new Error(`Missing declared variation ${axis}=${value}`);
        select.value = value;
        select.dispatchEvent(new Event("change", { bubbles: true }));
        await new Promise(resolve => setTimeout(resolve, 0));
      }
      if (!owns()) return;
      const button = [...document.querySelectorAll<HTMLButtonElement>("button")].find(button => button.textContent === "Edit this variation");
      if (!button || button.disabled) throw new Error("Choose a platform or environment variation before editing");
      button.click();
      await new Promise(resolve => setTimeout(resolve, 0));
    }
    for (const [key, value] of Object.entries(fields)) {
      const input = await until(`the field ${key}`, () => !owns() ? false :
        form.querySelector<HTMLInputElement | HTMLTextAreaElement>(`#${CSS.escape(`field-${key}`)}`),
      );
      if (!input) return;
      input.value = value;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    }
    // Let the form render the typed values before it reads them.
    await new Promise((r) => setTimeout(r, 50));
    if (owns() && form.isConnected) form.requestSubmit();
  } catch (err) {
    if (owns()) throw err;
  }
}

async function variantControls(form: HTMLFormElement, actions: VariantControlAction[], owns: () => boolean): Promise<void> {
  for (const action of actions) {
    if (!owns() || !form.isConnected) return;
    let label: string;
    switch (action.kind) {
      case "add": label = "Add variant"; break;
      case "empty": label = "Use no variants"; break;
      case "reset": label = "Reset to shared variants"; break;
      case "id": label = `ID for variant ${action.index + 1}`; break;
      case "description": label = `Description for variant ${action.index + 1}`; break;
      case "token": label = `${action.name} for variant ${action.index + 1}`; break;
      case "remove": label = `Remove variant ${action.index + 1}`; break;
      case "up": case "down": label = `Move variant ${action.index + 1} ${action.kind}`; break;
      case "omit-description": label = `Omit description for variant ${action.index + 1}`; break;
      case "omit-tokens": label = `Omit token list for variant ${action.index + 1}`; break;
    }
    const inputAction = ["id", "description", "token", "reset"].includes(action.kind);
    const control = inputAction ? [...form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>("input,textarea")]
      .find(input => [...input.labels ?? []].some(item => item.textContent?.trim() === label))
      : [...form.querySelectorAll<HTMLButtonElement>("button")].find(button => button.textContent === label);
    if (!control || control.matches(":disabled")) throw new Error(`The variant control is unavailable: ${label}`);
    if (action.kind === "token" || action.kind === "reset") {
      if (!(control instanceof HTMLInputElement) || control.type !== "checkbox") throw new Error(`Missing checkbox: ${label}`);
      const checked = action.kind === "token" ? action.checked : true;
      if (control.checked !== checked) control.click();
    } else if (action.kind === "id" || action.kind === "description") {
      if (control instanceof HTMLButtonElement) throw new Error(`Missing text control: ${label}`);
      control.value = action.value;
      control.dispatchEvent(new Event("input", {bubbles: true}));
    } else control.click();
    // Each control reads the latest shared JSON draft after its render.
    await new Promise(resolve => setTimeout(resolve, 0));
  }
}

async function propertyControls(form: HTMLFormElement, actions: PropertyControlAction[], owns: () => boolean): Promise<void> {
  for (const action of actions) {
    if (!owns() || !form.isConnected) return;
    const labelled = (label: string) => [...form.querySelectorAll<HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement>("input,select,textarea")]
      .find(input => [...input.labels ?? []].some(item => item.textContent?.trim() === label));
    const button = (label: string) => [...form.querySelectorAll<HTMLButtonElement>("button")].find(item => item.textContent === label);
    const control = action.kind === "add" ? button("Add property")
      : action.kind === "remove" ? button(`Remove property ${action.name}`)
      : action.kind === "name" ? [...form.querySelectorAll<HTMLInputElement>("[data-property-index] input")].find(input => input.value === action.name)
      : labelled(`${action.kind === "type" ? "Type" : action.kind === "values" ? "Enum members" : "Minimum"} for ${action.name}`);
    if (!control || control.matches(":disabled")) throw new Error(`Property control unavailable: ${JSON.stringify(action)}`);
    if (action.kind === "add" || action.kind === "remove") {
      if (!(control instanceof HTMLButtonElement)) throw new Error("Missing property action button");
      control.click();
    } else {
      if (control instanceof HTMLButtonElement) throw new Error("Missing property input");
      if (action.kind === "type" && (!(control instanceof HTMLSelectElement) || ![...control.options].some(option => option.value === action.value))) throw new Error("Choose a declared property type");
      control.value = action.value;
      control.dispatchEvent(new Event(action.kind === "type" ? "change" : "input",{bubbles:true}));
    }
    await new Promise(resolve => setTimeout(resolve,0));
  }
}

/** componentPreview uses labelled controls only; it grants no selector, script or file-write capability. */
async function componentPreview(component: string, defaults: Record<string, string | boolean>, isCurrent: () => boolean, reset?: boolean, actions?: VariantControlAction[], properties?: PropertyControlAction[], contract?: ContractControlAction[]): Promise<void> {
  const host = await until("the project", () => isCurrent() ? app.host.value : false);
  if (!host) return;
  const owns = () => isCurrent() && app.host.value === host;
  await app.reload();
  if (!owns()) return;
  forgetDrafts();
  navigate({ name: "components" });
  await new Promise(resolve => setTimeout(resolve, 0));
  if (!owns()) return;
  navigate({ name: "componentEdit", component });
  const form = await until("the component form", () => !owns() ? false :
    [...document.querySelectorAll<HTMLFormElement>("form.edit__form")].find(form => form.getAttribute("aria-label") === `Edit component ${component}`) ?? null);
  if (!form) return;
  if (reset === true) {
    const input = [...form.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')].find(input =>
      [...input.labels ?? []].some(label => label.textContent?.trim() === "Reset to shared runtime contract"));
    if (!input) throw new Error("No shared runtime contract is available to restore");
    if (!input.checked) input.click();
    await new Promise(resolve => setTimeout(resolve, 0));
  }
  if (actions) await variantControls(form, actions, owns);
  if (properties) await propertyControls(form, properties, owns);
  if (contract) await contractControls(form, contract, owns);
  for (const [name, value] of Object.entries(defaults)) {
    if (!owns() || !form.isConnected) return;
    const input = [...form.querySelectorAll<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>("input,textarea,select")]
      .find(input => [...input.labels ?? []].some(label => label.textContent?.trim() === `Default for ${name}`));
    if (!input) throw new Error(`Missing default control for ${name}`);
    if (input instanceof HTMLInputElement && input.type === "checkbox") {
      if (typeof value !== "boolean") throw new Error(`${name} needs a boolean`);
      if (input.checked !== value) input.click();
    } else {
      if (typeof value !== "string") throw new Error(`${name} needs text`);
      if (input instanceof HTMLSelectElement) {
        const option = [...input.options].find(option => option.textContent === value);
        if (!option) throw new Error(`Missing declared value for ${name}`);
        input.value = option.value;
        input.dispatchEvent(new Event("change", { bubbles: true }));
      } else {
        input.value = value;
        input.dispatchEvent(new Event("input", { bubbles: true }));
      }
    }
    // Let the shared schema draft render before the next control edits it.
    await new Promise(resolve => setTimeout(resolve, 0));
  }
  await new Promise(resolve => setTimeout(resolve, 50));
  if (owns() && form.isConnected) form.requestSubmit();
}

/** Drive labelled contrast controls; Preview and Apply retain their normal ownership checks. */
async function contrastPreview(rule: string | undefined, fields: ContrastTestFields, isCurrent: () => boolean): Promise<void> {
  const host = await until("the project", () => isCurrent() ? app.host.value : false);
  if (!host) return;
  const owns = () => isCurrent() && app.host.value === host;
  await app.reload();
  if (!owns()) return;
  forgetDrafts();
  navigate({name: "contrast"});
  await new Promise(resolve => setTimeout(resolve, 0));
  if (!owns()) return;
  navigate({name: "contrastEdit", ...(rule === undefined ? {} : {rule})});
  const form = await until("the contrast form", () => {
    if (!owns()) return false;
    // Invalid source is a real read-only error view, not an absent control to wait for.
    if (document.getElementById("contrast-edit-title") && document.querySelector("#main [role=alert]")) return false;
    return [...document.querySelectorAll<HTMLFormElement>("form.edit__form")].find(form => form.getAttribute("aria-label") === `Edit contrast rule ${rule ?? "new"}`) ?? null;
  });
  if (!form) return;
  const values: Record<string, string | boolean> = {};
  for (const [key, label] of Object.entries({id: "Rule ID", fg: "Foreground", bg: "Background layer 1", min: "Minimum ratio", remove: "Remove this rule"} as const)) {
    const value = fields[key as keyof Omit<ContrastTestFields, "contexts">];
    if (value !== undefined) values[label] = value;
  }
  for (const [axis, checked] of Object.entries(fields.contexts ?? {})) values[`Check ${axis}`] = checked;
  for (const [label, value] of Object.entries(values)) {
    if (!owns() || !form.isConnected) return;
    const control = [...form.querySelectorAll<HTMLInputElement | HTMLSelectElement>("input,select")]
      .find(input => [...input.labels ?? []].some(item => item.textContent?.trim() === label));
    if (!control || control.matches(":disabled")) throw new Error(`Contrast control unavailable: ${label}`);
    if (control instanceof HTMLInputElement && control.type === "checkbox") {
      if (typeof value !== "boolean") throw new Error(`${label} needs a boolean`);
      if (control.checked !== value) control.click();
    } else {
      if (typeof value !== "string") throw new Error(`${label} needs text`);
      if (control instanceof HTMLSelectElement && ![...control.options].some(option => option.value === value)) throw new Error(`Choose a declared token for ${label}`);
      control.value = value;
      control.dispatchEvent(new Event(control instanceof HTMLSelectElement ? "change" : "input", {bubbles: true}));
    }
    await new Promise(resolve => setTimeout(resolve, 0));
  }
  await new Promise(resolve => setTimeout(resolve, 50));
  if (owns() && form.isConnected) form.requestSubmit();
}

/** apply presses the edit form's Apply once a preview enables it. */
async function apply(): Promise<void> {
  const button = await until("an enabled Apply", () => {
    const b = document.querySelector<HTMLButtonElement>(".edit__actions .button--primary");
    return b && !b.disabled ? b : null;
  });
  button.click();
}

/** Report test-only status and drive controls; return cleanup for the owning document. */
export function startTestHook(channel: Channel, project: ReadonlySignal<string>, projectRevision: ReadonlySignal<number>): () => void {
  let stopped = false;
  const subscriptions: Array<() => void> = [];
  let last = "";
  /** The latest drive that filled its form, or gave up; see TestStatus.drives. */
  let drivesDone = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const report = () => {
    timer = undefined;
    if (stopped) return;
    const s = { ...status(project.value), drives: drivesDone };
    const key = JSON.stringify(s);
    if (key === last) return;
    last = key;
    channel.post({ type: "test-status", ...s });
  };
  const soon = () => {
    if (!stopped) timer ??= setTimeout(report, 50);
  };
  const observer = new MutationObserver(soon);
  observer.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true });
  // The signals the report reads that the page may not render at once.
  const stopEffect = effect(() => {
    void project.value;
    void app.notice.value;
    void route.value;
    soon();
  });
  let editSequence = 0;
  /** begin counts a new drive of the page, whose status is not the last one's failure. */
  const begin = () => {
    if (app.notice.value?.startsWith("test hook:")) app.notice.value = null;
    return ++editSequence;
  };
  /** finish counts drive sequence as done, unless a newer one has the page. */
  const finish = (sequence: number) => {
    if (editSequence !== sequence) return;
    drivesDone = sequence;
    soon();
  };
  const failed = (err: unknown) => {
    // The test reads this as the status, and fails on it.
    if (stopped) return;
    app.notice.value = `test hook: ${err instanceof Error ? err.message : String(err)}`;
  };
  subscriptions.push(channel.on("test-preview", (msg) => {
    if (msg.type !== "test-preview") return;
    const revision = projectRevision.value;
    const sequence = begin();
    const isCurrent = () => !stopped && projectRevision.value === revision && editSequence === sequence;
    preview(msg.token, msg.fields, isCurrent, msg.variation).catch((err) => { if (isCurrent()) failed(err); }).finally(() => finish(sequence));
  }));
  subscriptions.push(channel.on("test-contrast-preview", msg => {
    if (msg.type !== "test-contrast-preview") return;
    const revision = projectRevision.value;
    const sequence = begin();
    const isCurrent = () => !stopped && projectRevision.value === revision && editSequence === sequence;
    contrastPreview(msg.rule, msg.fields, isCurrent).catch(err => { if (isCurrent()) failed(err); }).finally(() => finish(sequence));
  }));
  subscriptions.push(channel.on("test-component-preview", msg => {
    if (msg.type !== "test-component-preview") return;
    const revision = projectRevision.value;
    const sequence = begin();
    const isCurrent = () => !stopped && projectRevision.value === revision && editSequence === sequence;
    componentPreview(msg.component, msg.defaults, isCurrent, msg.reset, undefined, msg.properties, msg.contract).catch(err => { if (isCurrent()) failed(err); }).finally(() => finish(sequence));
  }));
  subscriptions.push(channel.on("test-component-variants", msg => {
    if (msg.type !== "test-component-variants") return;
    const revision = projectRevision.value;
    const sequence = begin();
    const isCurrent = () => !stopped && projectRevision.value === revision && editSequence === sequence;
    componentPreview(msg.component, {}, isCurrent, undefined, msg.actions).catch(err => { if (isCurrent()) failed(err); }).finally(() => finish(sequence));
  }));
  subscriptions.push(channel.on("test-apply", () => {
    apply().catch(failed);
  }));
  return () => {
    stopped = true;
    editSequence++;
    observer.disconnect();
    stopEffect();
    for (const unsubscribe of subscriptions) unsubscribe();
    if (timer !== undefined) clearTimeout(timer);
    timer = undefined;
  };
}
