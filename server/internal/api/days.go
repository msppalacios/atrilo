package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type readingDay struct {
	Day     string          `json:"day"`
	Seconds int             `json:"seconds"`
	Reached bool            `json:"reached"` // the goal of that day
	Palette json.RawMessage `json:"palette,omitempty"`
}

// readingDays is each day read, newest first, with how long and in which colors,
// and the books finished.
func (s *Server) readingDays(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query(`SELECT d.day, d.seconds, d.seconds >= d.goal * 60, coalesce(b.palette, '') FROM reading_days d
		LEFT JOIN books b ON b.id = d.book_id AND b.user_id = d.user_id WHERE d.user_id = ? ORDER BY d.day DESC LIMIT 400`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	days := []readingDay{}
	for rows.Next() {
		var d readingDay
		var palette string
		if err := rows.Scan(&d.Day, &d.Seconds, &d.Reached, &palette); err != nil {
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
	goal, err := s.goal(u.ID)
	if err != nil {
		return err
	}
	return reply(w, map[string]any{"days": days, "finished": finished, "goal": goal})
}

// usualGoal is how many minutes make a reading day until the person says.
const usualGoal = 10

// goal is how many minutes a day the person means to read.
func (s *Server) goal(uid int64) (int, error) {
	set, err := s.settings(uid)
	if err != nil {
		return 0, err
	}
	if n, err := strconv.Atoi(set["goal"]); err == nil && n > 0 && n <= 24*60 {
		return n, nil
	}
	return usualGoal, nil
}
