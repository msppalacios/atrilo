//! Spike: a GTK 4 window around the system web view, the shape of the Linux app.
//! With no argument it shows a blur-and-motion page; pass a URL to load that instead.

use gtk4::prelude::*;
use gtk4::{Application, ApplicationWindow, gio, glib};
use webkit6::WebView;
use webkit6::prelude::*;

fn main() -> glib::ExitCode {
    // WebKitGTK ships with HLS, the streaming format Atrilo uses, turned off.
    // SAFETY: nothing else is running yet, so no other thread reads the environment.
    unsafe { std::env::set_var("WEBKIT_GST_ENABLE_HLS_SUPPORT", "1") };
    let url = std::env::args().nth(1);
    let app = Application::builder()
        .application_id("io.github.msppalacios.AtriloSpike")
        .flags(gio::ApplicationFlags::NON_UNIQUE)
        .build();
    app.connect_activate(move |app| {
        let view = WebView::new();
        match &url {
            Some(url) => view.load_uri(url),
            None => view.load_html(include_str!("page.html"), None),
        }
        view.connect_load_changed(|_, event| {
            if event == webkit6::LoadEvent::Finished {
                println!("loaded");
            }
        });
        view.connect_web_process_terminated(|_, reason| {
            eprintln!("web process died: {reason:?}");
        });
        ApplicationWindow::builder()
            .application(app)
            .title("Atrilo window test")
            .default_width(1100)
            .default_height(720)
            .child(&view)
            .build()
            .present();
    });
    println!(
        "WebKitGTK {}.{}.{}",
        webkit6::functions::major_version(),
        webkit6::functions::minor_version(),
        webkit6::functions::micro_version()
    );
    app.run_with_args::<&str>(&[])
}
