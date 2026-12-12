// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//! Updates. The updater itself is shared by the three uijig desktop apps and
//! lives in tarmac (tarmac_desktop::update, pinned in Cargo.toml): it reads
//! the newest release's latest.json, asks before downloading, checks the
//! signature, tries a broken download again, offers to move a translocated
//! or disk-image app to Applications (tarmac_desktop::relocate) and asks
//! again before it restarts to install. This file says only what is
//! Airframe's own: its name, where the user checks again (the Airframe menu
//! on macOS, Help elsewhere: menu.rs), its releases page and the environment
//! variable that turns the launch check off.

use tarmac_desktop::update::App;
use tauri::{AppHandle, Runtime};

/// The id of the Check for Updates… menu entry.
pub use tarmac_desktop::update::ID_CHECK;

/// Airframe, as the update dialogs say it.
static APP: App = App {
    name: "Airframe",
    check_again: if cfg!(target_os = "macos") {
        "from Airframe → Check for Updates…"
    } else {
        "from Help → Check for Updates…"
    },
    releases: "https://github.com/c65llc/airframe/releases",
    opt_out: "AIRFRAME_NO_UPDATE_CHECK",
};

/// check looks for an update without waiting for it. manual is whether the
/// user asked (the menu): only then does it say there is none, or why it
/// could not look.
pub fn check<R: Runtime>(app: &AppHandle<R>, manual: bool) {
    tarmac_desktop::update::check(&APP, app, manual);
}

#[cfg(test)]
mod tests {
    use super::*;
    use tarmac_desktop::update::failed;

    #[test]
    fn a_failure_names_this_apps_menu_and_releases() {
        let text = failed(&APP, "check for updates", "timed out", true);
        assert!(
            text.contains(&format!("try again {}, ", APP.check_again)),
            "{text}"
        );
        assert!(
            text.contains("https://github.com/c65llc/airframe/releases"),
            "{text}"
        );
        assert!(APP.check_again.starts_with("from "), "{}", APP.check_again);
    }
}
