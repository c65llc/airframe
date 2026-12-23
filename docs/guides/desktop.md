---
art:
  image: /showcase/editor.webp
  tools: [airframe]
  alt: "The Airframe desktop app."
---

# The desktop app

The desktop app is the [web app](app.md) in a window of its own, with
native access to your files. It opens a project by its path, so Safari and
Firefox users, whose browsers cannot write to a folder, can edit in place.
It remembers your recent checkouts and checks the project again as soon as
a file changes on disk. It adds two things a browser cannot do: it
**compares git refs**, and its token editor's **colour picker** writes
OKLCH and warns, per platform, where a colour is out of gamut (the web app
has the picker too). It runs the same core as the CLI, compiled to
WebAssembly in the window, so what it lints, diffs and writes is what
`airframe` lints, diffs and writes. Nothing leaves your machine: there is no
account, no server and no telemetry. The one request it makes on its own is
the check for a newer signed release on GitHub (see [Updates](#updates)). Beyond that, only if you set up the [Agent panel](agent-panel.md) does the app send anything: the project's files go to the AI provider or coding agent you chose, as the agent reads them.

It runs on macOS (Apple silicon), Windows (x64) and Linux (x64), and ships
with each release since v0.13.0.

## Install

Each [release](https://github.com/c65llc/airframe/releases) carries the
bundles and one checksum file. The home page's
[Download section](https://airframe.uijig.com/#download) links the current
release's bundle for each OS, puts yours first and walks through
installing it:

| OS | File |
|----|------|
| macOS (Apple silicon) | `Airframe_<version>_aarch64.dmg` |
| Windows (x64) | `Airframe_<version>_x64-setup.exe` |
| Linux (x64) | `Airframe_<version>_amd64.AppImage` |
| all | `airframe-desktop.sha256` |

There is no Intel Mac build: GitHub no longer offers Intel macOS runners to
build one on. Check a download before you open it (run it in the folder
that holds the files; `shasum -a 256 -c` on macOS):

```bash
sha256sum -c --ignore-missing airframe-desktop.sha256
```

The release's other desktop files, `Airframe_<version>_aarch64.app.tar.gz`,
the `.sig` files and `latest.json`, are for the app's own updates (below);
there is nothing to do with them by hand.

**The macOS app is signed and notarised.** It carries a Developer ID
signature and Apple's notarisation ticket. The Windows and Linux bundles are
not code signed yet, so those OSes warn about them; the checksum above is
how you know the file is the one the release built.

- **macOS.** Open the `.dmg` and drag Airframe to Applications, then open it.
  macOS checks it once and asks whether to open an app downloaded from the
  internet; choose **Open**. Later launches open straight away.
- **Windows.** Run the installer. SmartScreen says "Windows protected your
  PC": choose **More info**, then **Run anyway**.
- **Linux.** Make the file executable and run it:

  ```bash
  chmod +x Airframe_<version>_amd64.AppImage
  ./Airframe_<version>_amd64.AppImage
  ```

  The AppImage carries its own WebKitGTK 4.1 libraries, so it needs none
  installed.

To update, install the next release over the old one. The app does not
check for updates.

## Updates

Once installed, the app keeps itself up to date. At launch, and from
**Check for Updates…** (in the **Airframe** menu on macOS, the **Help**
menu on Windows and Linux), it looks at the newest release on
GitHub. When there is a newer one, it asks whether to download it; once
the download is verified, it asks again before it closes to install it, so
save any unsaved work first. On Windows the release's own installer runs;
on macOS and Linux the app is replaced in place. Then it opens again.

On macOS the app can only replace itself once it is in a folder it can
change. An app opened from where it was downloaded, instead of after being
dragged to Applications, runs as a temporary, read-only copy (macOS's App
Translocation), and one opened inside its disk image is read-only too. In
either case, when an update is out, Airframe says so and offers to move
itself to Applications (or `~/Applications` if you cannot write to
`/Applications`) and open again from there, where it offers the update.

An update is installed only if it is signed with Airframe's release key:
the app checks the signature, and that it was made for the version
offered, before it installs anything. Only the AppImage updates itself on
Linux. Set `AIRFRAME_NO_UPDATE_CHECK=1` to skip the check at launch. A
copy installed before the app could update itself needs one last download
by hand.

## Command line tools

The app carries the `airframe` command, so installing the app is all it
takes to get the command line too. Choose **Install Command Line Tools…**
(in the **Airframe** menu on macOS, the **Help** menu on Windows and
Linux), confirm, then open a new terminal window and run:

```bash
airframe version
```

Until the command is installed, the start screen also offers it: choose
**Install Command Line Tools…** there, or **Not now** to hide it until
the app next opens.

| OS | What it does |
|----|--------------|
| macOS | Links `/usr/local/bin/airframe` to the command inside `Airframe.app`. macOS asks for your password if you cannot write to `/usr/local/bin`. Because it is a link, each update of the app updates the command too. |
| Windows | Copies `airframe.exe` to `%LOCALAPPDATA%\uijig\bin` and adds that folder to your own PATH (no administrator needed). |
| Linux | Copies `airframe` to `~/.local/bin`. If that folder is not on your PATH yet, the app says how to add it. |

On Windows and Linux the app checks its copy each time it opens and
replaces it when an update has brought a newer one. If an `airframe`
that the app did not install is already there, the app asks before it
replaces it.

On macOS, move the app to Applications and open it from there first: a
link to an app still on the disk image, or not yet moved, would stop
working, so the app asks you to move it.

Prefer the terminal? On macOS the same link is one command:

```bash
sudo ln -sf /Applications/Airframe.app/Contents/MacOS/airframe /usr/local/bin/airframe
```

The command is also published on its own, for machines without the app:
each release carries `airframe_<version>_<os>_<arch>` archives, and
`go install github.com/c65llc/airframe/cmd/airframe@latest` builds it.

## Open a project

Choose **Open a folder…** and pick the project's folder, the one that
holds `airframe.yaml`, in your system's own folder dialog. The app opens it
by its path, read and write. The dialog is the only way in: the app can
read and write only inside a folder you chose there, or one from **Recent**
that you chose before. Recent lists the last ten projects you opened, with
their paths, newest first; **Open** reopens one in a click. They are kept
in the app's own settings folder, never in a project.

**New Project…** (on the start screen, and File → New Project…) is
`airframe init`: pick a profile, then an empty folder in the system's own
folder dialog. The page sends the new project's files; the app refuses
any file a new project does not hold (only `airframe.yaml` and `README.md`
at the root, and `.json`, `.yaml`, `.css` and `.md` files in folders that
are not hidden), refuses a folder that holds anything, writes each file
only if it does not exist yet, `airframe.yaml` last, and opens the
project.

**Open Example Project** opens the bundled example in memory, as in the web
app.

On macOS the window's title bar is the app's own toolbar, with the traffic
lights over it; drag the window by the toolbar. **File → Close Project**
(Shift+Cmd/Ctrl+W) closes the project and goes back to the start screen,
as the project menu's Close Project does. **About Airframe** (the Airframe
menu on macOS, Help on Windows and Linux) shows the version, the
copyright, the license and the website: the window itself shows no
version.

## Git access

Settings… (Cmd+, on macOS; File → Settings… on Windows and Linux) has an
**Allow Git access** switch, on by default. It is for the whole app, every
project, and is kept in the app's settings file in your config folder.

Turned off, Airframe runs no `git` and reads nothing in a project's `.git`
folder: it shows no branch, and actions that need git (Compare's git refs, and
Base Status…, Check Base for Updates…, Vendor Base… and Update Base…) are refused before they start, with a message naming the setting.
Every program the app starts, its command line tool and a local agent, gets
`UIJIG_DENY_GIT=1`, and the `airframe` command then runs no git either. (A
local agent's own use of git is up to the agent.)

`UIJIG_DENY_GIT=1` works without the app too: set it in your shell and
`airframe`, like the other uijig command line tools, runs no git. If the app
itself is started with it set, the switch stays off and says why.

## Menus

The menu bar is laid out the same way in Airframe, Starboard and Gantry,
as each platform expects:

- **Airframe** (macOS only): About Airframe (the version), Check for
  Updates…, Settings… (Cmd+,; [Git access](#git-access), and on to the agent's settings), Install Command Line
  Tools…, Hide and Quit.
- **File**: New Project…, Import CSS… (`airframe import css`, with a project open), Open Folder… (Cmd/Ctrl+O), Open Recent (the same recent
  projects as the start screen), Close Window and Close Project
  (Shift+Cmd/Ctrl+W), which goes back to the start screen, as **Close
  Project** in the toolbar's project menu does. On Windows and Linux,
  Settings… and Quit are here too.
- **Edit**: [Undo and Redo](#undo-and-history), which name what they would
  take, Cut, Copy, Paste and Select All.
- **View**: Tokens, Modes, Contrast, Components, Diff and Specimen
  (Cmd/Ctrl+1 to 6), then the sidebar (Ctrl+Cmd+S on macOS, Ctrl+B
  elsewhere), the inspector (Alt+Cmd/Ctrl+I), the agent (Alt+Cmd/Ctrl+A)
  the problems (Shift+Cmd/Ctrl+M) and Show History; macOS adds Enter Full
  Screen.
- **Project**: what the command line does to a project. **Format Files**
  is `airframe fmt` and **Build Outputs** is `airframe build`; each writes
  only the files it changes and says how many. Build Outputs writes
  nothing while the build has errors. **Export for Figma** writes the
  folder Figma's variables import reads ([Figma](figma.md)), and **Export
  Specimen Sheets** is `airframe specimen`. **Declare
  Starboard Widget…** is `airframe widget declare` for the Starboard
  project in the same folder. **Retire Treatment…** is
  `airframe retire --treatment`. The toolbar's
  project menu has them too, in the browser as well. In the desktop app
  alone, when `airframe.yaml` extends a base, it also has the extends
  runs ([The base airframe.yaml](#the-base-airframeyaml-extends)).
- **Window**: Minimize and Zoom (macOS and Windows).
- **Help**: Airframe Help, Release Notes, Report an Issue and Source
  Code, which open in your browser. On Windows and Linux it also has
  Check for Updates…, Install Command Line Tools… and About Airframe (the
  version).

The app reads what the web app reads ([What the app
reads](app.md#what-the-app-reads)): what the core says the project
reaches, and never `.git` or `node_modules`.

## Undo, and History

**Edit → Undo** (Cmd/Ctrl+Z) takes back the last thing you did, and the menu
names it: **Undo Rename Token**. It covers every change the app writes: edits,
new and renamed records, the Project menu's commands and an agent's
proposals you applied. In a text field it is the field's own undo first.
**Redo** makes the change again. The last 100 are kept while the project is
open.

Undo never writes over someone else's change. When a file changed since (an
editor, an agent, `git checkout`), the app says which file and writes
nothing; your other steps still work. Undoing the change that made a file
deletes the file, only while it holds exactly what the app wrote.

**View → Show History** lists every change to the project's own files, newest
first: yours, a local agent's, another program's, and what changed while the
app was closed. Narrow it to the record you are looking at with **Show
changes to**. A change opens to its differences, and **Restore** puts one
file, or all of them, back to before or after it. The app shows what
would change and any new errors first, and Undo takes a restore back. The outputs are built again, not kept.

History is for this computer and your account alone: it is in the app's data
folder, not in the project, for 30 days and up to 200 MB. **Clear History…**
in Settings… deletes it. It is best effort: when it cannot be written, your
edits still save.

### Git

Airframe expects a project to be in git. One that isn't shows **Not in git**
in History, with the commands that set it up. With [Git access](#git-access)
on, History marks each file git does not have as it is now, and **Show
Versions in Git** lists the commits of a record's file, to look at or to
restore. The app reads git and never writes it: commit its changes as you
would your own.

## Edit, and changes on disk

Editing works as it does in the web app: the same views and the same
forms, with a preview of every file an edit writes, and the outputs it
regenerates. Saves land in the folder straight away, each file written
atomically (a temporary file, then a rename).

The app watches the project while it is open. When another program (an
editor, an agent, `git checkout`) changes a file the project reaches, the
app reads it again and lints again, within about a second; a new token file
is picked up the same way. Changes elsewhere in the folder, and the app's
own saves, are not news. Coming back to the window checks again. A save
never writes over a file that changed on disk since the app read it: the
project reloads instead, and says so ("Reloaded: changed on disk").

## Compare git refs

The **Diff** view gains **Compare git refs**: choose a **Base** and a
**Head**, each one of the repository's branches or tags, or the working
tree (the project as the app has it, saved changes included), and choose
**Compare**. The app reads each ref's files straight from git, the ones the
core says the project reaches at that ref, without checking anything out,
and the core diffs them as `airframe diff <base> <head>` does: tokens
added, removed, possibly renamed and changed, each changed value with its
swatches. A comparison with the working tree follows your edits. A ref from
before the project had `airframe.yaml` is an empty set of tokens, as in the
CLI.

The app never fetches. In a partial clone (`git clone --filter=blob:none`)
a ref whose files were never fetched still lists, and the app reads the
files the clone has; if the comparison needs one it lacks, it says so
instead of comparing, and you fetch it with git first (checking the ref
out once is enough), then compare again.

Comparing with a second folder, or importing a diff JSON, works as in the
web app.

## The base airframe.yaml (extends)

When the project's `airframe.yaml` extends a base, the Project menu has
**Base Status…**, **Check Base for Updates…**, **Vendor Base…** and
**Update Base…**. Each runs the command line tool the app carries in the
open project: `airframe extends status`, `airframe extends update
--dry-run`, `airframe extends vendor` and `airframe extends update`. These
fetch the base's repository with git, which the page cannot, so the app
asks first in its own dialog, naming the command and the folder, and runs
it only when you choose **Run**. It runs with no shell and no input, with
your login shell's `PATH` (so git and its credential helpers are found as
in a terminal), for at most 15 minutes, and shows what it printed (up to
1 MB of each stream) and how it ended. After Vendor Base and Update Base
the app reads the project again, so the vendored copy, the lock and the new
pin take effect. The page can name only these four commands; it never
sends a program or an argument. The browser app and VS Code don't offer
them: run the commands in a terminal there.

## The colour picker

A colour token's value fields have **Pick a colour**: OKLCH lightness,
chroma, hue and alpha, or your system's colour picker (sRGB). For each
platform format that writes a colour (CSS, Apple colorsets, Kotlin, XAML)
the picker shows the gamut option that maps it, the value exactly as
`airframe build` writes it, and, where the colour lies outside the space
that format writes, a warning with the colour difference (ΔE) between your
colour and what is written. **Use this colour** writes it into the field as
an OKLCH `$value`. See [The colour picker](app.md#the-colour-picker).

## What the app never does

- It **reaches files only inside the project you opened.** A path that
  tries to leave it, by `..`, an absolute path or a symbolic link that
  points out, is refused; so is anything inside `.git`.
- It **writes only when you save** (or when New Project writes a new
  project into an empty folder you chose), and **deletes no file but one it
  made itself**, when you undo making it.
- It **runs git itself only to compare refs and to show a file's versions**
  (Show Versions in Git), and then only git's read-only commands
  (`for-each-ref`, `symbolic-ref`, `rev-parse`, `ls-tree`, `cat-file`,
  `log`), with no shell, `core.fsmonitor` off, optional locks off,
  lazy fetching off, every transport refused (`GIT_ALLOW_PROTOCOL=none`,
  so a partial clone's missing file never makes git fetch it through the
  repository's own `core.sshCommand`, whatever the git version), and the
  variables that could point git at another repository or config removed. It takes only a branch or tag the repository lists, so a ref
  such as `--output=x`, a path inside a tree, or a ref that does not exist
  never reaches git. It writes nothing to `.git`. Opening a project runs
  nothing. The extends commands above run git through the command line
  tool, only after you confirm each run. The only other processes it starts are an update's installer
  and, when you install the command line tools, `osascript` (macOS, for
  the password prompt) or PowerShell (Windows, for your PATH).
- It **makes no network request** of its own. Its page security policy allows none,
  its window cannot leave the app's own page (a navigation anywhere else
  is refused); only the update check, made by the app itself and not the
  page, reaches GitHub, and an extends run you confirm fetches the base's
  repository through git. Links to the web (the docs, the
  source, each finding's rule page) show as their address in plain text,
  for you to open in your browser; the app opens nothing itself.

## Build it yourself

```bash
make desktop-test                                   # its tests
make desktop-bundle BUNDLES=dmg VERSION=0.0.0       # a bundle for this OS, unsigned
```

`BUNDLES` is `dmg` on macOS, `nsis` on Windows or `appimage` on Linux. It
needs Go, Node (see `web/.nvmrc`), corepack's pnpm and Rust 1.90 or newer;
on Linux, the WebKitGTK 4.1 development packages. A release builds each
OS's bundle on a runner of its own: see [Releasing](../releasing.md).
