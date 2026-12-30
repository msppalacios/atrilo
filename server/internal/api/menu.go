package api

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// listening is what the owner is hearing, as the menu of a desktop app shows it.
type listening struct {
	book    int64
	device  string
	playing bool
	at      time.Time
}

// Listening describes the owner's book for the desktop app on this computer. It
// is never about anyone else: what others read is theirs.
type Listening struct {
	Title   string `json:"title"`
	Cover   string `json:"cover,omitempty"`
	Device  string `json:"device"`
	Playing bool   `json:"playing"`
}

// A place is saved every paragraph; after this long without one, nothing plays.
const quiet = 2 * time.Minute

// hear notes that the owner plays or has paused a book, and returns whether the
// desktop app asked for it to pause.
func (s *Server) hear(u *User, book int64, userAgent string, playing bool) bool {
	if !u.Owner {
		return false
	}
	s.menu.Lock()
	defer s.menu.Unlock()
	pause := playing && s.pause == book
	// A pause that was asked for is passed on once.
	s.pause = 0
	s.heard = &listening{book, deviceKind(userAgent), playing && !pause, time.Now()}
	return pause
}

// Now is what the owner is listening to, or nil.
func (s *Server) Now() *Listening {
	s.menu.Lock()
	defer s.menu.Unlock()
	h := s.heard
	if h == nil || time.Since(h.at) > quiet {
		return nil
	}
	out := &Listening{Device: h.device, Playing: h.playing}
	var cover string
	if s.Store.DB.QueryRow("SELECT title, cover FROM books WHERE id = ?", h.book).Scan(&out.Title, &cover) != nil {
		return nil
	}
	if cover != "" {
		path := filepath.Join(s.Store.BookDir(h.book), filepath.Base(cover))
		if _, err := os.Stat(path); err == nil {
			out.Cover = path
		}
	}
	return out
}

// Pause asks the device that is playing to pause. It does so when it next saves
// its place, a few seconds at most.
func (s *Server) Pause() {
	s.menu.Lock()
	defer s.menu.Unlock()
	if s.heard != nil && s.heard.playing {
		s.pause = s.heard.book
	}
}

func deviceKind(userAgent string) string {
	switch {
	case strings.HasPrefix(userAgent, "AtriloApp/") || strings.Contains(userAgent, " AtriloApp/"):
		return "this computer"
	case strings.Contains(userAgent, "iPhone") || strings.Contains(userAgent, "Android"):
		return "a phone"
	case strings.Contains(userAgent, "iPad"):
		return "a tablet"
	}
	return "a browser"
}
