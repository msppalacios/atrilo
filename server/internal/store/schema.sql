CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  pass TEXT NOT NULL,
  owner INTEGER NOT NULL DEFAULT 0,
  may_share INTEGER NOT NULL DEFAULT 1, -- may use the owner's shared services
  created INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS sessions (
  id INTEGER PRIMARY KEY,
  hash TEXT NOT NULL UNIQUE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  device TEXT NOT NULL,
  created INTEGER NOT NULL DEFAULT (unixepoch()),
  seen INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS invites (
  hash TEXT PRIMARY KEY,
  expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS settings (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  value TEXT NOT NULL,
  PRIMARY KEY (user_id, key)
);
CREATE TABLE IF NOT EXISTS books (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  author TEXT NOT NULL,
  format TEXT NOT NULL,
  hash TEXT NOT NULL,
  cover TEXT NOT NULL DEFAULT '',
  palette TEXT NOT NULL DEFAULT '',
  shelf TEXT NOT NULL DEFAULT 'reading' CHECK (shelf IN ('reading','want','finished')),
  fiction INTEGER NOT NULL DEFAULT 1,
  blocks INTEGER NOT NULL,
  words INTEGER NOT NULL,
  position INTEGER NOT NULL DEFAULT 0,
  added INTEGER NOT NULL DEFAULT (unixepoch()),
  opened INTEGER NOT NULL DEFAULT 0,
  UNIQUE (user_id, hash)
);
CREATE TABLE IF NOT EXISTS chapters (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  n INTEGER NOT NULL,
  title TEXT NOT NULL,
  first INTEGER NOT NULL,
  count INTEGER NOT NULL,
  words INTEGER NOT NULL,
  PRIMARY KEY (book_id, n)
);
CREATE TABLE IF NOT EXISTS blocks (
  id INTEGER PRIMARY KEY,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  n INTEGER NOT NULL,
  kind TEXT NOT NULL,
  text TEXT NOT NULL,
  src TEXT NOT NULL DEFAULT '',
  UNIQUE (book_id, n)
);
CREATE VIRTUAL TABLE IF NOT EXISTS blocks_fts USING fts5(text, content='blocks', content_rowid='id', tokenize='porter unicode61');
CREATE TRIGGER IF NOT EXISTS blocks_ai AFTER INSERT ON blocks BEGIN
  INSERT INTO blocks_fts(rowid, text) VALUES (new.id, new.text);
END;
CREATE TRIGGER IF NOT EXISTS blocks_ad AFTER DELETE ON blocks BEGIN
  INSERT INTO blocks_fts(blocks_fts, rowid, text) VALUES ('delete', old.id, old.text);
END;
CREATE TABLE IF NOT EXISTS underlines (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  block INTEGER NOT NULL,
  text TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT '',
  created INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS echoes (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  question TEXT NOT NULL,
  text TEXT NOT NULL,
  created INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS messages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  role TEXT NOT NULL,
  content TEXT NOT NULL,
  attached TEXT NOT NULL DEFAULT '',
  created INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE TABLE IF NOT EXISTS summaries (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  chapter INTEGER NOT NULL,
  text TEXT NOT NULL,
  PRIMARY KEY (book_id, chapter)
);
CREATE TABLE IF NOT EXISTS services (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('chat','voice')),
  provider TEXT NOT NULL,
  url TEXT NOT NULL,
  key BLOB,
  model TEXT NOT NULL DEFAULT '',
  shared INTEGER NOT NULL DEFAULT 0,
  UNIQUE (user_id, kind)
);
CREATE TABLE IF NOT EXISTS usage (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  day TEXT NOT NULL,
  amount INTEGER NOT NULL,
  PRIMARY KEY (user_id, kind, day)
);
CREATE TABLE IF NOT EXISTS reading_days (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day TEXT NOT NULL,
  PRIMARY KEY (user_id, day)
);
-- Titles someone wants to read and has no file for.
CREATE TABLE IF NOT EXISTS wants (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  author TEXT NOT NULL DEFAULT '',
  source TEXT NOT NULL DEFAULT '' -- who it came from, where someone sent it
);
-- One person's underline or echo, copied to another: words, never the book.
CREATE TABLE IF NOT EXISTS sent (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  from_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  to_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  title TEXT NOT NULL,
  author TEXT NOT NULL,
  text TEXT NOT NULL,
  created INTEGER NOT NULL DEFAULT (unixepoch())
);
-- How one book is read, where it differs from the person's settings.
CREATE TABLE IF NOT EXISTS book_settings (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  value TEXT NOT NULL,
  PRIMARY KEY (book_id, key)
);
CREATE TABLE IF NOT EXISTS characters (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  about TEXT NOT NULL DEFAULT '',
  gender TEXT NOT NULL DEFAULT '',
  chapter INTEGER NOT NULL, -- first met here; not shown before
  voice TEXT NOT NULL DEFAULT '', -- chosen by the reader
  UNIQUE (book_id, name COLLATE NOCASE)
);
-- Who says the q-th quotation of a paragraph. 0 is the narrator.
CREATE TABLE IF NOT EXISTS speakers (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  block INTEGER NOT NULL,
  q INTEGER NOT NULL,
  character_id INTEGER NOT NULL,
  PRIMARY KEY (book_id, block, q)
);
CREATE TABLE IF NOT EXISTS cast_done (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  chapter INTEGER NOT NULL,
  PRIMARY KEY (book_id, chapter)
);
-- One part of an audiobook of one's own. A book of format 'audio' counts its
-- place in seconds, so blocks is its length and a chapter starts at a second.
CREATE TABLE IF NOT EXISTS tracks (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  n INTEGER NOT NULL,
  file TEXT NOT NULL,
  start REAL NOT NULL, -- where the chapter begins inside the file
  PRIMARY KEY (book_id, n)
);
-- An audiobook put together with the book it reads.
CREATE TABLE IF NOT EXISTS recordings (
  audio_id INTEGER PRIMARY KEY REFERENCES books(id) ON DELETE CASCADE,
  book_id INTEGER NOT NULL UNIQUE REFERENCES books(id) ON DELETE CASCADE
);
-- A page someone wants to find again.
CREATE TABLE IF NOT EXISTS bookmarks (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  block INTEGER NOT NULL,
  created INTEGER NOT NULL DEFAULT (unixepoch()),
  UNIQUE (user_id, book_id, block)
);
-- Where each passage of a book lies among meanings. Made again when missing.
CREATE TABLE IF NOT EXISTS passages (
  book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
  first INTEGER NOT NULL,
  vector BLOB NOT NULL,
  PRIMARY KEY (book_id, first)
);
