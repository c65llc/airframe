// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The messages between the VS Code extension and the token panel's webview,
// and the guards each side reads them through (ported from Gantry's
// vscode-messages.ts). Both sides import this file, so the two agree on one
// shape. A message that is not one of these, or that names a path other
// than a clean project-relative one, is refused before anything acts on it.
//
// The webview asks; the extension answers with a reply of the same id. A
// core call carries only the arguments after the files: the extension
// passes core its own read of the project, so a page can never have core
// speak of files the extension did not read. A write is checked here for
// shape and size alone; the extension still takes it only when it is an
// edit result its own core produced. The extension also tells the webview
// when the project changed (reload) and what it is called (project).
//
// Under integration tests alone (EmbedConfig.test, set by AIRFRAME_PANEL_TEST),
// bounded messages report the view and drive existing labelled edit controls.
// The page ignores control actions unless its config says test.

import { checkPath } from "./host.ts";

/**
 * The bounded token/component calls the webview may make (show is the
 * inspector's resolved chains, find the token search). Never scope or diff.
 */
export const CORE_FNS = ["values", "matrix", "contrastRules", "contrastRuleSet", "lint", "tokenSet", "components", "componentSet", "gamut", "show", "find"] as const;
export type CoreFn = (typeof CORE_FNS)[number];

/** The most text one write may carry, all its files together, in UTF-16 code units (counted without encoding). */
export const MAX_WRITE_BYTES = 16 * 1024 * 1024;

/** The most text a test-status may carry of the page's view. */
export const MAX_TEST_TEXT = 256 * 1024;

/** What the panel's page carries in its JSON script tag (id airframe-embed), which the bundle reads. */
export interface EmbedConfig {
  /** The project folder's name, shown in the header. */
  project: string;
  /** The view the panel opens: one of the embed routes. */
  route: string;
  /** Set only under the integration tests (AIRFRAME_PANEL_TEST): turns on the test-only messages. */
  test?: boolean;
}

/** What the page shows, as test-status reports it under the integration tests. */
export interface TestStatus {
  /** The project name in the header. */
  project: string;
  /** The route shown. */
  route: string;
  /** The edit form's status line, or "" when there is none. */
  status: string;
  /** The app's notice, or "". */
  notice: string;
  /** The view's text (capped at MAX_TEST_TEXT). */
  text: string;
  /** Whether the edit form shows a preview. */
  preview: boolean;
  /** Actual Apply-button availability under native tests only. */
  canApply?: boolean;
  /** Values read from labelled runtime default controls, under native tests only. */
  defaults?: Record<string, string | boolean>;
  /**
   * How many of the previews the tests asked for since the page started it
   * has filled and submitted, or given up on. A status with fewer than were
   * asked for still shows the view an earlier one left. Absent: none.
   */
  drives?: number;
}

// ---------------------------------------------------------------------
// Webview → extension.

export type ToExtension =
  | { type: "readAll"; id: number }
  | { type: "stat"; id: number; path: string }
  /** args follow the project's files, which the extension supplies. */
  | { type: "core"; id: number; fn: CoreFn; args: unknown[] }
  /** The new text of each file; Airframe never deletes, so no null. */
  | { type: "write"; id: number; changes: Record<string, string> }
  /** Reveal where a token is used, in the editor. */
  | { type: "usages"; token: string }
  /** The webview's bundle is running and listening. */
  | { type: "ready" }
  /** Test-only: what the page shows now. */
  | ({ type: "test-status" } & TestStatus);

// ---------------------------------------------------------------------
// Extension → webview.

/** Fixed semantic control actions under native integration tests only. */
export type PropertyControlAction =
  | {kind: "add"}
  | {kind: "remove"; name: string}
  | {kind: "name" | "type" | "values" | "minimum"; name: string; value: string};

/** Bounded integration-only actions for existing state/event controls. */
export type ContractControlAction =
  | {kind:"add-state"|"add-event"}
  | {kind:"rename-state"|"rename-event";name:string;value:string}
  | {kind:"remove-state"|"remove-event";name:string}
  | {kind:"state-assign";state:string;property:string;checked:boolean}
  | {kind:"state-value";state:string;property:string;value:string|boolean}
  | {kind:"add-payload";event:string}
  | {kind:"payload";event:string;index:number;value:string}
  | {kind:"remove-payload"|"payload-up"|"payload-down";event:string;index:number};

export type VariantControlAction =
  | {kind: "add" | "empty" | "reset"}
  | {kind: "remove" | "up" | "down" | "omit-description" | "omit-tokens"; index: number}
  | {kind: "id" | "description"; index: number; value: string}
  | {kind: "token"; index: number; name: string; checked: boolean};

/** Bounded integration-only values for the contrast editor's existing controls. */
export interface ContrastTestFields {
  id?: string;
  fg?: string;
  bg?: string;
  min?: string;
  remove?: boolean;
  contexts?: Record<string, boolean>;
}

export type FromExtension =
  | { type: "reply"; id: number; ok: true; value: unknown }
  | { type: "reply"; id: number; ok: false; error: string; name: string }
  /** The project changed (a file, or a buffer typed in): check it again. */
  | { type: "reload" }
  /** The project folder's name. */
  | { type: "project"; name: string }
  /** Test-only: open token's edit form, fill these fields (by key) and preview. */
  | { type: "test-preview"; token: string; fields: Record<string, string>; variation?: Record<string, string> }
  /** Test-only: press the edit form's Apply. */
  | { type: "test-contrast-preview"; rule?: string; fields: ContrastTestFields }
  | { type: "test-apply" }
  /** Test-only: fill labelled default controls in one component form and preview. */
  | { type: "test-component-preview"; component: string; defaults: Record<string, string | boolean>; reset?: boolean; properties?: PropertyControlAction[]; contract?: ContractControlAction[] }
  | {type: "test-component-variants"; component: string; actions: VariantControlAction[]};

// ---------------------------------------------------------------------
// The guards.

/** A guard's verdict: the message, typed, or why it was refused. */
export type Checked<T> = { ok: true; value: T } | { ok: false; error: string };

const refuse = (error: string): { ok: false; error: string } => ({ ok: false, error });

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v) && !ArrayBuffer.isView(v);
}

function isId(v: unknown): v is number {
  return typeof v === "number" && Number.isSafeInteger(v) && v >= 0;
}

/** isPath reports whether v is a clean project-relative slash path (host.ts's checkPath). */
function isPath(v: unknown): v is string {
  if (typeof v !== "string") return false;
  try {
    checkPath(v);
    return true;
  } catch {
    return false;
  }
}

/** checkWrite checks a write's changes: clean paths, text only (never null), within MAX_WRITE_BYTES. */
function checkWrite(changes: unknown): string | undefined {
  if (!isObject(changes)) return "a write carries changes";
  const paths = Object.keys(changes);
  if (paths.length === 0) return "a write changes at least one file";
  let size = 0;
  for (const path of paths) {
    if (!isPath(path)) return `${JSON.stringify(path)} is not a path inside the project`;
    const text = changes[path];
    if (text === null) return `${path}: Airframe never deletes a file`;
    if (typeof text !== "string") return `${path}: a change is text`;
    size += path.length + text.length;
    if (size > MAX_WRITE_BYTES) return `the write is over ${MAX_WRITE_BYTES} characters`;
  }
  return undefined;
}

/** The keys core's payload takes from the extension: an argument object must never carry them, or it would override what the extension read. */
const RESERVED = ["files", "base", "head"] as const;

/** The options values takes (ValuesOptions in core's types.ts). */
const VALUES_OPTIONS = ["contexts", "file", "origins"];

/** The options find takes (FindOptions in core's types.ts). */
const FIND_OPTIONS = ["file", "type", "limit", "retired"];

function isPlain(v: unknown): v is Record<string, unknown> {
  return isObject(v) && (Object.getPrototypeOf(v) === Object.prototype || Object.getPrototypeOf(v) === null);
}

/** reserved names the first of files, base or head that o owns, if any. */
function reserved(o: Record<string, unknown>): string | undefined {
  return RESERVED.find((k) => Object.hasOwn(o, k));
}

/**
 * checkCoreArgs checks a core call's arguments, which follow the files the
 * extension supplies. core's client spreads an argument object into the
 * payload after files, so an object carrying files would replace the
 * extension's read of the project; each call's shape is held exactly.
 */
function checkCoreArgs(fn: CoreFn, args: unknown[]): string | undefined {
  for (const a of args) {
    if (isObject(a)) {
      const k = reserved(a);
      if (k !== undefined) return `core's arguments may not carry ${k}: the extension supplies the project's files`;
    }
  }
  switch (fn) {
    case "components":
    case "contrastRules":
    case "matrix":
      return args.length === 0 ? undefined : `${fn} takes no arguments`;
    case "lint":
      return args.length === 0 || (args.length === 1 && typeof args[0] === "boolean") ? undefined : "lint takes no arguments or strict, true or false";
    case "values": {
      if (args.length === 0) return undefined;
      const o = args[0];
      if (args.length !== 1 || !isPlain(o)) return "values takes no arguments or one object of options";
      const bad = Object.keys(o).find((k) => !VALUES_OPTIONS.includes(k));
      if (bad !== undefined) return `values has no option ${JSON.stringify(bad)}`;
      if (Object.hasOwn(o, "origins") && typeof o["origins"] !== "boolean") return "values origins must be true or false";
      return undefined;
    }
    case "contrastRuleSet": {
      const options = args[0];
      if (args.length !== 1 || !isPlain(options)) return "contrastRuleSet takes one rule operation object";
      const extra = Object.keys(options).find(key => !["id", "set", "create", "remove", "baseVersion"].includes(key));
      if (extra !== undefined) return `contrastRuleSet has no option ${JSON.stringify(extra)}; remove it and retry`;
      if (typeof options["id"] !== "string" || options["id"] === "") return "contrastRuleSet needs a nonempty rule ID; choose a rule and retry";
      for (const flag of ["create", "remove"]) if (options[flag] !== undefined && typeof options[flag] !== "boolean") return `contrastRuleSet ${flag} must be true or false; fix it and retry`;
      if (options["baseVersion"] !== undefined && typeof options["baseVersion"] !== "string") return "contrastRuleSet baseVersion must be a record version string; reload the rule and retry";
      if (options["remove"] === true) return options["create"] === true || options["set"] !== undefined ? "rule removal cannot include create or set; choose one operation" : undefined;
      if (!isPlain(options["set"])) return "contrastRuleSet needs an object of field changes in set; fix set and retry";
      return options["create"] === true && options["baseVersion"] !== undefined ? "a new rule has no baseVersion; remove it and preview again" : undefined;
    }
    case "componentSet": {
      const options = args[0];
      if (args.length !== 1 || !isPlain(options)) return "componentSet takes one object with id, set and optional boolean create";
      const extra = Object.keys(options).find(key => !["id", "set", "create"].includes(key));
      if (extra !== undefined) return `componentSet has no option ${JSON.stringify(extra)}; use id, set and optional create`;
      if (typeof options["id"] !== "string" || options["id"] === "") return "componentSet needs a non-empty component id; choose a component and retry";
      if (!isPlain(options["set"])) return "componentSet needs an object of field changes in set; fix set and retry";
      if (options["create"] !== undefined && typeof options["create"] !== "boolean") return "componentSet create must be true or false; fix create and retry";
      return undefined;
    }
    case "tokenSet": {
      const o = args[0];
      if (args.length !== 1 || !isPlain(o)) return "tokenSet takes one object, name and set";
      const extra = Object.keys(o).find((k) => k !== "name" && k !== "set");
      if (extra !== undefined) return `tokenSet takes only name and set, not ${JSON.stringify(extra)}`;
      if (typeof o["name"] !== "string" || o["name"] === "") return "tokenSet's name is a non-empty string";
      return isPlain(o["set"]) ? undefined : "tokenSet's set is an object";
    }
    case "show":
      return args.length === 1 && typeof args[0] === "string" && args[0] !== "" ? undefined : "show takes one token name";
    case "find": {
      if (args.length < 1 || args.length > 2 || typeof args[0] !== "string") return "find takes a query and, optionally, an object of options";
      const o = args[1];
      if (o === undefined) return undefined;
      if (!isPlain(o)) return "find takes a query and, optionally, an object of options";
      const bad = Object.keys(o).find((k) => !FIND_OPTIONS.includes(k));
      if (bad !== undefined) return `find has no option ${JSON.stringify(bad)}`;
      if (o["limit"] !== undefined && !(typeof o["limit"] === "number" && Number.isSafeInteger(o["limit"]) && o["limit"] >= 0)) return "find's limit is a count";
      if (o["retired"] !== undefined && typeof o["retired"] !== "boolean") return "find's retired is true or false";
      if (o["type"] !== undefined && typeof o["type"] !== "string") return "find's type is a string";
      if (o["file"] !== undefined && !isPath(o["file"])) return "find's file is a path inside the project";
      return undefined;
    }
    case "gamut":
      return args.length === 1 && isPlain(args[0]) ? undefined : "gamut takes one colour object";
  }
}

/** checkToExtension reads a message from the webview; the extension acts on nothing else. */
export function checkToExtension(msg: unknown): Checked<ToExtension> {
  if (!isObject(msg) || typeof msg["type"] !== "string") return refuse("not a message");
  const m = msg;
  const withId = (check?: string): Checked<ToExtension> => {
    if (!isId(m["id"])) return refuse(`${String(m["type"])} has no id`);
    return check === undefined ? { ok: true, value: m as unknown as ToExtension } : refuse(check);
  };
  switch (m["type"]) {
    case "readAll":
      return withId();
    case "stat":
      return withId(isPath(m["path"]) ? undefined : `${JSON.stringify(m["path"])} is not a path inside the project`);
    case "write":
      return withId(checkWrite(m["changes"]));
    case "core": {
      const fn = m["fn"];
      if (!(CORE_FNS as readonly unknown[]).includes(fn)) return withId(`core has no call ${JSON.stringify(fn)} here`);
      const args = m["args"];
      return withId(Array.isArray(args) ? checkCoreArgs(fn as CoreFn, args) : "core's args are a list");
    }
    case "usages":
      return typeof m["token"] === "string" && m["token"] !== ""
        ? { ok: true, value: m as unknown as ToExtension }
        : refuse("usages names a token");
    case "ready":
      return { ok: true, value: { type: "ready" } };
    case "test-status": {
      const strings = ["project", "route", "status", "notice", "text"].every((k) => typeof m[k] === "string");
      if (!strings || typeof m["preview"] !== "boolean") return refuse("test-status carries the page's project, route, status, notice, text and preview");
      if (m["canApply"] !== undefined && typeof m["canApply"] !== "boolean") return refuse("test-status canApply must be boolean");
      if (m["drives"] !== undefined && !(Number.isSafeInteger(m["drives"]) && (m["drives"] as number) >= 0)) return refuse("test-status drives must be a count");
      if ((m["text"] as string).length > MAX_TEST_TEXT) return refuse(`test-status's text is over ${MAX_TEST_TEXT} characters`);
      if (m["defaults"] !== undefined && (!isPlain(m["defaults"]) || Object.keys(m["defaults"]).length > 128 || !Object.values(m["defaults"]).every(value => typeof value === "boolean" || typeof value === "string") || JSON.stringify(m["defaults"]).length > MAX_TEST_TEXT)) return refuse("test-status defaults must be a bounded map of control values");
      return { ok: true, value: m as unknown as ToExtension };
    }
    default:
      return refuse(`unknown message type ${JSON.stringify(m["type"])}`);
  }
}

/** checkFromExtension reads a message from the extension; the webview acts on nothing else. */
export function checkFromExtension(msg: unknown): Checked<FromExtension> {
  if (!isObject(msg) || typeof msg["type"] !== "string") return refuse("not a message");
  switch (msg["type"]) {
    case "reply": {
      if (!isId(msg["id"]) || typeof msg["ok"] !== "boolean") return refuse("a reply has an id and ok");
      if (!msg["ok"] && !(typeof msg["error"] === "string" && typeof msg["name"] === "string")) return refuse("a failed reply has an error");
      return { ok: true, value: msg as unknown as FromExtension };
    }
    case "reload":
      return { ok: true, value: { type: "reload" } };
    case "project":
      return typeof msg["name"] === "string" ? { ok: true, value: msg as unknown as FromExtension } : refuse("project carries a name");
    case "test-preview": {
      const fields = msg["fields"];
      if (typeof msg["token"] !== "string" || msg["token"] === "") return refuse("test-preview names a token");
      const variation = msg["variation"];
      if (variation !== undefined && (!isPlain(variation) || Object.keys(variation).length > 16 || !Object.values(variation).every(value => typeof value === "string") || JSON.stringify(variation).length > MAX_TEST_TEXT)) return refuse("test-preview variation is a bounded map of selector values");
      if (!isObject(fields) || !Object.values(fields).every((v) => typeof v === "string")) return refuse("test-preview's fields are text");
      return { ok: true, value: msg as unknown as FromExtension };
    }
    case "test-contrast-preview": {
      const fields = msg["fields"];
      if (Object.keys(msg).some(key => !["type", "rule", "fields"].includes(key))
        || (msg["rule"] !== undefined && (typeof msg["rule"] !== "string" || !msg["rule"]))
        || !isPlain(fields) || Object.keys(fields).some(key => !["id", "fg", "bg", "min", "remove", "contexts"].includes(key))
        || ["id", "fg", "bg", "min"].some(key => fields[key] !== undefined && typeof fields[key] !== "string")
        || (fields["remove"] !== undefined && typeof fields["remove"] !== "boolean")
        || (fields["contexts"] !== undefined && (!isPlain(fields["contexts"]) || Object.keys(fields["contexts"]).length > 128 || !Object.values(fields["contexts"]).every(value => typeof value === "boolean")))
        || JSON.stringify(msg).length > MAX_TEST_TEXT) return refuse("test-contrast-preview takes bounded named contrast controls");
      return {ok: true, value: msg as unknown as FromExtension};
    }
    case "test-component-variants": {
      const actions = msg["actions"];
      if (Object.keys(msg).some(key => !["type", "component", "actions"].includes(key)) || typeof msg["component"] !== "string" || !msg["component"] || msg["component"].length > MAX_TEST_TEXT
        || !Array.isArray(actions) || actions.length > 128 || !actions.every(isVariantAction) || JSON.stringify(actions).length + msg["component"].length > MAX_TEST_TEXT) return refuse("test-component-variants takes bounded named control actions");
      return {ok: true, value: msg as unknown as FromExtension};
    }
    case "test-component-preview": {
      if (Object.keys(msg).some(key => !["type","component","defaults","reset","properties","contract"].includes(key))) return refuse("test-component-preview takes only named controls");
      const defaults = msg["defaults"];
      if (msg["reset"] !== undefined && typeof msg["reset"] !== "boolean") return refuse("test-component-preview reset must be boolean");
      if (typeof msg["component"] !== "string" || msg["component"] === "") return refuse("test-component-preview names a component");
      if (!isPlain(defaults) || Object.keys(defaults).length > 128 || !Object.values(defaults).every(value => typeof value === "boolean" || typeof value === "string") || JSON.stringify(defaults).length > MAX_TEST_TEXT) return refuse("test-component-preview takes bounded control values");
      const properties = msg["properties"];
      if (properties !== undefined && (!Array.isArray(properties) || properties.length > 128 || !properties.every(isPropertyAction) || JSON.stringify(properties).length + JSON.stringify(defaults).length + msg["component"].length > MAX_TEST_TEXT)) return refuse("test-component-preview takes bounded named property actions");
      const contract = msg["contract"];
      if (contract !== undefined && (!Array.isArray(contract) || contract.length > 128 || !contract.every(isContractAction) || JSON.stringify(contract).length + JSON.stringify(properties ?? []).length + JSON.stringify(defaults).length + msg["component"].length > MAX_TEST_TEXT)) return refuse("test-component-preview takes bounded named contract actions");
      return { ok: true, value: msg as unknown as FromExtension };
    }
    case "test-apply":
      return { ok: true, value: { type: "test-apply" } };
    default:
      return refuse(`unknown message type ${JSON.stringify(msg["type"])}`);
  }
}

/** checkEmbedConfig reads the panel page's config: a project and a route, and test only when it is exactly true; else null. */
export function checkEmbedConfig(raw: unknown): EmbedConfig | null {
  if (!isObject(raw)) return null;
  if (typeof raw["project"] !== "string" || typeof raw["route"] !== "string") return null;
  return { project: raw["project"], route: raw["route"], ...(raw["test"] === true ? { test: true } : {}) };
}

function isVariantAction(value: unknown): value is VariantControlAction {
  if (!isPlain(value)) return false;
  const only = (...keys: string[]) => Object.keys(value).every(key => keys.includes(key));
  const kind = value["kind"];
  if (typeof kind !== "string") return false;
  if (["add", "empty", "reset"].includes(kind)) return only("kind");
  const index = value["index"];
  if (typeof index !== "number" || !Number.isInteger(index) || index < 0 || index >= 128) return false;
  if (["remove", "up", "down", "omit-description", "omit-tokens"].includes(kind)) return only("kind", "index");
  if (kind === "id" || kind === "description") return only("kind", "index", "value") && typeof value["value"] === "string" && value["value"].length <= MAX_TEST_TEXT;
  return kind === "token" && only("kind", "index", "name", "checked") && typeof value["name"] === "string" && value["name"] !== "" && value["name"].length <= MAX_TEST_TEXT && typeof value["checked"] === "boolean";
}

function isPropertyAction(value: unknown): value is PropertyControlAction {
  if (!isPlain(value)) return false;
  const only = (...keys: string[]) => Object.keys(value).every(key => keys.includes(key));
  if (value["kind"] === "add") return only("kind");
  if (typeof value["name"] !== "string" || !value["name"] || value["name"].length > MAX_TEST_TEXT) return false;
  if (value["kind"] === "remove") return only("kind","name");
  return typeof value["kind"] === "string" && ["name","type","values","minimum"].includes(value["kind"]) && only("kind","name","value") && typeof value["value"] === "string" && value["value"].length <= MAX_TEST_TEXT;
}

function isContractAction(value:unknown):value is ContractControlAction {
  if (!isPlain(value) || typeof value["kind"] !== "string") return false;
  const kind=value["kind"];
  const only=(...keys:string[])=>Object.keys(value).every(key=>keys.includes(key));
  const text=(key:string)=>typeof value[key]==="string" && value[key]!=="" && value[key].length<=MAX_TEST_TEXT;
  if (kind==="add-state" || kind==="add-event") return only("kind");
  if (kind==="remove-state" || kind==="remove-event") return only("kind","name") && text("name");
  if (kind==="rename-state" || kind==="rename-event") return only("kind","name","value") && text("name") && typeof value["value"]==="string" && value["value"].length<=MAX_TEST_TEXT;
  if (kind==="state-assign" || kind==="state-value") return text("state") && text("property") && (kind==="state-assign"
    ? only("kind","state","property","checked") && typeof value["checked"]==="boolean"
    : only("kind","state","property","value") && (typeof value["value"]==="boolean" || typeof value["value"]==="string" && value["value"].length<=MAX_TEST_TEXT));
  if (!text("event")) return false;
  if (kind==="add-payload") return only("kind","event");
  const index=value["index"];
  if (typeof index!=="number" || !Number.isInteger(index) || index<0 || index>=128) return false;
  if (kind==="payload") return only("kind","event","index","value") && text("value");
  return ["remove-payload","payload-up","payload-down"].includes(kind) && only("kind","event","index");
}
