// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//! git reads the opened project as it was at a branch or tag, for the Diff
//! view's "Compare git refs", with the read-only plumbing and the safety
//! rules of Airframe's internal/gitfs: nothing is checked out, and no git
//! command that writes is run. The refs are listed with `for-each-ref`, a
//! ref is resolved with `rev-parse --verify --end-of-options <ref>^{commit}`,
//! the tree is listed with `ls-tree -r -z -l`, and blobs are read with
//! `cat-file --batch` (which applies no filter or textconv).
//!
//! Every git command runs with an argument list (never a shell), with
//! GIT_TERMINAL_PROMPT=0, GIT_PAGER=cat, --no-pager, core.fsmonitor off,
//! optional locks off, lazy fetching off, every transport refused
//! (GIT_ALLOW_PROTOCOL=none, which also stops a lazy fetch on a git too
//! old for GIT_NO_LAZY_FETCH), replace objects off and literal pathspecs, and with the variables that would point git at another
//! repository, at another config file or inject config removed (gitfs's
//! scrubbed list), so the repository is always the one holding the opened
//! root. A ref is refused unless it is one for-each-ref listed (a branch or
//! a tag), so a ref that starts with `-`, names a tree or a path
//! (`HEAD:x`), or names nothing never reaches git; and a commit is read only
//! when this repository resolved it for the page (Repo::resolve).

use std::collections::{BTreeMap, HashSet};
use std::ffi::OsString;
use std::io::{BufRead, BufReader, Read, Write};
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};

use serde::Serialize;

use crate::confine::check_rel;
use crate::Refusal;

/// The variables gitfs removes from git's environment, with every
/// GIT_CONFIG_KEY_<n> and GIT_CONFIG_VALUE_<n>.
const SCRUBBED: [&str; 13] = [
    "GIT_DIR",
    "GIT_WORK_TREE",
    "GIT_INDEX_FILE",
    "GIT_COMMON_DIR",
    "GIT_OBJECT_DIRECTORY",
    "GIT_ALTERNATE_OBJECT_DIRECTORIES",
    "GIT_NAMESPACE",
    "GIT_PREFIX",
    "GIT_CONFIG_PARAMETERS",
    "GIT_CONFIG_COUNT",
    "GIT_CONFIG_GLOBAL",
    "GIT_CONFIG_SYSTEM",
    "GIT_CONFIG",
];

/// The variables every git command runs with, as gitfs sets them.
/// GIT_ALLOW_PROTOCOL=none refuses every transport, so a lazy fetch from
/// a partial clone's promisor remote can never run, not even through a
/// repository's own core.sshCommand on a git before 2.44, which ignores
/// GIT_NO_LAZY_FETCH (a repository's protocol.<name>.allow would override
/// `-c protocol.allow=never`; the variable it cannot).
const FIXED: [(&str, &str); 8] = [
    ("GIT_TERMINAL_PROMPT", "0"),
    ("GIT_PAGER", "cat"),
    ("PAGER", "cat"),
    ("GIT_OPTIONAL_LOCKS", "0"),
    ("GIT_NO_LAZY_FETCH", "1"),
    ("GIT_LITERAL_PATHSPECS", "1"),
    ("GIT_NO_REPLACE_OBJECTS", "1"),
    ("GIT_ALLOW_PROTOCOL", "none"),
];

/// The largest blob read: fsops' MAX_FILE_BYTES.
pub const MAX_BLOB_BYTES: u64 = crate::fsops::MAX_FILE_BYTES;

/// The most refs listed, and the most paths one read takes.
pub const MAX_REFS: usize = 10_000;
pub const MAX_READ: usize = 100_000;

/// is_scrubbed reports whether an environment variable is one git never sees.
fn is_scrubbed(name: &str) -> bool {
    SCRUBBED.contains(&name)
        || name.starts_with("GIT_CONFIG_KEY_")
        || name.starts_with("GIT_CONFIG_VALUE_")
}

/// env is the environment every git command runs in: the app's own, less
/// the scrubbed variables, plus the fixed ones.
pub fn env(from: impl Iterator<Item = (OsString, OsString)>) -> Vec<(OsString, OsString)> {
    let mut out: Vec<(OsString, OsString)> = from
        .filter(|(k, _)| !is_scrubbed(&k.to_string_lossy()))
        .filter(|(k, _)| !FIXED.iter().any(|(f, _)| k.to_string_lossy() == *f))
        .collect();
    out.extend(
        FIXED
            .iter()
            .map(|(k, v)| (OsString::from(k), OsString::from(v))),
    );
    out
}

/// find_git is the git binary on PATH, or None.
fn find_git() -> Option<PathBuf> {
    let names: &[&str] = if cfg!(windows) {
        &["git.exe", "git.cmd"]
    } else {
        &["git"]
    };
    std::env::split_paths(&std::env::var_os("PATH")?)
        .filter(|dir| dir.is_absolute())
        .flat_map(|dir| names.iter().map(move |n| dir.join(n)))
        .find(|p| p.is_file())
}

/// A branch or tag, as for-each-ref lists it: its full name, the one the
/// page sends back, and its short name, the one shown.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Ref {
    pub name: String,
    pub short: String,
}

/// The repository's branches and tags, and the branch checked out (none
/// on a detached HEAD).
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Refs {
    pub branches: Vec<Ref>,
    pub tags: Vec<Ref>,
    pub current: Option<String>,
}

/// One file of a commit's tree, under the project: its project-relative
/// path and size in bytes (0 for a blob a partial clone does not have,
/// which git_read then refuses with PartialCloneError).
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct TreeFile {
    pub path: String,
    pub size: u64,
}

/// A commit's tree under the project: the commit a ref resolved to, and its files.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Tree {
    pub commit: String,
    pub files: Vec<TreeFile>,
}

/// Repo is the git repository holding an opened root.
#[derive(Debug, Clone)]
pub struct Repo {
    /// The root's slash path inside the repository, with a trailing slash; "" at its root.
    prefix: String,
    /// The root, where git runs.
    dir: PathBuf,
    bin: PathBuf,
    /// Whether rev-parse understands --end-of-options (git 2.30).
    end_of_options: bool,
    /// Fixed variables left out, so a test can run git as one too old to
    /// know them (GIT_NO_LAZY_FETCH came in git 2.44); empty but in tests.
    unset: &'static [&'static str],
}

fn no_git() -> Refusal {
    Refusal::new(
        "NoGitError",
        "git is not installed (no git on PATH), so the desktop app cannot read other refs.".into(),
    )
}

fn not_repo() -> Refusal {
    Refusal::new(
        "NotRepositoryError",
        "This project is not inside a git work tree, so it has no refs to compare.".into(),
    )
}

fn bad_ref(r: &str, why: &str) -> Refusal {
    Refusal::new(
        "RefError",
        format!(
            "ref {}: {why}",
            serde_json::to_string(r).unwrap_or_default()
        ),
    )
}

/// is_sha reports whether s is a full SHA-1 or SHA-256 object name.
pub fn is_sha(s: &str) -> bool {
    (s.len() == 40 || s.len() == 64) && s.bytes().all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f'))
}

/// plain is path as git takes it on -C: a Windows verbatim path (`\\?\C:\x`,
/// as canonicalize gives it) without its verbatim prefix, which not every
/// git understands; any other path as it is.
fn plain(path: &Path) -> PathBuf {
    let s = path.to_string_lossy();
    if let Some(rest) = s.strip_prefix(r"\\?\UNC\") {
        return PathBuf::from(format!(r"\\{rest}"));
    }
    match s.strip_prefix(r"\\?\") {
        Some(rest) if rest.as_bytes().get(1) == Some(&b':') => PathBuf::from(rest),
        _ => path.to_path_buf(),
    }
}

impl Repo {
    /// command is git with the fixed leading options and the scrubbed
    /// environment, running in the root, its stdin closed.
    fn command(&self, args: &[&str]) -> Command {
        let mut cmd = Command::new(&self.bin);
        cmd.args(["--no-pager", "-c", "core.fsmonitor=false", "-C"])
            .arg(&self.dir)
            .args(args)
            .env_clear()
            .envs(
                env(std::env::vars_os())
                    .into_iter()
                    .filter(|(k, _)| !self.unset.iter().any(|u| k == u)),
            )
            .stdin(Stdio::null())
            .stdout(Stdio::piped())
            .stderr(Stdio::piped());
        cmd
    }

    /// run runs git and gives its stdout, or None when it failed.
    fn run(&self, args: &[&str]) -> Option<Vec<u8>> {
        let out = self.command(args).output().ok()?;
        out.status.success().then_some(out.stdout)
    }

    /// open finds the git work tree holding root (canonical): a refusal
    /// when git is not installed or root is not in a work tree.
    pub fn open(root: &Path) -> Result<Repo, Refusal> {
        Self::open_with(root, find_git().ok_or_else(no_git)?)
    }

    fn open_with(root: &Path, bin: PathBuf) -> Result<Repo, Refusal> {
        let mut r = Repo {
            prefix: String::new(),
            dir: plain(root),
            bin,
            end_of_options: false,
            unset: &[],
        };
        let inside = r
            .run(&["rev-parse", "--is-inside-work-tree"])
            .ok_or_else(not_repo)?;
        if String::from_utf8_lossy(&inside).trim() != "true" {
            return Err(not_repo());
        }
        let prefix = r
            .run(&["rev-parse", "--show-prefix"])
            .ok_or_else(not_repo)?;
        r.prefix = String::from_utf8_lossy(&prefix)
            .trim_end_matches(['\r', '\n'])
            .to_string();
        if let Some(v) = r.run(&["version"]) {
            r.end_of_options = at_least(&String::from_utf8_lossy(&v), 2, 30);
        }
        Ok(r)
    }

    /// refs lists the branches and tags, by name, and the branch checked out.
    pub fn refs(&self) -> Result<Refs, Refusal> {
        let out = self
            .run(&[
                "for-each-ref",
                "--format=%(refname)",
                "refs/heads",
                "refs/tags",
            ])
            .ok_or_else(not_repo)?;
        let (mut branches, mut tags) = (Vec::new(), Vec::new());
        for line in String::from_utf8_lossy(&out).lines().take(MAX_REFS) {
            if let Some(short) = line.strip_prefix("refs/heads/") {
                branches.push(Ref {
                    name: line.into(),
                    short: short.into(),
                });
            } else if let Some(short) = line.strip_prefix("refs/tags/") {
                tags.push(Ref {
                    name: line.into(),
                    short: short.into(),
                });
            }
        }
        let current = self
            .run(&["symbolic-ref", "--quiet", "HEAD"])
            .map(|o| String::from_utf8_lossy(&o).trim().to_string())
            .filter(|n| n.starts_with("refs/heads/"));
        Ok(Refs {
            branches,
            tags,
            current,
        })
    }

    /// resolve turns name, a branch or tag refs listed, into the SHA of the
    /// commit it names. A name that is empty, starts with "-" or holds a
    /// NUL is refused before git sees it, as gitfs refuses one; so is any
    /// name refs does not list (a tree-ish such as `HEAD:x`, a revision
    /// expression, a ref that does not exist). The rest goes to `rev-parse
    /// --verify --quiet --end-of-options <name>^{commit}`.
    pub fn resolve(&self, name: &str) -> Result<String, Refusal> {
        if name.is_empty() {
            return Err(bad_ref(name, "is empty"));
        }
        if name.starts_with('-') {
            return Err(bad_ref(
                name,
                "starts with \"-\"; refusing to pass it to git",
            ));
        }
        if name.contains('\0') {
            return Err(bad_ref(name, "contains a NUL byte"));
        }
        let refs = self.refs()?;
        if !refs
            .branches
            .iter()
            .chain(&refs.tags)
            .any(|r| r.name == name)
        {
            return Err(bad_ref(
                name,
                "is not one of this repository's branches or tags",
            ));
        }
        let spec = format!("{name}^{{commit}}");
        let mut args = vec!["rev-parse", "--verify", "--quiet"];
        if self.end_of_options {
            args.push("--end-of-options");
        }
        args.push(&spec);
        let out = self
            .run(&args)
            .ok_or_else(|| bad_ref(name, "names no commit in this repository"))?;
        let sha = String::from_utf8_lossy(&out).trim().to_string();
        if !is_sha(&sha) {
            return Err(bad_ref(name, "names no commit in this repository"));
        }
        Ok(sha)
    }

    /// tree lists commit's files under the project, paths relative to the
    /// root, regular files only (a link or submodule is left out), each a
    /// clean project-relative path, with its blob and size. The size is None
    /// for a blob this clone does not have (a partial clone's, which
    /// `ls-tree -l` reports as BAD with lazy fetching off): Airframe never
    /// fetches, so such a file is listed and refused only if it is read.
    pub fn tree(&self, commit: &str) -> Result<BTreeMap<String, (String, Option<u64>)>, Refusal> {
        if !is_sha(commit) {
            return Err(bad_ref(commit, "is not a commit SHA"));
        }
        let prefix = self.prefix.trim_end_matches('/').to_string();
        let mut args = vec!["ls-tree", "-r", "-z", "-l", "--full-tree", commit];
        if !prefix.is_empty() {
            args.extend(["--", prefix.as_str()]);
        }
        let out = self
            .run(&args)
            .ok_or_else(|| Refusal::new("GitError", format!("git could not list {commit}")))?;
        let mut files = BTreeMap::new();
        for rec in out.split(|b| *b == 0).filter(|r| !r.is_empty()) {
            let rec = String::from_utf8_lossy(rec);
            // <mode> SP <type> SP <object> SP+ <size> TAB <path>
            let Some((meta, name)) = rec.split_once('\t') else {
                return Err(Refusal::new(
                    "GitError",
                    format!("an unexpected ls-tree line {rec:?}"),
                ));
            };
            let fields: Vec<&str> = meta.split_whitespace().collect();
            let [mode, typ, oid, size] = fields[..] else {
                return Err(Refusal::new(
                    "GitError",
                    format!("an unexpected ls-tree line {rec:?}"),
                ));
            };
            if typ != "blob" || (mode != "100644" && mode != "100755") || !is_sha(oid) {
                continue;
            }
            let Some(rel) = name.strip_prefix(&self.prefix) else {
                continue;
            };
            if check_rel(rel).is_err() {
                continue;
            }
            let size = match size {
                "BAD" => None,
                n => Some(
                    n.parse::<u64>()
                        .map_err(|_| Refusal::new("GitError", format!("a bad size in {rec:?}")))?,
                ),
            };
            files.insert(rel.to_string(), (oid.to_string(), size));
        }
        Ok(files)
    }

    /// cat reads each of oids (blob names tree gave) through one `cat-file
    /// --batch`, in order.
    pub fn cat(&self, oids: &[String]) -> Result<Vec<Vec<u8>>, Refusal> {
        let fail = |why: String| Refusal::new("GitError", format!("git cat-file: {why}"));
        if oids.iter().any(|o| !is_sha(o)) {
            return Err(fail("an object name is not a SHA".into()));
        }
        let mut child = self
            .command(&["cat-file", "--batch"])
            .stdin(Stdio::piped())
            .stderr(Stdio::null())
            .spawn()
            .map_err(|e| fail(e.to_string()))?;
        let mut stdin = child.stdin.take().ok_or_else(|| fail("no stdin".into()))?;
        let input: String = oids.iter().map(|o| format!("{o}\n")).collect();
        // Written from a thread, so a large batch never deadlocks on full pipes.
        let writer = std::thread::spawn(move || {
            let _ = stdin.write_all(input.as_bytes());
        });
        let mut out = BufReader::new(
            child
                .stdout
                .take()
                .ok_or_else(|| fail("no stdout".into()))?,
        );
        let mut blobs = Vec::with_capacity(oids.len());
        let result = (|| {
            for oid in oids {
                // <oid> SP <type> SP <size> LF <contents> LF, or <oid> SP missing LF.
                let mut header = String::new();
                out.read_line(&mut header)
                    .map_err(|e| fail(e.to_string()))?;
                let fields: Vec<&str> = header.split_whitespace().collect();
                if fields[..] == [oid.as_str(), "missing"] {
                    return Err(not_in_clone(1));
                }
                let [got, "blob", size] = fields[..] else {
                    return Err(fail(format!(
                        "an unexpected reply {:?} for {oid}",
                        header.trim()
                    )));
                };
                if got != oid {
                    return Err(fail(format!(
                        "an unexpected reply {:?} for {oid}",
                        header.trim()
                    )));
                }
                let size: u64 = size
                    .parse()
                    .map_err(|_| fail(format!("a bad size in {:?}", header.trim())))?;
                if size > MAX_BLOB_BYTES {
                    return Err(Refusal::new(
                        "TooBigError",
                        format!("a file at this ref is over {MAX_BLOB_BYTES} bytes, more than Airframe reads."),
                    ));
                }
                let mut b = vec![0u8; size as usize + 1];
                out.read_exact(&mut b).map_err(|e| fail(e.to_string()))?;
                b.truncate(size as usize);
                blobs.push(b);
            }
            Ok(())
        })();
        if result.is_err() {
            let _ = child.kill();
        }
        drop(out);
        let _ = child.wait();
        let _ = writer.join();
        result.map(|_| blobs)
    }
}

/// not_in_clone is the refusal for reading n files whose blobs a partial
/// clone does not have: Airframe never fetches, so git must first.
fn not_in_clone(n: usize) -> Refusal {
    let files = if n == 1 {
        "a file".to_string()
    } else {
        format!("{n} files")
    };
    Refusal::new(
        "PartialCloneError",
        format!(
            "This repository is a partial clone without {files} the comparison needs at this ref, and Airframe never fetches. \
             Fetch them with git first (for example, check the ref out once, or clone without --filter), then compare again."
        ),
    )
}

/// at_least reports whether `git version` output names major.minor or later.
fn at_least(version: &str, major: u32, minor: u32) -> bool {
    let Some(rest) = version.trim().strip_prefix("git version ") else {
        return false;
    };
    let mut parts = rest.split(|c: char| !c.is_ascii_digit());
    let (Some(Ok(maj)), Some(Ok(min))) = (
        parts.next().map(str::parse::<u32>),
        parts.next().map(str::parse::<u32>),
    ) else {
        return false;
    };
    maj > major || (maj == major && min >= minor)
}

/// Blobs is the page's read of one commit: each path's text (invalid UTF-8
/// replaced), and which of the paths asked for the commit does not have.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
pub struct Blobs {
    pub files: BTreeMap<String, String>,
    pub missing: Vec<String>,
}

/// read reads paths at commit, from the tree tree gave.
pub fn read(repo: &Repo, commit: &str, paths: &[String]) -> Result<Blobs, Refusal> {
    if paths.len() > MAX_READ {
        return Err(Refusal::new(
            "InvalidArgument",
            format!("a read takes at most {MAX_READ} paths"),
        ));
    }
    for p in paths {
        check_rel(p)?;
    }
    let tree = repo.tree(commit)?;
    let (mut found, mut missing): (Vec<&String>, Vec<String>) = (Vec::new(), Vec::new());
    for p in paths {
        if tree.contains_key(p) {
            found.push(p);
        } else {
            missing.push(p.clone());
        }
    }
    let absent = found.iter().filter(|p| tree[**p].1.is_none()).count();
    if absent > 0 {
        return Err(not_in_clone(absent));
    }
    let oids: Vec<String> = found.iter().map(|p| tree[*p].0.clone()).collect();
    let blobs = repo.cat(&oids)?;
    let files = found
        .into_iter()
        .zip(blobs)
        .map(|(p, b)| (p.clone(), String::from_utf8_lossy(&b).into_owned()))
        .collect();
    Ok(Blobs { files, missing })
}

/// Commits is the commits a root's repository resolved for the page: the
/// only ones it may read.
#[derive(Debug, Default)]
pub struct Commits(HashSet<String>);

impl Commits {
    pub fn note(&mut self, sha: &str) {
        self.0.insert(sha.to_string());
    }

    pub fn check(&self, sha: &str) -> Result<(), Refusal> {
        if self.0.contains(sha) {
            Ok(())
        } else {
            Err(bad_ref(
                sha,
                "is not a commit this project resolved; list the ref first",
            ))
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::testdir::TestDir;

    /// TestRepo is a git repository in a TestDir, built with the user's
    /// and system config ignored, so no personal setting reaches the test.
    struct TestRepo {
        d: TestDir,
    }

    impl TestRepo {
        fn new() -> Option<Self> {
            find_git()?;
            let r = TestRepo { d: TestDir::new() };
            r.git(&["-c", "init.defaultBranch=main", "init", "-q"]);
            Some(r)
        }

        fn git(&self, args: &[&str]) -> String {
            let out = Command::new(find_git().unwrap())
                .args(args)
                .current_dir(self.d.path())
                .env_clear()
                .env("PATH", std::env::var_os("PATH").unwrap_or_default())
                .env("HOME", self.d.path())
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", self.d.path().join("no-gitconfig"))
                .env("GIT_AUTHOR_NAME", "t")
                .env("GIT_AUTHOR_EMAIL", "t@example.com")
                .env("GIT_COMMITTER_NAME", "t")
                .env("GIT_COMMITTER_EMAIL", "t@example.com")
                .output()
                .unwrap();
            assert!(
                out.status.success(),
                "git {args:?}: {}",
                String::from_utf8_lossy(&out.stderr)
            );
            String::from_utf8_lossy(&out.stdout).trim().to_string()
        }

        fn commit(&self, msg: &str) -> String {
            self.git(&["add", "-A"]);
            self.git(&["-c", "commit.gpgsign=false", "commit", "-q", "-m", msg]);
            self.git(&["rev-parse", "HEAD"])
        }

        fn root(&self, sub: &str) -> PathBuf {
            std::fs::canonicalize(self.d.path().join(sub)).unwrap()
        }
    }

    /// snapshot is every file under .git with its bytes: reading must change none.
    fn snapshot(dir: &Path) -> BTreeMap<PathBuf, Vec<u8>> {
        let mut out = BTreeMap::new();
        let mut stack = vec![dir.to_path_buf()];
        while let Some(d) = stack.pop() {
            for e in std::fs::read_dir(&d).unwrap().flatten() {
                let p = e.path();
                if p.is_dir() {
                    stack.push(p);
                } else {
                    out.insert(p.clone(), std::fs::read(&p).unwrap());
                }
            }
        }
        out
    }

    fn fixture() -> Option<(TestRepo, String, String)> {
        let r = TestRepo::new()?;
        r.d.write("README.md", "outside the project\n");
        r.d.write("proj/airframe.yaml", "version: 1\n");
        r.d.write("proj/ds/a.tokens.json", "{}\n");
        r.d.write("proj-sibling/x.txt", "no\n");
        let first = r.commit("one");
        r.git(&["tag", "v1"]);
        r.d.write("proj/ds/a.tokens.json", "{\"changed\": true}\n");
        r.d.write("proj/ds/b.tokens.json", "{}\n");
        let second = r.commit("two");
        r.git(&["branch", "feature"]);
        Some((r, first, second))
    }

    #[test]
    fn lists_branches_and_tags_and_the_current_branch() {
        let Some((r, _, _)) = fixture() else { return };
        let repo = Repo::open(&r.root("proj")).unwrap();
        let refs = repo.refs().unwrap();
        let names = |v: &[Ref]| v.iter().map(|r| r.short.clone()).collect::<Vec<_>>();
        assert_eq!(names(&refs.branches), ["feature", "main"]);
        assert_eq!(names(&refs.tags), ["v1"]);
        assert_eq!(refs.current.as_deref(), Some("refs/heads/main"));
    }

    #[test]
    fn reads_the_project_at_a_ref_under_its_prefix() {
        let Some((r, first, second)) = fixture() else {
            return;
        };
        let repo = Repo::open(&r.root("proj")).unwrap();
        assert_eq!(repo.resolve("refs/tags/v1").unwrap(), first);
        assert_eq!(repo.resolve("refs/heads/main").unwrap(), second);
        let tree = repo.tree(&first).unwrap();
        assert_eq!(
            tree.keys().collect::<Vec<_>>(),
            ["airframe.yaml", "ds/a.tokens.json"]
        );
        let got = read(
            &repo,
            &first,
            &[
                "ds/a.tokens.json".into(),
                "ds/b.tokens.json".into(),
                "airframe.yaml".into(),
            ],
        )
        .unwrap();
        assert_eq!(got.files["ds/a.tokens.json"], "{}\n");
        assert_eq!(got.files["airframe.yaml"], "version: 1\n");
        assert_eq!(got.missing, ["ds/b.tokens.json"]);
        let now = read(&repo, &second, &["ds/a.tokens.json".into()]).unwrap();
        assert_eq!(now.files["ds/a.tokens.json"], "{\"changed\": true}\n");
        // Nothing outside the project, by any spelling.
        for bad in ["../README.md", "README.md", "../proj-sibling/x.txt"] {
            let got = read(&repo, &first, &[bad.into()]);
            assert!(got.is_err() || got.unwrap().files.is_empty(), "{bad}");
        }
    }

    /// Review focus: a ref such as --output=x, a tree-ish path, or a ref
    /// that does not exist is refused, and reading never writes to .git.
    #[test]
    fn refuses_options_tree_ishes_and_unknown_refs_and_writes_nothing() {
        let Some((r, first, _)) = fixture() else {
            return;
        };
        let before = snapshot(&r.d.path().join(".git"));
        let repo = Repo::open(&r.root("proj")).unwrap();
        for bad in [
            "--output=x",
            "-x",
            "",
            "HEAD:proj/airframe.yaml",
            "refs/heads/main:proj",
            "HEAD",
            "HEAD~1",
            "main",
            "refs/heads/nope",
            "refs/heads/main\0",
            "refs/heads/main^{tree}",
            &first,
        ] {
            assert_eq!(repo.resolve(bad).unwrap_err().name, "RefError", "{bad:?}");
        }
        assert!(!r.d.path().join("proj/x").exists() && !r.d.path().join("x").exists());
        for bad in ["--output=x", "HEAD", "../x", "0123"] {
            assert!(repo.tree(bad).is_err(), "{bad}");
            assert!(repo.cat(&[bad.to_string()]).is_err(), "{bad}");
        }
        repo.refs().unwrap();
        let sha = repo.resolve("refs/tags/v1").unwrap();
        read(&repo, &sha, &["airframe.yaml".into()]).unwrap();
        assert_eq!(snapshot(&r.d.path().join(".git")), before);
    }

    #[test]
    fn only_a_commit_resolved_for_the_page_is_read() {
        let mut c = Commits::default();
        let sha = "0123456789abcdef0123456789abcdef01234567";
        assert_eq!(c.check(sha).unwrap_err().name, "RefError");
        c.note(sha);
        assert!(c.check(sha).is_ok());
    }

    #[test]
    fn a_folder_outside_any_repository_has_no_refs() {
        if find_git().is_none() {
            return;
        }
        let d = TestDir::new();
        d.write("airframe.yaml", "version: 1\n");
        // A TestDir sits under the system's temporary folder, in no repository.
        let root = std::fs::canonicalize(d.path()).unwrap();
        if let Err(e) = Repo::open(&root) {
            assert_eq!(e.name, "NotRepositoryError");
        }
    }

    #[test]
    fn the_environment_is_scrubbed_as_gitfs_scrubs_it() {
        let from = [
            ("PATH", "/usr/bin"),
            ("HOME", "/home/x"),
            ("GIT_DIR", "/elsewhere/.git"),
            ("GIT_WORK_TREE", "/elsewhere"),
            ("GIT_CONFIG_COUNT", "1"),
            ("GIT_CONFIG_KEY_0", "core.fsmonitor"),
            ("GIT_CONFIG_VALUE_0", "/bin/evil"),
            ("GIT_CONFIG_PARAMETERS", "'core.pager=evil'"),
            ("GIT_CONFIG_GLOBAL", "/tmp/evil"),
            ("GIT_PAGER", "less"),
            ("GIT_OPTIONAL_LOCKS", "1"),
        ]
        .map(|(k, v)| (OsString::from(k), OsString::from(v)));
        let got: BTreeMap<String, String> = env(from.into_iter())
            .into_iter()
            .map(|(k, v)| {
                (
                    k.to_string_lossy().into_owned(),
                    v.to_string_lossy().into_owned(),
                )
            })
            .collect();
        let want: BTreeMap<String, String> = [
            ("PATH", "/usr/bin"),
            ("HOME", "/home/x"),
            ("GIT_TERMINAL_PROMPT", "0"),
            ("GIT_PAGER", "cat"),
            ("PAGER", "cat"),
            ("GIT_OPTIONAL_LOCKS", "0"),
            ("GIT_NO_LAZY_FETCH", "1"),
            ("GIT_LITERAL_PATHSPECS", "1"),
            ("GIT_NO_REPLACE_OBJECTS", "1"),
            ("GIT_ALLOW_PROTOCOL", "none"),
        ]
        .map(|(k, v)| (k.to_string(), v.to_string()))
        .into();
        assert_eq!(got, want);
    }

    /// Review fix: a partial clone whose blob is missing makes git fetch
    /// it from the promisor remote, through the repository's own
    /// core.sshCommand, unless lazy fetching is off; git before 2.44 does
    /// not know GIT_NO_LAZY_FETCH. With it left out, as such a git would
    /// ignore it, the read still runs nothing (GIT_ALLOW_PROTOCOL=none
    /// refuses every transport) and fails cleanly.
    #[test]
    fn a_hostile_promisor_remote_runs_nothing_even_on_a_git_without_no_lazy_fetch() {
        let Some(r) = TestRepo::new() else { return };
        r.d.write("src/airframe.yaml", "version: 1\n");
        let a = r.d.path().join("src");
        let git = |dir: &Path, args: &[&str]| {
            let out = Command::new(find_git().unwrap())
                .args(args)
                .current_dir(dir)
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", r.d.path().join("no-gitconfig"))
                .env("GIT_AUTHOR_NAME", "t")
                .env("GIT_AUTHOR_EMAIL", "t@example.com")
                .env("GIT_COMMITTER_NAME", "t")
                .env("GIT_COMMITTER_EMAIL", "t@example.com")
                .output()
                .unwrap();
            assert!(
                out.status.success(),
                "git {args:?}: {}",
                String::from_utf8_lossy(&out.stderr)
            );
            String::from_utf8_lossy(&out.stdout).trim().to_string()
        };
        git(&a, &["-c", "init.defaultBranch=main", "init", "-q"]);
        git(&a, &["add", "-A"]);
        git(
            &a,
            &["-c", "commit.gpgsign=false", "commit", "-q", "-m", "one"],
        );
        git(&a, &["config", "uploadpack.allowFilter", "true"]);
        // file:// (a local path clones every blob); on Windows file:///C:/….
        let slashed = a.display().to_string().replace('\\', "/");
        let url = if slashed.starts_with('/') {
            format!("file://{slashed}")
        } else {
            format!("file:///{slashed}")
        };
        git(
            r.d.path(),
            &[
                "clone",
                "-q",
                "--no-checkout",
                "--filter=blob:none",
                &url,
                "b",
            ],
        );
        let b = r.d.path().join("b");
        git(&b, &["config", "remote.origin.url", "ssh://localhost/x"]);
        git(&b, &["config", "core.sshCommand", "touch PWNED"]);
        let oid = git(&b, &["rev-parse", "HEAD:airframe.yaml"]);
        let commit = git(&b, &["rev-parse", "HEAD"]);

        let mut repo = Repo::open(&std::fs::canonicalize(&b).unwrap()).unwrap();
        repo.unset = &["GIT_NO_LAZY_FETCH"];
        assert!(repo.cat(&[oid]).is_err(), "the missing blob is not read");
        let _ = repo.tree(&commit); // ls-tree -l wants the size: it may fail, and runs nothing
        assert!(read(&repo, &commit, &["airframe.yaml".into()]).is_err());
        assert!(
            !b.join("PWNED").exists(),
            "git ran the repository's core.sshCommand"
        );
    }

    /// #51: a partial clone lists every ref (ls-tree -l reports an absent
    /// blob's size as BAD), reads the blobs it has, and refuses a read of
    /// one it lacks with PartialCloneError, fetching nothing.
    #[test]
    fn a_partial_clone_lists_reads_what_it_has_and_names_what_it_lacks() {
        let Some(r) = TestRepo::new() else { return };
        let a = r.d.path().join("a");
        r.d.write("a/airframe.yaml", "version: 1\n");
        r.d.write("a/ds/a.tokens.json", "{}\n");
        let git = |dir: &Path, args: &[&str]| {
            let out = Command::new(find_git().unwrap())
                .args(args)
                .current_dir(dir)
                .env("GIT_CONFIG_NOSYSTEM", "1")
                .env("GIT_CONFIG_GLOBAL", r.d.path().join("no-gitconfig"))
                .env("GIT_AUTHOR_NAME", "t")
                .env("GIT_AUTHOR_EMAIL", "t@example.com")
                .env("GIT_COMMITTER_NAME", "t")
                .env("GIT_COMMITTER_EMAIL", "t@example.com")
                .output()
                .unwrap();
            assert!(
                out.status.success(),
                "git {args:?}: {}",
                String::from_utf8_lossy(&out.stderr)
            );
            String::from_utf8_lossy(&out.stdout).trim().to_string()
        };
        let commit = |dir: &Path, msg: &str| {
            git(dir, &["add", "-A"]);
            git(
                dir,
                &["-c", "commit.gpgsign=false", "commit", "-q", "-m", msg],
            );
            git(dir, &["rev-parse", "HEAD"])
        };
        git(&a, &["-c", "init.defaultBranch=main", "init", "-q"]);
        let old = commit(&a, "one");
        r.d.write("a/ds/a.tokens.json", "{\"changed\": true}\n");
        let new = commit(&a, "two");
        git(&a, &["config", "uploadpack.allowFilter", "true"]);
        let slashed = a.display().to_string().replace('\\', "/");
        let url = if slashed.starts_with('/') {
            format!("file://{slashed}")
        } else {
            format!("file:///{slashed}")
        };
        git(
            r.d.path(),
            &[
                "clone",
                "-q",
                "--no-checkout",
                "--filter=blob:none",
                &url,
                "b",
            ],
        );
        let b = r.d.path().join("b");
        // The newest commit's blobs come down, as a checkout would fetch them.
        git(&b, &["cat-file", "-p", &format!("{new}:airframe.yaml")]);
        git(&b, &["cat-file", "-p", &format!("{new}:ds/a.tokens.json")]);

        let repo = Repo::open(&std::fs::canonicalize(&b).unwrap()).unwrap();
        let listed = repo.tree(&old).expect("a partial clone's tree lists");
        assert_eq!(
            listed["ds/a.tokens.json"].1, None,
            "an absent blob has no size"
        );
        assert_eq!(
            listed["airframe.yaml"].1,
            Some(11),
            "the shared blob is here"
        );
        let files = ["airframe.yaml".to_string(), "ds/a.tokens.json".to_string()];
        let got = read(&repo, &new, &files).expect("the blobs it has read");
        assert_eq!(got.files["ds/a.tokens.json"], "{\"changed\": true}\n");
        let err = read(&repo, &old, &files).unwrap_err();
        assert_eq!(err.name, "PartialCloneError");
        assert!(err.message.contains("without a file"), "{}", err.message);
        let oid = listed["ds/a.tokens.json"].0.clone();
        assert_eq!(repo.cat(&[oid]).unwrap_err().name, "PartialCloneError");
    }

    #[test]
    fn a_verbatim_windows_path_loses_its_prefix_for_git() {
        assert_eq!(plain(Path::new(r"\\?\C:\proj")), PathBuf::from(r"C:\proj"));
        assert_eq!(
            plain(Path::new(r"\\?\UNC\server\share\proj")),
            PathBuf::from(r"\\server\share\proj")
        );
        assert_eq!(
            plain(Path::new("/home/x/proj")),
            PathBuf::from("/home/x/proj")
        );
    }

    #[test]
    fn reads_the_git_version_for_end_of_options() {
        // The repository tests skip themselves without git; every machine
        // they run on (a developer's, CI's three) has it, so they never do.
        assert!(find_git().is_some(), "no git on PATH");
        assert!(at_least("git version 2.30.0", 2, 30));
        assert!(at_least("git version 2.47.1 (Apple Git-154)", 2, 30));
        assert!(at_least("git version 3.0.0", 2, 30));
        assert!(!at_least("git version 2.29.2", 2, 30));
        assert!(!at_least("not git", 2, 30));
        assert!(is_sha("0123456789abcdef0123456789abcdef01234567"));
        assert!(!is_sha("0123456789ABCDEF0123456789abcdef01234567"));
        assert!(!is_sha("HEAD"));
    }
}
