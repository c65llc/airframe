// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
//
// Ported from Gantry's web/desktop (c65llc/gantry): the walk, reads, stat
// and atomic write are its; Airframe writes text only and never deletes.

//! fsops is every file operation the page may ask for, on one opened root:
//! walk a folder, read a file's text, stat it, and write. Every path goes
//! through confine first. A write is checked whole before any of it
//! happens: every path confined, and nothing deleted but a file the app
//! made itself. Each file is written atomically: to a temporary file
//! beside it, synced, then renamed over it.

use std::collections::BTreeMap;
use std::fs;
use std::io::{Read, Write};
use std::path::{Path, PathBuf};

use serde::Serialize;

use crate::confine::{confine, is_git, is_vendored};
use crate::Refusal;

/// The folders a walk skips anywhere: version control and installed
/// packages, as web/app's SKIPPED_DIRS does, so the app reads a project
/// exactly as the PWA and the VS Code extension do.
pub const SKIPPED_DIRS: [&str; 2] = [".git", "node_modules"];

/// The suffix of atomic_write's temporary files, which a walk passes over
/// (a crash may leave one behind; it is never project content).
pub const TEMP_MARK: &str = ".airframe-tmp-";

/// The largest file read_text reads: far past any token file or output.
pub const MAX_FILE_BYTES: u64 = 64 * 1024 * 1024;

/// A file's modified time, in milliseconds since the epoch, and its size in bytes.
#[derive(Debug, Clone, Copy, PartialEq, Serialize)]
pub struct Stamp {
    pub mtime: f64,
    pub size: u64,
}

/// walk is every file under dir (`.` for the whole root), at any depth, as
/// project-relative slash paths in order, as web/app's Tree.walk gives
/// them: none when dir is missing or is a file. SKIPPED_DIRS are skipped,
/// symbolic links to folders are not followed, a link to a file is listed
/// only when it resolves inside the root (and not into .git), temporary
/// files are left out, and so is a name that is not UTF-8, as no token file
/// can be named so.
pub fn walk(root: &Path, dir: &str) -> Result<Vec<String>, Refusal> {
    let (at, prefix) = if dir == "." {
        (root.to_path_buf(), String::new())
    } else {
        (confine(root, dir)?, format!("{dir}/"))
    };
    if !at.is_dir() {
        return Ok(Vec::new());
    }
    let mut out = Vec::new();
    walk_in(root, &at, &prefix, &mut out)?;
    out.sort();
    Ok(out)
}

fn walk_in(root: &Path, dir: &Path, prefix: &str, out: &mut Vec<String>) -> Result<(), Refusal> {
    let entries = fs::read_dir(dir).map_err(|e| Refusal::io(prefix, &e))?;
    for entry in entries {
        let entry = entry.map_err(|e| Refusal::io(prefix, &e))?;
        let Ok(name) = entry.file_name().into_string() else {
            continue;
        };
        let rel = format!("{prefix}{name}");
        let kind = entry.file_type().map_err(|e| Refusal::io(&rel, &e))?;
        if kind.is_dir() {
            if !SKIPPED_DIRS.contains(&name.as_str()) && !is_git(&name) {
                walk_in(root, &entry.path(), &format!("{rel}/"), out)?;
            }
        } else if name.contains(TEMP_MARK) {
            continue;
        } else if kind.is_file() {
            out.push(rel);
        } else if kind.is_symlink() && entry.path().is_file() && confine(root, &rel).is_ok() {
            // A link to a file is listed only when it resolves inside the
            // root, and not into .git: confine's own test.
            out.push(rel);
        }
    }
    Ok(())
}

/// open_file opens the file rel names under root for reading, or None when
/// there is none; a folder is no file.
fn open_file(root: &Path, rel: &str) -> Result<Option<(fs::File, u64)>, Refusal> {
    let path = confine(root, rel)?;
    match fs::metadata(&path) {
        Ok(m) if m.is_file() => {}
        Ok(_) => return Ok(None),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(None),
        Err(e) => return Err(Refusal::io(rel, &e)),
    }
    let f = fs::File::open(&path).map_err(|e| Refusal::io(rel, &e))?;
    let size = f.metadata().map_err(|e| Refusal::io(rel, &e))?.len();
    Ok(Some((f, size)))
}

fn too_big(rel: &str) -> Refusal {
    Refusal::new(
        "TooBigError",
        format!("{rel} is over {MAX_FILE_BYTES} bytes, more than Airframe reads."),
    )
}

/// read_bytes is the whole file, or None when there is none.
pub fn read_bytes(root: &Path, rel: &str) -> Result<Option<Vec<u8>>, Refusal> {
    let Some((f, size)) = open_file(root, rel)? else {
        return Ok(None);
    };
    if size > MAX_FILE_BYTES {
        return Err(too_big(rel));
    }
    let mut buf = Vec::with_capacity(size as usize);
    // One byte past the cap tells a file that grew since its stat.
    f.take(MAX_FILE_BYTES + 1)
        .read_to_end(&mut buf)
        .map_err(|e| Refusal::io(rel, &e))?;
    if buf.len() as u64 > MAX_FILE_BYTES {
        return Err(too_big(rel));
    }
    Ok(Some(buf))
}

/// read_text is the file's text (invalid UTF-8 replaced, as a browser's
/// File.text() does), or None when there is none.
pub fn read_text(root: &Path, rel: &str) -> Result<Option<String>, Refusal> {
    Ok(read_bytes(root, rel)?.map(|b| String::from_utf8_lossy(&b).into_owned()))
}

/// stat is the file's stamp, or None when there is no such file.
pub fn stat(root: &Path, rel: &str) -> Result<Option<Stamp>, Refusal> {
    let path = confine(root, rel)?;
    let m = match fs::metadata(&path) {
        Ok(m) if m.is_file() => m,
        Ok(_) => return Ok(None),
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => return Ok(None),
        Err(e) => return Err(Refusal::io(rel, &e)),
    };
    let mtime = m
        .modified()
        .ok()
        .and_then(|t| t.duration_since(std::time::UNIX_EPOCH).ok())
        .map_or(0.0, |d| d.as_secs_f64() * 1000.0);
    Ok(Some(Stamp {
        mtime,
        size: m.len(),
    }))
}

/// write writes changes (each path's new text) under root. A None is a
/// deletion, which Airframe makes only of a file it created and nothing
/// changed since (is_own: undoing the edit that made it): the whole write is
/// refused, writing nothing, when any path is another's deletion, or is not
/// confined (confine), or
/// resolves to the root itself, or is in the vendored base copy
/// (is_vendored), which only `airframe extends vendor` writes. Then each file is written atomically, in
/// path order. It gives the paths written.
pub fn write(
    root: &Path,
    changes: &BTreeMap<String, Option<String>>,
    is_own: &dyn Fn(&str) -> bool,
) -> Result<Vec<String>, Refusal> {
    let mut plan: Vec<(String, PathBuf, Option<&str>)> = Vec::new();
    for (rel, value) in changes {
        let path = confine(root, rel)?;
        // The file itself, reached through no link.
        if value.is_none() && !(path == root.join(rel) && is_own(rel)) {
            return Err(Refusal::deletion_refused(rel));
        }
        if path == root {
            return Err(Refusal::invalid_path(rel));
        }
        // The vendored base copy is the CLI's to write, as written or once
        // a link inside the project is resolved.
        let inside = path.strip_prefix(root).unwrap_or(&path);
        let segments: Vec<String> = inside
            .components()
            .map(|c| c.as_os_str().to_string_lossy().into_owned())
            .collect();
        if is_vendored(rel.split('/')) || is_vendored(segments.iter().map(String::as_str)) {
            return Err(Refusal::vendored(rel));
        }
        plan.push((rel.clone(), path, value.as_deref()));
    }
    let mut written = Vec::new();
    for (rel, path, text) in plan {
        match text {
            Some(text) => atomic_write(&path, text.as_bytes()),
            None => fs::remove_file(&path).or_else(|e| match e.kind() {
                std::io::ErrorKind::NotFound => Ok(()),
                _ => Err(e),
            }),
        }
        .map_err(|e| Refusal::io(&rel, &e))?;
        written.push(rel);
    }
    Ok(written)
}

/// temp_name is a name for a temporary file beside target, unlikely to be
/// taken: `<target>.airframe-tmp-<random>`.
fn temp_name(target: &Path) -> PathBuf {
    use std::hash::{BuildHasher, Hasher};
    use std::sync::atomic::{AtomicU64, Ordering};
    static COUNT: AtomicU64 = AtomicU64::new(0);
    // RandomState is seeded from the OS's randomness, once per process,
    // and varies per instance; the count and the clock vary it further.
    let mut h = std::collections::hash_map::RandomState::new().build_hasher();
    h.write_u64(COUNT.fetch_add(1, Ordering::Relaxed));
    h.write_u128(
        std::time::SystemTime::now()
            .duration_since(std::time::UNIX_EPOCH)
            .map_or(0, |d| d.as_nanos()),
    );
    h.write_u32(std::process::id());
    let mut name = target.file_name().unwrap_or_default().to_os_string();
    name.push(format!("{TEMP_MARK}{:016x}", h.finish()));
    target.with_file_name(name)
}

/// atomic_write writes data to path: to a temporary file in the same
/// folder (made if missing), synced to disk, then renamed over path, so a
/// reader sees the old file or the new one, never part of either.
pub fn atomic_write(path: &Path, data: &[u8]) -> std::io::Result<()> {
    if let Some(dir) = path.parent() {
        fs::create_dir_all(dir)?;
    }
    let tmp = temp_name(path);
    let result = (|| {
        let mut f = fs::OpenOptions::new()
            .write(true)
            .create_new(true)
            .open(&tmp)?;
        f.write_all(data)?;
        f.sync_all()?;
        drop(f);
        fs::rename(&tmp, path)
    })();
    if result.is_err() {
        let _ = fs::remove_file(&tmp);
    }
    result
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::confine::canonical_root;

    /// write, by an app that created none of the files.
    fn write(
        root: &Path,
        changes: &BTreeMap<String, Option<String>>,
    ) -> Result<Vec<String>, Refusal> {
        super::write(root, changes, &|_| false)
    }

    use crate::testdir::TestDir;

    fn root(d: &TestDir) -> PathBuf {
        canonical_root(d.path()).unwrap()
    }

    fn changes(items: &[(&str, Option<&str>)]) -> BTreeMap<String, Option<String>> {
        items
            .iter()
            .map(|(p, v)| (p.to_string(), v.map(str::to_string)))
            .collect()
    }

    #[test]
    fn walk_skips_git_node_modules_and_temporary_files_and_sorts() {
        let d = TestDir::new();
        for p in [
            "airframe.yaml",
            "design-system/b.tokens.json",
            "design-system/a.tokens.json",
            ".git/HEAD",
            "node_modules/x/a.json",
            "design-system/node_modules/y.json",
            "design-system/a.tokens.json.airframe-tmp-0123456789abcdef",
            ".github/ci.yml",
        ] {
            d.write(p, "x");
        }
        let r = root(&d);
        assert_eq!(
            walk(&r, ".").unwrap(),
            vec![
                ".github/ci.yml",
                "airframe.yaml",
                "design-system/a.tokens.json",
                "design-system/b.tokens.json"
            ]
        );
        assert_eq!(
            walk(&r, "design-system").unwrap(),
            vec!["design-system/a.tokens.json", "design-system/b.tokens.json"]
        );
        // A folder that is missing, or a file, has none.
        assert!(walk(&r, "missing").unwrap().is_empty());
        assert!(walk(&r, "airframe.yaml").unwrap().is_empty());
    }

    #[test]
    fn walk_refuses_a_folder_outside_the_root_or_in_git() {
        let d = TestDir::new();
        d.write("p/a.json", "x");
        d.write("p/.git/config", "x");
        let r = canonical_root(&d.path().join("p")).unwrap();
        for bad in ["..", "../p", "/", "/etc", ".git", "a/../..", "C:\\x"] {
            assert!(walk(&r, bad).is_err(), "{bad}");
        }
    }

    #[cfg(unix)]
    #[test]
    fn walk_does_not_follow_a_folder_link() {
        let outside = TestDir::new();
        outside.write("secret.json", "x");
        let d = TestDir::new();
        d.write("a.json", "x");
        std::os::unix::fs::symlink(outside.path(), d.path().join("out")).unwrap();
        let r = root(&d);
        assert_eq!(walk(&r, ".").unwrap(), vec!["a.json"]);
        assert_eq!(walk(&r, "out").unwrap_err().name, "OutsideRootError");
    }

    #[test]
    fn reads_text_and_stats() {
        let d = TestDir::new();
        d.write("a.json", "héllo");
        let r = root(&d);
        assert_eq!(read_text(&r, "a.json").unwrap().as_deref(), Some("héllo"));
        assert_eq!(read_text(&r, "missing.json").unwrap(), None);
        assert_eq!(
            read_bytes(&r, "a.json").unwrap().unwrap(),
            "héllo".as_bytes()
        );
        let s = stat(&r, "a.json").unwrap().unwrap();
        assert_eq!(s.size, 6);
        assert!(s.mtime > 0.0);
        assert_eq!(stat(&r, "missing.json").unwrap(), None);
        // A folder is not a file.
        d.write("dir/x.json", "x");
        assert_eq!(stat(&r, "dir").unwrap(), None);
        assert_eq!(read_text(&r, "dir").unwrap(), None);
    }

    #[test]
    fn every_read_and_write_is_confined() {
        let d = TestDir::new();
        let r = root(&d);
        for bad in ["../x", "/etc/hosts", "C:\\x", "\\\\?\\C:\\x", "a/../../x"] {
            assert!(read_text(&r, bad).is_err(), "{bad}");
            assert!(stat(&r, bad).is_err(), "{bad}");
            assert!(write(&r, &changes(&[(bad, Some("x"))])).is_err(), "{bad}");
        }
    }

    #[test]
    fn nothing_in_a_git_folder_is_read_or_written_in_any_case() {
        let d = TestDir::new();
        d.write(".git/config", "[core]");
        d.write(".git/hooks/pre-commit", "#!/bin/sh");
        let r = root(&d);
        for bad in [
            ".git/config",
            ".GIT/config",
            ".Git/hooks/pre-commit",
            "docs/.git/x",
            ".git./config",
        ] {
            assert!(read_text(&r, bad).is_err(), "{bad}");
            assert!(stat(&r, bad).is_err(), "{bad}");
            assert!(
                write(&r, &changes(&[(bad, Some("pwned"))])).is_err(),
                "{bad}"
            );
        }
        assert_eq!(d.read(".git/config"), "[core]");
    }

    #[cfg(unix)]
    #[test]
    fn a_link_into_the_git_folder_is_refused() {
        let d = TestDir::new();
        d.write(".git/hooks/pre-commit", "#!/bin/sh");
        d.write("design-system/a.json", "x");
        std::os::unix::fs::symlink(
            d.path().join(".git/hooks"),
            d.path().join("design-system/hooks"),
        )
        .unwrap();
        let r = root(&d);
        let err = write(
            &r,
            &changes(&[("design-system/hooks/pre-commit", Some("pwned"))]),
        )
        .unwrap_err();
        assert_eq!(err.name, "InvalidPathError");
        assert!(read_text(&r, "design-system/hooks/pre-commit").is_err());
        assert_eq!(d.read(".git/hooks/pre-commit"), "#!/bin/sh");
    }

    #[cfg(unix)]
    #[test]
    fn no_command_reads_or_writes_through_a_link_that_points_out() {
        let outside = TestDir::new();
        outside.write("secret.txt", "secret");
        let d = TestDir::new();
        std::os::unix::fs::symlink(outside.path().join("secret.txt"), d.path().join("link.txt"))
            .unwrap();
        std::os::unix::fs::symlink(outside.path(), d.path().join("out")).unwrap();
        let r = root(&d);
        for bad in ["link.txt", "out/secret.txt"] {
            assert!(read_text(&r, bad).is_err());
            assert!(read_bytes(&r, bad).is_err());
            assert!(stat(&r, bad).is_err());
        }
        assert!(write(&r, &changes(&[("link.txt", Some("pwned"))])).is_err());
        assert!(write(&r, &changes(&[("out/new.txt", Some("pwned"))])).is_err());
        assert_eq!(
            fs::read_to_string(outside.path().join("secret.txt")).unwrap(),
            "secret"
        );
        assert!(!outside.path().join("new.txt").exists());
    }

    #[cfg(unix)]
    #[test]
    fn walk_leaves_out_a_file_link_that_points_out() {
        let outside = TestDir::new();
        outside.write("secret.json", "x");
        let d = TestDir::new();
        d.write("a.json", "x");
        d.write(".git/config", "x");
        std::os::unix::fs::symlink(
            outside.path().join("secret.json"),
            d.path().join("out.json"),
        )
        .unwrap();
        std::os::unix::fs::symlink(d.path().join("a.json"), d.path().join("in.json")).unwrap();
        std::os::unix::fs::symlink(d.path().join(".git/config"), d.path().join("cfg.json"))
            .unwrap();
        assert_eq!(walk(&root(&d), ".").unwrap(), vec!["a.json", "in.json"]);
    }

    #[test]
    fn write_is_atomic_and_leaves_no_temporary_file() {
        let d = TestDir::new();
        d.write("design-system/tokens/a.json", "old");
        let r = root(&d);
        let got = write(
            &r,
            &changes(&[
                ("design-system/tokens/a.json", Some("new")),
                ("web/src/generated/tokens.css", Some("made")),
            ]),
        )
        .unwrap();
        assert_eq!(
            got,
            vec![
                "design-system/tokens/a.json",
                "web/src/generated/tokens.css"
            ]
        );
        assert_eq!(d.read("design-system/tokens/a.json"), "new");
        assert_eq!(d.read("web/src/generated/tokens.css"), "made");
        let names: Vec<String> = fs::read_dir(d.path().join("design-system/tokens"))
            .unwrap()
            .map(|e| e.unwrap().file_name().into_string().unwrap())
            .collect();
        assert_eq!(names, vec!["a.json"]);
    }

    #[test]
    fn a_deletion_is_refused_and_nothing_is_written() {
        let d = TestDir::new();
        d.write("design-system/a.json", "keep");
        let r = root(&d);
        let err = write(
            &r,
            &changes(&[
                ("design-system/a.json", None),
                ("design-system/b.json", Some("new")),
            ]),
        )
        .unwrap_err();
        assert_eq!(err.name, "DeletionRefusedError");
        assert_eq!(d.read("design-system/a.json"), "keep");
        assert!(!d.path().join("design-system/b.json").exists());
    }

    #[test]
    fn the_vendored_base_copy_is_never_written() {
        let d = TestDir::new();
        d.write(".airframe/base/app-design/airframe.yaml", "version: 1\n");
        let r = root(&d);
        for rel in [
            ".airframe/base/app-design/airframe.yaml",
            ".airframe/base/app-design/new.tokens.json",
        ] {
            let err = write(&r, &changes(&[("a.json", Some("x")), (rel, Some("x"))])).unwrap_err();
            assert_eq!(err.name, "VendoredBaseError", "{rel}");
        }
        assert_eq!(
            d.read(".airframe/base/app-design/airframe.yaml"),
            "version: 1\n"
        );
        assert!(!d.path().join("a.json").exists());
        // Reading it is the point: the core reads the base from there.
        assert_eq!(
            read_text(&r, ".airframe/base/app-design/airframe.yaml")
                .unwrap()
                .as_deref(),
            Some("version: 1\n")
        );
        // Another file of .airframe is written as any other.
        write(&r, &changes(&[(".airframe/notes.json", Some("{}"))])).unwrap();
    }

    #[cfg(unix)]
    #[test]
    fn a_link_into_the_vendored_base_copy_is_refused() {
        let d = TestDir::new();
        d.write(".airframe/base/app-design/airframe.yaml", "version: 1\n");
        std::os::unix::fs::symlink(d.path().join(".airframe/base"), d.path().join("vendored"))
            .unwrap();
        let r = root(&d);
        let err = write(
            &r,
            &changes(&[("vendored/app-design/airframe.yaml", Some("x"))]),
        )
        .unwrap_err();
        assert_eq!(err.name, "VendoredBaseError");
        assert_eq!(
            d.read(".airframe/base/app-design/airframe.yaml"),
            "version: 1\n"
        );
    }

    #[test]
    fn a_write_refused_part_way_writes_nothing() {
        let d = TestDir::new();
        let r = root(&d);
        // The bad path sorts last: still nothing lands.
        assert!(write(
            &r,
            &changes(&[("a.json", Some("x")), ("z/../../x", Some("x"))])
        )
        .is_err());
        assert!(!d.path().join("a.json").exists());
    }

    #[test]
    fn atomic_write_replaces_by_rename_and_cleans_up_on_failure() {
        let d = TestDir::new();
        d.write("a.json", "old");
        atomic_write(&d.path().join("a.json"), b"new").unwrap();
        assert_eq!(d.read("a.json"), "new");
        // The target is a folder: the rename fails, and the temporary file goes.
        d.write("dir/x.json", "x");
        assert!(atomic_write(&d.path().join("dir"), b"new").is_err());
        let left: Vec<String> = fs::read_dir(d.path())
            .unwrap()
            .map(|e| e.unwrap().file_name().into_string().unwrap())
            .filter(|n| n.contains(TEMP_MARK))
            .collect();
        assert!(left.is_empty(), "{left:?}");
    }

    #[test]
    fn temporary_names_differ() {
        let p = Path::new("/x/a.json");
        let a = temp_name(p);
        let b = temp_name(p);
        assert_ne!(a, b);
        assert!(a
            .file_name()
            .unwrap()
            .to_str()
            .unwrap()
            .starts_with("a.json.airframe-tmp-"));
        assert_eq!(a.parent(), p.parent());
    }
}
