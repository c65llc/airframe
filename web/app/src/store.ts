// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// The app's single state and the actions the Open screen and the header
// take, ported from Starboard's. Every project is opened here, so each path
// records Recent's summary and reports a failure the same way.

import { effect, signal } from "@preact/signals";
import type { ExportFigmaResult, ExportSpecimenResult, Files } from "@c65llc/airframe-core";

import { arrivalFor } from "./arrival.ts";
import { getCore } from "./core.ts";
import { fetchDemo, holdsDemo } from "./demo.ts";
import { canOpenInPlace, createProjectFolder, FsAccessHost, openFolder, reconnect, summaryRecorder } from "./host/fsaccess.ts";
import type { RecentEntry } from "./host/fsaccess.ts";
import type { CliSetup } from "./components/CliPrompt.tsx";
import type { NativeMenu } from "./menu-commands.ts";
import type { Bridge, DesktopHost } from "./host/desktop.ts";
import { inDesktop } from "./host/desktop-messages.ts";
import type { RecentCheckout } from "./host/desktop-messages.ts";
import type { Host, ScopeFn } from "./host/host.ts";
import { createMemoryHost } from "./host/memory.ts";
import { fromDirectoryInput, fromDrop, ReadonlyHost } from "./host/readonly.ts";
import { hrefFor, navigate, replaceRoute, route } from "./router.ts";
import type { Route } from "./router.ts";
import { createState } from "./state.ts";
import type { EditOutcome } from "./state.ts";
import { saveAs } from "./undo-steps.ts";

export const app = createState(getCore(), {
  outputs: async (files) => (await getCore().scope(files)).outputs,
  // Both the outputs that differ, and nothing for sources that do not build: lint then says they are stale.
  rebuild: async (files) => {
    const built = await getCore().build(files);
    return built.diagnostics.errors.length === 0 ? built.files : null;
  },
  showing: () => route.value,
  // The desktop app keeps a History (src-tauri/src/history.rs).
  hasHistory: () => app.host.peek()?.kind === "desktop",
});

/** What went wrong opening a project, in words the user can act on; null when nothing did. */
export const openError = signal<string | null>(null);
/** A project is being opened. */
export const opening = signal(false);

const scope: ScopeFn = (files) => getCore().scope(files);

async function openWith(make: () => Promise<Host>): Promise<void> {
  if (opening.value) return;
  opening.value = true;
  openError.value = null;
  // A link followed here with no project open names what it wants to show; from another project, a new one starts at its tokens.
  const wanted: Route = app.host.value === null ? route.value : { name: "open" };
  try {
    const host = await make();
    await app.open(host);
    const { to, notice } = await arrivalFor(wanted, getCore(), app.files.value);
    if (app.host.value !== host) return;
    if (hrefFor(to) === hrefFor(wanted)) replaceRoute(to);
    else navigate(to);
    if (notice !== undefined) app.notice.value = notice;
  } catch (err) {
    // The picker's own Cancel is not an error.
    if (!(err instanceof DOMException && err.name === "AbortError")) openError.value = describe(err);
  } finally {
    opening.value = false;
  }
}

function describe(err: unknown): string {
  if (err instanceof Error && err.message) return err.message;
  return `Airframe could not open the project (${String(err)}). Try again, or choose another folder.`;
}

export const openExample = () =>
  openWith(async () => {
    const { exampleFiles, EXAMPLE_NAME } = await import("./example.ts");
    return createMemoryHost(exampleFiles, { name: EXAMPLE_NAME });
  });

/**
 * openDemo opens one of uijig.com's example projects in memory (src/demo.ts),
 * for /app/?demo=<name>. A route in the address is where the reader lands;
 * without one, the Tokens view.
 */
export async function openDemo(name: string): Promise<void> {
  await openWith(async () => {
    const demo = await fetchDemo(name);
    return holdsDemo(createMemoryHost(demo.files, { name: demo.name }), name);
  });
}

/** openMemory opens files held in memory: the e2e hook's way in (src/e2e-hook.ts). */
export const openMemory = (files: Files, name: string) => openWith(() => Promise.resolve(createMemoryHost(files, { name })));

export const openInPlace = () => openWith(() => openFolder({ scope }));

export const openRecent = (entry: RecentEntry) => openWith(() => reconnect(entry, { scope }));

export const openViewOnly = (files: FileList) => openWith(() => fromDirectoryInput(files, { scope }));

export const openDropped = (items: DataTransferItemList) => openWith(() => fromDrop(items, { scope }));

// --- the desktop app (web/desktop) ---------------------------------------------

/** Whether the app runs in the desktop app's window, which opens folders through Rust. */
export const desktop = inDesktop();

const desktopHost = () => import("./host/desktop.ts");

// The open desktop project's files-changed subscription, stopped when
// another project is opened.
let unfollow: (() => void) | undefined;

/**
 * openDesktop opens the folder make gives (null: the dialog was
 * cancelled), on Tauri's own bridge or the one given (the e2e hook's), and
 * follows its files-changed events: a change in scope is checked, and
 * linted again, as it lands.
 */
function openDesktop(make: (m: Awaited<ReturnType<typeof desktopHost>>, bridge: Bridge) => Promise<DesktopHost | null>, given?: Bridge): Promise<void> {
  return openWith(async () => {
    const m = await desktopHost();
    const bridge = given ?? m.tauriBridge();
    const host = await make(m, bridge);
    if (host === null) throw new DOMException("The folder dialog was cancelled.", "AbortError");
    unfollow?.();
    unfollow = await m.followChanges(host, app);
    return host;
  });
}

/** openDesktopFolder asks for a folder through the native dialog. */
export const openDesktopFolder = () => openDesktop((m, bridge) => m.openDialog(bridge, { scope }));

/** openDesktopRecent reopens a recent checkout by the path desktopRecents gave. */
export const openDesktopRecent = (path: string) => openDesktop((m, bridge) => m.openRecentCheckout(bridge, path, { scope }));

/** openDesktopOn opens the folder bridge's dialog gives: the e2e hook's way into the desktop path, over a stand-in for Rust. */
export const openDesktopOn = (bridge: Bridge) => openDesktop((m) => m.openDialog(bridge, { scope }), bridge);

// --- New Project (`airframe init`) -------------------------------------------------

/** The New Project dialog was asked for, from the File menu or the start screen. */
export const newProjectOpen = signal(false);

/**
 * canCreateProject says whether this window can write a new project: the
 * desktop app, or a browser that edits folders in place. VS Code's panel
 * cannot; its own folder is the project.
 */
export function canCreateProject(): boolean {
  if (app.host.value?.kind === "vscode") return false;
  return desktop || canOpenInPlace();
}

/**
 * newProjectBlocker is why New Project cannot run now, in words that say
 * what to do; null when it can. Opening another project would drop changes
 * not yet written or downloaded.
 */
export function newProjectBlocker(canCreate: boolean = canCreateProject()): string | null {
  if (!canCreate) return "New Project needs the desktop app or a browser that edits folders in place (Chrome, Edge). Open Airframe there and retry.";
  if (opening.value) return "A project is opening. Wait for it, then retry New Project.";
  const host = app.host.value;
  if (app.dirty.value.size > 0 || (host instanceof ReadonlyHost && host.summary().length > 0)) return "Save or download your changes, then retry New Project.";
  return null;
}

/**
 * createProject is New Project: it asks for an empty folder, writes the
 * profile's starter files there (core.init, as `airframe init --profile`
 * writes them) and opens the new project, as Open Folder… does. In the
 * desktop app Rust asks for the folder (on bridge, the e2e hook's, when
 * given); in a browser call it from a click, as its picker needs one. A
 * failure says what to do next, on the start screen or as a notice.
 */
export async function createProject(profile: string, bridge?: Bridge): Promise<void> {
  const blocker = newProjectBlocker(bridge !== undefined || canCreateProject());
  if (blocker !== null) {
    app.notice.value = blocker;
    return;
  }
  const plan = () => getCore().init(profile);
  if (desktop || bridge) {
    await openDesktop(async (m, b) => m.createProject(b, await plan(), { scope }), bridge);
  } else {
    await openWith(() => createProjectFolder({ scope, plan }));
  }
  // The start screen shows openError; inside a project it is a notice.
  if (openError.value !== null && app.host.value !== null) {
    app.notice.value = openError.value;
    openError.value = null;
  }
}

/**
 * cliSetup is the desktop app's offer of the `airframe` command for the
 * start screen (src-tauri/src/cli.rs: cli_offer, cli_install,
 * cli-changed); null outside the desktop app.
 */
export const cliSetup: CliSetup | null = desktop
  ? {
      offered: async () => (await (await desktopHost()).tauriBridge().invoke("cli_offer")) === true,
      install: async () => {
        await (await desktopHost()).tauriBridge().invoke("cli_install");
      },
      onInstalled: async (handler) => (await desktopHost()).tauriBridge().listen("cli-changed", () => handler()),
    }
  : null;

/**
 * nativeMenu is the desktop app's menu bar, which shows the page's own
 * commands (menu-commands.ts; src-tauri/src/menu.rs); null outside it.
 */
export const nativeMenu: NativeMenu | null = desktop
  ? {
      setCommands: async (commands) => {
        const m = await desktopHost();
        return m.desktopNativeMenu(m.tauriBridge()).setCommands(commands);
      },
      onCommand: async (handler) => {
        const m = await desktopHost();
        return m.desktopNativeMenu(m.tauriBridge()).onCommand(handler);
      },
    }
  : null;

/** desktopRecents is the desktop app's recent checkouts, newest first. */
export const desktopRecents = async (): Promise<RecentCheckout[]> => {
  const m = await desktopHost();
  return m.recentCheckouts(m.tauriBridge());
};

/**
 * downloadChanges saves a view-only host's pending changes as a download
 * and says where they go: one file by its base name, so the notice names
 * its project-relative path; several as a zip. With nothing pending it
 * gives the last download again (until the next edit), since the browser
 * may have blocked or lost it.
 */
export function downloadChanges(): void {
  const host = app.host.value;
  if (!(host instanceof ReadonlyHost)) return;
  const only = host.downloadPath();
  const name = host.downloadName();
  const url = URL.createObjectURL(host.downloadPending());
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  a.hidden = true;
  // The link is put in the document for the click, which some browsers
  // need, and the URL outlives the click, as a browser may read the blob
  // after click returns.
  document.body.append(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
  host.clearPending();
  app.markDownloaded();
  app.notice.value =
    only !== null ? `Downloaded ${name}. Save as ${only} in your project.` : `Downloaded ${name}. Unzip ${name} into ${host.name}.`;
}

/**
 * exportForFigma writes the folder Figma's variables import reads into
 * the project (core.exportFigma): at the out of the platform that emits
 * figma, or at <content>/generated/figma/ when none does. A view-only
 * host keeps it for download with any other changes. The notice says
 * where it went and what to do next.
 */
export async function exportForFigma(): Promise<void> {
  if (!app.host.value) return;
  let result: ExportFigmaResult | null = null;
  let error: unknown = null;
  const outcome = await saveAs("Export for Figma", () => app.applyEdit(async (files) => {
    try {
      result = await getCore().exportFigma(files);
    } catch (err) {
      error = err;
      return {};
    }
    return Object.fromEntries(Object.entries(result.files).filter(([p, text]) => files[p] !== text));
  }));
  // applyEdit discards work from an earlier project, including its notice.
  if (outcome === "discarded") return;
  app.notice.value = figmaNotice(outcome, result, error);
}

/** figmaNotice is what exportForFigma says, given how its write came out. */
export function figmaNotice(outcome: EditOutcome, result: ExportFigmaResult | null, error: unknown): string | null {
  if (error) return `Airframe could not export for Figma: ${error instanceof Error ? error.message : String(error)}. Retry Export for Figma; if it keeps failing, reopen the project.`;
  if (!result) return app.notice.value;
  const r: ExportFigmaResult = result;
  const total = Object.keys(r.files).length;
  if (total === 0) return "The project has errors, so it cannot be exported for Figma. Fix what Problems lists, then export again.";
  const next = `In Figma, import its collections in the order ${r.dir}/IMPORT.md gives.`;
  const keep = r.configured ? "" : " To keep it current on every build, add a platform that emits figma to airframe.yaml.";
  switch (outcome) {
    case "saved":
      return `Exported ${total} ${total === 1 ? "file" : "files"} to ${r.dir}. ${next}${keep}`;
    case "pending":
      return `The Figma folder (${r.dir}, ${total} ${total === 1 ? "file" : "files"}) is ready to download with your other changes. ${next}`;
    default:
      return app.notice.value; // failed, reloaded or refused: the save already said why
  }
}

/**
 * exportSpecimens writes every specimen sheet into the project
 * (core.exportSpecimen), at <content>/generated/specimen/ as `airframe
 * specimen` does, each one only when it changed. A view-only host keeps
 * them for download with any other changes. The notice says where they went.
 */
export async function exportSpecimens(): Promise<void> {
  if (!app.host.value) return;
  let result: ExportSpecimenResult | null = null;
  let error: unknown = null;
  const outcome = await saveAs("Export Specimen Sheets", () => app.applyEdit(async (files) => {
    try {
      result = await getCore().exportSpecimen(files);
    } catch (err) {
      error = err;
      return {};
    }
    return Object.fromEntries(Object.entries(result.files).filter(([p, text]) => files[p] !== text));
  }));
  // applyEdit discards work from an earlier project, including its notice.
  if (outcome === "discarded") return;
  app.notice.value = specimenNotice(outcome, result, error);
}

/** specimenNotice is what exportSpecimens says, given how its write came out. */
export function specimenNotice(outcome: EditOutcome, result: ExportSpecimenResult | null, error: unknown): string | null {
  if (error) return `Airframe could not export the specimen sheets: ${error instanceof Error ? error.message : String(error)}. Retry Export Specimen Sheets; if it keeps failing, reopen the project.`;
  if (!result) return app.notice.value;
  const r: ExportSpecimenResult = result;
  const total = Object.keys(r.files).length;
  if (total === 0) return "The project has errors, so its specimen sheets cannot be exported. Fix what Problems lists, then export again.";
  const sheets = `${total} ${total === 1 ? "sheet" : "sheets"}`;
  switch (outcome) {
    case "saved":
      return `Exported ${sheets} to ${r.dir}.`;
    case "pending":
      return `The specimen sheets (${r.dir}, ${sheets}) are ready to download with your other changes.`;
    default:
      return app.notice.value; // failed, reloaded or refused: the save already said why
  }
}

// Recent shows each folder's counts as of its last lint. Most lints leave
// them as they were; summaryRecorder writes only a change, in order, and
// counts it as written once IndexedDB has it.
const recordSummary = summaryRecorder();
effect(() => {
  const host = app.host.value;
  const lint = app.lint.value;
  if (!(host instanceof FsAccessHost) || !lint) return;
  void recordSummary(host.recentId, { errors: lint.errors.length, warnings: lint.warnings.length });
});
