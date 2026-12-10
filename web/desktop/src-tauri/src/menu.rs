// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

//! The app's native menu, which holds the app's own commands:
//! Check for Updates… (update.rs) and Install Command Line Tools… (cli.rs),
//! which never involve the page, and **Close Project** (Shift+Cmd/Ctrl+W),
//! which sends the page `menu-close` and goes back to the start screen, as
//! the project menu's Close Project does (@ruling:chrome-brand-on-start-only).
//!
//! - **macOS**: Tauri's standard menu, with the two commands after About in
//!   the Airframe menu, and Close Project at the top of File.
//! - **Windows and Linux**: a menu bar with File (Close Project) and Help
//!   (About, then the two commands).
//!
//! The About item (the app menu on macOS, Help elsewhere) is Tauri's
//! native About panel, given the version, copyright, license and website
//! (about_metadata): the version is there, and nowhere in the window
//! (@ruling:chrome-version-in-about).

#[cfg(target_os = "macos")]
use tauri::menu::MenuItemKind;
use tauri::menu::{AboutMetadata, IsMenuItem, Menu, MenuItem, PredefinedMenuItem, Submenu};
use tauri::{AppHandle, Emitter, Runtime};

/// The event File → Close Project sends the page.
pub const MENU_CLOSE: &str = "menu-close";

/// The About panel's website and copyright.
pub const WEBSITE: &str = "https://airframe.uijig.com";
pub const SOURCE: &str = "https://github.com/c65llc/airframe";
pub const COPYRIGHT: &str = "© 2026 C65 LLC";
pub const LICENSE: &str = "AGPL-3.0-only";

/// The window the page is in.
const MAIN_WINDOW: &str = "main";

const ID_CLOSE_PROJECT: &str = "close-project";

/// entries is the menu's own commands, as (id, label), in order.
pub fn entries() -> [(&'static str, &'static str); 2] {
    [
        (crate::update::ID_CHECK, "Check for Updates…"),
        (crate::cli::ID_INSTALL, "Install Command Line Tools…"),
    ]
}

/// close_entry is File's Close Project, as (id, label, accelerator).
pub fn close_entry() -> (&'static str, &'static str, &'static str) {
    (ID_CLOSE_PROJECT, "Close Project", "Shift+CmdOrCtrl+W")
}

/// page_event is the event the menu entry of id sends the page, if any.
pub fn page_event(id: &str) -> Option<&'static str> {
    (id == ID_CLOSE_PROJECT).then_some(MENU_CLOSE)
}

fn items<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Vec<MenuItem<R>>> {
    entries()
        .iter()
        .map(|(id, label)| MenuItem::with_id(app, *id, *label, true, None::<&str>))
        .collect()
}

fn close_item<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<MenuItem<R>> {
    let (id, label, accelerator) = close_entry();
    MenuItem::with_id(app, id, label, true, Some(accelerator))
}

/// about_metadata is what the native About panel shows: the app's name and
/// version, the copyright, the license and the website, with the source's
/// address as the comment.
pub fn about_metadata(name: &str, version: &str) -> AboutMetadata<'static> {
    AboutMetadata {
        name: Some(name.to_string()),
        version: Some(version.to_string()),
        short_version: about_build(),
        copyright: Some(COPYRIGHT.to_string()),
        license: Some(LICENSE.to_string()),
        website: Some(WEBSITE.to_string()),
        website_label: Some("airframe.uijig.com".to_string()),
        comments: Some(format!(
            "Design tokens, as typed source files.\nSource: {SOURCE}"
        )),
        credits: Some(format!("Source: {SOURCE}")),
        ..Default::default()
    }
}

/// about_build is the About panel's build, shown in brackets after the
/// version. macOS reads it from the bundle's CFBundleVersion when it is not
/// given, which Tauri sets to the version itself, so the panel said the
/// version twice ("1.2.3 (1.2.3)"); an empty build shows none. Elsewhere
/// muda puts any build in brackets after the version, so there is none.
fn about_build() -> Option<String> {
    cfg!(target_os = "macos").then(String::new)
}

/// is_about reports whether a predefined item labelled text is Tauri's About
/// (macOS, whose standard app menu has one to replace).
#[cfg_attr(not(target_os = "macos"), allow(dead_code))]
pub fn is_about(text: &str) -> bool {
    text.starts_with("About")
}

fn about<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<PredefinedMenuItem<R>> {
    let info = app.package_info();
    PredefinedMenuItem::about(
        app,
        None,
        Some(about_metadata(&info.name, &info.version.to_string())),
    )
}

/// build is the app's menu on this OS.
#[cfg(target_os = "macos")]
pub fn build<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Menu<R>> {
    let menu = Menu::default(app)?;
    let subs: Vec<Submenu<R>> = menu
        .items()?
        .iter()
        .filter_map(|k| k.as_submenu().cloned())
        .collect();
    if let Some(app_menu) = subs.first() {
        // About with the version, copyright, license and website, in place of Tauri's own.
        for (at, item) in app_menu.items()?.iter().enumerate() {
            if let MenuItemKind::Predefined(p) = item {
                if is_about(&p.text()?) {
                    app_menu.remove(p)?;
                    app_menu.insert(&about(app)?, at)?;
                    break;
                }
            }
        }
        let made = items(app)?;
        let separator = PredefinedMenuItem::separator(app)?;
        let mut ours: Vec<&dyn IsMenuItem<R>> =
            made.iter().map(|i| i as &dyn IsMenuItem<R>).collect();
        ours.push(&separator);
        app_menu.insert_items(&ours, 1)?;
    }
    for sub in &subs {
        if sub.text()? == "File" {
            let close = close_item(app)?;
            let separator = PredefinedMenuItem::separator(app)?;
            sub.insert_items(&[&close as &dyn IsMenuItem<R>, &separator], 0)?;
        }
    }
    Ok(menu)
}

/// build is the app's menu on this OS.
#[cfg(not(target_os = "macos"))]
pub fn build<R: Runtime>(app: &AppHandle<R>) -> tauri::Result<Menu<R>> {
    let close = close_item(app)?;
    let file = Submenu::with_items(app, "File", true, &[&close as &dyn IsMenuItem<R>])?;
    let about = about(app)?;
    let separator = PredefinedMenuItem::separator(app)?;
    let made = items(app)?;
    let mut ours: Vec<&dyn IsMenuItem<R>> = vec![&about, &separator];
    ours.extend(made.iter().map(|i| i as &dyn IsMenuItem<R>));
    let help = Submenu::with_items(app, "Help", true, &ours)?;
    Menu::with_items(app, &[&file, &help])
}

/// on_event runs what the menu entry of id names, if it is one of ours:
/// Close Project sends the page menu-close.
pub fn on_event<R: Runtime>(app: &AppHandle<R>, id: &str) {
    if id == crate::update::ID_CHECK {
        crate::update::check(app, true);
    } else if id == crate::cli::ID_INSTALL {
        crate::cli::install(app);
    } else if let Some(event) = page_event(id) {
        if let Err(e) = app.emit_to(MAIN_WINDOW, event, ()) {
            eprintln!("airframe: could not send {event}: {e}");
        }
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

    /// Close Project goes back to the start screen: the page closes the
    /// project on menu-close.
    #[test]
    fn close_project_sends_the_page_menu_close() {
        assert_eq!(
            close_entry(),
            ("close-project", "Close Project", "Shift+CmdOrCtrl+W")
        );
        assert_eq!(page_event(ID_CLOSE_PROJECT), Some("menu-close"));
        for none in [crate::update::ID_CHECK, crate::cli::ID_INSTALL, "quit", ""] {
            assert_eq!(page_event(none), None, "{none}");
        }
    }

    /// The version is in About, with the copyright, license and website.
    #[test]
    fn about_shows_the_version_copyright_license_and_website() {
        let meta = about_metadata("Airframe", "1.2.3");
        assert_eq!(meta.name.as_deref(), Some("Airframe"));
        assert_eq!(meta.version.as_deref(), Some("1.2.3"));
        // The version once: no build after it, on macOS an empty one.
        let build = meta.short_version.clone();
        if cfg!(target_os = "macos") {
            assert_eq!(build.as_deref(), Some(""));
        } else {
            assert_eq!(build, None);
        }
        assert_eq!(meta.copyright.as_deref(), Some("© 2026 C65 LLC"));
        assert_eq!(meta.license.as_deref(), Some("AGPL-3.0-only"));
        assert_eq!(meta.website.as_deref(), Some("https://airframe.uijig.com"));
        assert!(meta.comments.unwrap().contains(SOURCE));
        assert!(is_about("About Airframe"));
        assert!(!is_about("Quit Airframe"));
    }
}
