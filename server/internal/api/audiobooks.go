package api

// Audiobooks of one's own: MP3 or M4B, or a zip of them.

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"atrilo/internal/audio"
	"atrilo/internal/book"
)

// audioFormat names FFmpeg's reader for a file that starts like this.
func audioFormat(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte("ID3")), len(head) > 1 && head[0] == 0xff && head[1]&0xe6 == 0xe2:
		return "mp3"
	case len(head) >= 12 && string(head[4:8]) == "ftyp":
		return "mov"
	}
	return ""
}

var audioExt = map[string]string{".mp3": "mp3", ".m4a": "mov", ".m4b": "mov"}

// audioEntries are a zip's recordings, in the order their names count.
func audioEntries(z *zip.Reader) []*zip.File {
	var out []*zip.File
	for _, f := range z.File {
		if f.Name == "META-INF/container.xml" {
			return nil // an EPUB
		}
		if audioExt[strings.ToLower(path.Ext(f.Name))] != "" && !strings.HasPrefix(path.Base(f.Name), ".") {
			out = append(out, f)
		}
	}
	slices.SortFunc(out, func(a, b *zip.File) int { return natural(a.Name, b.Name) })
	return out
}

// natural compares names so that 2 comes before 10.
func natural(a, b string) int {
	for a != "" && b != "" {
		na, nb := digits(a), digits(b)
		if na > 0 && nb > 0 {
			x, y := strings.TrimLeft(a[:na], "0"), strings.TrimLeft(b[:nb], "0")
			if len(x) != len(y) {
				return len(x) - len(y)
			}
			if c := strings.Compare(x, y); c != 0 {
				return c
			}
			a, b = a[na:], b[nb:]
			continue
		}
		x, y := unicode.ToLower(rune(a[0])), unicode.ToLower(rune(b[0]))
		if x != y {
			return int(x - y)
		}
		a, b = a[1:], b[1:]
	}
	return len(a) - len(b)
}

func digits(s string) (n int) {
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return n
}

func isAudioZip(f *os.File, size int64) bool {
	z, err := zip.NewReader(f, size)
	return err == nil && len(audioEntries(z)) > 0
}

type part struct {
	file, title string
	start, long float64
}

func (s *Server) addAudio(w http.ResponseWriter, r *http.Request, u *User, hash, name, tmp, format string) error {
	res, err := s.Store.DB.Exec("INSERT INTO books(user_id, title, author, format, hash, blocks, words) VALUES (?, ?, '', 'audio', ?, 0, 0)", u.ID, name, hash)
	if err != nil {
		return err
	}
	bid, err := res.LastInsertId()
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done {
			s.Store.DB.Exec("DELETE FROM books WHERE id = ?", bid)
			s.removeBookFiles(bid)
		}
	}()
	dir := s.Store.BookDir(bid)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	files, err := unpackAudio(dir, tmp, name, format)
	if err != nil {
		return err
	}
	var parts []part
	var title, author string
	var cover []byte
	for _, f := range files {
		info, err := s.Player.Probe(r.Context(), filepath.Join(dir, f.file), audioExt[path.Ext(f.file)])
		if err != nil {
			return bad("%v", err)
		}
		if title == "" {
			title, author = info.Title, info.Author
		}
		if cover == nil {
			cover = info.Cover
		}
		chapters := info.Chapters
		if len(chapters) < 2 {
			label := f.title
			if len(files) == 1 {
				label = ""
			}
			chapters = []audio.Chapter{{Title: label, Start: 0, End: info.Seconds}}
		}
		for i, c := range chapters {
			end := info.Seconds
			if i+1 < len(chapters) {
				end = chapters[i+1].Start
			}
			if end-c.Start >= 0.5 {
				parts = append(parts, part{f.file, c.Title, c.Start, end - c.Start})
			}
		}
	}
	if len(parts) == 0 {
		return bad("there is no audio in that file")
	}
	if title == "" {
		title = strings.TrimSuffix(name, path.Ext(name))
	}
	at := 0
	for i, p := range parts {
		long := max(1, int(math.Round(p.long)))
		if p.title == "" {
			p.title = "Part " + strconv.Itoa(i+1)
		}
		if _, err := s.Store.DB.Exec("INSERT INTO tracks(book_id, n, file, start) VALUES (?,?,?,?)", bid, i, p.file, p.start); err != nil {
			return err
		}
		if _, err := s.Store.DB.Exec("INSERT INTO chapters(book_id, n, title, first, count, words) VALUES (?,?,?,?,?,?)", bid, i, p.title, at, long, long*165/60); err != nil {
			return err
		}
		at += long
	}
	small, palette := book.Cover(cover)
	coverName := ""
	if small != nil {
		if err := os.WriteFile(filepath.Join(dir, "cover.jpg"), small, 0o600); err != nil {
			return err
		}
		coverName = "cover.jpg"
	}
	// The same pace as a narrator, so "time left" comes out right.
	if _, err := s.Store.DB.Exec("UPDATE books SET title = ?, author = ?, cover = ?, palette = ?, blocks = ?, words = ? WHERE id = ?",
		title, author, coverName, palette, at, at*165/60, bid); err != nil {
		return err
	}
	done = true
	if err := s.arrived(u.ID, bid); err != nil {
		return err
	}
	row, err := s.ownedID(u, bid)
	if err != nil {
		return err
	}
	match, err := s.matching(u.ID, row.Title)
	if err != nil {
		return err
	}
	return reply(w, struct {
		bookRow
		Match *matched `json:"match,omitempty"`
	}{row, match})
}

type unpacked struct{ file, title string }

// unpackAudio puts the upload's recordings in dir under names of our own.
func unpackAudio(dir, tmp, name, format string) ([]unpacked, error) {
	if format != "" {
		file := "001.mp3"
		if format == "mov" {
			file = "001.m4a"
		}
		return []unpacked{{file, strings.TrimSuffix(name, path.Ext(name))}}, os.Rename(tmp, filepath.Join(dir, file))
	}
	z, err := zip.OpenReader(tmp)
	if err != nil {
		return nil, bad("that zip cannot be read")
	}
	defer z.Close()
	entries := audioEntries(&z.Reader)
	if len(entries) > 2000 {
		return nil, bad("that zip has too many files")
	}
	left := int64(maxAudiobook)
	var out []unpacked
	for i, e := range entries {
		ext := strings.ToLower(path.Ext(e.Name))
		file := strconv.Itoa(1000 + i)[1:] + ext
		if i >= 999 {
			file = strconv.Itoa(i+1) + ext
		}
		in, err := e.Open()
		if err != nil {
			return nil, bad("that zip cannot be read")
		}
		to, err := os.OpenFile(filepath.Join(dir, file), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			in.Close()
			return nil, err
		}
		n, err := io.Copy(to, io.LimitReader(in, left+1))
		in.Close()
		if err := errors.Join(err, to.Close()); err != nil {
			return nil, bad("that zip cannot be read")
		}
		if left -= n; left < 0 {
			return nil, bad("that audiobook is larger than 2 GB")
		}
		out = append(out, unpacked{file, strings.TrimSuffix(path.Base(e.Name), path.Ext(e.Name))})
	}
	return out, nil
}

type matched struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// plain keeps the letters and digits of a title, up to any subtitle.
func plain(title string) string {
	title, _, _ = strings.Cut(title, ":")
	title, _, _ = strings.Cut(title, "(")
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, title)
}

// matching finds the book an audiobook of this title would read.
func (s *Server) matching(uid int64, title string) (*matched, error) {
	rows, err := s.Store.DB.Query("SELECT id, title FROM books WHERE user_id = ? AND format != 'audio' AND id NOT IN (SELECT book_id FROM recordings)", uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	want := plain(title)
	for rows.Next() {
		var m matched
		if err := rows.Scan(&m.ID, &m.Title); err != nil {
			return nil, err
		}
		if want != "" && plain(m.Title) == want {
			return &m, nil
		}
	}
	return nil, rows.Err()
}

// track sends one chapter's file; several chapters may share it.
func (s *Server) track(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var file string
	if err := s.Store.DB.QueryRow("SELECT file FROM tracks WHERE book_id = ? AND n = ?", b.ID, id(r, "n")).Scan(&file); err != nil {
		return err
	}
	w.Header().Set("Content-Type", map[string]string{".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".m4b": "audio/mp4"}[path.Ext(file)])
	w.Header().Set("Cache-Control", "private, max-age=86400")
	http.ServeFile(w, r, filepath.Join(s.Store.BookDir(b.ID), file))
	return nil
}

type trackRow struct {
	File  string  `json:"file"`
	Start float64 `json:"start"`
}

func (s *Server) tracks(bookID int64) ([]trackRow, error) {
	rows, err := s.Store.DB.Query("SELECT file, start FROM tracks WHERE book_id = ? ORDER BY n", bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []trackRow
	for rows.Next() {
		var t trackRow
		if err := rows.Scan(&t.File, &t.Start); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// putRecording puts an audiobook together with the book it reads.
func (s *Server) putRecording(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct{ Audio int64 }
	if err := read(w, r, &in); err != nil {
		return err
	}
	a, err := s.ownedID(u, in.Audio)
	if err != nil {
		return err
	}
	if a.Format != "audio" || b.Format == "audio" {
		return bad("put an audiobook together with a book that has text")
	}
	if _, err := s.Store.DB.Exec("INSERT OR REPLACE INTO recordings(audio_id, book_id) VALUES (?, ?)", a.ID, b.ID); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) unjoin(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("DELETE FROM recordings WHERE book_id = ?", b.ID); err != nil {
		return err
	}
	return ok(w)
}
