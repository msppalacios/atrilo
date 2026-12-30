package api

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"atrilo/internal/book"
)

const maxPicture = 12 << 20

func (s *Server) rename(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Name string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	name := strings.TrimSpace(in.Name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 40 {
		return bad("choose a name of up to 40 characters")
	}
	if _, err := s.Store.DB.Exec("UPDATE users SET name = ? WHERE id = ?", name, u.ID); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return bad("that name is taken")
		}
		return err
	}
	return ok(w)
}

// picture reads an uploaded image.
func picture(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPicture))
	if err != nil {
		return nil, bad("that picture is too large")
	}
	return raw, nil
}

func (s *Server) putPhoto(w http.ResponseWriter, r *http.Request, u *User) error {
	raw, err := picture(w, r)
	if err != nil {
		return err
	}
	photo := book.Square(raw)
	if photo == nil {
		return bad("that file is not a picture Atrilo can read")
	}
	if _, err := s.Store.DB.Exec("UPDATE users SET photo = ?, photo_at = unixepoch() WHERE id = ?", photo, u.ID); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) deletePhoto(w http.ResponseWriter, _ *http.Request, u *User) error {
	if _, err := s.Store.DB.Exec("UPDATE users SET photo = NULL, photo_at = 0 WHERE id = ?", u.ID); err != nil {
		return err
	}
	return ok(w)
}

// photo shows a person their own picture, and the owner anyone's.
func (s *Server) photo(w http.ResponseWriter, r *http.Request, u *User) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || (id != u.ID && !u.Owner) {
		return errNotFound
	}
	var photo []byte
	if s.Store.DB.QueryRow("SELECT photo FROM users WHERE id = ?", id).Scan(&photo) != nil || len(photo) == 0 {
		return errNotFound
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, err = w.Write(photo)
	return err
}
