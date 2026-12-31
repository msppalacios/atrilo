package api

import (
	"database/sql"
	"errors"
	"net/http"
)

// The most lines one person can have waiting from others.
const maxSent = 500

type personRow struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// others are the people a line can be sent to.
func (s *Server) others(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query("SELECT id, name FROM users WHERE id != ? ORDER BY name", u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []personRow{}
	for rows.Next() {
		var p personRow
		if err := rows.Scan(&p.ID, &p.Name); err != nil {
			return err
		}
		list = append(list, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, list)
}

type sentRow struct {
	ID      int64  `json:"id"`
	From    string `json:"from"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	Text    string `json:"text"`
	Short   bool   `json:"short,omitempty"`
	Created int64  `json:"created"`
}

// send gives someone a copy of one highlight or echo: the words and the book's
// name, never the book.
func (s *Server) sendKept(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		To   int64
		Kind string
		ID   int64
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	short := "0"
	if in.Kind == "underline" {
		short = "k.short"
	}
	table := map[string]string{"underline": "underlines", "echo": "echoes"}[in.Kind]
	if table == "" || in.To == u.ID {
		return errNotFound
	}
	var to, n int64
	if err := s.Store.DB.QueryRow("SELECT id FROM users WHERE id = ?", in.To).Scan(&to); errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	} else if err != nil {
		return err
	}
	if err := s.Store.DB.QueryRow("SELECT count(*) FROM sent WHERE to_id = ?", to).Scan(&n); err != nil {
		return err
	}
	if n >= maxSent {
		return bad("they have too many lines waiting")
	}
	res, err := s.Store.DB.Exec(`INSERT INTO sent(from_id, to_id, kind, title, author, text, short)
		SELECT ?1, ?2, ?3, b.title, b.author, k.text, `+short+` FROM `+table+` k JOIN books b ON b.id = k.book_id WHERE k.id = ?4 AND k.user_id = ?1`, u.ID, to, in.Kind, in.ID)
	if err != nil {
		return err
	}
	if added, _ := res.RowsAffected(); added == 0 {
		return errNotFound
	}
	return ok(w)
}

func (s *Server) received(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query(`SELECT x.id, p.name, x.kind, x.title, x.author, x.text, x.short, x.created
		FROM sent x JOIN users p ON p.id = x.from_id WHERE x.to_id = ? ORDER BY x.id DESC`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []sentRow{}
	for rows.Next() {
		var x sentRow
		if err := rows.Scan(&x.ID, &x.From, &x.Kind, &x.Title, &x.Author, &x.Text, &x.Short, &x.Created); err != nil {
			return err
		}
		list = append(list, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, list)
}

func (s *Server) deleteSent(w http.ResponseWriter, r *http.Request, u *User) error {
	res, err := s.Store.DB.Exec("DELETE FROM sent WHERE id = ? AND to_id = ?", r.PathValue("id"), u.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return ok(w)
}

// wantSent puts the book a line came from on the person's Want to read, unless
// they have it already.
func (s *Server) wantSent(w http.ResponseWriter, r *http.Request, u *User) error {
	var title, author, kind, from string
	err := s.Store.DB.QueryRow(`SELECT x.title, x.author, x.kind, p.name FROM sent x JOIN users p ON p.id = x.from_id
		WHERE x.id = ? AND x.to_id = ?`, r.PathValue("id"), u.ID).Scan(&title, &author, &kind, &from)
	if errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	} else if err != nil {
		return err
	}
	source := "From " + from + "’s " + map[string]string{"underline": "Highlight", "echo": "Echo"}[kind]
	// lower() covers ASCII only, which is enough to not list a book twice.
	if _, err := s.Store.DB.Exec(`INSERT INTO wants(user_id, title, author, source) SELECT ?1, ?2, ?3, ?4
		WHERE NOT EXISTS (SELECT 1 FROM wants WHERE user_id = ?1 AND lower(title) = lower(?2))
		AND NOT EXISTS (SELECT 1 FROM books WHERE user_id = ?1 AND lower(title) = lower(?2))
		AND (SELECT count(*) FROM wants WHERE user_id = ?1) < ?5`, u.ID, title, author, source, maxWants); err != nil {
		return err
	}
	return ok(w)
}
