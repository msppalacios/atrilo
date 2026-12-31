package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"atrilo/internal/book"
)

const (
	maxUpload    = 200 << 20
	maxAudiobook = 2 << 30
)

type bookRow struct {
	ID       int64           `json:"id"`
	Title    string          `json:"title"`
	Author   string          `json:"author"`
	Format   string          `json:"format"`
	Cover    bool            `json:"cover"`
	Palette  json.RawMessage `json:"palette,omitempty"`
	Shelf    string          `json:"shelf"`
	Fiction  bool            `json:"fiction"`
	Changed  bool            `json:"changed,omitempty"` // details differ from the file's own
	Blocks   int             `json:"blocks"`
	Words    int             `json:"words"`
	Position int             `json:"position"`
	Opened   int64           `json:"opened"`
	Added    int64           `json:"added"`
	Finished int64           `json:"finished,omitempty"`
	// Recording is the audiobook put together with this book, and Of the book
	// this audiobook reads.
	Recording int64 `json:"recording,omitempty"`
	Of        int64 `json:"of,omitempty"`
}

const bookColumns = `id, title, author, format, cover, palette, shelf, fiction, blocks, words, position, opened, added, finished,
	coalesce((SELECT audio_id FROM recordings WHERE book_id = books.id), 0),
	coalesce((SELECT book_id FROM recordings WHERE audio_id = books.id), 0), was != ''`

func scanBook(row interface{ Scan(...any) error }) (b bookRow, err error) {
	var cover, palette string
	err = row.Scan(&b.ID, &b.Title, &b.Author, &b.Format, &cover, &palette, &b.Shelf, &b.Fiction, &b.Blocks, &b.Words, &b.Position, &b.Opened, &b.Added, &b.Finished, &b.Recording, &b.Of, &b.Changed)
	b.Cover = cover != ""
	if palette != "" {
		b.Palette = json.RawMessage(palette)
	}
	return b, err
}

// owned returns the book only if it belongs to u. Every book route goes through it.
func (s *Server) owned(r *http.Request, u *User) (bookRow, error) {
	return s.ownedID(u, id(r, "id"))
}

func (s *Server) ownedID(u *User, bookID int64) (bookRow, error) {
	b, err := scanBook(s.Store.DB.QueryRow("SELECT "+bookColumns+" FROM books WHERE id = ? AND user_id = ?", bookID, u.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return b, errNotFound
	}
	return b, err
}

func (s *Server) books(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query("SELECT "+bookColumns+" FROM books WHERE user_id = ? ORDER BY opened DESC, added DESC, id DESC", u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []bookRow{}
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

func (s *Server) addBook(w http.ResponseWriter, r *http.Request, u *User) error {
	// The body is the file itself; its name comes in the query. It goes to disk
	// first: an audiobook can be larger than memory.
	tmp, err := os.CreateTemp(s.Store.Dir, "upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, h), http.MaxBytesReader(w, r.Body, maxAudiobook))
	if err != nil {
		return bad("that file did not arrive whole, or is larger than 2 GB")
	}
	hash := hex.EncodeToString(h.Sum(nil))
	// One heavy import at a time, once the file is here: a slow upload must not
	// hold up everyone else's.
	s.import1.Lock()
	defer s.import1.Unlock()
	var existing int64
	if err := s.Store.DB.QueryRow("SELECT id FROM books WHERE user_id = ? AND hash = ?", u.ID, hash).Scan(&existing); err == nil {
		b, err := s.ownedID(u, existing)
		if err != nil {
			return err
		}
		return reply(w, b)
	}
	name := filepath.Base(r.URL.Query().Get("name"))
	head := make([]byte, 12)
	n, _ := tmp.ReadAt(head, 0)
	head = head[:n]
	if format := audioFormat(head); format != "" || isAudioZip(tmp, size) {
		return s.addAudio(w, r, u, hash, name, tmp.Name(), format)
	}
	if size > maxUpload {
		return bad("that file is too large (the limit is 200 MB)")
	}
	data, err := os.ReadFile(tmp.Name())
	if err != nil {
		return err
	}
	b, err := book.Parse(r.Context(), data, name)
	if errors.Is(err, book.ErrNotABook) {
		return fail{http.StatusUnsupportedMediaType, "Atrilo reads EPUB and PDF books with text in them, and audiobooks in MP3 or M4B"}
	}
	if err != nil {
		return err
	}
	bid, err := s.saveBook(u.ID, hash, b, data)
	if err != nil {
		return err
	}
	if err := s.arrived(u.ID, bid); err != nil {
		return err
	}
	row, err := s.ownedID(u, bid)
	if err != nil {
		return err
	}
	return reply(w, row)
}

func (s *Server) saveBook(uid int64, hash string, b *book.Book, original []byte) (int64, error) {
	var total int
	for _, c := range b.Chapters {
		total += len(c.Blocks)
	}
	cover, palette := book.Cover(b.Cover)
	coverName := ""
	if cover != nil {
		coverName = "cover.jpg"
	}
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	res, err := tx.Exec("INSERT INTO books(user_id, title, author, format, hash, cover, palette, blocks, words, fiction, checked, colors) VALUES (?,?,?,?,?,?,?,?,?,?,1,2)",
		uid, b.Title, b.Author, b.Format, hash, coverName, palette, total, b.Words(), b.Fiction())
	if err != nil {
		return 0, err
	}
	bid, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	dir := s.Store.BookDir(bid)
	done := false
	defer func() {
		if !done {
			os.RemoveAll(dir)
		}
	}()
	if err := os.MkdirAll(filepath.Join(dir, "img"), 0o700); err != nil {
		return 0, err
	}
	files := map[string][]byte{"original." + b.Format: original}
	if cover != nil {
		files["cover.jpg"] = cover
	}
	for name, data := range b.Images {
		files[filepath.Join("img", name)] = data
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			return 0, err
		}
	}
	ins, err := tx.Prepare("INSERT INTO blocks(book_id, n, kind, text, src) VALUES (?,?,?,?,?)")
	if err != nil {
		return 0, err
	}
	n := 0
	for i, c := range b.Chapters {
		words := 0
		first := n
		for _, bl := range c.Blocks {
			if bl.Kind != "img" {
				words += len(strings.Fields(bl.Text))
			}
			if _, err := ins.Exec(bid, n, bl.Kind, bl.Text, bl.Src); err != nil {
				return 0, err
			}
			n++
		}
		if _, err := tx.Exec("INSERT INTO chapters(book_id, n, title, first, count, words) VALUES (?,?,?,?,?,?)", bid, i, c.Title, first, len(c.Blocks), words); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	done = true
	return bid, nil
}

type chapterRow struct {
	N     int    `json:"n"`
	Title string `json:"title"`
	First int    `json:"first"`
	Count int    `json:"count"`
	Words int    `json:"words"`
}

func (s *Server) getBook(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	rows, err := s.Store.DB.Query("SELECT n, title, first, count, words FROM chapters WHERE book_id = ? ORDER BY n", b.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	chapters := []chapterRow{}
	for rows.Next() {
		var c chapterRow
		if err := rows.Scan(&c.N, &c.Title, &c.First, &c.Count, &c.Words); err != nil {
			return err
		}
		chapters = append(chapters, c)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	tracks, err := s.tracks(b.ID)
	if err != nil {
		return err
	}
	own, err := s.bookSettings(b.ID)
	if err != nil {
		return err
	}
	return reply(w, struct {
		bookRow
		Chapters []chapterRow `json:"chapters"`
		Tracks   []trackRow   `json:"tracks,omitempty"`
		// Short says the person reads this one in short.
		Short bool `json:"short,omitempty"`
	}{b, chapters, tracks, own["short"] == "yes" && !b.Fiction})
}

func (s *Server) patchBook(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct {
		Title, Author, Shelf *string
		Fiction              *bool
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	if in.Title != nil || in.Author != nil {
		if err := s.remember(b.ID); err != nil {
			return err
		}
	}
	set := func(column string, v any) error {
		_, err := s.Store.DB.Exec("UPDATE books SET "+column+" = ? WHERE id = ?", v, b.ID)
		return err
	}
	for column, v := range map[string]*string{"title": in.Title, "author": in.Author} {
		if v == nil {
			continue
		}
		t := strings.Join(strings.Fields(*v), " ")
		if t == "" || len(t) > 600 {
			return bad("the %s cannot be empty", column)
		}
		if err := set(column, t); err != nil {
			return err
		}
	}
	if in.Shelf != nil {
		if *in.Shelf != "reading" && *in.Shelf != "want" && *in.Shelf != "finished" {
			return bad("unknown shelf")
		}
		if err := set("shelf", *in.Shelf); err != nil {
			return err
		}
		// When it was finished, once, for the year's count.
		if _, err := s.Store.DB.Exec("UPDATE books SET finished = iif(shelf = 'finished', iif(finished = 0, unixepoch(), finished), 0) WHERE id = ?", b.ID); err != nil {
			return err
		}
	}
	if in.Fiction != nil {
		if err := set("fiction", *in.Fiction); err != nil {
			return err
		}
		if err := set("checked", true); err != nil {
			return err
		}
	}
	return ok(w)
}

// remember keeps a book's own title and author from before the first change.
func (s *Server) remember(id int64) error {
	_, err := s.Store.DB.Exec("UPDATE books SET was = json_object('title', title, 'author', author) WHERE id = ? AND was = ''", id)
	return err
}

// The cover the file came with, set aside before the first change of cover. An
// empty file means it came with none.
const firstCover = "cover.first.jpg"

func (s *Server) putCover(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	raw, err := picture(w, r)
	if err != nil {
		return err
	}
	small, palette := book.Cover(raw)
	if small == nil {
		return bad("that file is not a picture Atrilo can read")
	}
	dir := s.Store.BookDir(b.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	current, first := filepath.Join(dir, "cover.jpg"), filepath.Join(dir, firstCover)
	if _, err := os.Stat(first); errors.Is(err, os.ErrNotExist) {
		old := []byte{}
		if b.Cover {
			if old, err = os.ReadFile(current); err != nil {
				return err
			}
		}
		if err := os.WriteFile(first, old, 0o600); err != nil {
			return err
		}
	}
	if err := s.remember(b.ID); err != nil {
		return err
	}
	if err := os.WriteFile(current, small, 0o600); err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("UPDATE books SET cover = 'cover.jpg', palette = ? WHERE id = ?", palette, b.ID); err != nil {
		return err
	}
	return ok(w)
}

// original puts a book's title, author and cover back as the file had them.
func (s *Server) original(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec(`UPDATE books SET title = json_extract(was, '$.title'), author = json_extract(was, '$.author'), was = ''
		WHERE id = ? AND was != ''`, b.ID); err != nil {
		return err
	}
	dir := s.Store.BookDir(b.ID)
	old, err := os.ReadFile(filepath.Join(dir, firstCover))
	if errors.Is(err, os.ErrNotExist) {
		return ok(w)
	}
	if err != nil {
		return err
	}
	cover, palette := "", ""
	if len(old) > 0 {
		_, palette = book.Cover(old)
		cover = "cover.jpg"
		if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), old, 0o600); err != nil {
			return err
		}
	}
	if _, err := s.Store.DB.Exec("UPDATE books SET cover = ?, palette = ? WHERE id = ?", cover, palette, b.ID); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, firstCover)); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) bookIDs(uid int64) ([]int64, error) {
	rows, err := s.Store.DB.Query("SELECT id FROM books WHERE user_id = ?", uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var n int64
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *Server) removeBookFiles(ids ...int64) {
	for _, n := range ids {
		os.RemoveAll(s.Store.BookDir(n))
	}
}

func (s *Server) deleteBook(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("DELETE FROM books WHERE id = ?", b.ID); err != nil {
		return err
	}
	s.removeBookFiles(b.ID)
	return ok(w)
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	if !b.Cover {
		return errNotFound
	}
	// The cover can be changed, so a browser asks each time whether it has.
	w.Header().Set("Cache-Control", "private, no-cache")
	http.ServeFile(w, r, filepath.Join(s.Store.BookDir(b.ID), "cover.jpg"))
	return nil
}

// coverTiny gives the cover's pixels, few enough to read. A page cannot safely
// read them from the picture itself: Safari's engine can stop for 15 seconds
// when it is asked to, and that ends whatever is playing.
func (s *Server) coverTiny(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	if !b.Cover {
		return errNotFound
	}
	path := filepath.Join(s.Store.BookDir(b.ID), "cover.jpg")
	at, err := os.Stat(path)
	if err != nil {
		return err
	}
	kept := filepath.Join(s.Store.BookDir(b.ID), "cover.tiny")
	if have, err := os.Stat(kept); err != nil || !have.ModTime().Equal(at.ModTime()) {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		tiny := book.Tiny(data)
		if tiny == nil {
			return errNotFound
		}
		if err := os.WriteFile(kept, tiny, 0o600); err != nil {
			return err
		}
		if err := os.Chtimes(kept, at.ModTime(), at.ModTime()); err != nil {
			return err
		}
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeFile(w, r, kept)
	return nil
}

var imageName = regexp.MustCompile(`^[0-9]+\.(jpg|png|gif|webp)$`)

func (s *Server) image(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if !imageName.MatchString(name) {
		return errNotFound
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, filepath.Join(s.Store.BookDir(b.ID), "img", name))
	return nil
}

type blockRow struct {
	N    int    `json:"n"`
	Kind string `json:"kind"`
	Text string `json:"text"`
	Src  string `json:"src,omitempty"`
}

func (s *Server) blocks(bookID int64, chapter int) ([]blockRow, error) {
	rows, err := s.Store.DB.Query(`SELECT b.n, b.kind, b.text, b.src FROM chapters c JOIN blocks b ON b.book_id = c.book_id AND b.n >= c.first AND b.n < c.first + c.count
		WHERE c.book_id = ? AND c.n = ? ORDER BY b.n`, bookID, chapter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []blockRow{}
	for rows.Next() {
		var b blockRow
		if err := rows.Scan(&b.N, &b.Kind, &b.Text, &b.Src); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, errNotFound
	}
	return out, nil
}

// blocksFrom returns the text from block n on, until there are enough words.
func (s *Server) blocksFrom(bookID int64, n, words int) ([]blockRow, error) {
	rows, err := s.Store.DB.Query("SELECT n, kind, text FROM blocks WHERE book_id = ? AND n >= ? AND kind != 'img' ORDER BY n", bookID, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []blockRow
	for total := 0; total < words && rows.Next(); {
		var b blockRow
		if err := rows.Scan(&b.N, &b.Kind, &b.Text); err != nil {
			return nil, err
		}
		total += len(strings.Fields(b.Text))
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Server) chapter(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	blocks, err := s.blocks(b.ID, int(id(r, "n")))
	if err != nil {
		return err
	}
	return reply(w, blocks)
}

func (s *Server) position(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct {
		Block int
		// Set by a player: whether the book is being heard.
		Playing *bool
		// Seconds read or heard since the last save, as the page measured them.
		Spent int64
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	if in.Block < 0 || in.Block >= b.Blocks {
		return bad("that place is not in the book")
	}
	if _, err := s.Store.DB.Exec("UPDATE books SET position = ?, opened = unixepoch(), shelf = iif(shelf = 'want', 'reading', shelf) WHERE id = ?", in.Block, b.ID); err != nil {
		return err
	}
	// The page knows what was read or heard. Two pages open at once, or a wrong
	// one, still cannot count more than the time that has passed.
	spent := s.within(u.ID, in.Spent)
	// Opening a book is not reading it: a day begins with the first minutes spent.
	if spent > 0 {
		goal, err := s.goal(u.ID)
		if err != nil {
			return err
		}
		if _, err := s.Store.DB.Exec(`INSERT INTO reading_days(user_id, day, seconds, book_id, goal) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(user_id, day) DO UPDATE SET seconds = seconds + excluded.seconds, book_id = excluded.book_id, goal = excluded.goal`, u.ID, today(), spent, b.ID, goal); err != nil {
			return err
		}
	}
	if err := s.follow(u, b, in.Block); err != nil {
		return err
	}
	if in.Playing != nil && s.hear(u, b.ID, r.UserAgent(), *in.Playing) {
		return reply(w, map[string]bool{"pause": true})
	}
	return ok(w)
}

// longest is the most seconds one save may count, for the first one of a while.
const longest = 150

// within holds seconds to those that have passed since the person's last ones.
func (s *Server) within(uid, seconds int64) int64 {
	if seconds <= 0 {
		return 0
	}
	now := time.Now()
	most := int64(longest)
	if last, ok := s.seen.Swap(uid, now); ok {
		// Rounded up: a page rounds its own seconds.
		most = min(most, int64(now.Sub(last.(time.Time)).Seconds())+1)
	}
	return min(seconds, most)
}

// ftsQuery quotes each word, so nothing a person types is query syntax.
func ftsQuery(q, join string) string {
	var parts []string
	for _, w := range strings.FieldsFunc(q, func(r rune) bool { return !isWordRune(r) }) {
		if len([]rune(w)) > 2 && len(parts) < 12 {
			parts = append(parts, strconv.Quote(w))
		}
	}
	return strings.Join(parts, join)
}

// find matches paragraphs up to block last.
func (s *Server) find(bookID int64, query string, last, limit int) ([]blockRow, error) {
	out := []blockRow{}
	if query == "" {
		return out, nil
	}
	rows, err := s.Store.DB.Query(`SELECT b.n, b.kind, b.text FROM blocks_fts f JOIN blocks b ON b.id = f.rowid
		WHERE blocks_fts MATCH ? AND b.book_id = ? AND b.n <= ? ORDER BY rank LIMIT ?`, query, bookID, last, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var b blockRow
		if err := rows.Scan(&b.N, &b.Kind, &b.Text); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *Server) search(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	hits, err := s.find(b.ID, ftsQuery(r.URL.Query().Get("q"), " "), b.Blocks, 40)
	if err != nil {
		return err
	}
	return reply(w, hits)
}

// days are those on which the person read for as long as they meant to.
func (s *Server) days(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query("SELECT day FROM reading_days WHERE user_id = ? AND seconds >= goal * 60 ORDER BY day DESC LIMIT 400", u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}
