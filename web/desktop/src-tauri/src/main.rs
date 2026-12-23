// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// Ported from Gantry's web/desktop (c65llc/gantry): the roots, the
// commands, the recents and serving the PWA build are its. Gantry's
// captures (intake), tray and content-directory rules are left out.

//! Airframe's desktop app: a Tauri window around web/app's PWA build, whose
//! `desktop` host (web/app/src/host/desktop.ts) reads and writes a project
//! through the commands here. The page names files only as project-relative
//! slash paths under a root the user opened, by its root_id: a root is
//! added only through the folder dialog (open_dialog) or a recent checkout
//! (open_recent), and every path goes through confine. All of Airframe's
//! logic (scope, lint, edit, build, diff) stays in the wasm core in the
//! page; Rust does file I/O, watching, windowing, updates (update.rs:
//! at launch, and from the menu (menu.rs), it checks GitHub for a newer
//! release and installs it only when the user says yes and its signature
//! checks out) and the command line tools (cli.rs: the menu's Install
//! Command Line Tools… puts the airframe CLI the app carries on PATH), and
//! nothing else.

#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod acp;
mod agent;
mod cli;
mod cli_run;
mod confine;
mod fsops;
mod git;
mod git_access;
mod history;
mod menu;
mod new_project;
mod recents;
mod studio;
mod studio_index;
mod suite_index;
mod update;
mod watch;

use std::borrow::Cow;
use std::collections::BTreeMap;
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex};

use serde::Serialize;
use tarmac_desktop::kept::{About, Kept};
use tauri::utils::assets::{AssetKey, AssetsIter, CspHash};
use tauri::{Assets, Emitter, Runtime};

use crate::confine::{canonical_root, check_rel, confine};
use crate::recents::Recent;
use crate::watch::{FilesChanged, Scope, SharedScope, Sink, Suppress};

/// The event the page's check of the files on disk runs on: the page asked
/// for one (refresh), or the watcher saw a change in scope that the app did
/// not make.
pub const FILES_CHANGED: &str = "files-changed";

/// The file that makes a folder an Airframe project.
pub const CONFIG_FILE: &str = "airframe.yaml";

/// A refusal, as the page receives it: the name of the error (the host's
/// own names, such as DeletionRefusedError, where it has one) and a
/// sentence saying what was refused and why.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Refusal {
    pub name: String,
    pub message: String,
}

impl Refusal {
    pub fn new(name: &str, message: String) -> Self {
        Self {
            name: name.to_string(),
            message,
        }
    }

    pub fn invalid_path(rel: &str) -> Self {
        Self::new(
            "InvalidPathError",
            format!(
                "{} is not a path inside the project; use a relative path written with /.",
                json_string(rel)
            ),
        )
    }

    pub fn deletion_refused(rel: &str) -> Self {
        Self::new(
            "DeletionRefusedError",
            format!(
                "Airframe never deletes files; {rel} was not deleted. Delete it yourself if you meant to."
            ),
        )
    }

    pub fn vendored(rel: &str) -> Self {
        Self::new(
            "VendoredBaseError",
            format!(
                "{rel} is in the vendored copy of the base (.airframe/base/), which `airframe extends vendor` writes; Airframe does not edit it. Change the base in its own repository instead."
            ),
        )
    }

    pub fn io(rel: &str, err: &std::io::Error) -> Self {
        Self::new("IoError", format!("{rel}: {err}"))
    }

    fn unknown_root(id: u32) -> Self {
        Self::new(
            "UnknownRootError",
            format!("No folder is open as {id}; open the project again."),
        )
    }
}

fn json_string(s: &str) -> String {
    serde_json::to_string(s).unwrap_or_else(|_| s.to_string())
}

/// What opening a folder gives the page: the id it names the root by from
/// then on, and the folder's name for the header.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Opened {
    pub root_id: u32,
    pub name: String,
}

/// One opened root: its canonical path, the scope the watcher filters its
/// changes by (set_scope), and the commits its repository resolved for the
/// page (git_list), the only ones git_read reads.
struct Root {
    path: PathBuf,
    scope: SharedScope,
    commits: git::Commits,
}

/// The roots the user opened this session; a root_id is an index. The
/// same folder opened again keeps its id.
#[derive(Default)]
struct Roots(Vec<Root>);

impl Roots {
    fn add(&mut self, path: PathBuf) -> u32 {
        if let Some(i) = self.0.iter().position(|r| r.path == path) {
            return i as u32;
        }
        self.0.push(Root {
            path,
            scope: Arc::new(Mutex::new(None)),
            commits: git::Commits::default(),
        });
        (self.0.len() - 1) as u32
    }

    fn get(&self, id: u32) -> Result<&Root, Refusal> {
        self.0
            .get(id as usize)
            .ok_or_else(|| Refusal::unknown_root(id))
    }

    fn get_mut(&mut self, id: u32) -> Result<&mut Root, Refusal> {
        self.0
            .get_mut(id as usize)
            .ok_or_else(|| Refusal::unknown_root(id))
    }
}

/// The most folders and files one set_scope names.
const MAX_SCOPE: usize = 100_000;

/// Desktop is the commands' state and their logic, apart from Tauri so the
/// tests drive it directly.
pub struct Desktop {
    roots: Mutex<Roots>,
    /// Where the recent checkouts are kept; None when the OS gives no config folder.
    recents_file: Option<PathBuf>,
    /// The watcher of the open root, replaced when another is opened.
    watching: Mutex<Option<watch::ProjectWatch>>,
    /// The paths the app just wrote, which the watcher passes over.
    suppress: Arc<Mutex<Suppress>>,
}

fn now_ms() -> f64 {
    std::time::SystemTime::now()
        .duration_since(std::time::UNIX_EPOCH)
        .map_or(0.0, |d| d.as_secs_f64() * 1000.0)
}

impl Desktop {
    pub fn new(recents_file: Option<PathBuf>) -> Self {
        Self {
            roots: Mutex::new(Roots::default()),
            recents_file,
            watching: Mutex::new(None),
            suppress: Arc::new(Mutex::new(Suppress::default())),
        }
    }

    fn lock(&self) -> std::sync::MutexGuard<'_, Roots> {
        // A panic elsewhere never leaves the list half changed: each change is one push.
        self.roots.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// root is the canonical path of the root id names.
    fn root(&self, id: u32) -> Result<PathBuf, Refusal> {
        Ok(self.lock().get(id)?.path.clone())
    }

    /// watch starts the watcher of root id, the one the window now has
    /// open, in place of any other root's. A watcher that cannot start is
    /// reported and left out; the project still opens.
    fn watch(&self, id: u32, sink: &Sink) -> Result<(), Refusal> {
        let (root, scope) = {
            let roots = self.lock();
            let r = roots.get(id)?;
            (r.path.clone(), r.scope.clone())
        };
        // The old watcher stops first, so no two run for one folder.
        let old = self
            .watching
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .take();
        drop(old);
        let project =
            watch::watch_project(id, root.clone(), self.suppress.clone(), scope, sink.clone())
                .map_err(|e| eprintln!("airframe: could not watch {}: {e}", root.display()))
                .ok();
        *self.watching.lock().unwrap_or_else(|e| e.into_inner()) = project;
        Ok(())
    }

    /// open adds the folder at path as a root, once it is seen to be an
    /// Airframe project (it holds airframe.yaml), and puts it first in the
    /// recent checkouts. Only open_dialog and open_recent call it.
    fn open(&self, path: &Path) -> Result<Opened, Refusal> {
        let root = canonical_root(path)?;
        let name = root.file_name().map_or_else(
            || root.display().to_string(),
            |n| n.to_string_lossy().into_owned(),
        );
        if !confine(&root, CONFIG_FILE)?.is_file() {
            return Err(Refusal::new(
                "NoProjectError",
                format!(
                    "{name} has no airframe.yaml, so it is not an Airframe project. \
                     Choose the folder that holds airframe.yaml, or run `airframe init` in it first."
                ),
            ));
        }
        let key = root.to_string_lossy().into_owned();
        let root_id = self.lock().add(root);
        if let Some(file) = &self.recents_file {
            let list = recents::remember(&recents::load(file), &key, &name, now_ms());
            // Not remembering it is no reason to refuse the folder.
            if let Err(e) = recents::save(file, &list) {
                eprintln!(
                    "airframe: could not save the recent checkouts to {}: {e}",
                    file.display()
                );
            }
        }
        Ok(Opened { root_id, name })
    }

    /// open_recent opens path, which must be one of the recent checkouts.
    fn open_recent(&self, path: &str) -> Result<Opened, Refusal> {
        if !recents::contains(&self.recents(), path) {
            return Err(Refusal::new(
                "NotRecentError",
                "That folder is not among the recent checkouts; open it with Open a folder… instead."
                    .to_string(),
            ));
        }
        self.open(Path::new(path))
    }

    fn recents(&self) -> Vec<Recent> {
        self.recents_file
            .as_deref()
            .map(recents::load)
            .unwrap_or_default()
    }

    fn walk(&self, id: u32, dir: &str) -> Result<Vec<String>, Refusal> {
        fsops::walk(&self.root(id)?, dir)
    }

    fn read_text(&self, id: u32, path: &str) -> Result<Option<String>, Refusal> {
        fsops::read_text(&self.root(id)?, path)
    }

    fn stat(&self, id: u32, path: &str) -> Result<Option<fsops::Stamp>, Refusal> {
        fsops::stat(&self.root(id)?, path)
    }

    /// write writes changes under the root; the watcher passes over them.
    /// History keeps the texts before and after, as about says; a failure to
    /// keep them stops nothing.
    fn write(
        &self,
        id: u32,
        changes: &BTreeMap<String, Option<String>>,
        about: &About,
        kept: &Kept,
    ) -> Result<Vec<String>, Refusal> {
        let root = self.root(id)?;
        // Hold suppression through I/O and start its quiet window at completion;
        // delayed own-write notifications must not reload the page's edits.
        let named: Vec<String> = changes.keys().cloned().collect();
        self.suppress
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .during_write(id, &named, || {
                kept.write(
                    &root,
                    about,
                    changes,
                    &|path| history::read(&root, path),
                    || fsops::write(&root, changes, &|path| kept.may_delete(&root, path)),
                )
            })
    }

    /// git_refs lists the branches and tags of root id's repository.
    fn git_refs(&self, id: u32) -> Result<git::Refs, Refusal> {
        git::Repo::open(&self.root(id)?)?.refs()
    }

    /// git_list resolves name, one of git_refs' branches or tags, and lists
    /// the project's files at that commit, which it notes as one the page may read.
    fn git_list(&self, id: u32, name: &str) -> Result<git::Tree, Refusal> {
        let repo = git::Repo::open(&self.root(id)?)?;
        let commit = repo.resolve(name)?;
        let files = repo
            .tree(&commit)?
            .into_iter()
            .map(|(path, (_, size))| git::TreeFile {
                path,
                size: size.unwrap_or(0),
            })
            .collect();
        self.lock().get_mut(id)?.commits.note(&commit);
        Ok(git::Tree { commit, files })
    }

    /// git_read reads paths at commit, one git_list resolved for root id.
    fn git_read(&self, id: u32, commit: &str, paths: &[String]) -> Result<git::Blobs, Refusal> {
        let root = {
            let roots = self.lock();
            let r = roots.get(id)?;
            r.commits.check(commit)?;
            r.path.clone()
        };
        git::read(&git::Repo::open(&root)?, commit, paths)
    }

    /// set_scope keeps what of root id the page reads, which the watcher
    /// filters its changes by: each a clean project-relative path (`.`, a
    /// folder, for the whole root).
    fn set_scope(&self, id: u32, dirs: Vec<String>, files: Vec<String>) -> Result<(), Refusal> {
        if dirs.len() + files.len() > MAX_SCOPE {
            return Err(Refusal::new(
                "InvalidArgument",
                format!("a scope names at most {MAX_SCOPE} folders and files"),
            ));
        }
        for d in dirs.iter().filter(|d| d.as_str() != ".") {
            check_rel(d)?;
        }
        for f in &files {
            check_rel(f)?;
        }
        let roots = self.lock();
        let r = roots.get(id)?;
        *r.scope.lock().unwrap_or_else(|e| e.into_inner()) = Some(Scope::new(dirs, files));
        Ok(())
    }
}

fn files_changed<R: Runtime>(app: &tauri::AppHandle<R>, e: FilesChanged) {
    if let Err(err) = app.emit(FILES_CHANGED, e) {
        eprintln!("airframe: could not emit {FILES_CHANGED}: {err}");
    }
}

/// sink is where the watcher's news goes: an event to the page.
fn sink<R: Runtime>(app: &tauri::AppHandle<R>) -> Sink {
    let app = app.clone();
    Arc::new(move |e| files_changed(&app, e))
}

/// opened starts watching the root just opened, and gives it to the page.
fn opened<R: Runtime>(app: &tauri::AppHandle<R>, desktop: &Desktop, o: Opened) -> Reply<Opened> {
    desktop.watch(o.root_id, &sink(app))?;
    // Open Recent lists the project just opened first.
    menu::refresh(app);
    Ok(o)
}

// ---------------------------------------------------------------------
// The commands. Each is async, so Tauri runs it off the main thread and
// file I/O never stalls the window.

type Reply<T> = Result<T, Refusal>;

#[tauri::command]
async fn open_dialog<R: Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
) -> Reply<Option<Opened>> {
    use tauri_plugin_dialog::DialogExt;
    let Some(picked) = app
        .dialog()
        .file()
        .set_title("Open an Airframe project")
        .blocking_pick_folder()
    else {
        return Ok(None);
    };
    let path = picked
        .into_path()
        .map_err(|e| Refusal::new("IoError", e.to_string()))?;
    opened(&app, &desktop, desktop.open(&path)?).map(Some)
}

/// initialize_project is New Project: the page sends core.init's files,
/// Rust's own dialog picks the folder (the page names none), new_project
/// writes them into it if it is empty, and the new project opens.
#[tauri::command]
async fn initialize_project<R: Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
    files: BTreeMap<String, String>,
) -> Reply<Option<Opened>> {
    use tauri_plugin_dialog::DialogExt;
    new_project::validate_plan(&files)?;
    let picked = app
        .dialog()
        .file()
        .set_title("Choose an empty folder for the new Airframe project")
        .blocking_pick_folder();
    let destination = picked
        .map(|picked| {
            picked
                .into_path()
                .map_err(|e| Refusal::new("IoError", e.to_string()))
        })
        .transpose()?;
    let Some(root) = new_project::create(destination, &files)? else {
        return Ok(None);
    };
    let project = desktop.open(&root).map_err(|e| {
        Refusal::new(
            "ProjectCreationError",
            format!(
                "The project was written, but Airframe could not open it: {} Use Open Folder… to open it.",
                e.message
            ),
        )
    })?;
    opened(&app, &desktop, project).map(Some)
}

#[tauri::command]
async fn open_recent<R: Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
    path: String,
) -> Reply<Opened> {
    let o = desktop.open_recent(&path).inspect_err(|_| {
        // A recent checkout that has moved leaves the list, and Open Recent.
        menu::refresh(&app);
    })?;
    opened(&app, &desktop, o)
}

#[tauri::command]
async fn recents(desktop: tauri::State<'_, Desktop>) -> Reply<Vec<Recent>> {
    Ok(desktop.recents())
}

#[tauri::command]
async fn walk(desktop: tauri::State<'_, Desktop>, root_id: u32, dir: String) -> Reply<Vec<String>> {
    desktop.walk(root_id, &dir)
}

#[tauri::command]
async fn read_text(
    desktop: tauri::State<'_, Desktop>,
    root_id: u32,
    path: String,
) -> Reply<Option<String>> {
    desktop.read_text(root_id, &path)
}

#[tauri::command]
async fn stat(
    desktop: tauri::State<'_, Desktop>,
    root_id: u32,
    path: String,
) -> Reply<Option<fsops::Stamp>> {
    desktop.stat(root_id, &path)
}

#[tauri::command]
async fn write(
    desktop: tauri::State<'_, Desktop>,
    root_id: u32,
    changes: BTreeMap<String, Option<String>>,
    about: About,
    kept: tauri::State<'_, Arc<Kept>>,
) -> Reply<Vec<String>> {
    desktop.write(root_id, &changes, &about, &kept)
}

#[tauri::command]
async fn set_scope(
    desktop: tauri::State<'_, Desktop>,
    root_id: u32,
    dirs: Vec<String>,
    files: Vec<String>,
) -> Reply<()> {
    desktop.set_scope(root_id, dirs, files)
}

#[tauri::command]
async fn git_refs(
    desktop: tauri::State<'_, Desktop>,
    git: tauri::State<'_, Arc<tarmac_desktop::git_access::GitAccess>>,
    root_id: u32,
) -> Reply<git::Refs> {
    git_access::check(&git, "Compare git refs")?;
    desktop.git_refs(root_id)
}

#[tauri::command]
async fn git_list(
    desktop: tauri::State<'_, Desktop>,
    git: tauri::State<'_, Arc<tarmac_desktop::git_access::GitAccess>>,
    root_id: u32,
    name: String,
) -> Reply<git::Tree> {
    git_access::check(&git, "Compare git refs")?;
    desktop.git_list(root_id, &name)
}

#[tauri::command]
async fn git_read(
    desktop: tauri::State<'_, Desktop>,
    git: tauri::State<'_, Arc<tarmac_desktop::git_access::GitAccess>>,
    root_id: u32,
    commit: String,
    paths: Vec<String>,
) -> Reply<git::Blobs> {
    git_access::check(&git, "Compare git refs")?;
    desktop.git_read(root_id, &commit, &paths)
}

/// refresh asks for the check of the files on disk: it emits files-changed for root_id, naming no path.
#[tauri::command]
async fn refresh<R: Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
    root_id: u32,
) -> Reply<()> {
    desktop.root(root_id)?;
    files_changed(
        &app,
        FilesChanged {
            root_id,
            paths: Vec::new(),
            truncated: false,
        },
    );
    Ok(())
}

// ---------------------------------------------------------------------
// Serving the PWA build.

/// pwa_key maps a request for the PWA's base path, /app/…, to the file in
/// web/app/dist-desktop: the build is made for the web, where it is served
/// from /app/, and Tauri serves the build itself from /. None for any other path.
fn pwa_key(key: &str) -> Option<String> {
    key.strip_prefix("/app/").map(|rest| format!("/{rest}"))
}

/// strip_csp_meta takes the PWA's own Content-Security-Policy meta tag out
/// of its page. The web deployment's policy allows no IPC, and a page with
/// two policies is held to both; under Tauri the policy is the one
/// tauri.conf.json gives, which Tauri sends with the page.
fn strip_csp_meta(html: &str) -> Cow<'_, str> {
    const OPEN: &str = "<meta http-equiv=\"Content-Security-Policy\"";
    let Some(start) = html.find(OPEN) else {
        return Cow::Borrowed(html);
    };
    let Some(len) = html[start..].find('>') else {
        return Cow::Borrowed(html);
    };
    let mut end = start + len + 1;
    // The line it stood on goes too.
    if html[end..].starts_with('\n') {
        end += 1;
    }
    let line_start = html[..start].rfind('\n').map_or(start, |i| {
        if html[i + 1..start].trim().is_empty() {
            i + 1
        } else {
            start
        }
    });
    Cow::Owned(format!("{}{}", &html[..line_start], &html[end..]))
}

/// PwaAssets is web/app/dist-desktop as Tauri embeds it, served under the
/// /app/ base the build expects, its page without the web's CSP meta tag.
struct PwaAssets<R: Runtime> {
    inner: Box<dyn Assets<R>>,
}

impl<R: Runtime> PwaAssets<R> {
    fn key(key: &AssetKey) -> AssetKey {
        pwa_key(key.as_ref()).map_or_else(|| key.clone(), AssetKey::from)
    }
}

impl<R: Runtime> Assets<R> for PwaAssets<R> {
    fn setup(&self, app: &tauri::App<R>) {
        self.inner.setup(app);
    }

    fn get(&self, key: &AssetKey) -> Option<Cow<'_, [u8]>> {
        let key = Self::key(key);
        let bytes = self.inner.get(&key)?;
        if key.as_ref() != "/index.html" {
            return Some(bytes);
        }
        let html = String::from_utf8_lossy(&bytes);
        Some(Cow::Owned(strip_csp_meta(&html).into_owned().into_bytes()))
    }

    fn iter(&self) -> Box<AssetsIter<'_>> {
        self.inner.iter()
    }

    fn csp_hashes(&self, html_path: &AssetKey) -> Box<dyn Iterator<Item = CspHash<'_>> + '_> {
        self.inner.csp_hashes(&Self::key(html_path))
    }
}

/// Empty stands in for the assets while PwaAssets takes them over.
struct Empty;

impl<R: Runtime> Assets<R> for Empty {
    fn get(&self, _: &AssetKey) -> Option<Cow<'_, [u8]>> {
        None
    }
    fn iter(&self) -> Box<AssetsIter<'_>> {
        Box::new(std::iter::empty())
    }
    fn csp_hashes(&self, _: &AssetKey) -> Box<dyn Iterator<Item = CspHash<'_>> + '_> {
        Box::new(std::iter::empty())
    }
}

// ---------------------------------------------------------------------
// The window's navigation guard.

/// navigation_allowed reports whether the window may go to url: the app's
/// own origin alone, as each OS's webview serves it (`tauri://localhost`
/// on macOS and Linux, `http(s)://tauri.localhost` on Windows), or, in a
/// debug build that has one, the dev server's origin. Anything else (a
/// link or a redirect to the web, a file, another scheme) is refused, so
/// the window never leaves the app's page, whose policy allows no network.
fn navigation_allowed(url: &tauri::Url, dev: Option<&tauri::Url>) -> bool {
    let own = match url.scheme() {
        "tauri" => url.host_str() == Some("localhost") && url.port().is_none(),
        "http" | "https" => url.host_str() == Some("tauri.localhost") && url.port().is_none(),
        _ => false,
    };
    own || dev.is_some_and(|d| d.origin() == url.origin())
}

/// context is the app's Tauri context, its assets served as PwaAssets.
fn context() -> tauri::Context<tauri::Wry> {
    let mut context = tauri::generate_context!();
    let inner = context.set_assets(Box::new(Empty));
    context.set_assets(Box::new(PwaAssets { inner }));
    context
}

/// agent_key_status says whether a key is saved for base_url's origin.
#[tauri::command]
async fn agent_key_status(agent: tauri::State<'_, agent::Agent>, base_url: String) -> Reply<bool> {
    agent.has_key(&base_url)
}

/// agent_key_set saves key in the keychain for base_url's origin.
#[tauri::command]
async fn agent_key_set(
    agent: tauri::State<'_, agent::Agent>,
    base_url: String,
    key: String,
) -> Reply<()> {
    agent.set_key(&base_url, &key)
}

#[tauri::command]
async fn agent_key_delete(agent: tauri::State<'_, agent::Agent>, base_url: String) -> Reply<()> {
    agent.delete_key(&base_url)
}

/// agent_audit logs the audit line of one of the panel's tool calls to
/// stderr, as the MCP server logs its own: on one line, with no control
/// characters, cut at MAX_AUDIT_LINE characters.
#[tauri::command]
fn agent_audit(line: String) {
    eprintln!("{}", audit_line(&line));
}

const MAX_AUDIT_LINE: usize = 4096;

fn audit_line(line: &str) -> String {
    line.chars()
        .filter(|c| !c.is_control())
        .take(MAX_AUDIT_LINE)
        .collect()
}

/// agent_request sends the panel's request with the saved key added.
#[tauri::command]
async fn agent_request(
    agent: tauri::State<'_, agent::Agent>,
    request: agent::AgentRequest,
) -> Reply<agent::AgentResponse> {
    agent.send(&request).await
}

/// The events a local agent sends the page: its progress (a session/update's
/// update), a permission it asks for, and that it ended.
const AGENT_UPDATE: &str = "agent-update";
const AGENT_PERMISSION: &str = "agent-permission";
const AGENT_EXIT: &str = "agent-exit";

/// acp_sink passes what the local agent says to the page as events.
fn acp_sink<R: tauri::Runtime>(
    app: &tauri::AppHandle<R>,
) -> Arc<dyn Fn(acp::Incoming) + Send + Sync> {
    use tauri::Emitter;
    let app = app.clone();
    Arc::new(move |m| {
        let sent = match m {
            acp::Incoming::Update(u) => app.emit(AGENT_UPDATE, u),
            acp::Incoming::Permission { id, params } => app.emit(
                AGENT_PERMISSION,
                serde_json::json!({"id": id, "request": params}),
            ),
            acp::Incoming::Closed => app.emit(AGENT_EXIT, ()),
        };
        if let Err(e) = sent {
            eprintln!("starboard: could not send the agent's news: {e}");
        }
    })
}

/// blocking runs f off the async runtime: talking to an agent waits on it.
async fn blocking<T: Send + 'static>(f: impl FnOnce() -> Reply<T> + Send + 'static) -> Reply<T> {
    tauri::async_runtime::spawn_blocking(f)
        .await
        .map_err(|e| Refusal::new("AgentError", format!("The agent's task failed: {e}")))?
}

/// acp_agents lists the local agents the panel offers.
#[tauri::command]
async fn acp_agents(acp: tauri::State<'_, Arc<acp::Acp>>) -> Reply<acp::Agents> {
    let acp = acp.inner().clone();
    // Asking the login shell takes a moment, so it runs off the main thread.
    blocking(move || Ok(acp.agents())).await
}

/// acp_set_custom keeps the command line of the user's own agent.
#[tauri::command]
async fn acp_set_custom(acp: tauri::State<'_, Arc<acp::Acp>>, command: String) -> Reply<()> {
    acp.set_custom(&command)
}

/// acp_start starts agent_id in the folder of root_id and opens a session.
#[tauri::command]
async fn acp_start<R: tauri::Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
    acp: tauri::State<'_, Arc<acp::Acp>>,
    agent_id: String,
    root_id: u32,
) -> Reply<()> {
    let root = desktop.root(root_id)?;
    let acp = acp.inner().clone();
    let on = acp_sink(&app);
    blocking(move || acp.start(&agent_id, &root, on)).await
}

/// acp_prompt sends the user's message and waits for the agent's turn to end.
#[tauri::command]
async fn acp_prompt(acp: tauri::State<'_, Arc<acp::Acp>>, text: String) -> Reply<String> {
    let acp = acp.inner().clone();
    blocking(move || acp.prompt(&text)).await
}

/// acp_permission answers a permission request: option_id, or none to refuse all.
#[tauri::command]
async fn acp_permission(
    acp: tauri::State<'_, Arc<acp::Acp>>,
    id: serde_json::Value,
    option_id: Option<String>,
) -> Reply<()> {
    acp.permission_reply(id, option_id.as_deref())
}

#[tauri::command]
async fn acp_cancel(acp: tauri::State<'_, Arc<acp::Acp>>) -> Reply<()> {
    acp.cancel()
}

#[tauri::command]
async fn acp_stop(acp: tauri::State<'_, Arc<acp::Acp>>) -> Reply<()> {
    acp.stop();
    Ok(())
}

fn main() {
    let context = context();
    let git = git_access::load();
    let builder = tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_updater::Builder::new().build());
    builder
        .on_menu_event(|app, event| menu::on_event(app, event.id().as_ref()))
        .manage(agent::Agent::new(Box::new(agent::Keychain)))
        .manage(git.clone())
        .manage(history::load(git.clone()))
        .manage(Arc::new(
            acp::Acp::new(acp::settings_file()).with_git_access(git),
        ))
        .manage(Desktop::new(recents::recents_file()))
        .manage(studio_index::SuiteCatalogPublisher::default())
        // The window is made here (tauri.conf.json's has "create": false),
        // so it carries the navigation guard from its first page.
        .setup(|app| {
            let dev = if cfg!(debug_assertions) {
                app.config().build.dev_url.clone()
            } else {
                None
            };
            for config in app.config().app.windows.clone() {
                let dev = dev.clone();
                let builder = tauri::WebviewWindowBuilder::from_config(app.handle(), &config)?;
                // macOS: the page draws the title bar (the toolbar), with the
                // traffic lights over it; the page leaves room (data-chrome).
                #[cfg(target_os = "macos")]
                let builder = builder
                    .title_bar_style(tauri::TitleBarStyle::Overlay)
                    .hidden_title(true);
                builder
                    .on_navigation(move |url| {
                        let ok = navigation_allowed(url, dev.as_ref());
                        if !ok {
                            eprintln!("airframe: refused to navigate the window to {url}");
                        }
                        ok
                    })
                    .build()?;
            }
            if let Err(e) = menu::install(app.handle()) {
                eprintln!("airframe: could not set the menu: {e}");
            }
            update::check(app.handle(), false);
            cli::refresh();
            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            open_dialog,
            initialize_project,
            studio::studio_branch,
            git_access::git_access_state,
            git_access::git_access_set,
            studio::studio_path,
            studio_index::studio_publish,
            studio_index::studio_read,
            studio_index::studio_send,
            studio_index::studio_take,
            open_recent,
            recents,
            walk,
            read_text,
            stat,
            write,
            refresh,
            set_scope,
            git_refs,
            git_list,
            git_read,
            agent_key_status,
            agent_key_set,
            agent_key_delete,
            agent_request,
            agent_audit,
            acp_agents,
            acp_set_custom,
            acp_start,
            acp_prompt,
            acp_permission,
            acp_cancel,
            acp_stop,
            cli::cli_offer,
            cli::cli_install,
            cli_run,
            menu::menu_commands,
            menu::menu_undo,
            history::history_sync,
            history::history_list,
            history::history_texts,
            history::history_clear,
            history::git_look,
            history::git_versions,
            history::git_version_text
        ])
        .run(context)
        .expect("error while running Airframe");
}

/// cli_run is Project → Base Status, Check Base for Updates, Vendor Base and
/// Update Base: Rust asks first in its own dialog, naming the command and
/// the open project, then runs the CLI the app carries there (cli_run).
/// None: the user said no, and nothing ran.
#[tauri::command]
async fn cli_run<R: Runtime>(
    app: tauri::AppHandle<R>,
    desktop: tauri::State<'_, Desktop>,
    git: tauri::State<'_, Arc<tarmac_desktop::git_access::GitAccess>>,
    root_id: u32,
    action: cli_run::Action,
) -> Reply<Option<cli_run::Ran>> {
    use tauri_plugin_dialog::{DialogExt, MessageDialogButtons, MessageDialogKind};
    // Refused before the dialog: asking to run what will be refused helps no one.
    git_access::check(&git, action.git_action())?;
    let git = Arc::clone(&git);
    let root = desktop.root(root_id)?;
    let exe = std::env::current_exe()
        .ok()
        .and_then(|exe| cli_run::bundled(&exe, std::env::consts::OS))
        .ok_or_else(|| {
            Refusal::new(
                "CliMissingError",
                "Airframe could not find its own executable. Run the command in a terminal.".into(),
            )
        })?;
    if !exe.is_file() {
        return Err(cli_run::not_bundled(action, &exe));
    }
    let yes = app
        .dialog()
        .message(cli_run::confirm_text(action, &root))
        .title(format!("Run {}", action.command()))
        .kind(MessageDialogKind::Info)
        .buttons(MessageDialogButtons::OkCancelCustom(
            "Run".into(),
            "Cancel".into(),
        ))
        .blocking_show();
    if !yes {
        return Ok(None);
    }
    tauri::async_runtime::spawn_blocking(move || {
        // The login shell's PATH: an app opened from the Finder has a bare one.
        let path = acp::login_path();
        let mut cmd = cli_run::cli_command(&exe, &root, action, path.as_deref());
        git.apply(&mut cmd);
        cli_run::run(cmd, action.command(), cli_run::LIMITS)
    })
    .await
    .map_err(|e| {
        Refusal::new(
            "CliRunError",
            format!(
                "The run of `{}` failed: {e}. Run it in a terminal.",
                action.command()
            ),
        )
    })?
    .map(Some)
}

#[cfg(test)]
pub mod testdir {
    //! TestDir is a fresh folder under the system's temporary folder,
    //! removed when it is dropped.

    use std::path::{Path, PathBuf};

    pub struct TestDir(PathBuf);

    impl Default for TestDir {
        fn default() -> Self {
            Self::new()
        }
    }

    impl TestDir {
        pub fn new() -> Self {
            use std::hash::{BuildHasher, Hasher};
            let mut h = std::collections::hash_map::RandomState::new().build_hasher();
            h.write_u32(std::process::id());
            let dir =
                std::env::temp_dir().join(format!("airframe-desktop-test-{:016x}", h.finish()));
            std::fs::create_dir_all(&dir).unwrap();
            Self(dir)
        }

        pub fn path(&self) -> &Path {
            &self.0
        }

        pub fn write(&self, rel: &str, text: &str) {
            let p = self.0.join(rel);
            std::fs::create_dir_all(p.parent().unwrap()).unwrap();
            std::fs::write(p, text).unwrap();
        }

        pub fn read(&self, rel: &str) -> String {
            std::fs::read_to_string(self.0.join(rel)).unwrap()
        }
    }

    impl Drop for TestDir {
        fn drop(&mut self) {
            let _ = std::fs::remove_dir_all(&self.0);
        }
    }
}

#[cfg(test)]
mod tests {
    #[test]
    fn an_audit_line_stays_one_line() {
        assert_eq!(
            super::audit_line("tool=x\nforged=1\r\u{1b}[2J"),
            "tool=xforged=1[2J"
        );
        assert_eq!(
            super::audit_line(&"a".repeat(5000)).len(),
            super::MAX_AUDIT_LINE
        );
    }

    use super::*;
    use crate::testdir::TestDir;

    use tarmac_desktop::git_access::GitAccess;

    impl Desktop {
        /// put is write by an app with nowhere to keep a History.
        fn put(
            &self,
            id: u32,
            changes: &BTreeMap<String, Option<String>>,
        ) -> Result<Vec<String>, Refusal> {
            let git = GitAccess::from_parts(git_access::APP, PathBuf::new(), false);
            let kept = Kept::new("Airframe", None, Arc::new(git));
            self.write(id, changes, &About::default(), &kept)
        }
    }

    #[test]
    fn a_save_is_kept_and_only_a_file_the_app_made_can_be_unmade() {
        let d = TestDir::new();
        d.write("alpha/airframe.yaml", "version: 1\n");
        let desk = Desktop::new(None);
        let id = desk.open(&d.path().join("alpha")).unwrap().root_id;
        let git = GitAccess::from_parts(git_access::APP, d.path().join("settings.json"), false);
        let kept = Kept::new("Airframe", Some(d.path().join("history")), Arc::new(git));
        let write = |path: &str, text: Option<&str>| {
            let changes = [(path.to_string(), text.map(str::to_string))].into();
            let about = About {
                label: "New File".into(),
                kept: vec![path.into()],
            };
            desk.write(id, &changes, &about, &kept)
        };
        let new = "design-system/new.tokens.json";
        write(new, Some("x")).unwrap();
        let root = desk.root(id).unwrap();
        let steps = kept.steps(&root).unwrap();
        assert_eq!(steps[0].label, "New File");
        assert_eq!(steps[0].files[0].path, new);

        let theirs = "design-system/theirs.tokens.json";
        d.write(&format!("alpha/{theirs}"), "x");
        assert_eq!(
            write(theirs, None).unwrap_err().name,
            "DeletionRefusedError"
        );
        write(new, Some("y")).unwrap();
        d.write(&format!("alpha/{new}"), "changed by hand");
        assert_eq!(write(new, None).unwrap_err().name, "DeletionRefusedError");
        d.write(&format!("alpha/{new}"), "y");
        write(new, None).unwrap();
        assert!(!d.path().join("alpha").join(new).exists());
        assert_eq!(kept.steps(&root).unwrap()[0].files[0].change, "deleted");
    }
    use std::time::{Duration, Instant};

    fn project(d: &TestDir, name: &str) -> PathBuf {
        d.write(&format!("{name}/airframe.yaml"), "version: 1\n");
        d.path().join(name)
    }

    fn changes(items: &[(&str, Option<&str>)]) -> BTreeMap<String, Option<String>> {
        items
            .iter()
            .map(|(p, v)| (p.to_string(), v.map(str::to_string)))
            .collect()
    }

    #[test]
    fn opening_a_project_gives_a_root_id_and_remembers_it() {
        let d = TestDir::new();
        let desk = Desktop::new(Some(d.path().join("cfg/recents.json")));
        let a = desk.open(&project(&d, "alpha")).unwrap();
        assert_eq!(
            a,
            Opened {
                root_id: 0,
                name: "alpha".into()
            }
        );
        let b = desk.open(&project(&d, "beta")).unwrap();
        assert_eq!(b.root_id, 1);
        // The same folder again keeps its id.
        assert_eq!(desk.open(&d.path().join("alpha")).unwrap().root_id, 0);
        let names: Vec<String> = desk.recents().into_iter().map(|r| r.name).collect();
        assert_eq!(names, ["alpha", "beta"]);
        let canonical = std::fs::canonicalize(d.path().join("alpha")).unwrap();
        assert_eq!(desk.recents()[0].path, canonical.to_string_lossy());
    }

    #[test]
    fn a_folder_without_airframe_yaml_is_refused_and_not_remembered() {
        let d = TestDir::new();
        d.write("plain/readme.md", "x");
        let desk = Desktop::new(Some(d.path().join("recents.json")));
        assert_eq!(
            desk.open(&d.path().join("plain")).unwrap_err().name,
            "NoProjectError"
        );
        assert_eq!(
            desk.open(&d.path().join("missing")).unwrap_err().name,
            "IoError"
        );
        assert!(desk.recents().is_empty());
        assert!(desk.walk(0, ".").is_err());
    }

    #[test]
    fn open_recent_takes_only_a_listed_path() {
        let d = TestDir::new();
        let desk = Desktop::new(Some(d.path().join("recents.json")));
        let p = project(&d, "alpha");
        project(&d, "other");
        assert_eq!(
            desk.open_recent(&p.to_string_lossy()).unwrap_err().name,
            "NotRecentError"
        );
        desk.open(&p).unwrap();
        let listed = desk.recents()[0].path.clone();
        // A fresh session: the list is read from the file.
        let later = Desktop::new(Some(d.path().join("recents.json")));
        assert_eq!(later.open_recent(&listed).unwrap().name, "alpha");
        for bad in [
            d.path().join("other").to_string_lossy().into_owned(),
            "/".into(),
            "".into(),
            format!("{listed}/.."),
        ] {
            assert_eq!(
                later.open_recent(&bad).unwrap_err().name,
                "NotRecentError",
                "{bad}"
            );
        }
    }

    #[test]
    fn an_unknown_root_id_is_refused_by_every_command() {
        let d = TestDir::new();
        let desk = Desktop::new(None);
        desk.open(&project(&d, "alpha")).unwrap();
        assert_eq!(desk.walk(7, ".").unwrap_err().name, "UnknownRootError");
        assert!(desk.read_text(7, "airframe.yaml").is_err());
        assert!(desk.stat(7, "airframe.yaml").is_err());
        assert!(desk.put(7, &changes(&[("a.json", Some("x"))])).is_err());
        assert!(desk.set_scope(7, vec![], vec![]).is_err());
    }

    /// Review focus: a request for ../x, /etc/hosts or a link out of the
    /// root is refused by every command.
    #[test]
    fn every_command_refuses_a_path_that_escapes_the_root() {
        let d = TestDir::new();
        d.write("secret.txt", "secret");
        let desk = Desktop::new(None);
        let p = project(&d, "alpha");
        #[cfg(unix)]
        std::os::unix::fs::symlink(d.path().join("secret.txt"), p.join("link.txt")).unwrap();
        let id = desk.open(&p).unwrap().root_id;
        let mut bad = vec![
            "../secret.txt",
            "/etc/hosts",
            "C:\\x",
            "\\\\?\\C:\\x",
            "..",
            "a/../../secret.txt",
        ];
        if cfg!(unix) {
            bad.push("link.txt");
        }
        for bad in bad {
            assert!(desk.read_text(id, bad).is_err(), "{bad}");
            assert!(desk.stat(id, bad).is_err(), "{bad}");
            assert!(desk.walk(id, bad).is_err(), "{bad}");
            assert!(
                desk.put(id, &changes(&[(bad, Some("x"))])).is_err(),
                "{bad}"
            );
            // A scope only names paths (the watcher filters by them), so
            // it refuses the unclean ones; a link is a clean name.
            if bad != "link.txt" {
                assert!(
                    desk.set_scope(id, vec![bad.to_string()], vec![]).is_err(),
                    "{bad}"
                );
                assert!(
                    desk.set_scope(id, vec![], vec![bad.to_string()]).is_err(),
                    "{bad}"
                );
            }
        }
        assert_eq!(d.read("secret.txt"), "secret");
    }

    #[test]
    fn writes_never_delete_nor_touch_git() {
        let d = TestDir::new();
        let p = project(&d, "alpha");
        d.write("alpha/.git/config", "[core]\n");
        d.write("alpha/design-system/a.json", "keep");
        let desk = Desktop::new(None);
        let id = desk.open(&p).unwrap().root_id;
        for (path, value) in [
            (".git/config", Some("pwned")),
            (".GIT/config", Some("pwned")),
            ("design-system/a.json", None),
        ] {
            assert!(desk.put(id, &changes(&[(path, value)])).is_err(), "{path}");
        }
        assert_eq!(
            desk.put(id, &changes(&[("design-system/a.json", None)]))
                .unwrap_err()
                .name,
            "DeletionRefusedError"
        );
        assert_eq!(d.read("alpha/.git/config"), "[core]\n");
        assert_eq!(d.read("alpha/design-system/a.json"), "keep");
        assert_eq!(
            desk.put(
                id,
                &changes(&[
                    ("design-system/a.json", Some("new")),
                    ("web/out.css", Some("x"))
                ])
            )
            .unwrap(),
            vec!["design-system/a.json", "web/out.css"]
        );
        assert_eq!(d.read("alpha/web/out.css"), "x");
    }

    #[test]
    fn walk_reads_the_folders_scope_names() {
        let d = TestDir::new();
        let p = project(&d, "alpha");
        d.write("alpha/design-system/tokens/a.json", "{}");
        d.write("alpha/web/src/app.css", "x");
        let desk = Desktop::new(None);
        let id = desk.open(&p).unwrap().root_id;
        assert_eq!(
            desk.walk(id, "design-system").unwrap(),
            vec!["design-system/tokens/a.json"]
        );
        assert_eq!(
            desk.walk(id, ".").unwrap(),
            vec![
                "airframe.yaml",
                "design-system/tokens/a.json",
                "web/src/app.css"
            ]
        );
        assert_eq!(
            desk.read_text(id, "web/src/app.css").unwrap().as_deref(),
            Some("x")
        );
        assert_eq!(desk.stat(id, "web/src/app.css").unwrap().unwrap().size, 1);
    }

    #[test]
    fn set_scope_takes_clean_paths_and_a_bounded_count() {
        let d = TestDir::new();
        let desk = Desktop::new(None);
        let id = desk.open(&project(&d, "alpha")).unwrap().root_id;
        desk.set_scope(
            id,
            vec![".".into(), "design-system".into()],
            vec!["airframe.yaml".into()],
        )
        .unwrap();
        assert!(desk.set_scope(id, vec![".git".into()], vec![]).is_err());
        let many: Vec<String> = (0..=MAX_SCOPE).map(|i| format!("f{i}")).collect();
        assert_eq!(
            desk.set_scope(id, vec![], many).unwrap_err().name,
            "InvalidArgument"
        );
    }

    /// Review focus: an outside edit in scope reaches the page within
    /// about a second; one out of scope, and the app's own write, do not.
    #[test]
    fn the_watcher_follows_the_scope_and_passes_over_the_apps_own_write() {
        let d = TestDir::new();
        let p = project(&d, "alpha");
        d.write("alpha/design-system/a.json", "{}");
        d.write("alpha/README.md", "x");
        let desk = Desktop::new(None);
        let id = desk.open(&p).unwrap().root_id;
        desk.set_scope(
            id,
            vec!["design-system".into()],
            vec!["airframe.yaml".into()],
        )
        .unwrap();
        let got = Arc::new(Mutex::new(Vec::new()));
        let g = got.clone();
        let sink: Sink = Arc::new(move |e| g.lock().unwrap().push(e));
        desk.watch(id, &sink).unwrap();
        // Wait for demonstrated delivery from this subscription before
        // draining startup events. Quiet alone cannot establish readiness.
        let marker = "design-system/watch-ready.json";
        d.write(&format!("alpha/{marker}"), "{}");
        let start = Instant::now();
        while !got
            .lock()
            .unwrap()
            .iter()
            .any(|event: &FilesChanged| event.paths.iter().any(|path| path == marker))
            && start.elapsed().as_secs() < 10
        {
            std::thread::sleep(Duration::from_millis(20));
        }
        assert!(
            got.lock()
                .unwrap()
                .iter()
                .any(|event| { event.paths.iter().any(|path| path == marker) }),
            "native watcher did not deliver the readiness marker"
        );
        // FSEvents can deliver the writes made just before the watch began:
        // drain those completed events before checking suppression.
        let start = Instant::now();
        let (mut seen, mut quiet) = (usize::MAX, Instant::now());
        while start.elapsed().as_secs() < 10 {
            let n = got.lock().unwrap().len();
            if n != seen {
                (seen, quiet) = (n, Instant::now());
            } else if quiet.elapsed().as_secs() >= 1 {
                break;
            }
            std::thread::sleep(Duration::from_millis(50));
        }
        got.lock().unwrap().clear();
        desk.put(
            id,
            &changes(&[("design-system/a.json", Some("{\"mine\":1}"))]),
        )
        .unwrap();
        d.write("alpha/README.md", "changed");
        std::thread::sleep(Duration::from_millis(900));
        {
            let mut events = got.lock().unwrap();
            assert!(
                events
                    .iter()
                    .all(|event| event.truncated && event.paths.is_empty()),
                "{events:?}"
            );
            events.clear();
        }
        let start = Instant::now();
        d.write("alpha/design-system/a.json", "{\"theirs\":1}");
        while got.lock().unwrap().is_empty() && start.elapsed().as_secs() < 10 {
            std::thread::sleep(Duration::from_millis(20));
        }
        assert!(
            start.elapsed() < Duration::from_millis(1500),
            "{:?}",
            start.elapsed()
        );
        assert_eq!(
            got.lock().unwrap().first(),
            Some(&FilesChanged {
                root_id: id,
                paths: vec!["design-system/a.json".into()],
                truncated: false
            })
        );
    }

    fn is_service_worker_asset(key: &str) -> bool {
        key.rsplit('/').next() == Some("sw.js") || key.contains("workbox")
    }

    #[test]
    fn hashed_asset_suffix_is_not_a_service_worker() {
        assert!(!is_service_worker_asset("/assets/desktop-B5rA5-sw.js"));
        for key in ["/sw.js", "/app/sw.js", "/workbox-abc123.js"] {
            assert!(is_service_worker_asset(key), "{key}");
        }
    }

    /// The smoke test: the context the app runs with embeds the PWA's
    /// desktop build, served under /app/ without the web's CSP meta tag,
    /// with its core, and nothing a release does not need (Review Focus 5).
    #[test]
    fn the_embedded_pwa_has_its_page_and_core_and_no_source_maps() {
        let context = context();
        let assets = context.assets();
        let page = assets
            .get(&AssetKey::from("/app/index.html"))
            .expect("the page");
        let page = String::from_utf8_lossy(&page);
        assert!(page.contains("<div id=\"app\">"), "{page}");
        assert!(!page.contains("Content-Security-Policy"), "{page}");
        for core in ["/app/core/airframe.wasm", "/app/core/wasm_exec.js"] {
            assert!(
                assets
                    .get(&AssetKey::from(core))
                    .is_some_and(|b| !b.is_empty()),
                "{core}"
            );
        }
        let keys: Vec<String> = assets.iter().map(|(k, _)| k.to_string()).collect();
        assert!(
            keys.iter()
                .any(|k| k.starts_with("/assets/") && k.ends_with(".js")),
            "{keys:?}"
        );
        for k in &keys {
            assert!(!k.ends_with(".map"), "a source map is embedded: {k}");
            assert!(
                !k.starts_with("/.vite/"),
                "a build manifest is embedded: {k}"
            );
            assert!(
                !is_service_worker_asset(k),
                "a service worker is embedded: {k}"
            );
        }
    }

    /// Review focus: git reads only a branch or tag the repository lists,
    /// and only a commit it resolved for this root, and writes nothing.
    #[test]
    fn git_reads_only_listed_refs_and_resolved_commits() {
        let d = TestDir::new();
        let git = |args: &[&str]| {
            let out = std::process::Command::new("git")
                .args(args)
                .current_dir(d.path())
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", d.path().join("no-gitconfig"))
                .env("GIT_AUTHOR_NAME", "t")
                .env("GIT_AUTHOR_EMAIL", "t@example.com")
                .env("GIT_COMMITTER_NAME", "t")
                .env("GIT_COMMITTER_EMAIL", "t@example.com")
                .output();
            out.is_ok_and(|o| o.status.success())
        };
        if !git(&["-c", "init.defaultBranch=main", "init", "-q"]) {
            return; // no git here
        }
        d.write("airframe.yaml", "version: 1\n");
        d.write("ds/a.tokens.json", "{}\n");
        assert!(
            git(&["add", "-A"])
                && git(&["-c", "commit.gpgsign=false", "commit", "-q", "-m", "one"])
        );
        let desk = Desktop::new(None);
        let id = desk.open(d.path()).unwrap().root_id;
        let refs = desk.git_refs(id).unwrap();
        assert_eq!(refs.branches[0].name, "refs/heads/main");
        assert_eq!(
            desk.git_list(id, "--output=x").unwrap_err().name,
            "RefError"
        );
        assert_eq!(desk.git_list(id, "HEAD:ds").unwrap_err().name, "RefError");
        let tree = desk.git_list(id, "refs/heads/main").unwrap();
        assert_eq!(
            tree.files
                .iter()
                .map(|f| f.path.as_str())
                .collect::<Vec<_>>(),
            ["airframe.yaml", "ds/a.tokens.json"]
        );
        let other = "0123456789abcdef0123456789abcdef01234567";
        assert_eq!(desk.git_read(id, other, &[]).unwrap_err().name, "RefError");
        let got = desk
            .git_read(id, &tree.commit, &["ds/a.tokens.json".into()])
            .unwrap();
        assert_eq!(got.files["ds/a.tokens.json"], "{}\n");
        assert!(desk.git_read(id, &tree.commit, &["../x".into()]).is_err());
        assert!(desk.git_read(9, &tree.commit, &[]).is_err());
    }

    /// Review fix: the window goes nowhere but the app's own page. A link,
    /// a redirect or a script taking it to the web, a file or another
    /// scheme is refused; the dev URL is allowed only when one is given (a
    /// debug build's).
    #[test]
    fn navigation_stays_on_the_apps_own_origin() {
        let url = |s: &str| tauri::Url::parse(s).unwrap();
        for ok in [
            "tauri://localhost/app/index.html",
            "tauri://localhost/app/#/tokens",
            "http://tauri.localhost/app/index.html",
            "https://tauri.localhost/app/",
        ] {
            assert!(navigation_allowed(&url(ok), None), "{ok}");
        }
        for bad in [
            "https://github.com/c65llc/airframe",
            "https://airframe.uijig.com/rules/contrast-below/",
            "http://localhost:1420/",
            "tauri://evil.example/",
            "http://tauri.localhost.evil.example/",
            "http://tauri.localhost:8080/",
            "file:///etc/hosts",
            "data:text/html,hi",
            "javascript:alert(1)",
            "ftp://tauri.localhost/",
        ] {
            assert!(!navigation_allowed(&url(bad), None), "{bad}");
        }
        let dev = url("http://localhost:1420/");
        assert!(navigation_allowed(
            &url("http://localhost:1420/app/"),
            Some(&dev)
        ));
        assert!(!navigation_allowed(
            &url("http://localhost:1421/app/"),
            Some(&dev)
        ));
    }

    #[test]
    fn pwa_paths_map_to_dist() {
        assert_eq!(
            pwa_key("/app/assets/index.js").as_deref(),
            Some("/assets/index.js")
        );
        assert_eq!(pwa_key("/app/index.html").as_deref(), Some("/index.html"));
        assert_eq!(
            pwa_key("/app/core/airframe.wasm").as_deref(),
            Some("/core/airframe.wasm")
        );
        assert_eq!(pwa_key("/index.html"), None);
        assert_eq!(pwa_key("/application.js"), None);
    }

    #[test]
    fn the_web_csp_meta_tag_is_taken_out() {
        let html = "<head>\n    <meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'self'; connect-src 'self'\" />\n    <meta charset=\"utf-8\" />\n</head>";
        assert_eq!(
            strip_csp_meta(html),
            "<head>\n    <meta charset=\"utf-8\" />\n</head>"
        );
        let none = "<head><meta charset=\"utf-8\" /></head>";
        assert_eq!(strip_csp_meta(none), none);
    }

    #[test]
    fn refusals_and_answers_serialize_as_the_page_reads_them() {
        let v = serde_json::to_value(Refusal::deletion_refused("a.json")).unwrap();
        assert_eq!(v["name"], "DeletionRefusedError");
        assert!(v["message"]
            .as_str()
            .unwrap()
            .contains("a.json was not deleted"));
        let o = serde_json::to_value(Opened {
            root_id: 3,
            name: "x".into(),
        })
        .unwrap();
        assert_eq!(o, serde_json::json!({"rootId": 3, "name": "x"}));
        let c = serde_json::to_value(FilesChanged {
            root_id: 1,
            paths: vec!["a".into()],
            truncated: false,
        })
        .unwrap();
        assert_eq!(
            c,
            serde_json::json!({"rootId": 1, "paths": ["a"], "truncated": false})
        );
    }
}
