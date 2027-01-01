//! Atrilo for Linux: a window around the system web view. It signs in to a
//! server, or keeps the library on this computer by running one beside it.

mod config;
mod server;

use std::cell::{Cell, RefCell};
use std::rc::Rc;

use config::Config;
use gtk4::prelude::*;
use gtk4::{Application, ApplicationWindow, gio, glib};
use webkit6::prelude::*;
use webkit6::{NavigationPolicyDecision, PolicyDecisionType, WebView};

const ID: &str = "io.github.msppalacios.Atrilo";
const CHOOSE: &str = include_str!("../../web/dist-shell/choose.html");

struct Shell {
    window: ApplicationWindow,
    view: WebView,
    server: RefCell<Option<server::Local>>,
    /// The address whose pages belong in this window.
    origin: RefCell<String>,
    updating: Cell<bool>,
    /// The first screen has just shown what Atrilo does, so the page after it need not.
    told: Cell<bool>,
}

fn main() -> glib::ExitCode {
    // WebKitGTK ships with HLS, the streaming format Atrilo uses, turned off.
    // SAFETY: nothing else is running yet, so no other thread reads the environment.
    unsafe { std::env::set_var("WEBKIT_GST_ENABLE_HLS_SUPPORT", "1") };

    let app = Application::builder().application_id(ID).build();
    let shell: Rc<RefCell<Option<Rc<Shell>>>> = Rc::default();
    let held = shell.clone();
    app.connect_activate(move |app| {
        let existing = held.borrow().clone();
        match existing {
            // Opening Atrilo again shows the window that is already there.
            Some(shell) => shell.window.present(),
            None => *held.borrow_mut() = Some(build(app)),
        }
    });
    let code = app.run();
    if let Some(shell) = shell.borrow().as_ref() {
        shell.server.borrow_mut().take(); // stops the server
    }
    code
}

fn build(app: &Application) -> Rc<Shell> {
    // The pages are dark, so the window's buttons are drawn for dark too.
    if let Some(settings) = gtk4::Settings::default() {
        settings.set_gtk_application_prefer_dark_theme(true);
    }
    let view = WebView::new();
    view.set_background_color(&gtk4::gdk::RGBA::BLACK);
    if let Some(settings) = WebViewExt::settings(&view) {
        // Installed with the package source, the app can update itself.
        let sources = [
            "/etc/apt/sources.list.d/atrilo.sources",
            "/etc/yum.repos.d/atrilo.repo",
        ];
        let updates = if sources.iter().any(|f| std::path::Path::new(f).exists()) {
            " AtriloUpdates"
        } else {
            ""
        };
        let agent = settings.user_agent().unwrap_or_default();
        let version = env!("CARGO_PKG_VERSION");
        settings.set_user_agent(Some(&format!(
            "{agent} AtriloApp/{version} (linux) AtriloWays{updates}"
        )));
    }
    let window = ApplicationWindow::builder()
        .application(app)
        .title("Atrilo")
        .default_width(1180)
        .default_height(780)
        .child(&edge_to_edge(&view))
        .build();
    // No title bar of its own: the page reaches the top edge.
    let hidden = gtk4::Box::new(gtk4::Orientation::Horizontal, 0);
    hidden.set_visible(false);
    window.set_titlebar(Some(&hidden));
    let shell = Rc::new(Shell {
        window,
        view,
        server: RefCell::default(),
        origin: RefCell::default(),
        updating: Cell::default(),
        told: Cell::default(),
    });

    links(&shell);
    unreachable(&shell);
    downloads(&shell);
    actions(app, &shell);

    // Closing stops everything, unless the owner chose otherwise.
    let held = shell.clone();
    shell.window.connect_close_request(move |window| {
        let serving = held
            .server
            .borrow()
            .as_ref()
            .is_some_and(|s| s.keeps_running());
        if serving {
            window.set_visible(false);
            glib::Propagation::Stop
        } else {
            glib::Propagation::Proceed
        }
    });

    start(&shell, Config::load());
    shell.window.present();
    shell
}

/// The page, with the window's buttons over its top right corner and a strip
/// along the top that moves the window.
fn edge_to_edge(view: &WebView) -> gtk4::Overlay {
    let overlay = gtk4::Overlay::new();
    overlay.set_child(Some(view));
    let strip = gtk4::WindowHandle::new();
    let space = gtk4::Box::new(gtk4::Orientation::Horizontal, 0);
    space.set_height_request(32);
    strip.set_child(Some(&space));
    strip.set_valign(gtk4::Align::Start);
    overlay.add_overlay(&strip);
    let buttons = gtk4::WindowControls::new(gtk4::PackType::End);
    buttons.set_halign(gtk4::Align::End);
    buttons.set_valign(gtk4::Align::Start);
    buttons.set_margin_top(6);
    buttons.set_margin_end(8);
    overlay.add_overlay(&buttons);
    overlay
}

fn start(shell: &Rc<Shell>, config: Config) {
    match config {
        Config::Unset => greet(shell),
        Config::Server(url) => open(shell, &url, &url),
        Config::Local { phone } => {
            // One that is already running has to be gone first.
            shell.server.borrow_mut().take();
            match server::Local::start(phone) {
                Ok(local) => {
                    let url = local.url.clone();
                    *shell.server.borrow_mut() = Some(local);
                    wait(shell, url);
                }
                Err(problem) => choose(shell, &problem),
            }
        }
    }
}

/// The first start: the greeting, then where the books are.
fn greet(shell: &Shell) {
    shell.origin.borrow_mut().clear();
    shell.view.load_html(CHOOSE, None);
}

/// Loads the first screen, with what went wrong if something did.
fn choose(shell: &Shell, problem: &str) {
    let note = format!(
        "<p class=\"problem\" role=\"alert\">{}</p>",
        glib::markup_escape_text(problem)
    );
    shell.origin.borrow_mut().clear();
    shell.view.load_html(
        &CHOOSE
            .replacen("<!--problem-->", &note, 1)
            .replacen("<body data-first>", "<body>", 1),
        None,
    );
}

fn open(shell: &Shell, origin: &str, url: &str) {
    *shell.origin.borrow_mut() = origin.to_string();
    shell.view.load_uri(url);
}

/// Waits for the local server to answer, without freezing the window.
fn wait(shell: &Rc<Shell>, url: String) {
    let shell = shell.clone();
    let mut tries = 0;
    glib::timeout_add_local(std::time::Duration::from_millis(150), move || {
        tries += 1;
        let mut server = shell.server.borrow_mut();
        let Some(local) = server.as_mut() else {
            return glib::ControlFlow::Break;
        };
        if local.ready() {
            let page = match local.setup_code() {
                Some(code) => format!(
                    "{url}/#code={code}{}",
                    if shell.told.take() { "&told" } else { "" }
                ),
                None => url.clone(),
            };
            drop(server);
            open(&shell, &url, &page);
        } else if local.stopped() || tries > 200 {
            let problem = local.problem();
            server.take();
            drop(server);
            choose(&shell, &problem);
        } else {
            return glib::ControlFlow::Continue;
        }
        glib::ControlFlow::Break
    });
}

/// Keeps Atrilo's pages in the window and sends every other link to the browser.
fn links(shell: &Rc<Shell>) {
    let held = shell.clone();
    shell.view.connect_decide_policy(move |_, decision, kind| {
        if !matches!(
            kind,
            PolicyDecisionType::NavigationAction | PolicyDecisionType::NewWindowAction
        ) {
            return false;
        }
        let Some(navigation) = decision.downcast_ref::<NavigationPolicyDecision>() else {
            return false;
        };
        let uri = navigation
            .navigation_action()
            .and_then(|a| a.request())
            .and_then(|r| r.uri())
            .unwrap_or_default();
        if let Some(wanted) = uri.strip_prefix("atrilo://") {
            decision.ignore();
            // The ways out of the sign-in screen.
            if !held.origin.borrow().is_empty() {
                match wanted.trim_end_matches('/') {
                    "choose" => {
                        held.server.borrow_mut().take();
                        choose(&held, "");
                        return true;
                    }
                    "reset" => {
                        new_password(&held);
                        return true;
                    }
                    "fresh" => {
                        empty_library(&held);
                        return true;
                    }
                    "quit" => {
                        if let Some(app) = held.window.application() {
                            app.quit();
                        }
                        return true;
                    }
                    _ => {}
                }
            }
            // Settings offers the update; the system asks for the password.
            if wanted.starts_with("update") {
                if !held.origin.borrow().is_empty() {
                    update(&held);
                }
                return true;
            }
            // Only the first screen may change where the books are.
            // A second click while the first is starting does nothing.
            if held.origin.borrow().is_empty() && held.server.borrow().is_none() {
                chosen(&held, wanted);
            }
            return true;
        }
        let origin = held.origin.borrow().clone();
        let ours = !origin.is_empty() && (uri == origin || uri.starts_with(&format!("{origin}/")));
        if ours && kind == PolicyDecisionType::NavigationAction {
            return false;
        }
        if uri.starts_with("about:") || uri.starts_with("blob:") || uri.starts_with("data:") {
            return false;
        }
        decision.ignore();
        if uri.starts_with("https://") || uri.starts_with("http://") {
            gtk4::UriLauncher::new(&uri).launch(Some(&held.window), gio::Cancellable::NONE, |_| {});
        }
        true
    });
}

fn chosen(shell: &Rc<Shell>, wanted: &str) {
    let Some(config) = Config::from_link(wanted) else {
        return;
    };
    if let Err(problem) = config.save() {
        eprintln!("atrilo: the choice was not saved: {problem}");
    }
    shell.told.set(wanted.ends_with("&told=1"));
    start(shell, config);
}

/// Asks the person at this computer before doing something.
fn confirm(shell: &Rc<Shell>, title: &str, detail: &str, action: &str, then: Action) {
    let held = shell.clone();
    gtk4::AlertDialog::builder()
        .message(title)
        .detail(detail)
        .buttons(["Cancel", action])
        .cancel_button(0)
        .modal(true)
        .build()
        .choose(Some(&shell.window), gio::Cancellable::NONE, move |answer| {
            if matches!(answer, Ok(1)) {
                then(&held);
            }
        });
}

/// Opens the page that sets a new password, with a code only this app could
/// have left for the server.
fn new_password(shell: &Rc<Shell>) {
    if shell.server.borrow().is_none() {
        return;
    }
    confirm(
        shell,
        "Choose a new password?",
        "Everyone signed in as the owner is signed out.",
        "Continue",
        Box::new(|shell| {
            let Some((data, url)) = shell
                .server
                .borrow()
                .as_ref()
                .map(|s| (s.data.clone(), s.url.clone()))
            else {
                return;
            };
            let code = format!(
                "{}{}",
                glib::uuid_string_random(),
                glib::uuid_string_random()
            );
            if let Err(problem) = private_file(&data.join("reset-code"), &code) {
                eprintln!("atrilo: no reset code was written: {problem}");
                return;
            }
            open(shell, &url, &format!("{url}/reset#{code}"));
        }),
    );
}

fn private_file(path: &std::path::Path, text: &str) -> std::io::Result<()> {
    use std::io::Write;
    use std::os::unix::fs::OpenOptionsExt;
    std::fs::OpenOptions::new()
        .write(true)
        .create(true)
        .truncate(true)
        .mode(0o600)
        .open(path)?
        .write_all(text.as_bytes())
}

/// Sets the library aside, under another name, and starts again.
fn empty_library(shell: &Rc<Shell>) {
    let Some(data) = shell.server.borrow().as_ref().map(|s| s.data.clone()) else {
        return;
    };
    let mut old = data.with_file_name("atrilo old");
    let mut n = 2;
    while old.exists() {
        old = data.with_file_name(format!("atrilo old {n}"));
        n += 1;
    }
    let name = old.file_name().unwrap_or_default().to_string_lossy();
    let detail =
        format!("Your books and accounts are kept in the folder “{name}”, beside the new one.");
    confirm(
        shell,
        "Start with an empty library?",
        &detail,
        "Start over",
        Box::new(move |shell| {
            shell.server.borrow_mut().take();
            if let Err(problem) = std::fs::rename(&data, &old) {
                eprintln!("atrilo: the library was not moved: {problem}");
                return choose(
                    shell,
                    "Your library could not be moved. Nothing was changed.",
                );
            }
            // The downloaded voice moves along, so it is not downloaded twice.
            let _ = std::fs::create_dir_all(&data);
            let _ = std::fs::rename(old.join("voice"), data.join("voice"));
            if let Err(problem) = Config::Unset.save() {
                eprintln!("atrilo: the choice was not saved: {problem}");
            }
            greet(shell);
        }),
    );
}

/// Installs the new version, then starts it.
fn update(shell: &Rc<Shell>) {
    if shell.updating.replace(true) {
        return;
    }
    let run = ["pkexec", "/usr/lib/atrilo/update"].map(std::ffi::OsStr::new);
    let process = match gio::Subprocess::newv(&run, gio::SubprocessFlags::NONE) {
        Ok(process) => process,
        Err(problem) => {
            shell.updating.set(false);
            return failed(shell, &problem.to_string());
        }
    };
    let shell = shell.clone();
    process
        .clone()
        .wait_check_async(gio::Cancellable::NONE, move |done| {
            shell.updating.set(false);
            match done {
                Ok(()) => restart(&shell),
                // 126: the password prompt was closed.
                Err(_) if process.has_exited() && process.exit_status() == 126 => {}
                Err(problem) => failed(&shell, &problem.to_string()),
            }
        });
}

fn failed(shell: &Shell, problem: &str) {
    eprintln!("atrilo: the update did not install: {problem}");
    gtk4::AlertDialog::builder()
        .message("The update did not install")
        .detail("Install it with your software updater.")
        .build()
        .show(Some(&shell.window));
}

fn restart(shell: &Rc<Shell>) {
    shell.server.borrow_mut().take();
    // After this one has gone, so the new one does not just raise its window.
    if let Err(problem) = std::process::Command::new("sh")
        .args(["-c", "sleep 2; exec /usr/lib/atrilo/atrilo-app"])
        .spawn()
    {
        eprintln!("atrilo: could not start again: {problem}");
    }
    if let Some(app) = shell.window.application() {
        app.quit();
    }
}

/// A server that cannot be reached leads back to the first screen, not to a
/// page of the web view's own.
fn unreachable(shell: &Rc<Shell>) {
    let held = shell.clone();
    shell.view.connect_load_failed(move |_, _, uri, error| {
        let ours = !held.origin.borrow().is_empty() && held.server.borrow().is_none();
        if !ours || error.matches(webkit6::NetworkError::Cancelled) {
            return false;
        }
        eprintln!("atrilo: {uri} was not reached: {error}");
        choose(
            &held,
            "That server cannot be reached. Check the address and your connection.",
        );
        true
    });
}

/// Saves what the page offers for download, such as a share card.
fn downloads(shell: &Rc<Shell>) {
    let Some(session) = shell.view.network_session() else {
        return;
    };
    session.connect_download_started(|_, download| {
        download.connect_decide_destination(|download, suggested| {
            let dir = glib::user_special_dir(glib::UserDirectory::Downloads)
                .unwrap_or_else(glib::home_dir);
            let name = std::path::Path::new(suggested)
                .file_name()
                .map(|n| n.to_string_lossy().into_owned())
                .unwrap_or_else(|| "atrilo".into());
            let mut path = dir.join(&name);
            let mut n = 2;
            while path.exists() {
                path = dir.join(format!("{n}-{name}"));
                n += 1;
            }
            download.set_destination(&path.to_string_lossy());
            true
        });
    });
}

type Action = Box<dyn Fn(&Rc<Shell>)>;

fn actions(app: &Application, shell: &Rc<Shell>) {
    let add = |name: &str, key: &str, run: Action| {
        let action = gio::SimpleAction::new(name, None);
        let held = shell.clone();
        action.connect_activate(move |_, _| run(&held));
        app.add_action(&action);
        app.set_accels_for_action(&format!("app.{name}"), &[key]);
    };
    add(
        "quit",
        "<Control>q",
        Box::new(|s| {
            if let Some(app) = s.window.application() {
                app.quit();
            }
        }),
    );
    add("reload", "<Control>r", Box::new(|s| s.view.reload()));
    // Start over, to move from one place for the books to another.
    add(
        "choose",
        "<Control><Shift>o",
        Box::new(|s| {
            s.server.borrow_mut().take();
            choose(s, "");
        }),
    );
}
