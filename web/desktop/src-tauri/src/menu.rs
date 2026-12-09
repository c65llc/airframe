// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//! The app's native menu, which holds the app's two commands of its own:
//! Check for Updates… (update.rs) and Install Command Line Tools… (cli.rs).
//! Neither involves the page.
//!
//! - **macOS**: Tauri's standard menu, with the two after About in the
//!   Airframe menu.
//! - **Windows and Linux**: a menu bar with one menu, Help, holding the
//!   two. Before, these had no menu bar, so Check for Updates… could only
//!   be reached by opening the app again.

#[cfg(target_os = "macos")]
use tauri::menu::PredefinedMenuItem;
#[cfg(not(target_os = "macos"))]
use tauri::menu::Submenu;
use tauri::menu::{IsMenuItem, Menu, MenuItem};
use tauri::{AppHandle, Runtime};

/// entries is the menu's own items, as (id, label), in order.
pub fn entries() -> [(&'static str, &'static str); 2] {
    [
        (crate::update::ID_CHECK, "Check for Updates…"),
        (crate::cli::ID_INSTALL, "Install Command Line Tools…"),
    ]
}

fn items<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Vec<MenuItem<R>>> {
    entries()
        .iter()
        .map(|(id, label)| MenuItem::with_id(app, *id, *label, true, None::<&str>))
        .collect()
}

/// build is the app's menu on this OS.
#[cfg(target_os = "macos")]
pub fn build<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Menu<R>> {
    let menu = Menu::default(app)?;
    if let Some(app_menu) = menu.items()?.first().and_then(|k| k.as_submenu().cloned()) {
        let made = items(app)?;
        let separator = PredefinedMenuItem::separator(app)?;
        let mut ours: Vec<&dyn IsMenuItem<R>> =
            made.iter().map(|i| i as &dyn IsMenuItem<R>).collect();
        ours.push(&separator);
        app_menu.insert_items(&ours, 1)?;
    }
    Ok(menu)
}

/// build is the app's menu on this OS.
#[cfg(not(target_os = "macos"))]
pub fn build<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Menu<R>> {
    let made = items(app)?;
    let ours: Vec<&dyn IsMenuItem<R>> = made.iter().map(|i| i as &dyn IsMenuItem<R>).collect();
    let help = Submenu::with_items(app, "Help", true, &ours)?;
    Menu::with_items(app, &[&help])
}

/// on_event runs what the menu entry of id names, if it is one of ours.
pub fn on_event<R: Runtime>(app: &AppHandle<R>, id: &str) {
    if id == crate::update::ID_CHECK {
        crate::update::check(app, true);
    } else if id == crate::cli::ID_INSTALL {
        crate::cli::install(app);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_menu_checks_for_updates_then_installs_the_command_line_tools() {
        assert_eq!(
            entries(),
            [
                ("check-updates", "Check for Updates…"),
                ("install-cli", "Install Command Line Tools…"),
            ]
        );
    }
}
