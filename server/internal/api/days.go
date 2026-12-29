package api

import (
	"encoding/json"
	"net/http"
)

type readingDay struct {
	Day     string          `json:"day"`
	Seconds int             `json:"seconds"`
	Palette json.RawMessage `json:"palette,omitempty"`
}

// readingDays is each day read, newest first, with how long and in which colors,
// and the books finished.
func (s *Server) readingDays(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query(`SELECT d.day, d.seconds, coalesce(b.palette, '') FROM reading_days d
		LEFT JOIN books b ON b.id = d.book_id AND b.user_id = d.user_id WHERE d.user_id = ? ORDER BY d.day DESC LIMIT 400`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	days := []readingDay{}
	for rows.Next() {
		var d readingDay
		var palette string
		if err := rows.Scan(&d.Day, &d.Seconds, &palette); err != nil {
			return err
		}
		if palette != "" {
			d.Palette = json.RawMessage(palette)
		}
		days = append(days, d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	var finished int
	if err := s.Store.DB.QueryRow(`SELECT count(*) FROM books WHERE user_id = ? AND finished > 0
		AND strftime('%Y', finished, 'unixepoch') = strftime('%Y', 'now')`, u.ID).Scan(&finished); err != nil {
		return err
	}
	return reply(w, map[string]any{"days": days, "finished": finished})
}
