// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

import { render } from "preact";

import "./generated/chrome.css";
import "./app.css";
import { App } from "./App.tsx";
import { connectHistory, followUndoLabels, refreshHistory } from "./file-history.ts";
import { startPwa } from "./pwa.ts";
import { followRecord } from "./record-files.ts";
import { startRouter } from "./router.ts";
import { closeProject } from "./shell.ts";
import { enableStudio, shellHost } from "./shell-adapter.ts";
import { checkFailedNotice } from "./state.ts";
import { demoName } from "./demo.ts";
import { app, desktop, openDemo } from "./store.ts";

startRouter();
startPwa();

// An agent or an editor may have changed the files while the app was in
// the background: check them on focus (state also checks before each save).
// checkDisk turns its own failures into a notice; anything else that
// escapes is shown too, never dropped as an unhandled rejection. In the
// desktop app the host is asked instead (Host.refresh), and its
// files-changed event runs the same check, as its folder watcher does.
addEventListener("focus", () => {
  const host = app.host.value;
  (host?.refresh ? host.refresh() : app.checkDisk()).catch((err: unknown) => {
    app.notice.value = checkFailedNotice(err);
  });
});

// Under browser automation only (Playwright sets navigator.webdriver), a
// hook lets the e2e tests open fixtures and read the memory host.
// The desktop app's build leaves it out (__E2E_HOOK__).
if (__E2E_HOOK__ && navigator.webdriver) void import("./e2e-hook.ts").then((m) => m.install());

// In the desktop app: File → Open Folder… (⌘O) and Open Recent open a
// project, and File → Close Project (⇧⌘W, menu.rs) goes back to the start
// screen, as the project menu's entries do; and on macOS the
// window's traffic lights sit over the page (main.rs, the overlay title
// bar), so the chrome leaves room for them (the titlebar mode, data-chrome),
// but for in full screen, where macOS hides them.
if (desktop) {
  // The native window takes the page's title, which names the open project.
  void import("./host/window-chrome.ts")
    .then((m) => m.followTitle(m.tauriWindow(), document))
    .catch((err: unknown) => {
      console.warn("Airframe could not name its window after the project; the window keeps the app's name.", err);
    });
  if (/Mac/.test(navigator.platform)) {
    void import("./host/desktop.ts")
      .then(module => enableStudio(module.tauriBridge(), host => host instanceof module.DesktopHost ? host.rootId : undefined))
      .catch((error: unknown) => console.warn("Airframe could not start the suite workspace.", error));
    document.documentElement.dataset["chrome"] = "mac-overlay";
    void import("./host/window-chrome.ts")
      .then((m) => m.followMacChrome(m.tauriWindow(), document.documentElement))
      .catch((err: unknown) => {
        console.warn("Airframe could not follow the window into full screen; the toolbar keeps room for the window's buttons there.", err);
      });
  }
  // History and git (src-tauri/src/history.rs), and the Edit menu's Undo and Redo, which are the page's.
  void Promise.all([import("./host/desktop.ts"), import("./host/desktop-edit.ts")])
    .then(([host, edit]) => {
      const bridge = host.tauriBridge();
      followRecord();
      connectHistory({
        invoke: (command, args) => bridge.invoke(command, args),
        rootId: () => {
          const open = app.host.value;
          return open instanceof host.DesktopHost ? open.rootId : null;
        },
        project: shellHost.history,
      });
      // A commit made in a terminal changes what git has, and no file.
      addEventListener("focus", refreshHistory);
      followUndoLabels(shellHost.history, (labels) => bridge.invoke("menu_undo", { labels }), document);
      const edits = new edit.DesktopEdits({
        execCommand: (step) => void document.execCommand(step),
        now: () => performance.now(),
        mac: /Mac/.test(navigator.platform),
      });
      edits.listen(window);
      return edit.onMenuEdit(bridge, edits, document);
    })
    .catch((err: unknown) => {
      console.warn("Airframe could not start History or follow the Edit menu; saving works as usual, and Ctrl+Z or ⌘Z undoes.", err);
    });
  void import("./host/desktop.ts")
    .then((m) =>
      Promise.all([
        m.onMenuClose(m.tauriBridge(), () => closeProject()),
        // File → Open Folder… and Open Recent open as the start screen does, so its recent list follows.
        m.onMenuOpen(m.tauriBridge(), {
          folder: () => shellHost.openDesktopFolder(),
          recent: (path) => shellHost.openDesktopRecent(path),
        }),
      ]),
    )
    .catch((err: unknown) => {
      console.warn("Airframe could not follow the app's File menu; close the project from the project menu instead.", err);
    });
}

// /app/?demo=<name>: open that example from uijig.com (the walkthroughs embed the app this way).
const demo = demoName(location.search);
if (demo) void openDemo(demo);

const root = document.getElementById("app");
if (root) render(<App />, root);
