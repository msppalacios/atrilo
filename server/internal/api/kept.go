package api

import (
	"net/http"
	"strings"
)

type keptRow struct {
	ID      int64  `json:"id"`
	Kind    string `json:"kind"` // underline or echo
	Book    int64  `json:"book"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Block   int    `json:"block"`
	Text    string `json:"text"`
	Note    string `json:"note"` // for an echo, the question
	Created int64  `json:"created"`
}

func (s *Server) kept(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query(`
		SELECT k.id, 'underline', b.id, b.title, b.author, k.block, k.text, k.note, k.created FROM underlines k JOIN books b ON b.id = k.book_id WHERE k.user_id = ?1
		UNION ALL
		SELECT k.id, 'echo', b.id, b.title, b.author, 0, k.text, k.question, k.created FROM echoes k JOIN books b ON b.id = k.book_id WHERE k.user_id = ?1
		ORDER BY 9 DESC`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []keptRow{}
	for rows.Next() {
		var k keptRow
		if err := rows.Scan(&k.ID, &k.Kind, &k.Book, &k.Title, &k.Author, &k.Block, &k.Text, &k.Note, &k.Created); err != nil {
			return err
		}
		out = append(out, k)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

func (s *Server) addUnderline(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Book  int64
		Block int
		Text  string
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	b, err := s.ownedID(u, in.Book)
	if err != nil {
		return err
	}
	var text string
	if err := s.Store.DB.QueryRow("SELECT text FROM blocks WHERE book_id = ? AND n = ?", b.ID, in.Block).Scan(&text); err != nil {
		return err
	}
	in.Text = strings.Join(strings.Fields(in.Text), " ")
	if in.Text == "" || !strings.Contains(text, in.Text) {
		return bad("select words from one paragraph")
	}
	res, err := s.Store.DB.Exec("INSERT INTO underlines(user_id, book_id, block, text) VALUES (?,?,?,?)", u.ID, b.ID, in.Block, in.Text)
	if err != nil {
		return err
	}
	n, _ := res.LastInsertId()
	return reply(w, map[string]int64{"id": n})
}

func (s *Server) noteUnderline(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Note string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if len(in.Note) > 4000 {
		return bad("that note is too long")
	}
	if err := changed(s.Store.DB.Exec("UPDATE underlines SET note = ? WHERE id = ? AND user_id = ?", strings.TrimSpace(in.Note), id(r, "id"), u.ID)); err != nil {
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
