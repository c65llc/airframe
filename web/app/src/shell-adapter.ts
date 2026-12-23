// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Airframe's ShellHost (shell-host.ts): what the shared shell
// (components/AppShell.tsx, views/Open.tsx, shell.ts) knows of Airframe.
// This file is Airframe's own; the shell files are the same in Starboard
// and Gantry, whose adapters say the same things of them.

import { effect, signal } from "@preact/signals";
import type { Files } from "@c65llc/airframe-core";

import { ExternalLink } from "./components/ExternalLink.tsx";
import { getCore } from "./core.ts";
import type { Host } from "./host/host.ts";
import { ReadonlyHost } from "./host/readonly.ts";
import { navigate, route } from "./router.ts";
import type { Route } from "./router.ts";
import type { MenuCommand } from "./menu-commands.ts";
import { built, formatted } from "./project-commands.ts";
import type { ShellHost, ShellStudio } from "./shell-host.ts";
import type { StudioEntry } from "./studio.ts";
import { retireTreatmentOpen } from "./treatment-retire.ts";
import { countDrafts, hasDrafts } from "./drafts.ts";
import { canRedo, canUndo, redo, redoLabel, undo, undoLabel } from "./undo.ts";
import { menuTitle, saveAs } from "./undo-steps.ts";
import { historyFiles, recordShowing } from "./record-files.ts";
import { createSuiteLinks } from "./host/suite-catalog.ts";
import { openPane, subtitle } from "./shell.ts";
import { app, canCreateProject, cliSetup, createProject, desktop, desktopRecents, exportForFigma, exportSpecimens, nativeMenu, newProjectBlocker, newProjectOpen, openDesktopFolder, openDesktopRecent } from "./store.ts";
import { importCSSOpen } from "./css-import.ts";
import { connectGitAccess, gitAccess } from "./host/git-access.ts";
import { declareWidgetOpen } from "./widget-declare.ts";
import { CLI_RUN_LABELS, runCli } from "./cli-run.ts";
import { CLI_ACTIONS } from "./host/desktop-messages.ts";
import { extractOpen } from "./pattern-extract.ts";

/**
 * subtitleFor is what the toolbar says under the project's name: whether
 * the edits are on disk (Saved, Saving…, or View only) and whether
 * something typed is still waiting for its Save, then the
 * selection as the current view says it (shell.ts subtitle).
 */
export function subtitleFor(r: Route, readonly: boolean): string {
  const state = readonly ? "View only" : app.dirty.value.size > 0 ? "Saving…" : hasDrafts() ? "Unsaved changes" : "Saved";
  const what = r.name === "tokens" && r.token ? r.token : subtitle.value;
  return what ? `${state} · ${what}` : state;
}

/** extendsBase reports whether the open project's airframe.yaml has an extends block, which the extends commands need. */
const extendsBase = () => /^extends\s*:/m.test(app.files.value["airframe.yaml"] ?? "");

/**
 * airframeCommands is Airframe's own commands for both menus: in File, New
 * Project… (`airframe init`), where this window can write a folder; in Project,
 * the CLI's project commands (`airframe fmt`, `airframe build`) on the open
 * project, each writing only the files it changes, Export for Figma, Export Specimen
 * Sheets (`airframe specimen`), Declare Starboard Widget… (`airframe
 * widget declare`), Retire Treatment… (`airframe retire --treatment`) and
 * Extract Patterns… (`airframe extract`), in File, Import CSS… (`airframe
 * import css`), and in the desktop app Base Status…, Check Base for Updates…,
 * Vendor Base… and Update Base… (`airframe extends`), enabled when
 * airframe.yaml extends a base. The editor's panel in
 * VS Code leaves them to the extension's own core.
 */
export function airframeCommands(): MenuCommand[] {
  const host = app.host.value;
  // New Project… (`airframe init`) shows with no project open too, where a folder can be written.
  const creation: MenuCommand[] = canCreateProject()
    ? [{ id: "new-project", label: "New Project…", menu: "file", enabled: newProjectBlocker() === null, run: () => (newProjectOpen.value = true) }]
    : [];
  if (!host || host.kind === "vscode") return creation;
  return [
    ...creation,
    // Import CSS… is `airframe import css` (css-import.ts).
    { id: "import-css", label: "Import CSS…", menu: "file", run: () => (importCSSOpen.value = true) },
    // The desktop app's Edit menu has them (src-tauri/src/menu.rs); the browser's window has no Edit menu of the app's.
    ...(host.kind === "desktop"
      ? []
      : [
          { id: "undo-edit", label: menuTitle("undo", undoLabel.value), menu: "project" as const, enabled: canUndo.value, run: () => void undo() },
          { id: "redo-edit", label: menuTitle("redo", redoLabel.value), menu: "project" as const, enabled: canRedo.value, run: () => void redo() },
        ]),
    { id: "format", label: "Format Files", menu: "project", separator: true, run: () => void saveAs("Format Files", () => app.applyTidy("formatted", (f) => formatted(getCore(), f))) },
    { id: "build", label: "Build Outputs", menu: "project", run: () => void saveAs("Build Outputs", () => app.applyTidy("built", (f) => built(getCore(), f))) },
    // Export for Figma writes the folder Figma's variables import reads (store.ts exportForFigma).
    { id: "export-figma", label: "Export for Figma", menu: "project", separator: true, run: () => void exportForFigma() },
    // Export Specimen Sheets writes what `airframe specimen` does (store.ts exportSpecimens).
    { id: "export-specimen", label: "Export Specimen Sheets", menu: "project", run: () => void exportSpecimens() },
    // Declare Starboard Widget… is `airframe widget declare` (widget-declare.ts).
    { id: "declare-widget", label: "Declare Starboard Widget…", menu: "project", run: () => (declareWidgetOpen.value = true) },
    // `airframe retire --treatment` (treatment-retire.ts); a token is retired from its edit form.
    { id: "retire-treatment", label: "Retire Treatment…", menu: "project", run: () => (retireTreatmentOpen.value = true) },
    // Extract Patterns… is `airframe extract` on a comps board (pattern-extract.ts).
    { id: "extract-patterns", label: "Extract Patterns…", menu: "project", run: () => (extractOpen.value = true) },
    // The desktop app runs the CLI it carries for these, asking first (cli-run.ts, src-tauri/src/cli_run.rs).
    ...(host.kind === "desktop"
      ? CLI_ACTIONS.map((action, i): MenuCommand => ({ id: `cli-${action}`, label: `${CLI_RUN_LABELS[action]}…`, menu: "project", separator: i === 0, enabled: extendsBase(), run: () => void runCli(action) }))
      : []),
  ];
}

/**
 * Counts each open the desktop app's own ways made, or tried: opening moves
 * a checkout to the top of its recent list, and one that has moved or gone
 * leaves it, so the start screen reads the list again after each.
 */
const recentsChanged = signal(0);
const afterOpen = (open: Promise<void>) =>
  open.finally(() => {
    recentsChanged.value++;
  });

/** newProject runs New Project with profile, then has Recent read again, as opening does. */
export const newProject = (profile: string) => afterOpen(createProject(profile));

/** The desktop app's recents, from Rust; one object, so the start screen reads them once per change. */
const desktopList = { recents: () => desktopRecents() };


const indexed = signal<{ host: Host; files: Files; entries: StudioEntry[] } | null>(null);

function followStudioCatalog() {
  return effect(() => {
    const host = app.host.value;
    if (!host) return;
    const files = app.files.value;
    let live = true;
    void Promise.all([getCore().values(files), getCore().components(files)]).then(
      ([values, inventory]) => {
        if (!live) return;
        const entries: StudioEntry[] = [
          ...values.tokens.map((token): StudioEntry => ({
            app: "airframe", kind: "token", id: token.name, label: token.name, detail: token.description || token.type,
            run: () => {
              if (app.host.peek() !== host) return;
              const changesView = route.peek().name !== "tokens";
              navigate({ name: "tokens", token: token.name });
              if (!changesView) {
                openPane("inspector");
                return;
              }
              // A new view resets its pane choices during layout.
              requestAnimationFrame(() => {
                const destination = route.peek();
                if (app.host.peek() === host && destination.name === "tokens" && destination.token === token.name) {
                  openPane("inspector");
                }
              });
            },
          })),
          ...inventory.components.map((component): StudioEntry => ({
            app: "airframe", kind: "component", id: component.id, label: component.noun || component.id, detail: component.description || component.id,
            run: () => navigate({ name: "components", component: component.id }),
          })),
        ];
        indexed.value = { host, files, entries };
      },
      (error: unknown) => {
        if (!live) return;
        indexed.value = { host, files, entries: [] };
        console.warn("Airframe could not index this project's tokens and components.", error);
      },
    );
    return () => { live = false; };
  });
}

function studioEntries(): StudioEntry[] | null {
  const current = indexed.value;
  return current?.host === app.host.value && current.files === app.files.value ? current.entries : null;
}

function studioStatus() {
  const errors = app.lint.value?.errors;
  if (!errors?.length || !errors.every(item => item.rule === "contrast-below")) return undefined;
  const text = errors.length + " contrast " + (errors.length === 1 ? "issue" : "issues");
  return { text, label: text, tone: "error" };
}

interface StudioNativeBridge {
  invoke(command: string, values: Record<string, unknown>): Promise<unknown>;
}

const studioBranch = signal<string | null>(null);
const studioPath = signal<string | null>(null);
const studioNative = signal<StudioNativeBridge | null>(null);
const suiteLinks = createSuiteLinks();
export const { hasSuiteRecord, jumpToSuiteRecord } = suiteLinks;

export function enableStudio(bridge: StudioNativeBridge, rootOf: (host: unknown) => number | undefined): void {
  studioNative.value = bridge;
  suiteLinks.start({
    app: "airframe",
    invoke: (command, args) => bridge.invoke(command, args),
    root: () => rootOf(app.host.value),
    localEntries: studioEntries,
    notice: message => { app.notice.value = message; },
  });
  // Settings… holds the app-wide Git access switch, kept by Rust (src-tauri/src/git_access.rs).
  void connectGitAccess((command, args) => bridge.invoke(command, args ?? {}));
  effect(() => {
    const rootId = rootOf(app.host.value);
    // Turning Git access off or on shows or hides the branch at once.
    void gitAccess.value?.denied;
    studioBranch.value = null;
    studioPath.value = null;
    if (rootId === undefined) return;
    let request = 0;
    const refresh = () => {
      const at = ++request;
      void bridge.invoke("studio_path", { rootId }).then(
        value => { if (at === request) studioPath.value = typeof value === "string" ? value : null; },
        (error: unknown) => console.warn("Airframe could not read the opened project’s folder path.", error),
      );
      void bridge.invoke("studio_branch", { rootId }).then(
        value => { if (at === request) studioBranch.value = typeof value === "string" ? value : null; },
        (error: unknown) => console.warn("Airframe could not read the opened project's branch.", error),
      );
    };
    refresh();
    window.addEventListener("focus", refresh);
    return () => {
      request++;
      window.removeEventListener("focus", refresh);
    };
  });
  followStudioCatalog();
}

const studio: ShellStudio = {
  app: "airframe",
  projectPath: () => studioPath.value,
  persistence: () => app.host.value?.kind === "memory"
    ? { label: "Example Sandbox", detail: "Example edits are held in this session. Open a folder to save changes to disk." }
    : { label: studioBranch.value ? "Disk · " + studioBranch.value : "Disk", detail: "Changes are written to the opened project folder." },
  entries: () => [...(studioEntries() ?? []), ...suiteLinks.entries()],
  wideStage: r => r.name === "specimen",
  status: studioStatus,
};

export const shellHost: ShellHost = {
  get studio() { return studioNative.value ? studio : undefined; },
  name: "Airframe",
  tagline: "Design tokens, as typed source files.",
  docs: "https://airframe.uijig.com/guides/app/",
  source: "https://github.com/c65llc/airframe",
  iconUrl: `${import.meta.env.BASE_URL}icons/icon-192.png`,
  projectFile: "airframe.yaml",

  views: [
    { label: "Tokens", to: { name: "tokens" }, match: ["tokens", "tokenEdit", "usages"] },
    { label: "Modes", to: { name: "modes" }, match: ["modes"] },
    { label: "Contrast", to: { name: "contrast" }, match: ["contrast", "contrastEdit"] },
    { label: "Components", to: { name: "components" }, match: ["components", "componentEdit"] },
    { label: "Diff", to: { name: "diff" }, match: ["diff"] },
    { label: "Specimen", to: { name: "specimen" }, match: ["specimen"] },
  ],
  subtitle: subtitleFor,
  problems: { to: { name: "lint" }, isView: true },
  commands: airframeCommands,
  nativeMenu,

  // ExternalLink knows the desktop app itself (plain text there), so the shell's externalLinks is not needed.
  ExternalLink: ({ href, children }) => ExternalLink({ href, children }),

  desktop: () => (desktop ? desktopList : null),
  desktopRecentsChanged: () => recentsChanged.value,
  // Arrows, not the functions themselves: the shell and the store import each other, so read them when called.
  openDesktopFolder: () => afterOpen(openDesktopFolder()),
  openDesktopRecent: (path) => afterOpen(openDesktopRecent(path)),
  // The desktop app's File menu opens a folder with ⌘O (src-tauri/src/menu.rs).
  openFolderKbd: "⌘O",
  cliSetup: () => cliSetup,

  // A recent folder's row says only how it lints.
  recentCounts: () => null,
  linkedTo: () => {
    const r = route.value;
    if ((r.name === "tokens" || r.name === "tokenEdit" || r.name === "usages") && r.token) return `the token ${r.token}`;
    if ((r.name === "components" || r.name === "componentEdit") && r.component) return `the component ${r.component}`;
    if (r.name === "contrastEdit" && r.rule) return `the contrast rule ${r.rule}`;
    return null;
  },
  notice: () => null,

  history: {
    files: historyFiles,
    reads: () => app.reads.value,
    record: () => recordShowing.value,
    undoLabel: () => undoLabel.value,
    redoLabel: () => redoLabel.value,
    problems: (texts) => app.newErrors(texts),
    restore: async (label, texts, shown) => {
      const outcome = await saveAs(label, () => app.applyRestore(texts, shown));
      if (outcome === "saved" || outcome === "pending") return null;
      return app.notice.peek() ?? "Not restored: another project was opened. Open this one again, then restore.";
    },
  },

  pendingChanges: () => {
    const host = app.host.value;
    if (!(host instanceof ReadonlyHost)) return countDrafts();
    return countDrafts() + host.downloadSummary().length;
  },
};
