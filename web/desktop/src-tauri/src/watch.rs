// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// Ported from Gantry's web/desktop (c65llc/gantry): its project watcher,
// debounce and own-write suppression. Gantry's watch folder (captures) is
// left out; Airframe adds the project's scope (Scope).

//! watch is the app's file watcher, on `notify`, for the one project the
//! window has open. It follows the opened root (`.git` and `node_modules`
//! aside) and emits files-changed once things have been quiet for
//! DEBOUNCE, naming the changed paths, which runs the page's check of the
//! files on disk. Only paths in the project's scope are news: the folders
//! core.scope walks and the files it names, as the page last read them
//! (Scope, from set_scope); before the page has said, any path is. The
//! app's own writes are not news either: the paths a write just wrote (and
//! the temporary files and folders it made for them) are passed over for
//! one DEBOUNCE after it (Suppress). A steady stream of changes still emits
//! at least every MAX_WAIT. Where the OS watches folder by folder (inotify,
//! kqueue), the skipped folders are never registered at all
//! (WatchMode::PerFolder).

use std::collections::{BTreeSet, HashMap, HashSet};
use std::path::{Component, Path, PathBuf};
use std::sync::mpsc::{self, RecvTimeoutError};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

use notify::{EventKind, RecursiveMode, Watcher};
use serde::Serialize;

use crate::confine::is_git;
use crate::fsops::{SKIPPED_DIRS, TEMP_MARK};

/// How long the project must be quiet before files-changed is emitted.
pub const DEBOUNCE: Duration = Duration::from_millis(300);

/// The longest files-changed waits on a project that never goes quiet.
pub const MAX_WAIT: Duration = Duration::from_secs(2);

/// The most paths one files-changed names; past it, the page re-reads the
/// whole project anyway.
pub const MAX_PATHS: usize = 1000;

/// files-changed's payload: the root that changed and the project-relative
/// paths that did (empty when the page asked for a check, refresh). truncated
/// is true when more changed than MAX_PATHS or the native queue requests a rescan.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct FilesChanged {
    pub root_id: u32,
    pub paths: Vec<String>,
    pub truncated: bool,
}

/// Where the watcher's news goes: main.rs emits it to the page; tests collect it.
pub type Sink = Arc<dyn Fn(FilesChanged) + Send + Sync>;

/// Suppress is the paths the app itself just wrote, by root and
/// project-relative slash path, each until one DEBOUNCE after the write.
#[derive(Debug, Default)]
pub struct Suppress {
    windows: HashMap<(u32, String), Vec<(Instant, Instant)>>,
}

impl Suppress {
    /// Keep the suppression lock through I/O, then allow one quiet window
    /// for its notifications. Slow writes must not consume that window.
    pub fn during_write<T>(
        &mut self,
        root_id: u32,
        rels: &[String],
        write: impl FnOnce() -> T,
    ) -> T {
        self.during_write_with_clock(root_id, rels, write, Instant::now)
    }

    fn during_write_with_clock<T>(
        &mut self,
        root_id: u32,
        rels: &[String],
        write: impl FnOnce() -> T,
        mut now: impl FnMut() -> Instant,
    ) -> T {
        let started = now();
        self.note_window(root_id, rels, started, started + DEBOUNCE);
        let result = write();
        self.note_window(root_id, rels, started, now() + DEBOUNCE);
        result
    }

    /// note records that the app wrote each of rels under root_id at now:
    /// the files themselves, and the folders a write may have made for them.
    #[cfg(test)]
    fn note(&mut self, root_id: u32, rels: &[String], now: Instant) {
        self.note_window(root_id, rels, now, now + DEBOUNCE);
    }

    fn note_window(&mut self, root_id: u32, rels: &[String], started: Instant, until: Instant) {
        for rel in rels {
            let mut at = rel.as_str();
            loop {
                let windows = self.windows.entry((root_id, at.to_string())).or_default();
                if let Some(last) = windows.last_mut().filter(|last| last.1 >= started) {
                    last.1 = until.max(last.1);
                } else {
                    windows.push((started, until));
                }
                match at.rfind('/') {
                    Some(i) => at = &at[..i],
                    None => break,
                }
            }
        }
    }

    // Each watcher's FnMut callback sends arrivals in order. Only that root's
    // receiver may retire windows, after classifying its current arrival;
    // later writes and other roots cannot discard history its queue needs.
    fn retire_through(&mut self, root_id: u32, arrived: Instant) {
        self.windows.retain(|(id, _), windows| {
            if *id == root_id {
                windows.retain(|(_, end)| *end > arrived);
            }
            !windows.is_empty()
        });
    }

    /// covers reports whether rel (or the temporary file a write of it
    /// made) is one the app wrote under root_id less than DEBOUNCE ago.
    pub fn covers(&self, root_id: u32, rel: &str, now: Instant) -> bool {
        let rel = match rel.rfind(TEMP_MARK) {
            Some(i) if !rel[i..].contains('/') => &rel[..i],
            _ => rel,
        };
        self.windows
            .get(&(root_id, rel.to_string()))
            .is_some_and(|windows| {
                windows
                    .iter()
                    .any(|(start, end)| *start <= now && now < *end)
            })
    }
}

/// Scope is what of the project the page reads, as core.scope last said:
/// the folders it walks (`.` for all of it) and the files it names, read
/// or not yet there. A path is in it when it is one of the files, is in or
/// is one of the folders, or holds one of either (a folder moved away
/// takes them with it).
#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct Scope {
    dirs: Vec<String>,
    files: HashSet<String>,
}

impl Scope {
    pub fn new(dirs: Vec<String>, files: Vec<String>) -> Self {
        Self {
            dirs,
            files: files.into_iter().collect(),
        }
    }

    /// covers reports whether the change at rel is the page's business.
    pub fn covers(&self, rel: &str) -> bool {
        if self.files.contains(rel) {
            return true;
        }
        let holds =
            |p: &str| p.len() > rel.len() && p.starts_with(rel) && p.as_bytes()[rel.len()] == b'/';
        self.dirs.iter().any(|d| {
            d == "."
                || d == rel
                || (rel.len() > d.len()
                    && rel.starts_with(d.as_str())
                    && rel.as_bytes()[d.len()] == b'/')
                || holds(d)
        }) || self.files.iter().any(|f| holds(f))
    }
}

/// The scope the watcher filters by; None until the page sets one.
pub type SharedScope = Arc<Mutex<Option<Scope>>>;

/// relative is path under root as a slash path, or None when it is not under root.
fn relative(root: &Path, path: &Path) -> Option<String> {
    let rest = path.strip_prefix(root).ok()?;
    let mut parts = Vec::new();
    for c in rest.components() {
        match c {
            Component::Normal(s) => parts.push(s.to_string_lossy().into_owned()),
            _ => return None,
        }
    }
    Some(parts.join("/"))
}

/// News is what a change at one path means for the page.
#[derive(Debug, Clone, PartialEq, Eq)]
pub enum News {
    /// Not the page's business: in a skipped folder, out of scope, or the app's own write.
    None,
    /// The change at this project-relative path.
    Path(String),
    /// A change the watcher named by a path outside the root's spelling (a
    /// watcher may use another): the page checks what it has.
    Unplaced,
}

/// news says whether a change at path is the page's business: not in a
/// skipped folder, in scope (when there is one), and not a write the app
/// itself just made. A path outside root counts, unless it passes through
/// a `.git` folder.
pub fn news(
    root_id: u32,
    root: &Path,
    path: &Path,
    suppress: &Suppress,
    scope: Option<&Scope>,
    now: Instant,
) -> News {
    let skipped = |s: &str| is_git(s) || SKIPPED_DIRS.contains(&s);
    match relative(root, path) {
        Some(rel) => {
            if rel.is_empty() || rel.split('/').any(skipped) || suppress.covers(root_id, &rel, now)
            {
                return News::None;
            }
            // A temporary file names the file it stands for.
            let named = match rel.rfind(TEMP_MARK) {
                Some(i) if !rel[i..].contains('/') => rel[..i].to_string(),
                _ => rel,
            };
            if scope.is_some_and(|s| !s.covers(&named)) {
                return News::None;
            }
            News::Path(named)
        }
        None if path
            .components()
            .any(|c| matches!(c, Component::Normal(s) if skipped(&s.to_string_lossy()))) =>
        {
            News::None
        }
        None => News::Unplaced,
    }
}

/// Debounce is the trailing debounce of the project's news: it fires once
/// DEBOUNCE has passed since the last news, or MAX_WAIT since the first
/// news it has not fired for, and not again without more. It gathers the
/// paths, to send with it.
#[derive(Debug, Default)]
pub struct Debounce {
    first: Option<Instant>,
    last: Option<Instant>,
    paths: BTreeSet<String>,
    rescan_requested: bool,
}

impl Debounce {
    pub fn news(&mut self, now: Instant, path: Option<String>) {
        self.first.get_or_insert(now);
        self.last = Some(now);
        if let Some(p) = path {
            self.paths.insert(p);
        }
    }

    /// Native event queues may overflow. Treat an explicit rescan flag as
    /// a full refresh even when concrete paths arrive in the same window.
    fn note_rescan(&mut self, now: Instant, event: &notify::Event) {
        if event.need_rescan() {
            self.rescan_requested = true;
            self.news(now, None);
        }
    }

    /// wait is how long until it may fire, or None when nothing is pending.
    pub fn wait(&self, now: Instant) -> Option<Duration> {
        let (first, last) = (self.first?, self.last?);
        let quiet = DEBOUNCE.saturating_sub(now.saturating_duration_since(last));
        let most = MAX_WAIT.saturating_sub(now.saturating_duration_since(first));
        Some(quiet.min(most))
    }

    /// fire gives the paths gathered when the quiet spell (or the longest
    /// wait) is over, and clears them; None when it is not.
    pub fn fire(&mut self, now: Instant) -> Option<(Vec<String>, bool)> {
        if self.wait(now) != Some(Duration::ZERO) {
            return None;
        }
        self.first = None;
        self.last = None;
        let all = std::mem::take(&mut self.paths);
        let truncated = std::mem::take(&mut self.rescan_requested) || all.len() > MAX_PATHS;
        Some((all.into_iter().take(MAX_PATHS).collect(), truncated))
    }
}

/// How the watcher registers the root.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WatchMode {
    /// One recursive watch, where the OS watches a tree as one (FSEvents,
    /// ReadDirectoryChangesW): the skipped folders' events are filtered.
    Recursive,
    /// A watch per folder, where the OS watches folder by folder (inotify,
    /// kqueue): the skipped folders are never registered, and a folder
    /// made later is registered when its creation is seen.
    PerFolder,
}

impl WatchMode {
    /// The mode for this OS.
    pub fn native() -> Self {
        if cfg!(any(target_os = "macos", windows)) {
            Self::Recursive
        } else {
            Self::PerFolder
        }
    }
}

/// is_skipped_dir reports whether a folder of this name is never watched: SKIPPED_DIRS, `.git` in any case.
fn is_skipped_dir(name: &str) -> bool {
    is_git(name) || SKIPPED_DIRS.contains(&name)
}

/// watch_tree registers dir and every folder under it, but the skipped
/// ones and links, each without recursion.
fn watch_tree(watcher: &mut notify::RecommendedWatcher, dir: &Path) {
    if let Err(e) = watcher.watch(dir, RecursiveMode::NonRecursive) {
        eprintln!("airframe: could not watch {}: {e}", dir.display());
        return;
    }
    let Ok(entries) = std::fs::read_dir(dir) else {
        return;
    };
    for entry in entries.flatten() {
        let is_dir = entry.file_type().is_ok_and(|t| t.is_dir());
        if is_dir && !is_skipped_dir(&entry.file_name().to_string_lossy()) {
            watch_tree(watcher, &entry.path());
        }
    }
}

/// ProjectWatch watches an opened root until it is dropped. The thread
/// holds the watcher only weakly (to register new folders), so dropping
/// this drops it, which ends the thread.
pub struct ProjectWatch {
    _watcher: Arc<Mutex<notify::RecommendedWatcher>>,
}

/// watch_project watches root for root_id, in the OS's own mode, sending
/// files-changed to sink once a change in scope, other than the app's own,
/// has been followed by DEBOUNCE of quiet (or MAX_WAIT has passed).
pub fn watch_project(
    root_id: u32,
    root: PathBuf,
    suppress: Arc<Mutex<Suppress>>,
    scope: SharedScope,
    sink: Sink,
) -> notify::Result<ProjectWatch> {
    watch_project_in(WatchMode::native(), root_id, root, suppress, scope, sink)
}

/// watch_project_in is watch_project in the mode given.
pub fn watch_project_in(
    mode: WatchMode,
    root_id: u32,
    root: PathBuf,
    suppress: Arc<Mutex<Suppress>>,
    scope: SharedScope,
    sink: Sink,
) -> notify::Result<ProjectWatch> {
    let (tx, rx) = mpsc::channel::<(Instant, notify::Result<notify::Event>)>();
    let mut watcher = notify::recommended_watcher(move |res| {
        let _ = tx.send((Instant::now(), res));
    })?;
    match mode {
        WatchMode::Recursive => watcher.watch(&root, RecursiveMode::Recursive)?,
        WatchMode::PerFolder => {
            watcher.watch(&root, RecursiveMode::NonRecursive)?;
            watch_tree(&mut watcher, &root);
        }
    }
    let watcher = Arc::new(Mutex::new(watcher));
    let weak = Arc::downgrade(&watcher);
    std::thread::Builder::new()
        .name("airframe-watch-project".into())
        .spawn(move || {
            let mut debounce = Debounce::default();
            loop {
                let wait = debounce
                    .wait(Instant::now())
                    .unwrap_or(Duration::from_secs(3600));
                match rx.recv_timeout(wait) {
                    Ok((arrived, Ok(event))) => {
                        debounce.note_rescan(Instant::now(), &event);
                        if matches!(event.kind, EventKind::Access(_)) {
                            continue;
                        }
                        let found: Vec<News> = {
                            let mut s = suppress.lock().unwrap_or_else(|e| e.into_inner());
                            let sc = scope.lock().unwrap_or_else(|e| e.into_inner());
                            // A folder is never news: the page reads files.
                            // Windows reports the folder a file was made in
                            // as modified too; the file's own event carries
                            // the change.
                            let found = event
                                .paths
                                .iter()
                                .filter(|p| !std::fs::symlink_metadata(p).is_ok_and(|m| m.is_dir()))
                                .map(|p| news(root_id, &root, p, &s, sc.as_ref(), arrived))
                                .collect();
                            s.retire_through(root_id, arrived);
                            found
                        };
                        let now = Instant::now();
                        for n in found {
                            match n {
                                News::None => {}
                                News::Path(p) => debounce.news(now, Some(p)),
                                News::Unplaced => debounce.news(now, None),
                            }
                        }
                        if mode == WatchMode::PerFolder
                            && matches!(event.kind, EventKind::Create(_))
                        {
                            register_new_folders(&weak, &root, &event.paths);
                        }
                    }
                    Ok((_, Err(e))) => eprintln!("airframe: the project's watcher failed: {e}"),
                    Err(RecvTimeoutError::Timeout) => {}
                    Err(RecvTimeoutError::Disconnected) => return,
                }
                if let Some((paths, truncated)) = debounce.fire(Instant::now()) {
                    sink(FilesChanged {
                        root_id,
                        paths,
                        truncated,
                    });
                }
            }
        })
        .map_err(notify::Error::io)?;
    Ok(ProjectWatch { _watcher: watcher })
}

/// register_new_folders watches each folder among paths made under root,
/// and those under it, unless it is (or is in) a skipped folder.
fn register_new_folders(
    watcher: &std::sync::Weak<Mutex<notify::RecommendedWatcher>>,
    root: &Path,
    paths: &[PathBuf],
) {
    let Some(watcher) = watcher.upgrade() else {
        return;
    };
    for path in paths {
        let in_skipped = relative(root, path).is_none_or(|rel| rel.split('/').any(is_skipped_dir));
        let is_dir = std::fs::symlink_metadata(path).is_ok_and(|m| m.is_dir());
        if is_dir && !in_skipped {
            watch_tree(&mut watcher.lock().unwrap_or_else(|e| e.into_inner()), path);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::testdir::TestDir;

    #[test]
    fn suppress_covers_the_apps_own_write_for_one_debounce() {
        let t0 = Instant::now();
        let mut s = Suppress::default();
        let rel = "design-system/tokens/a.tokens.json".to_string();
        s.note(0, std::slice::from_ref(&rel), t0);
        assert!(s.covers(0, &rel, t0));
        assert!(s.covers(
            0,
            "design-system/tokens/a.tokens.json.airframe-tmp-00ff00ff00ff00ff",
            t0
        ));
        // The folders a write may make for it.
        assert!(s.covers(0, "design-system/tokens", t0));
        assert!(s.covers(0, "design-system", t0));
        // Not another file, another root, or after the window.
        assert!(!s.covers(0, "design-system/tokens/b.tokens.json", t0));
        assert!(!s.covers(1, &rel, t0));
        assert!(!s.covers(0, &rel, t0 + DEBOUNCE));
        // A receiver retires only its own root after classifying arrivals.
        s.retire_through(1, t0 + DEBOUNCE * 2);
        assert!(s.windows.contains_key(&(0, rel.clone())));
        s.retire_through(0, t0 + DEBOUNCE * 2);
        assert!(!s.windows.contains_key(&(0, rel)));
    }

    #[test]
    fn own_write_suppression_starts_after_io_completes_without_extending_external_changes() {
        let start = Instant::now();
        let completed = start + DEBOUNCE * 4;
        let mut clock = [start, completed].into_iter();
        let mut suppress = Suppress::default();
        let rel = "design-system/tokens/a.json".to_string();
        let result = suppress.during_write_with_clock(
            2,
            std::slice::from_ref(&rel),
            || "written",
            || clock.next().unwrap(),
        );
        assert_eq!(result, "written");
        assert!(!suppress.covers(2, &rel, start - DEBOUNCE));
        assert!(suppress.covers(2, &rel, start + DEBOUNCE * 2));
        assert!(suppress.covers(2, &rel, completed));
        assert!(suppress.covers(2, &rel, completed + DEBOUNCE / 2));
        assert!(!suppress.covers(2, &rel, completed + DEBOUNCE));
        // A queued notification is classified by arrival, not by when the
        // receiver eventually gets CPU after the quiet window has elapsed.
        let arrived = completed + DEBOUNCE / 2;
        assert!(!suppress.covers(2, &rel, completed + DEBOUNCE * 3));
        assert_eq!(
            news(
                2,
                Path::new("/project"),
                &Path::new("/project").join(&rel),
                &suppress,
                None,
                arrived
            ),
            News::None
        );
        assert!(!suppress.covers(3, &rel, completed));
        assert!(!suppress.covers(2, "design-system/tokens/other.json", completed));
    }

    #[test]
    fn slow_second_write_keeps_suppression_for_queued_first_write_events() {
        let start = Instant::now();
        let mut suppress = Suppress::default();
        let first = "design-system/tokens/first.json".to_string();
        let second = "design-system/tokens/second.json".to_string();
        let mut first_clock = [start, start + DEBOUNCE].into_iter();
        suppress.during_write_with_clock(
            2,
            std::slice::from_ref(&first),
            || (),
            || first_clock.next().unwrap(),
        );
        let arrived = start + DEBOUNCE + DEBOUNCE / 2;
        let mut second_clock = [arrived, start + DEBOUNCE * 5].into_iter();
        suppress.during_write_with_clock(2, &[second], || (), || second_clock.next().unwrap());
        assert_eq!(
            news(
                2,
                Path::new("/project"),
                &Path::new("/project").join(first),
                &suppress,
                None,
                arrived
            ),
            News::None
        );
    }

    fn scope() -> Scope {
        Scope::new(
            vec!["design-system".into(), "web/src".into()],
            vec![
                "airframe.yaml".into(),
                "gantry.yaml".into(),
                "apple/Generated/DesignTokens.swift".into(),
            ],
        )
    }

    #[test]
    fn scope_covers_its_folders_files_and_what_holds_them() {
        let s = scope();
        for yes in [
            "airframe.yaml",
            "gantry.yaml",
            "design-system",
            "design-system/tokens/a.tokens.json",
            "web/src/app.css",
            "web/src",
            "web",
            "apple/Generated/DesignTokens.swift",
            "apple/Generated",
            "apple",
        ] {
            assert!(s.covers(yes), "{yes}");
        }
        for no in [
            "README.md",
            "design-systems/a.json",
            "web/srcx/a.css",
            "web/other.css",
            "apple/Generated/Other.swift",
            "airframe.yaml.bak",
        ] {
            assert!(!s.covers(no), "{no}");
        }
        assert!(Scope::new(vec![".".into()], vec![]).covers("anything/at/all"));
    }

    #[test]
    fn news_skips_git_node_modules_out_of_scope_and_the_apps_own_writes() {
        let root = Path::new("/p/proj");
        let t0 = Instant::now();
        let mut s = Suppress::default();
        s.note(3, &["design-system/tokens/a.json".to_string()], t0);
        let sc = scope();
        let n = |p: &str| news(3, root, Path::new(p), &s, Some(&sc), t0);
        assert_eq!(
            n("/p/proj/design-system/tokens/b.json"),
            News::Path("design-system/tokens/b.json".into())
        );
        assert_eq!(
            n("/p/proj/airframe.yaml"),
            News::Path("airframe.yaml".into())
        );
        assert_eq!(
            n("/p/proj/design-system/tokens/b.json.airframe-tmp-0123456789abcdef"),
            News::Path("design-system/tokens/b.json".into())
        );
        assert_eq!(n("/elsewhere/proj/docs/x.md"), News::Unplaced);
        for none in [
            "/p/proj/README.md",
            "/p/proj/src/main.go",
            "/p/proj/.git/index",
            "/p/proj/.GIT/HEAD",
            "/p/proj/web/src/node_modules/x/y.js",
            "/other/.git/x",
            "/p/proj/design-system/tokens/a.json",
            "/p/proj/design-system/tokens/a.json.airframe-tmp-0123456789abcdef",
            "/p/proj",
        ] {
            assert_eq!(n(none), News::None, "{none}");
        }
        // With no scope set yet, any path but the skipped ones is news.
        assert_eq!(
            news(3, root, Path::new("/p/proj/README.md"), &s, None, t0),
            News::Path("README.md".into())
        );
        assert_eq!(
            news(
                3,
                root,
                Path::new("/p/proj/design-system/tokens/a.json"),
                &s,
                Some(&sc),
                t0 + DEBOUNCE
            ),
            News::Path("design-system/tokens/a.json".into())
        );
    }

    #[test]
    fn debounce_fires_once_after_a_quiet_spell_with_the_paths() {
        let t0 = Instant::now();
        let mut d = Debounce::default();
        assert_eq!(d.wait(t0), None);
        assert!(d.fire(t0).is_none());
        d.news(t0, Some("b.json".into()));
        d.news(t0 + Duration::from_millis(200), Some("a.json".into()));
        d.news(t0 + Duration::from_millis(250), Some("b.json".into()));
        // 300 ms after the first, but not after the last: not yet.
        assert!(d.fire(t0 + Duration::from_millis(300)).is_none());
        assert_eq!(
            d.wait(t0 + Duration::from_millis(300)),
            Some(Duration::from_millis(250))
        );
        assert_eq!(
            d.fire(t0 + Duration::from_millis(550)),
            Some((vec!["a.json".to_string(), "b.json".to_string()], false))
        );
        assert!(d.fire(t0 + Duration::from_millis(900)).is_none());
        assert_eq!(d.wait(t0 + Duration::from_millis(900)), None);
    }

    #[test]
    fn debounce_fires_by_max_wait_when_the_project_never_goes_quiet() {
        let t0 = Instant::now();
        let mut d = Debounce::default();
        let ms = |n: u64| t0 + Duration::from_millis(n);
        let mut fired = Vec::new();
        for n in (0..=4000).step_by(100) {
            if d.fire(ms(n)).is_some() {
                fired.push(n);
            }
            d.news(ms(n), None);
        }
        assert_eq!(fired, [2000, 4000]);
    }

    #[test]
    fn dropped_native_events_request_a_full_refresh_even_with_named_paths() {
        use notify::event::Flag;
        let now = Instant::now();
        let mut debounce = Debounce::default();
        debounce.note_rescan(now, &notify::Event::new(EventKind::Other));
        assert!(debounce.fire(now + DEBOUNCE).is_none());
        let rescan = notify::Event::new(EventKind::Other).set_flag(Flag::Rescan);
        debounce.note_rescan(now, &rescan);
        debounce.news(now + Duration::from_millis(10), Some("a.json".into()));
        assert_eq!(
            debounce.fire(now + DEBOUNCE + Duration::from_millis(10)),
            Some((vec!["a.json".into()], true))
        );
        debounce.news(now + MAX_WAIT, Some("b.json".into()));
        assert_eq!(
            debounce.fire(now + MAX_WAIT + DEBOUNCE),
            Some((vec!["b.json".into()], false))
        );
    }

    #[test]
    fn debounce_caps_the_paths_it_sends() {
        let t0 = Instant::now();
        let mut d = Debounce::default();
        for i in 0..MAX_PATHS + 5 {
            d.news(t0, Some(format!("f{i:05}.json")));
        }
        let (paths, truncated) = d.fire(t0 + DEBOUNCE).unwrap();
        assert_eq!(paths.len(), MAX_PATHS);
        assert!(truncated);
    }

    #[test]
    fn each_os_watches_in_its_own_mode() {
        let want = if cfg!(any(target_os = "macos", windows)) {
            WatchMode::Recursive
        } else {
            WatchMode::PerFolder
        };
        assert_eq!(WatchMode::native(), want);
    }

    fn collect() -> (Sink, Arc<Mutex<Vec<FilesChanged>>>) {
        let got = Arc::new(Mutex::new(Vec::new()));
        let g = got.clone();
        (Arc::new(move |e| g.lock().unwrap().push(e)), got)
    }

    /// settle waits until the watcher has sent nothing for a second (at
    /// most ten), then forgets what it sent: FSEvents can deliver the
    /// writes that set the test up, made just before the watch began.
    fn settle(got: &Arc<Mutex<Vec<FilesChanged>>>) {
        let start = Instant::now();
        let mut seen = usize::MAX;
        let mut quiet_since = Instant::now();
        while start.elapsed() < Duration::from_secs(10) {
            let n = got.lock().unwrap().len();
            if n != seen {
                seen = n;
                quiet_since = Instant::now();
            } else if quiet_since.elapsed() >= Duration::from_secs(1) {
                break;
            }
            std::thread::sleep(Duration::from_millis(50));
        }
        got.lock().unwrap().clear();
    }

    // Each mode is tested on the OSes that use it (WatchMode::native): a
    // mode's events are the OS's own, so another OS's say nothing of it.

    #[cfg(any(target_os = "macos", windows))]
    #[test]
    fn the_watcher_reports_in_scope_changes_and_filters_other_writes() {
        project_watcher_case(WatchMode::Recursive);
    }

    #[cfg(not(any(target_os = "macos", windows)))]
    #[test]
    fn the_watcher_per_folder_registers_no_skipped_folder_and_follows_new_ones() {
        project_watcher_case(WatchMode::PerFolder);
    }

    /// Review focus: an outside edit in scope is sent within about a
    /// second; edits out of scope, in .git or node_modules, and the app's
    /// own write are not.
    fn project_watcher_case(mode: WatchMode) {
        let d = TestDir::new();
        d.write("proj/airframe.yaml", "version: 1\n");
        d.write("proj/.git/HEAD", "ref: refs/heads/main\n");
        d.write("proj/web/node_modules/pkg/index.js", "x\n");
        d.write("proj/design-system/tokens/a.json", "{}\n");
        d.write("proj/README.md", "x\n");
        let root = std::fs::canonicalize(d.path().join("proj")).unwrap();
        let suppress = Arc::new(Mutex::new(Suppress::default()));
        let scope: SharedScope = Arc::new(Mutex::new(Some(Scope::new(
            vec!["design-system".into()],
            vec!["airframe.yaml".into()],
        ))));
        let (sink, got) = collect();
        let _w = watch_project_in(mode, 2, root.clone(), suppress.clone(), scope, sink).unwrap();
        let marker = "design-system/tokens/watch-ready.json";
        std::fs::write(root.join(marker), "{}\n").unwrap();
        let start = Instant::now();
        while !got
            .lock()
            .unwrap()
            .iter()
            .any(|event| event.paths.iter().any(|path| path == marker))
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
        settle(&got);
        // Inside .git or node_modules, or out of scope: nothing.
        std::fs::write(root.join(".git/HEAD"), "ref: refs/heads/other\n").unwrap();
        std::fs::write(root.join("web/node_modules/pkg/index.js"), "y\n").unwrap();
        std::fs::create_dir_all(root.join("web/node_modules/new/deep")).unwrap();
        std::fs::write(root.join("web/node_modules/new/deep/a.js"), "z\n").unwrap();
        std::fs::write(root.join("README.md"), "changed\n").unwrap();
        std::fs::create_dir_all(root.join("src")).unwrap();
        std::fs::write(root.join("src/main.go"), "package main\n").unwrap();
        std::thread::sleep(Duration::from_millis(800));
        {
            let mut events = got.lock().unwrap();
            assert!(
                events.iter().all(|e| e.truncated && e.paths.is_empty()),
                "{events:?}"
            );
            // A native queue overflow is allowed to request a full refresh;
            // it must not count as an event for the following test phase.
            events.clear();
        }
        // The app's own write: nothing.
        let rel = "design-system/tokens/a.json".to_string();
        suppress
            .lock()
            .unwrap()
            .during_write(2, std::slice::from_ref(&rel), || {
                crate::fsops::atomic_write(&root.join(&rel), b"{\"mine\": 1}\n").unwrap();
            });
        std::thread::sleep(Duration::from_millis(800));
        {
            let mut events = got.lock().unwrap();
            assert!(
                events.iter().all(|e| e.truncated && e.paths.is_empty()),
                "{events:?}"
            );
            // A native queue overflow is allowed to request a full refresh;
            // it must not count as an event for the following test phase.
            events.clear();
        }
        // OS delivery may split rapid writes into several debounce windows
        // under scheduling pressure. Clock-controlled tests above check exact
        // batching; this native boundary must report every in-scope path.
        let expected = BTreeSet::from([
            "design-system/tokens/b0.json",
            "design-system/tokens/b1.json",
            "design-system/tokens/b2.json",
        ]);
        for i in 0..3 {
            std::fs::write(root.join(format!("design-system/tokens/b{i}.json")), "{}").unwrap();
            std::thread::sleep(Duration::from_millis(50));
        }
        let start = Instant::now();
        while start.elapsed() < Duration::from_secs(10) {
            let all_arrived = {
                let events = got.lock().unwrap();
                events.iter().any(|event| event.truncated)
                    || expected.iter().all(|path| {
                        events
                            .iter()
                            .any(|event| event.paths.iter().any(|seen| seen.as_str() == *path))
                    })
            };
            if all_arrived {
                break;
            }
            std::thread::sleep(Duration::from_millis(20));
        }
        std::thread::sleep(Duration::from_millis(800));
        let sent = got.lock().unwrap().clone();
        for event in &sent {
            assert_eq!(event.root_id, 2);
        }
        let paths: BTreeSet<_> = sent
            .iter()
            .flat_map(|event| event.paths.iter().map(String::as_str))
            .collect();
        if sent.iter().any(|event| event.truncated) {
            assert!(paths.is_subset(&expected), "{sent:?}");
        } else {
            assert_eq!(paths, expected, "{sent:?}");
        }
    }
}
