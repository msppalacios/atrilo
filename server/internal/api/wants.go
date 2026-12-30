package api

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// The most titles one person can keep for later.
const maxWants = 500

type want struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Source string `json:"source"`
}

// line makes one tidy line of what someone typed.
func line(s string) string { return strings.Join(strings.Fields(s), " ") }

func (s *Server) wants(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query("SELECT id, title, author, source FROM wants WHERE user_id = ? ORDER BY id DESC", u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	list := []want{}
	for rows.Next() {
		var x want
		if err := rows.Scan(&x.ID, &x.Title, &x.Author, &x.Source); err != nil {
			return err
		}
		list = append(list, x)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, list)
}

func (s *Server) addWant(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Title, Author string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	title, author := line(in.Title), line(in.Author)
	if title == "" || utf8.RuneCountInString(title) > 200 || utf8.RuneCountInString(author) > 200 {
		return bad("type a title of up to 200 characters")
	}
	var n int
	if err := s.Store.DB.QueryRow("SELECT count(*) FROM wants WHERE user_id = ?", u.ID).Scan(&n); err != nil {
		return err
	}
	if n >= maxWants {
		return bad("this list is full")
	}
	if _, err := s.Store.DB.Exec("INSERT INTO wants(user_id, title, author) VALUES (?,?,?)", u.ID, title, author); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) deleteWant(w http.ResponseWriter, r *http.Request, u *User) error {
	res, err := s.Store.DB.Exec("DELETE FROM wants WHERE id = ? AND user_id = ?", r.PathValue("id"), u.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return ok(w)
}

// arrived moves a wanted title to the book just added under it.
func (s *Server) arrived(userID, bookID int64) error {
	var title string
	if err := s.Store.DB.QueryRow("SELECT title FROM books WHERE id = ?", bookID).Scan(&title); err != nil {
		return err
	}
	rows, err := s.Store.DB.Query("SELECT id, title FROM wants WHERE user_id = ?", userID)
	if err != nil {
		return err
	}
	var found []int64
	for rows.Next() {
		var id int64
		var wanted string
		if err := rows.Scan(&id, &wanted); err != nil {
			rows.Close()
			return err
		}
		if strings.EqualFold(wanted, line(title)) {
			found = append(found, id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(found) == 0 {
		return err
	}
	for _, id := range found {
		if _, err := s.Store.DB.Exec("DELETE FROM wants WHERE id = ?", id); err != nil {
			return err
		}
	}
	_, err = s.Store.DB.Exec("UPDATE books SET shelf = 'want' WHERE id = ?", bookID)
	return err
}
