package api

import (
	"cmp"
	"net/http"
	"slices"
	"strings"
)

type keptRow struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"` // underline, echo or bookmark
	Book    int64  `json:"book"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Block   int    `json:"block"`
	Short   bool   `json:"short,omitempty"` // from the book in short
	Text    string `json:"text"`
	Note    string `json:"note"`
	Color   string `json:"color,omitempty"` // of a highlight
	Asked   string `json:"question"`        // for an echo
	Chapter string `json:"chapter"`         // where it is; an echo is from no page
	Place   int    `json:"place"`           // its order in the book, -1 for an echo
	Created int64  `json:"created"`
}

func (s *Server) kept(w http.ResponseWriter, _ *http.Request, u *User) error {
	// A highlight from the book in short is numbered by its chapter.
	rows, err := s.Store.DB.Query(`
		SELECT k.id, k.kind, b.id, b.title, b.author, k.block, k.short, k.text, k.note, k.color, k.question, k.created,
			coalesce(c.title, ''), iif(k.kind = 'echo', -1, iif(k.short, coalesce(c.first, 0), k.block))
		FROM (
			SELECT id, 'underline' AS kind, book_id, block, short, text, note, color, '' AS question, created FROM underlines WHERE user_id = ?1
			UNION ALL
			SELECT id, 'echo', book_id, 0, 0, text, note, '', question, created FROM echoes WHERE user_id = ?1
			UNION ALL
			SELECT m.id, 'bookmark', m.book_id, m.block, 0, substr(coalesce((SELECT text FROM blocks WHERE book_id = m.book_id AND n >= m.block AND kind != 'img' ORDER BY n LIMIT 1), ''), 1, 320), '', '', '', m.created
			FROM bookmarks m WHERE m.user_id = ?1
		) k JOIN books b ON b.id = k.book_id
		LEFT JOIN chapters c ON c.book_id = k.book_id AND k.kind != 'echo' AND c.n = iif(k.short, k.block / 1000,
			(SELECT n FROM chapters WHERE book_id = k.book_id AND first <= k.block ORDER BY first DESC LIMIT 1))
		ORDER BY k.created DESC, k.id DESC`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []keptRow{}
	for rows.Next() {
		var k keptRow
		if err := rows.Scan(&k.ID, &k.Kind, &k.Book, &k.Title, &k.Author, &k.Block, &k.Short, &k.Text, &k.Note, &k.Color, &k.Asked, &k.Created, &k.Chapter, &k.Place); err != nil {
			return err
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

// The colors a highlight can have.
var inks = []string{"yellow", "green", "blue", "pink", "purple"}

func (s *Server) addUnderline(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Book  int64
		Block int
		Text  string
		Short bool // Block is a paragraph of the book in short
		Color string
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	if in.Color = cmp.Or(in.Color, inks[0]); !slices.Contains(inks, in.Color) {
		return bad("that is not a highlight color")
	}
	b, err := s.ownedID(u, in.Book)
	if err != nil {
		return err
	}
	var text string
	if in.Short {
		p, err := s.shortParagraph(b.ID, in.Block)
		if err != nil {
			return err
		}
		text = p.Text
	} else if text, err = s.paragraph(b.ID, in.Block); err != nil {
		return err
	}
	in.Text = strings.Join(strings.Fields(in.Text), " ")
	if in.Text == "" || !strings.Contains(text, in.Text) {
		return bad("select words from one paragraph")
	}
	n, err := s.mark(u.ID, b.ID, in.Block, in.Short, text, in.Text, in.Color)
	if err != nil {
		return err
	}
	return reply(w, map[string]int64{"id": n})
}

// mark highlights words of a paragraph. Words already highlighted, or touching
// a highlight, become one highlight with it, in the color chosen last: nothing is
// kept twice.
func (s *Server) mark(uid, bookID int64, block int, short bool, paragraph, words, color string) (int64, error) {
	paragraph = strings.Join(strings.Fields(paragraph), " ")
	from := strings.Index(paragraph, words)
	if from < 0 {
		return 0, bad("select words from one paragraph")
	}
	to := from + len(words)
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT id, text, note FROM underlines WHERE user_id = ? AND book_id = ? AND block = ? AND short = ? ORDER BY id", uid, bookID, block, short)
	if err != nil {
		return 0, err
	}
	type kept struct {
		id         int64
		text, note string
		from       int
	}
	var all []kept
	for rows.Next() {
		var k kept
		if err := rows.Scan(&k.id, &k.text, &k.note); err != nil {
			rows.Close()
			return 0, err
		}
		if k.from = strings.Index(paragraph, k.text); k.from >= 0 {
			all = append(all, k)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var joined []kept
	in := map[int64]bool{}
	// Joining one can make the stretch reach another.
	for grew := true; grew; {
		grew = false
		for _, k := range all {
			end := k.from + len(k.text)
			if !in[k.id] && from <= end+1 && k.from <= to+1 {
				from, to = min(from, k.from), max(to, end)
				in[k.id], grew = true, true
				joined = append(joined, k)
			}
		}
	}
	text := paragraph[from:to]
	if len(joined) == 0 {
		res, err := tx.Exec("INSERT INTO underlines(user_id, book_id, block, short, text, color) VALUES (?,?,?,?,?,?)", uid, bookID, block, short, text, color)
		if err != nil {
			return 0, err
		}
		n, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}
		return n, tx.Commit()
	}
	keep := slices.MinFunc(joined, func(a, b kept) int { return cmp.Compare(a.id, b.id) })
	var notes []string
	for _, k := range joined {
		if k.note != "" && !slices.Contains(notes, k.note) {
			notes = append(notes, k.note)
		}
		if k.id != keep.id {
			if _, err := tx.Exec("DELETE FROM underlines WHERE id = ?", k.id); err != nil {
				return 0, err
			}
		}
	}
	if _, err := tx.Exec("UPDATE underlines SET text = ?, note = ?, color = ? WHERE id = ?", text, strings.Join(notes, "\n\n"), color, keep.id); err != nil {
		return 0, err
	}
	return keep.id, tx.Commit()
}

// changeUnderline changes a highlight's note, its color, or both.
func (s *Server) changeUnderline(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Note, Color *string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if in.Note != nil {
		if len(*in.Note) > 4000 {
			return bad("that note is too long")
		}
		*in.Note = strings.TrimSpace(*in.Note)
	}
	if in.Color != nil && !slices.Contains(inks, *in.Color) {
		return bad("that is not a highlight color")
	}
	if err := changed(s.Store.DB.Exec("UPDATE underlines SET note = coalesce(?, note), color = coalesce(?, color) WHERE id = ? AND user_id = ?", in.Note, in.Color, id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) noteEcho(w http.ResponseWriter, r *http.Request, u *User) error {
	return s.setNote(w, r, u, "UPDATE echoes SET note = ? WHERE id = ? AND user_id = ?")
}

// setNote writes the person's note on something they kept.
func (s *Server) setNote(w http.ResponseWriter, r *http.Request, u *User, update string) error {
	var in struct{ Note string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if len(in.Note) > 4000 {
		return bad("that note is too long")
	}
	if err := changed(s.Store.DB.Exec(update, strings.TrimSpace(in.Note), id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) deleteUnderline(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := changed(s.Store.DB.Exec("DELETE FROM underlines WHERE id = ? AND user_id = ?", id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}

// addEcho keeps one of the person's own chat answers.
func (s *Server) addEcho(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Message int64 }
	if err := read(w, r, &in); err != nil {
		return err
	}
	res, err := s.Store.DB.Exec(`INSERT INTO echoes(user_id, book_id, question, text)
		SELECT m.user_id, m.book_id, coalesce((SELECT q.content FROM messages q WHERE q.user_id = m.user_id AND q.book_id = m.book_id AND q.role = 'user' AND q.id < m.id ORDER BY q.id DESC LIMIT 1), ''), m.content
		FROM messages m WHERE m.id = ? AND m.user_id = ? AND m.role = 'assistant'`, in.Message, u.ID)
	if err := changed(res, err); err != nil {
		return err
	}
	n, _ := res.LastInsertId()
	return reply(w, map[string]int64{"id": n})
}

func (s *Server) deleteEcho(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := changed(s.Store.DB.Exec("DELETE FROM echoes WHERE id = ? AND user_id = ?", id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}

type bookmarkRow struct {
	ID      int64  `json:"id"`
	Block   int    `json:"block"`
	Text    string `json:"text"`
	Chapter string `json:"chapter"`
	Created int64  `json:"created"`
}

// bookmarks lists the pages marked in a book, in reading order, each with its
// first words.
func (s *Server) bookmarks(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	rows, err := s.Store.DB.Query(`SELECT m.id, m.block, substr(coalesce((SELECT text FROM blocks WHERE book_id = m.book_id AND n >= m.block AND kind != 'img' ORDER BY n LIMIT 1), ''), 1, 160),
		coalesce((SELECT title FROM chapters WHERE book_id = m.book_id AND first <= m.block ORDER BY first DESC LIMIT 1), ''), m.created
		FROM bookmarks m WHERE m.user_id = ? AND m.book_id = ? ORDER BY m.block`, u.ID, b.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []bookmarkRow{}
	for rows.Next() {
		var m bookmarkRow
		if err := rows.Scan(&m.ID, &m.Block, &m.Text, &m.Chapter, &m.Created); err != nil {
			return err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

func (s *Server) addBookmark(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct{ Block int }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if in.Block < 0 || in.Block >= b.Blocks {
		return bad("that place is not in the book")
	}
	var n int64
	err = s.Store.DB.QueryRow(`INSERT INTO bookmarks(user_id, book_id, block) VALUES (?,?,?)
		ON CONFLICT DO UPDATE SET block = excluded.block RETURNING id`, u.ID, b.ID, in.Block).Scan(&n)
	if err != nil {
		return err
	}
	return reply(w, map[string]int64{"id": n})
}

func (s *Server) deleteBookmark(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := changed(s.Store.DB.Exec("DELETE FROM bookmarks WHERE id = ? AND user_id = ?", id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}
