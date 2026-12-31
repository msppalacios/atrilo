//! Where the books are, remembered between starts.

use std::path::PathBuf;

use gtk4::glib;

#[derive(Debug, PartialEq)]
pub enum Config {
    Unset,
    Server(String),
    Local { phone: bool },
}

impl Config {
    fn path() -> PathBuf {
        glib::user_config_dir().join("atrilo").join("app")
    }

    pub fn load() -> Self {
        std::fs::read_to_string(Self::path())
            .ok()
            .and_then(|s| Self::parse(s.trim()))
            .unwrap_or(Self::Unset)
    }

    pub fn save(&self) -> std::io::Result<()> {
        let line = match self {
            Self::Unset => String::new(),
            Self::Server(url) => format!("server {url}"),
            Self::Local { phone: true } => "local phone".into(),
            Self::Local { phone: false } => "local".into(),
        };
        let path = Self::path();
        if let Some(dir) = path.parent() {
            std::fs::create_dir_all(dir)?;
        }
        std::fs::write(path, line)
    }

    fn parse(line: &str) -> Option<Self> {
        match line.split_once(' ') {
            Some(("server", url)) if safe(url) => Some(Self::Server(url.into())),
            Some(("local", "phone")) => Some(Self::Local { phone: true }),
            None if line == "local" => Some(Self::Local { phone: false }),
            _ => None,
        }
    }

    /// Reads a choice made on the first screen.
    pub fn from_link(link: &str) -> Option<Self> {
        let (what, query) = link.split_once('?')?;
        let (key, value) = query.split('&').next()?.split_once('=')?;
        match (what.trim_end_matches('/'), key) {
            ("local", "phone") => Some(Self::Local {
                phone: value == "1",
            }),
            ("server", "url") => {
                let url = glib::Uri::unescape_string(value, None::<&str>)?;
                safe(&url).then(|| Self::Server(url.into()))
            }
            _ => None,
        }
    }
}

/// A web address, nothing that could reach a file or run something.
fn safe(url: &str) -> bool {
    (url.starts_with("https://") || url.starts_with("http://")) && !url.contains(['\n', ' ', '"'])
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn choices() {
        assert_eq!(
            Config::from_link("server?url=https%3A%2F%2Fbooks.example.com"),
            Some(Config::Server("https://books.example.com".into()))
        );
        assert_eq!(
            Config::from_link("local?phone=1"),
            Some(Config::Local { phone: true })
        );
        assert_eq!(
            Config::from_link("local?phone=0&told=1"),
            Some(Config::Local { phone: false })
        );
        assert_eq!(
            Config::from_link("server?url=http%3A%2F%2F192.0.2.10%3A8484"),
            Some(Config::Server("http://192.0.2.10:8484".into()))
        );
        assert_eq!(Config::from_link("server?url=file%3A%2F%2F%2Fetc"), None);
        assert_eq!(Config::parse("local"), Some(Config::Local { phone: false }));
        assert_eq!(Config::parse("server javascript:alert(1)"), None);
    }
}
