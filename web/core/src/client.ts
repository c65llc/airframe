// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Ported from Starboard's web/core. The request/response/restart logic,
// independent of how the worker is hosted: the browser's module Worker
// (index.ts) and the tests' worker_threads shim are both a
// TransportFactory.

import type { FnName, FromWorker, ToWorker } from "./protocol.ts";
import type {
  AgentCatalog,
  AgentResult,
  BuildResult,
  DeclareWidgetResult,
  ExtractResult,
  ImportCSSResult,
  ExportFigmaResult,
  ExportSpecimenResult,
  RenameResult,
  RetireTreatmentRequest,
  RetireTreatmentResult,
  CanReadResult,
  ColorInput,
  Completion,
  ComponentsResult,
  ComponentSetArgs,
  ContrastCell,
  ContrastRule,
  ContrastRuleSetArgs,
  DiffReport,
  EditResult,
  Files,
  FindOptions,
  FormatResult,
  GamutResult,
  Hit,
  LintReport,
  Literal,
  Ref,
  Sheet,
  ScopeResult,
  TriggersResult,
  Shown,
  TokenSetArgs,
  Usages,
  ValuesOptions,
  ValuesResult,
} from "./types.ts";

/**
 * Airframe's core, each call answered by airframe.wasm in a worker. Every
 * call but diff takes the project as files; the results are what the CLI
 * prints with --json (and the MCP server returns) for the same project.
 */
export interface AirframeCore {
  /** `airframe lint --json`; strict also counts warnings, as --strict. */
  lint(files: Files, strict?: boolean): Promise<LintReport>;
  /** The files `airframe fmt` would rewrite, in canonical form. */
  format(files: Files): Promise<FormatResult>;
  /** The outputs `airframe build` would write, and its findings. */
  build(files: Files): Promise<BuildResult>;
  /** The figma folder, whole, whether or not a platform emits figma. */
  exportFigma(files: Files): Promise<ExportFigmaResult>;
  /** Every sheet `airframe specimen` writes, at <content>/generated/specimen/. */
  exportSpecimen(files: Files): Promise<ExportSpecimenResult>;
  /**
   * The files `airframe init --profile` leaves in an empty folder, for New
   * Project: the profile's files and the outputs its first build writes.
   * No profile is "minimal"; an unknown one rejects.
   */
  init(profile?: string): Promise<Files>;
  /**
   * `airframe widget declare` as a pure call: starboard holds the Starboard
   * project's files read so far; needs names the next to read. Without id it
   * lists the widgets, with one it plans the declaration (nothing is written).
   */
  declareWidget(files: Files, starboard: Files, id?: string): Promise<DeclareWidgetResult>;
  /** The comps boards, and with a board the patterns it repeats (airframe extract --json). */
  extract(files: Files, board?: string): Promise<ExtractResult>;
  /** `airframe rename old new [--path path]` planned, with every file it would write. */
  rename(files: Files, old: string, newName: string, path?: string): Promise<RenameResult>;
  /** `airframe retire --treatment` planned: retired.yaml with the treatment, and what lint will report. */
  retireTreatment(files: Files, request: RetireTreatmentRequest): Promise<RetireTreatmentResult>;
  /**
   * `airframe import css` planned: sheets are the stylesheets by name, which findings cite. order is their names in the order
   * picked, since a later sheet's declaration wins, and must name each once; without it they go in name order. Nothing is written.
   */
  importCSS(files: Files, sheets: Files, order?: readonly string[]): Promise<ImportCSSResult>;
  /** A token, or with component a component, as airframe_show returns it. */
  show(files: Files, name: string, opts?: { component?: boolean }): Promise<Shown>;
  /** `airframe find --json`; opts.file is a path from the project root. */
  find(files: Files, query: string, opts?: FindOptions): Promise<Hit[]>;
  /** `airframe usages --json`, optionally for one platform. */
  usages(files: Files, token: string, platform?: string, opts?: { transitive?: boolean; context?: string }): Promise<Usages>;
  /** Whether the consumer file (from the root) may read token, and why. */
  canRead(files: Files, file: string, token: string): Promise<CanReadResult>;
  /** Every declared contrast pair in each of its contexts, as contrast-below measures it. */
  matrix(files: Files, repairs?: boolean): Promise<ContrastCell[]>;
  /** Contrast policies, including their source ownership, versions and editable fields. */
  contrastRules(files: Files): Promise<ContrastRule[]>;
  /** Create, edit or remove one local contrast policy, computed and not written. */
  contrastRuleSet(files: Files, args: ContrastRuleSetArgs): Promise<EditResult>;
  /** `airframe show --component --json` for every component, by ID, with the configured platforms. */
  components(files: Files): Promise<ComponentsResult>;
  /** How the tokens changed from base to head, as `airframe diff --format json`. */
  diff(base: Files, head: Files, aliasPropagation?: boolean): Promise<DiffReport>;
  /** One specimen sheet's SVG; variant is the fan-out value, for a project that fans out. */
  specimen(files: Files, sheet: Sheet, variant?: string): Promise<string>;
  /** A token edit, computed and not written. */
  tokenSet(files: Files, args: TokenSetArgs): Promise<EditResult>;
  /** A component edit, computed and not written. */
  componentSet(files: Files, args: ComponentSetArgs): Promise<EditResult>;
  /** Replace/add/remove a mode axis, preserving unrelated config. */
  axisSet(files: Files, args: { name: string; value: unknown }): Promise<EditResult>;
  /** Which of a folder's files the project reaches (ScopeResult). */
  scope(files: Files): Promise<ScopeResult>;
  /** Every token resolved in each of opts.contexts, as show resolves it, with canRead for opts.file (ValuesResult). */
  values(files: Files, opts?: ValuesOptions): Promise<ValuesResult>;
  /** Every token reference in the consumer file (from the root), as lint's scanner finds it; none for a file no platform scans. */
  refs(files: Files, file: string): Promise<Ref[]>;
  /** The tokens the consumer file may read (canRead), each as its adapter spells a reference. */
  complete(files: Files, file: string): Promise<Completion[]>;
  /** The tokens whose base value equals text (as fallback-literal compares), readable from file first, each with its replacement there. */
  literals(files: Files, file: string, text: string): Promise<Literal[]>;
  /** What each of the project's platforms writes for color, and whether it had to be mapped into gamut there (GamutResult): the colour picker's question. */
  gamut(files: Files, color: ColorInput): Promise<GamutResult>;
  /** Where each adapter's references open and the characters that trigger completion there (TriggersResult); it takes no project. */
  triggers(): Promise<TriggersResult>;
  /** The agent chat panel's tools: the MCP server's, less airframe_diff (no git in the page). */
  agentTools(): Promise<AgentCatalog>;
  /**
   * Runs one of agentTools' tools on files, as the MCP server would on a
   * folder, and returns its result and the files it would change. Nothing
   * is written.
   */
  agentCall(files: Files, name: string, args: unknown): Promise<AgentResult>;
  /** Stops the worker and rejects what is in flight; a later call starts a new one. */
  close(): void;
}

/** Core refused the call, such as for an unknown screen; the worker is fine. */
export class AirframeError extends Error {
  override name = "AirframeError";
}

/** The worker died, failed to load the module, or the module exited; the call never finished. */
export class AirframeCrashError extends Error {
  override name = "AirframeCrashError";
}

/** What a transport reports back to the client. */
export interface TransportEvents {
  message(msg: FromWorker): void;
  /** The worker is unusable: it errored, exited, or could not start. */
  crash(error: Error): void;
}

/** A started worker; the factory has already sent it its InitMessage. */
export interface Transport {
  post(msg: ToWorker): void;
  terminate(): void;
}

export type TransportFactory = (events: TransportEvents) => Transport;

interface Pending {
  resolve(value: unknown): void;
  reject(error: Error): void;
}

export interface ClientOptions {
  /**
   * How long, in ms, a worker with calls in flight may go without sending
   * anything before it is taken for hung and treated as crashed. 0 turns
   * the watchdog off.
   *
   * The module runs each call synchronously, so it cannot report progress
   * mid-call; silence is the only sign of a hang, and the wait has to
   * outlast the slowest real call. So: the watchdog is not armed until a
   * worker has answered once (fetching and compiling the module, however
   * slow the link, never trips it); the wait restarts on every reply (a
   * queue of slow calls is not cut short); and the default is ten minutes,
   * far past any lint or edit of a real project, so only a module that has
   * stopped is caught.
   */
  timeoutMs?: number;
}

/** The default ClientOptions.timeoutMs: ten minutes. */
export const DEFAULT_TIMEOUT_MS = 600_000;

/**
 * createClient returns a AirframeCore over workers from spawn. It starts
 * one on the first call, gives every call the next id and settles it with
 * the reply of that id. When the worker crashes, or, once its module is
 * up, goes silent for timeoutMs with calls in flight, it is terminated, every call in flight
 * is rejected with AirframeCrashError, and the next call starts a fresh
 * worker. Events from a replaced worker are ignored.
 */
export function createClient(spawn: TransportFactory, opts: ClientOptions = {}): AirframeCore {
  const timeoutMs = opts.timeoutMs ?? DEFAULT_TIMEOUT_MS;
  // The live worker's slot; a replaced worker's events find it changed.
  // loaded: the worker has answered once, so its module is up and the watchdog may run.
  let current: { transport?: Transport; loaded?: boolean } | undefined;
  const pending = new Map<number, Pending>();
  let nextId = 1;
  let watchdog: ReturnType<typeof setTimeout> | undefined;

  /** watch (re)starts the wait for the worker while calls are in flight, and stops it otherwise. */
  function watch(): void {
    clearTimeout(watchdog);
    watchdog = undefined;
    const slot = current;
    if (timeoutMs <= 0 || pending.size === 0 || !slot?.loaded) return;
    watchdog = setTimeout(() => {
      if (current !== slot) return;
      const error = new Error(`no reply in ${timeoutMs} ms`);
      stop(new AirframeCrashError(`airframe core crashed: ${error.message}`, { cause: error }));
    }, timeoutMs);
  }

  function stop(error: Error): void {
    current?.transport?.terminate();
    current = undefined;
    const calls = [...pending.values()];
    pending.clear();
    watch();
    for (const call of calls) call.reject(error);
  }

  function worker(): Transport {
    if (current?.transport) return current.transport;
    const slot: { transport?: Transport; loaded?: boolean } = {};
    const live = () => current === slot;
    const crash = (error: Error) => {
      if (live()) stop(new AirframeCrashError(`airframe core crashed: ${error.message}`, { cause: error }));
    };
    current = slot; // before spawn, so an event it sends synchronously counts
    try {
      slot.transport = spawn({
        message(msg) {
          if (!live()) return;
          slot.loaded = true;
          if (msg.type === "crash") {
            crash(new Error(msg.error));
            return;
          }
          const call = pending.get(msg.id);
          if (!call) return;
          pending.delete(msg.id);
          watch();
          if (msg.ok) call.resolve(msg.value);
          else call.reject(new AirframeError(msg.error));
        },
        crash,
      });
    } catch (err) {
      if (live()) current = undefined;
      throw err;
    }
    if (!live()) {
      slot.transport.terminate(); // it crashed while starting; stop could not reach it
      throw new AirframeCrashError("airframe core crashed while starting");
    }
    return slot.transport;
  }

  function call<T>(fn: FnName, args: Record<string, unknown>): Promise<T> {
    let arg: string;
    try {
      arg = JSON.stringify(args);
    } catch (err) {
      return Promise.reject(new AirframeError(`${fn}: the arguments cannot be encoded as JSON`, { cause: err }));
    }
    return new Promise<T>((resolve, reject) => {
      const id = nextId++;
      pending.set(id, { resolve: resolve as (value: unknown) => void, reject });
      try {
        worker().post({ type: "call", id, fn, arg });
        if (pending.size === 1) watch(); // the first in flight; later ones wait on the replies before them
      } catch (err) {
        pending.delete(id);
        reject(err instanceof Error ? err : new Error(String(err)));
      }
    });
  }

  // Where a call spreads the caller's object into its payload, files comes
  // last, so an object that carries a files key (a VS Code panel's page,
  // say) can never replace the files the caller passed.
  return {
    lint: (files, strict = false) => call("lint", { files, strict }),
    format: (files) => call("format", { files }),
    build: (files) => call("build", { files }),
    exportFigma: (files) => call("exportFigma", { files }),
    exportSpecimen: (files) => call("exportSpecimen", { files }),
    init: (profile = "") => call("init", { profile }),
    declareWidget: (files, starboard, id = "") => call("declareWidget", { files, starboard, id }),
    extract: (files, board = "") => call("extract", { files, board }),
    rename: (files, old, newName, path = "") => call("rename", { files, old, new: newName, path }),
    retireTreatment: (files, request) => call("retireTreatment", { ...request, files }),
    importCSS: (files, sheets, order) => call("importCSS", { files, sheets, order }),
    show: (files, name, opts = {}) => call("show", { name, ...opts, files }),
    find: (files, query, opts = {}) => call("find", { query, ...opts, files }),
    usages: (files, token, platform, opts = {}) => call("usages", { ...opts, ...(platform ? { platform } : {}), files, token }),
    canRead: (files, file, token) => call("canRead", { files, file, token }),
    matrix: (files, repairs) => call("matrix", repairs ? { files, repairs } : { files }),
    contrastRules: (files) => call("contrastRules", { files }),
    contrastRuleSet: (files, args) => call("contrastRuleSet", { ...args, files }),
    components: (files) => call("components", { files }),
    diff: (base, head, aliasPropagation) => call("diff", aliasPropagation ? { base, head, aliasPropagation } : { base, head }),
    specimen: (files, sheet, variant) => call("specimen", variant ? { files, sheet, variant } : { files, sheet }),
    tokenSet: (files, args) => call("tokenSet", { ...args, files }),
    componentSet: (files, args) => call("componentSet", { ...args, files }),
    axisSet: (files, args) => call("axisSet", { ...args, files }),
    scope: (files) => call("scope", { files }),
    values: (files, opts = {}) => call("values", { ...opts, files }),
    refs: (files, file) => call("refs", { files, file }),
    complete: (files, file) => call("complete", { files, file }),
    literals: (files, file, text) => call("literals", { files, file, text }),
    gamut: (files, color) => call("gamut", { files, color }),
    triggers: () => call("triggers", {}),
    agentTools: () => call("agentTools", {}),
    agentCall: (files, name, args) => call("agentCall", { files, name, args: args ?? {} }),
    close: () => stop(new Error("airframe core closed")),
  };
}
