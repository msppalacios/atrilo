package api

import (
	"log"
	"net/http"
	"strings"
	"unicode"
)

// problem writes down something that went wrong on a screen, such as sound
// that would not play, where whoever looks after the library can find it.
func (s *Server) problem(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Text string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	text := strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return ' '
		}
		return c
	}, in.Text)
	log.Printf("screen: %.400s", text)
	return ok(w)
}
