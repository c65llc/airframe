// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//! The desktop app's runs of the CLI it carries: `airframe extends status`,
//! `extends vendor` and `extends update` (with and without --dry-run), the
//! commands that run git to read the pinned base's repository, which the
//! page cannot. The page names an action, never a program or an
//! argument; Rust asks first in its own dialog, naming the command and the
//! folder, then runs the bundled CLI in the open project with no shell and
//! no input, and gives back what it printed. Every run's process is built
//! by cli_command alone. A run that outlives its limit is told to stop
//! (SIGTERM to its process group: the CLI and the git it started), killed after a grace period, and its output stops being
//! read after a short drain, so a process it left behind cannot hold the
//! run open.

use std::ffi::OsStr;
use std::io::Read;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};
use std::sync::mpsc::{channel, Receiver};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};

use serde::{Deserialize, Serialize};

use crate::Refusal;

/// The most of each stream a run gives back; the rest is cut.
pub const MAX_OUTPUT: usize = 1_000_000;
/// How long a run may take, how long a run told to stop has before it is
/// killed, and how long its output is still read once it ended.
#[derive(Debug, Clone, Copy)]
pub struct Limits {
    pub timeout: Duration,
    pub grace: Duration,
    pub drain: Duration,
}

/// The limits of a run from the menu: a first fetch of a large base can be slow.
pub const LIMITS: Limits = Limits {
    timeout: Duration::from_secs(15 * 60),
    grace: Duration::from_secs(5),
    drain: Duration::from_secs(2),
};

/// An action the page may ask for: each is one fixed command.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Deserialize)]
pub enum Action {
    #[serde(rename = "extends-status")]
    Status,
    #[serde(rename = "extends-vendor")]
    Vendor,
    #[serde(rename = "extends-check")]
    Check,
    #[serde(rename = "extends-update")]
    Update,
}

impl Action {
    /// args is the command's arguments after `airframe --root <root>`.
    pub fn args(self) -> &'static [&'static str] {
        match self {
            Action::Status => &["extends", "status"],
            Action::Vendor => &["extends", "vendor"],
            Action::Check => &["extends", "update", "--dry-run"],
            Action::Update => &["extends", "update"],
        }
    }

    /// git_action names the command for Settings' Git access: every
    /// extends command runs git, so each is refused up front while git is
    /// off, before the confirmation.
    pub fn git_action(self) -> &'static str {
        match self {
            Action::Status => "Base Status",
            Action::Vendor => "Vendor Base",
            Action::Check => "Check Base for Updates",
            Action::Update => "Update Base",
        }
    }

    /// command is the command as a person would type it.
    pub fn command(self) -> String {
        format!("airframe {}", self.args().join(" "))
    }

    /// why is what the command does, for the confirmation.
    fn why(self) -> &'static str {
        match self {
            Action::Status => "It runs git to fetch the base airframe.yaml extends into Airframe's cache and says whether the pin, the lock and the vendored copy agree. It changes no project file.",
            Action::Vendor => "It runs git to fetch the pinned base and copies it into .airframe/base/ in the project, which the app reads, and writes airframe.lock.json.",
            Action::Check => "It runs git to fetch the base's latest commit and prints what updating the pin would change, writing nothing.",
            Action::Update => "It runs git to fetch the base's latest commit, moves the pin in airframe.yaml to it, and rewrites airframe.lock.json and the vendored copy.",
        }
    }
}

/// What a run printed, and how it ended.
#[derive(Debug, Clone, PartialEq, Eq, Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Ran {
    pub command: String,
    /// The exit code; None when the run was stopped or ended by a signal.
    pub code: Option<i32>,
    pub stdout: String,
    pub stderr: String,
    /// Whether either stream was cut at MAX_OUTPUT.
    pub truncated: bool,
    /// Whether the run outlived its limit and was stopped.
    pub timed_out: bool,
}

/// cli_command is the process of action on the project at root, with the
/// CLI at exe: no shell, no input, the project as its folder, in a process
/// group of its own (Unix), and with path as PATH when given (the login
/// shell's, so git and its credential helpers are found as in a terminal).
/// Every run is built here, so a setting that applies to every run goes
/// here once.
pub fn cli_command(exe: &Path, root: &Path, action: Action, path: Option<&OsStr>) -> Command {
    let mut cmd = Command::new(exe);
    if let Some(path) = path {
        cmd.env("PATH", path);
    }
    #[cfg(unix)]
    {
        use std::os::unix::process::CommandExt;
        cmd.process_group(0);
    }
    cmd.arg("--root")
        .arg(root)
        .args(action.args())
        .current_dir(root)
        .stdin(Stdio::null())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .env("NO_COLOR", "1");
    cmd
}

/// confirm_text is the question Rust asks before running action on root.
pub fn confirm_text(action: Action, root: &Path) -> String {
    format!(
        "Run `{}` in {}?\n\n{}",
        action.command(),
        root.display(),
        action.why()
    )
}

/// bundled is the CLI the app carries, beside its own executable.
pub fn bundled(exe: &Path, os: &str) -> Option<PathBuf> {
    Some(exe.parent()?.join(crate::cli::exe_name(os)))
}

/// not_bundled says what to do when the app carries no CLI.
pub fn not_bundled(action: Action, path: &Path) -> Refusal {
    Refusal::new(
        "CliMissingError",
        format!(
            "This copy of Airframe does not carry its command line tool ({} is missing), so it cannot run `{}`. Reinstall Airframe from the release, or run `{}` in a terminal.",
            path.display(),
            action.command(),
            action.command()
        ),
    )
}

/// What a stream gave so far: at most MAX_OUTPUT bytes, and whether more came.
#[derive(Default)]
struct Captured {
    kept: Vec<u8>,
    cut: bool,
}

/// capture reads stream to its end on a thread of its own, keeping at most
/// MAX_OUTPUT bytes; the receiver hears when the stream closed.
fn capture(mut stream: impl Read + Send + 'static) -> (Arc<Mutex<Captured>>, Receiver<()>) {
    let got = Arc::new(Mutex::new(Captured::default()));
    let (tx, rx) = channel();
    let into = Arc::clone(&got);
    std::thread::spawn(move || {
        let mut buf = [0u8; 8192];
        loop {
            match stream.read(&mut buf) {
                Ok(0) | Err(_) => break,
                Ok(n) => {
                    let mut c = into.lock().unwrap_or_else(|e| e.into_inner());
                    let room = MAX_OUTPUT.saturating_sub(c.kept.len());
                    if n > room {
                        c.cut = true;
                    }
                    c.kept.extend_from_slice(&buf[..n.min(room)]);
                }
            }
        }
        let _ = tx.send(());
    });
    (got, rx)
}

/// taken is what got holds, as text.
fn taken(got: &Arc<Mutex<Captured>>) -> (String, bool) {
    let c = got.lock().unwrap_or_else(|e| e.into_inner());
    (String::from_utf8_lossy(&c.kept).into_owned(), c.cut)
}

/// signal_group sends signal (as kill(1) names it) to the process group the
/// run leads, and says whether kill reached any of it.
#[cfg(unix)]
fn signal_group(pgid: u32, signal: &str) -> bool {
    Command::new("kill")
        .args([signal, "--", &format!("-{pgid}")])
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .status()
        .is_ok_and(|s| s.success())
}

/// kill_group kills the run's whole process group (Unix; the run leads it),
/// then the run itself.
fn kill_group(child: &mut std::process::Child) {
    #[cfg(unix)]
    signal_group(child.id(), "-KILL");
    let _ = child.kill();
}

/// finish_group ends what is left of a stopped run's group once the run
/// itself has exited: a git or credential helper that ignored SIGTERM gets
/// SIGKILL when the grace since `at` runs out. On Windows taskkill /T /F
/// already ended the whole tree.
#[cfg_attr(not(unix), allow(unused_variables))]
fn finish_group(pgid: u32, at: Instant, grace: Duration) {
    #[cfg(unix)]
    while signal_group(pgid, "-0") {
        if at.elapsed() >= grace {
            signal_group(pgid, "-KILL");
            return;
        }
        std::thread::sleep(Duration::from_millis(50));
    }
}

/// run runs cmd (cli_command's) within limits, and gives what it printed.
pub fn run(cmd: Command, command: String, limits: Limits) -> Result<Ran, Refusal> {
    run_with_timeout(cmd, command, limits, |started| {
        started.elapsed() >= limits.timeout
    })
}

fn run_with_timeout(
    mut cmd: Command,
    command: String,
    limits: Limits,
    mut timeout_expired: impl FnMut(Instant) -> bool,
) -> Result<Ran, Refusal> {
    let mut child = cmd.spawn().map_err(|e| {
        Refusal::new(
            "CliRunError",
            format!("Airframe could not start `{command}`: {e}. Run it in a terminal to see why."),
        )
    })?;
    let out = child.stdout.take().map(capture);
    let err = child.stderr.take().map(capture);
    let started = Instant::now();
    let mut stopping: Option<Instant> = None;
    let pgid = child.id();
    let status = loop {
        match child.try_wait() {
            Ok(Some(status)) => {
                // The run may exit on SIGTERM while what it started does not.
                if let Some(at) = stopping {
                    finish_group(pgid, at, limits.grace);
                }
                break Some(status);
            }
            Ok(None) => match stopping {
                None if timeout_expired(started) => {
                    // SIGTERM to the group (taskkill /T on Windows): the CLI and the git it started.
                    crate::acp::end_tree(child.id());
                    stopping = Some(Instant::now());
                }
                Some(at) if at.elapsed() >= limits.grace => {
                    kill_group(&mut child);
                    break child.wait().ok();
                }
                _ => std::thread::sleep(Duration::from_millis(50)),
            },
            Err(_) => break None,
        }
    };
    // A process the run left behind may hold its output open: read it for
    // a moment more, then give what came.
    let deadline = Instant::now() + limits.drain;
    let mut streams = Vec::new();
    for (got, rx) in [out, err].into_iter().flatten() {
        let _ = rx.recv_timeout(deadline.saturating_duration_since(Instant::now()));
        streams.push(taken(&got));
    }
    let (stdout, cut_out) = streams.first().cloned().unwrap_or_default();
    let (stderr, cut_err) = streams.get(1).cloned().unwrap_or_default();
    let timed_out = stopping.is_some();
    Ok(Ran {
        command,
        code: if timed_out {
            None
        } else {
            status.and_then(|s| s.code())
        },
        stdout,
        stderr,
        truncated: cut_out || cut_err,
        timed_out,
    })
}

#[cfg(test)]
mod tests {
    use super::*;
    #[cfg(unix)]
    use crate::testdir::TestDir;

    #[test]
    fn should_map_each_action_to_one_fixed_command() {
        let parsed: Vec<Action> = serde_json::from_str(
            r#"["extends-status","extends-vendor","extends-check","extends-update"]"#,
        )
        .unwrap();
        let commands: Vec<String> = parsed.iter().map(|a| a.command()).collect();
        assert_eq!(
            commands,
            [
                "airframe extends status",
                "airframe extends vendor",
                "airframe extends update --dry-run",
                "airframe extends update"
            ]
        );
        for bad in [
            r#""rm""#,
            r#""extends update --to x""#,
            r#""ExtendsStatus""#,
            "1",
        ] {
            assert!(serde_json::from_str::<Action>(bad).is_err(), "{bad}");
        }
    }

    #[test]
    fn should_refuse_every_base_command_while_git_access_is_off() {
        use crate::git_access::{check, APP};
        use tarmac_desktop::git_access::GitAccess;
        let file = std::env::temp_dir()
            .join(format!("cli-run-git-{}", std::process::id()))
            .join("settings.json");
        let off = GitAccess::from_parts(APP, file.clone(), true);
        let on = GitAccess::from_parts(APP, file, false);
        for action in [
            Action::Status,
            Action::Vendor,
            Action::Check,
            Action::Update,
        ] {
            let refused = check(&off, action.git_action()).unwrap_err();
            assert_eq!(refused.name, "GitAccessError");
            assert!(
                refused.message.contains(action.git_action()),
                "{}",
                refused.message
            );
            assert!(check(&on, action.git_action()).is_ok());
            let env = |git: &GitAccess| {
                let mut cmd =
                    cli_command(Path::new("/app/airframe"), Path::new("/p"), action, None);
                git.apply(&mut cmd);
                cmd.get_envs()
                    .find(|(k, _)| *k == "UIJIG_DENY_GIT")
                    .map(|(_, v)| v.map(|v| v.to_string_lossy().into_owned()))
            };
            assert_eq!(env(&off), Some(Some("1".into())));
            assert_eq!(env(&on), Some(None));
        }
    }

    #[test]
    fn should_build_the_run_with_no_shell_in_the_project() {
        let root = Path::new("/p/proj");
        let cmd = cli_command(
            Path::new("/app/airframe"),
            root,
            Action::Vendor,
            Some(OsStr::new("/opt/homebrew/bin:/usr/bin")),
        );
        assert_eq!(cmd.get_program(), "/app/airframe");
        let args: Vec<_> = cmd
            .get_args()
            .map(|a| a.to_string_lossy().into_owned())
            .collect();
        assert_eq!(args, ["--root", "/p/proj", "extends", "vendor"]);
        assert_eq!(cmd.get_current_dir(), Some(root));
        let path = cmd
            .get_envs()
            .find(|(k, _)| *k == "PATH")
            .and_then(|(_, v)| v);
        assert_eq!(path, Some(OsStr::new("/opt/homebrew/bin:/usr/bin")));
        let bare = cli_command(Path::new("/app/airframe"), root, Action::Status, None);
        assert!(bare.get_envs().all(|(k, _)| k != "PATH"));
    }

    #[test]
    fn should_name_the_command_and_the_folder_when_asking() {
        let text = confirm_text(Action::Update, Path::new("/p/proj"));
        assert!(
            text.starts_with("Run `airframe extends update` in /p/proj?"),
            "{text}"
        );
        assert!(text.contains("airframe.lock.json"), "{text}");
    }

    #[test]
    fn should_say_what_to_do_when_the_cli_is_missing() {
        let r = not_bundled(Action::Status, Path::new("/app/airframe"));
        assert_eq!(r.name, "CliMissingError");
        assert!(
            r.message
                .contains("run `airframe extends status` in a terminal"),
            "{}",
            r.message
        );
        assert_eq!(
            bundled(Path::new("/app/Airframe"), "windows"),
            Some(PathBuf::from("/app/airframe.exe"))
        );
    }

    #[cfg(unix)]
    fn script(dir: &TestDir, body: &str) -> PathBuf {
        dir.write("fake-airframe.txt", &format!("#!/bin/sh\n{body}\n"));
        let path = dir.path().join("fake-airframe");
        // Another process writes the program: a test forking on another thread
        // would inherit this one's write descriptor, and Linux will not run a
        // file someone has open for writing ("Text file busy").
        let made = std::process::Command::new("/bin/sh")
            .args(["-c", r#"cat "$1" > "$2" && chmod 755 "$2""#, "sh"])
            .arg(dir.path().join("fake-airframe.txt"))
            .arg(&path)
            .status()
            .unwrap();
        assert!(made.success(), "could not write {}", path.display());
        path
    }

    #[cfg(unix)]
    #[test]
    fn should_give_back_what_the_run_printed_and_its_exit_code() {
        let dir = TestDir::new();
        let exe = script(
            &dir,
            r#"echo "args: $*"; echo "pwd: $(pwd)"; echo oops >&2; exit 3"#,
        );
        let root = std::fs::canonicalize(dir.path()).unwrap();
        let ran = run(
            cli_command(&exe, &root, Action::Status, None),
            "airframe extends status".into(),
            LIMITS,
        )
        .unwrap();
        assert_eq!(ran.code, Some(3));
        assert_eq!(
            ran.stdout,
            format!(
                "args: --root {} extends status\npwd: {}\n",
                root.display(),
                root.display()
            )
        );
        assert_eq!(ran.stderr, "oops\n");
        assert!(!ran.truncated && !ran.timed_out);
    }

    #[cfg(unix)]
    #[test]
    fn should_cut_long_output_and_stop_a_run_that_takes_too_long() {
        let dir = TestDir::new();
        let root = std::fs::canonicalize(dir.path()).unwrap();
        let big = script(
            &dir,
            &format!("head -c {} /dev/zero | tr '\\0' x", MAX_OUTPUT + 10),
        );
        let ran = run(
            cli_command(&big, &root, Action::Update, None),
            "airframe extends update".into(),
            LIMITS,
        )
        .unwrap();
        assert_eq!(ran.stdout.len(), MAX_OUTPUT);
        assert!(ran.truncated);
        let dir2 = TestDir::new();
        let slow = script(&dir2, "sleep 5");
        let ran = run(
            cli_command(&slow, &root, Action::Update, None),
            "airframe extends update".into(),
            quick(),
        )
        .unwrap();
        assert!(ran.timed_out);
        assert_eq!(ran.code, None);
    }

    #[cfg(unix)]
    #[test]
    fn should_kill_what_a_run_started_when_only_the_run_obeys_being_told_to_stop() {
        let dir = TestDir::new();
        let root = std::fs::canonicalize(dir.path()).unwrap();
        // The run exits on SIGTERM; the child it started, as a git or
        // credential helper might, ignores it and holds stderr open.
        let exe = script(
            &dir,
            "trap 'exit 0' TERM; sh -c 'trap \"\" TERM; echo $$ > child.pid.tmp; mv child.pid.tmp child.pid; exec sleep 30' & while :; do sleep 0.05; done",
        );
        let (ran, elapsed) = run_ready(
            cli_command(&exe, &root, Action::Update, None),
            &root.join("child.pid"),
        );
        assert!(ran.timed_out);
        assert!(elapsed < Duration::from_secs(3), "{elapsed:?}");
        let pid = std::fs::read_to_string(root.join("child.pid")).unwrap();
        // Gone, or a zombie (dead, waiting on an init that may not reap it).
        let state = Command::new("ps")
            .args(["-o", "stat=", "-p", pid.trim()])
            .output()
            .unwrap();
        let state = String::from_utf8_lossy(&state.stdout);
        assert!(
            state.trim().is_empty() || state.trim_start().starts_with('Z'),
            "the child {} outlived the stopped run ({})",
            pid.trim(),
            state.trim()
        );
    }

    #[cfg(unix)]
    fn quick() -> Limits {
        Limits {
            timeout: Duration::from_millis(200),
            grace: Duration::from_millis(500),
            drain: Duration::from_millis(300),
        }
    }

    #[cfg(unix)]
    fn run_ready(cmd: Command, marker: &Path) -> (Ran, Duration) {
        let limits = quick();
        let mut ready_at = None;
        let ran = run_with_timeout(cmd, "airframe extends update".into(), limits, |started| {
            if ready_at.is_none() && marker.is_file() {
                ready_at = Some(Instant::now());
            }
            // The fixture must reach the state whose cleanup it exercises.
            // Still stop a broken fixture that never signals readiness.
            ready_at.map_or_else(
                || started.elapsed() >= Duration::from_secs(10),
                |at| at.elapsed() >= limits.timeout,
            )
        })
        .unwrap();
        let elapsed = ready_at
            .expect("process fixture never became ready")
            .elapsed();
        (ran, elapsed)
    }

    #[cfg(unix)]
    #[test]
    fn should_stop_what_a_run_started_when_it_takes_too_long() {
        let dir = TestDir::new();
        let root = std::fs::canonicalize(dir.path()).unwrap();
        // A child of the run's that holds its output open, as git would.
        // Delay startup beyond the short cleanup-test deadline to reproduce a
        // loaded runner that has not scheduled the shell yet.
        let exe = script(
            &dir,
            "sleep 0.4; echo started; sleep 30 & echo ready > ready; wait",
        );
        let (ran, elapsed) = run_ready(
            cli_command(&exe, &root, Action::Update, None),
            &root.join("ready"),
        );
        assert!(ran.timed_out);
        assert_eq!(ran.stdout, "started\n");
        assert!(elapsed < Duration::from_secs(3), "{elapsed:?}");
    }

    #[cfg(unix)]
    #[test]
    fn should_kill_a_run_that_ignores_being_told_to_stop_and_not_wait_on_its_leftovers() {
        let dir = TestDir::new();
        let root = std::fs::canonicalize(dir.path()).unwrap();
        // It ignores SIGTERM, and leaves a process in a group of its own (as git might) holding stderr open.
        let exe = script(
            &dir,
            r#"trap '' TERM; perl -e 'setpgrp(0,0); open(my $f, ">", "detached.pid.tmp") or die; print $f $$; close $f; rename("detached.pid.tmp", "detached.pid") or die; sleep 30' & sleep 30"#,
        );
        let (ran, elapsed) = run_ready(
            cli_command(&exe, &root, Action::Update, None),
            &root.join("detached.pid"),
        );
        // This fixture intentionally leaves a separate process group alive to
        // exercise the bounded drain. Reap the test-owned child afterward.
        let pid = std::fs::read_to_string(root.join("detached.pid")).unwrap();
        let pid: u32 = pid.parse().unwrap();
        assert!(pid > 0);
        let _ = Command::new("kill")
            .args(["-KILL", &pid.to_string()])
            .status();
        assert!(ran.timed_out);
        assert!(elapsed < Duration::from_secs(3), "{elapsed:?}");
    }

    #[test]
    fn should_say_what_to_do_when_the_run_cannot_start() {
        let err = run(
            cli_command(
                Path::new("/nonexistent/airframe"),
                Path::new("/"),
                Action::Status,
                None,
            ),
            "airframe extends status".into(),
            LIMITS,
        )
        .unwrap_err();
        assert_eq!(err.name, "CliRunError");
        assert!(
            err.message.contains("Run it in a terminal"),
            "{}",
            err.message
        );
    }

    #[test]
    fn should_allow_cli_run_only_from_the_main_window() {
        use std::collections::BTreeMap;
        use tauri::ipc::Origin;
        use tauri::utils::acl::{capability::Capability, manifest::Manifest, resolved::Resolved};
        use tauri::utils::platform::Target;
        let manifests: BTreeMap<String, Manifest> =
            serde_json::from_str(include_str!("../gen/schemas/acl-manifests.json")).unwrap();
        let capabilities: BTreeMap<String, Capability> =
            serde_json::from_str(include_str!("../gen/schemas/capabilities.json")).unwrap();
        let resolved = Resolved::resolve(&manifests, capabilities, Target::current()).unwrap();
        let authority = tauri::runtime_authority!(manifests, resolved);
        assert!(authority
            .resolve_access("cli_run", "main", "main", &Origin::Local)
            .is_some());
        assert!(authority
            .resolve_access("cli_run", "other", "other", &Origin::Local)
            .is_none());
        let remote = Origin::Remote {
            url: "https://example.invalid".parse().unwrap(),
        };
        assert!(authority
            .resolve_access("cli_run", "main", "main", &remote)
            .is_none());
    }
}
