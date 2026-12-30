//! The server the app runs when the library lives on this computer.

use std::io::{BufRead, BufReader, Read};
use std::net::{TcpListener, TcpStream};
use std::path::PathBuf;
use std::process::{Child, Command, Stdio};
use std::sync::{Arc, Mutex};
use std::time::Duration;

use gtk4::{gio, glib};

const PORT: u16 = 8484;

pub struct Local {
    child: Child,
    port: u16,
    pub data: PathBuf,
    last: Arc<Mutex<String>>,
    pub url: String,
}

/// The server shipped with the app, else one on the path.
fn program() -> PathBuf {
    std::env::current_exe()
        .ok()
        .and_then(|exe| Some(exe.parent()?.join("atrilo")))
        .filter(|p| p.is_file())
        .unwrap_or_else(|| "atrilo".into())
}

fn data_dir() -> PathBuf {
    glib::user_data_dir().join("atrilo")
}

impl Local {
    pub fn start(phone: bool) -> Result<Self, String> {
        // The same port each time keeps you signed in; another if it is taken.
        let port = TcpListener::bind(("127.0.0.1", PORT))
            .or_else(|_| TcpListener::bind(("127.0.0.1", 0)))
            .and_then(|l| l.local_addr())
            .map_err(|e| {
                eprintln!("atrilo: no address is free: {e}");
                "Atrilo could not start. Restart the computer, then open Atrilo again.".to_string()
            })?
            .port();
        let data = data_dir();
        let mut command = Command::new(program());
        command
            .arg("-listen")
            .arg(format!("127.0.0.1:{port}"))
            .arg("-data")
            .arg(&data)
            .arg("-stop-with-stdin")
            .env("ATRILO_INSTALL", "app")
            .stdin(Stdio::piped())
            .stdout(Stdio::null())
            .stderr(Stdio::piped());
        if phone {
            command.arg("-tailscale");
        }
        let mut child = command.spawn().map_err(|e| {
            eprintln!("atrilo: the server did not start: {e}");
            "Atrilo could not start. Install it again.".to_string()
        })?;
        let last = Arc::new(Mutex::new(String::new()));
        if let Some(err) = child.stderr.take() {
            watch(err, last.clone());
        }
        Ok(Self {
            child,
            port,
            data,
            last,
            url: format!("http://127.0.0.1:{port}"),
        })
    }

    /// Whether to stay when closed, as chosen in Settings. Off unless chosen.
    pub fn keeps_running(&self) -> bool {
        std::fs::read_to_string(self.data.join("background")).is_ok_and(|s| s.starts_with("on"))
    }

    pub fn ready(&mut self) -> bool {
        !self.stopped()
            && TcpStream::connect_timeout(
                &([127, 0, 0, 1], self.port).into(),
                Duration::from_millis(100),
            )
            .is_ok()
    }

    pub fn stopped(&mut self) -> bool {
        !matches!(self.child.try_wait(), Ok(None))
    }

    pub fn problem(&self) -> String {
        let last = self.last.lock().map(|l| l.clone()).unwrap_or_default();
        if last.is_empty() {
            "Atrilo could not start. Restart the computer, then open Atrilo again.".into()
        } else {
            last
        }
    }

    /// The code that makes the first account, so it need not be typed.
    pub fn setup_code(&self) -> Option<String> {
        let code = std::fs::read_to_string(self.data.join("setup-code")).ok()?;
        let code = code.trim();
        code.chars()
            .all(|c| c.is_ascii_alphanumeric() || c == '-')
            .then(|| code.to_string())
    }
}

/// Keeps what went wrong for the first screen, and opens Tailscale's sign-in page.
fn watch(err: impl Read + Send + 'static, last: Arc<Mutex<String>>) {
    std::thread::spawn(move || {
        let mut opened = false;
        for line in BufReader::new(err).lines().map_while(Result::ok) {
            eprintln!("{line}");
            if let Some(at) = line.find("https://login.tailscale.com/")
                && !opened
            {
                opened = true;
                let url = line[at..].split_whitespace().next().unwrap_or_default();
                let _ = gio::AppInfo::launch_default_for_uri(url, None::<&gio::AppLaunchContext>);
            }
            // Only lines written for people are shown to them.
            if let Some(problem) = line.strip_prefix("problem: ")
                && let Ok(mut l) = last.lock()
            {
                *l = problem.to_string();
            }
        }
    });
}

impl Drop for Local {
    fn drop(&mut self) {
        // Closing its input asks it to stop cleanly, voice and audio tools too.
        drop(self.child.stdin.take());
        for _ in 0..40 {
            if self.stopped() {
                return;
            }
            std::thread::sleep(Duration::from_millis(100));
        }
        let _ = self.child.kill();
        let _ = self.child.wait();
    }
}
