package api

import (
	"crypto/subtle"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// resetCode is the file a desktop app leaves in the library folder when the
// person at that computer asks for a new password. Only the app, or someone who
// can already read the library, can write it, so nothing that reaches the server
// over a network can start a reset.
const resetCode = "reset-code"

// ownerReset gives the owner a new password. Without one, it answers with the
// owner's name, which may be forgotten too.
func (s *Server) ownerReset(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := read(w, r, &c); err != nil {
		return err
	}
	if !s.limiter.allow("reset " + client(r)) {
		return errSlow
	}
	file := filepath.Join(s.Store.Dir, resetCode)
	old := bad("this took too long; choose Forgot your password again")
	info, err := os.Stat(file)
	if err != nil || time.Since(info.ModTime()) > 15*time.Minute {
		return old
	}
	want, err := os.ReadFile(file)
	code := strings.TrimSpace(string(want))
	if err != nil || len(code) < 20 || subtle.ConstantTimeCompare([]byte(c.Code), []byte(code)) != 1 {
		return old
	}
	var uid int64
	if err := s.Store.DB.QueryRow("SELECT id, name FROM users WHERE owner = 1 ORDER BY id LIMIT 1").Scan(&uid, &c.Name); err != nil {
		return err
	}
	if c.Password == "" {
		return reply(w, map[string]string{"name": c.Name})
	}
	if err := c.check(); err != nil {
		return err
	}
	// Used once.
	if err := os.Remove(file); err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("UPDATE users SET pass = ? WHERE id = ?", newHash(c.Password), uid); err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("DELETE FROM sessions WHERE user_id = ?", uid); err != nil {
		return err
	}
	return s.startSession(w, r, uid)
}
