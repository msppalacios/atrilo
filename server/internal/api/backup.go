package api

import (
	"archive/zip"
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// A backup is the whole library: every account, its books and the key that
// protects service keys. Speech and voices are made again, so they stay behind.
func (s *Server) writeBackup(w io.Writer) error { return s.writeLibrary(w, func(moving) {}) }

// moving is how much of the library has been sent to a new server.
type moving struct {
	// Records are the accounts, notes, chats and places: one database.
	Records bool `json:"records"`
	Books   int  `json:"books"`
	Total   int  `json:"total"`
}

// writeLibrary writes a backup and tells how far it has come.
func (s *Server) writeLibrary(w io.Writer, tell func(moving)) error {
	tmp, err := os.MkdirTemp(s.Store.Dir, "upload-backup-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	// A whole copy of the database, taken while it is in use.
	db := filepath.Join(tmp, "atrilo.db")
	if _, err := s.Store.DB.Exec("VACUUM INTO ?", db); err != nil {
		return err
	}
	key, err := s.Store.Key()
	if err != nil {
		return err
	}
	z := zip.NewWriter(w)
	add := func(name, path string) error {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		// Audio and books are compressed already.
		out, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store, Modified: time.Now()})
		if err != nil {
			return err
		}
		_, err = io.Copy(out, f)
		return err
	}
	if err := add("atrilo.db", db); err != nil {
		return err
	}
	out, err := z.Create("secret.key")
	if err != nil {
		return err
	}
	if _, err := out.Write(key); err != nil {
		return err
	}
	books := filepath.Join(s.Store.Dir, "books")
	entries, err := os.ReadDir(books)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	at := moving{Records: true, Total: len(entries)}
	tell(at)
	for _, e := range entries {
		err := filepath.WalkDir(filepath.Join(books, e.Name()), func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			rel, err := filepath.Rel(s.Store.Dir, path)
			if err != nil {
				return err
			}
			return add(filepath.ToSlash(rel), path)
		})
		if err != nil {
			return err
		}
		at.Books++
		tell(at)
	}
	return z.Close()
}

func (s *Server) backup(w http.ResponseWriter, _ *http.Request, u *User) error {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="atrilo-backup-`+today()+`.zip"`)
	w.Header().Set("Cache-Control", "no-store")
	if err := s.writeBackup(w); err != nil {
		return err
	}
	_, err := s.Store.DB.Exec("INSERT INTO settings(user_id, key, value) VALUES (?, 'backedUp', unixepoch()) ON CONFLICT DO UPDATE SET value = excluded.value", u.ID)
	return err
}

// aboutBackup says how large a backup is, what it holds, when the last one was
// made and what is not in that one yet.
func (s *Server) aboutBackup(w http.ResponseWriter, _ *http.Request, u *User) error {
	type holds struct {
		Books    int `json:"books"`
		Kept     int `json:"kept"`
		Chats    int `json:"chats"`
		Accounts int `json:"accounts"`
	}
	var out struct {
		Bytes int64 `json:"bytes"`
		Last  int64 `json:"last"`
		All   holds `json:"all"`
		New   holds `json:"new"`
	}
	err := s.Store.DB.QueryRow("SELECT CAST(value AS INTEGER) FROM settings WHERE user_id = ? AND key = 'backedUp'", u.ID).Scan(&out.Last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	count := func(h *holds, since int64) error {
		return s.Store.DB.QueryRow(`SELECT
			(SELECT count(*) FROM books WHERE added >= ?1),
			(SELECT count(*) FROM underlines WHERE created >= ?1) + (SELECT count(*) FROM echoes WHERE created >= ?1) + (SELECT count(*) FROM bookmarks WHERE created >= ?1),
			(SELECT count(*) FROM (SELECT DISTINCT user_id, book_id FROM messages WHERE created >= ?1)),
			(SELECT count(*) FROM users)`, since).Scan(&h.Books, &h.Kept, &h.Chats, &h.Accounts)
	}
	if err := errors.Join(count(&out.All, 0), count(&out.New, out.Last)); err != nil {
		return err
	}
	if err := s.Store.DB.QueryRow("SELECT page_count * page_size FROM pragma_page_count(), pragma_page_size()").Scan(&out.Bytes); err != nil {
		return err
	}
	err = filepath.WalkDir(filepath.Join(s.Store.Dir, "books"), func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		if info, err := d.Info(); err == nil {
			out.Bytes += info.Size()
		}
		return nil
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return reply(w, out)
}

// move sends the library to a new server, which takes it in place of its setup.
func (s *Server) move(w http.ResponseWriter, r *http.Request, _ *User) error {
	var in struct{ Address, Code string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	to, err := moveTo(in.Address)
	if err != nil {
		return bad("%s", err.Error())
	}
	if !s.moveLock.TryLock() {
		return fail{http.StatusConflict, "your library is already moving"}
	}
	defer s.moveLock.Unlock()
	s.moved.Store(&moving{})
	defer s.moved.Store(nil)
	pr, pw := io.Pipe()
	go func() { pw.CloseWithError(s.writeLibrary(pw, func(m moving) { s.moved.Store(&m) })) }()
	defer pr.Close()
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", to+"/api/restore", pr)
	if err != nil {
		return bad("that address does not look right")
	}
	req.Header.Set("Content-Type", "application/zip")
	req.Header.Set("X-Setup-Code", strings.TrimSpace(in.Code))
	// The library and its key go to the address typed and nowhere else.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return bad("the new server could not be reached; check the address and that it is running")
	}
	defer res.Body.Close()
	if res.StatusCode/100 != 2 {
		var out struct{ Error string }
		if json.NewDecoder(io.LimitReader(res.Body, 4<<10)).Decode(&out) != nil || out.Error == "" {
			return bad("the new server answered %s", res.Status)
		}
		return bad("%s", out.Error)
	}
	return ok(w)
}

// moveProgress says how far a running move has come.
func (s *Server) moveProgress(w http.ResponseWriter, _ *http.Request, _ *User) error {
	return reply(w, s.moved.Load())
}

// moveTo checks the address a library may be sent to: encrypted, unless it stays
// on this network.
func moveTo(address string) (string, error) {
	address = strings.TrimSpace(address)
	if !strings.Contains(address, "://") {
		address = "https://" + address
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", errors.New("that address does not look right")
	}
	if u.Scheme == "http" && !private(u.Hostname()) {
		return "", errors.New("the address must start with https://")
	}
	return u.Scheme + "://" + u.Host + strings.TrimRight(u.Path, "/"), nil
}

func private(host string) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return host == "localhost" || strings.HasSuffix(host, ".local")
	}
	// The last range is the one private networks such as Tailscale use.
	_, shared, _ := net.ParseCIDR("100.64.0.0/10")
	return ip.IsLoopback() || ip.IsPrivate() || shared.Contains(ip)
}

// restore fills a server that has no accounts from a backup. The setup code
// guards it, as it guards setup.
func (s *Server) restore(w http.ResponseWriter, r *http.Request) error {
	if !s.limiter.allow("setup " + client(r)) {
		return errSlow
	}
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(r.Header.Get("X-Setup-Code")), "-", ""))
	if s.SetupCode == "" || subtle.ConstantTimeCompare([]byte(code), []byte(strings.ReplaceAll(s.SetupCode, "-", ""))) != 1 {
		return bad("that setup code is not right; it is printed where Atrilo was started")
	}
	s.import1.Lock()
	defer s.import1.Unlock()
	tmp, err := os.MkdirTemp(s.Store.Dir, "upload-restore-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	file, err := os.Create(filepath.Join(tmp, "backup.zip"))
	if err != nil {
		return err
	}
	defer file.Close()
	size, err := io.Copy(file, r.Body)
	if err != nil {
		return err
	}
	if err := s.takeBackup(file, size, tmp); err != nil {
		return err
	}
	s.SetupCode = ""
	os.Remove(filepath.Join(s.Store.Dir, "setup-code"))
	return ok(w)
}

var errNotBackup = fail{http.StatusBadRequest, "that file is not an Atrilo backup"}

func (s *Server) takeBackup(file io.ReaderAt, size int64, tmp string) error {
	z, err := zip.NewReader(file, size)
	if err != nil {
		return errNotBackup
	}
	// Only the names a backup has, each to its own place inside tmp.
	for _, f := range z.File {
		name := f.Name
		if name != "atrilo.db" && name != "secret.key" && !(strings.HasPrefix(name, "books/") && filepath.IsLocal(name)) {
			return errNotBackup
		}
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() {
			return errNotBackup
		}
		dest := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			return errNotBackup
		}
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			in.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		if err = errors.Join(err, out.Close()); err != nil {
			return err
		}
	}
	key, err := os.ReadFile(filepath.Join(tmp, "secret.key"))
	if err != nil || len(key) != 32 {
		return errNotBackup
	}
	if _, err := os.Stat(filepath.Join(tmp, "atrilo.db")); err != nil {
		return errNotBackup
	}
	// Books first: if the database then fails, the files are only unused.
	books := filepath.Join(s.Store.Dir, "books")
	entries, err := os.ReadDir(filepath.Join(tmp, "books"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, e := range entries {
		os.RemoveAll(filepath.Join(books, e.Name()))
		if err := os.Rename(filepath.Join(tmp, "books", e.Name()), filepath.Join(books, e.Name())); err != nil {
			return err
		}
	}
	if err := copyRows(s.Store.DB, filepath.Join(tmp, "atrilo.db")); err != nil {
		return err
	}
	return s.Store.SetKey(key)
}

// Every table a library has, parents before those that point at them.
var tables = []string{"users", "invites", "settings", "books", "chapters", "blocks", "underlines", "echoes", "messages",
	"summaries", "services", "usage", "reading_days", "book_settings", "characters", "speakers", "cast_done", "tracks", "recordings", "wants", "sent", "bookmarks"}

// copyRows brings the rows of another library into this empty one, column by
// column, so a backup from an older version still fits.
func copyRows(db *sql.DB, from string) error {
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err := c.ExecContext(ctx, "ATTACH DATABASE ? AS old", from); err != nil {
		return errNotBackup
	}
	defer c.ExecContext(ctx, "DETACH DATABASE old")
	tx, err := c.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var users int
	if err := tx.QueryRow("SELECT count(*) FROM main.users").Scan(&users); err != nil {
		return err
	}
	if users > 0 {
		return fail{http.StatusConflict, "this library already has an owner"}
	}
	for _, t := range tables {
		rows, err := tx.Query("SELECT name FROM pragma_table_info(?, 'old') WHERE name IN (SELECT name FROM pragma_table_info(?, 'main'))", t, t)
		if err != nil {
			return errNotBackup
		}
		var cols []string
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				rows.Close()
				return err
			}
			// Our own column names, quoted; the other file's are only matched.
			cols = append(cols, `"`+strings.ReplaceAll(name, `"`, `""`)+`"`)
		}
		rows.Close()
		if len(cols) == 0 {
			continue
		}
		list := strings.Join(cols, ", ")
		if _, err := tx.Exec(fmt.Sprintf("INSERT INTO main.%s (%s) SELECT %s FROM old.%s", t, list, list, t)); err != nil {
			return fmt.Errorf("restoring %s: %w", t, err)
		}
	}
	return tx.Commit()
}
