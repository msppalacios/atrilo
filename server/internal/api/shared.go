package api

// follow keeps a book and its audiobook at the same place. The two have no
// common clock, so the place is the same chapter and the same way through it.
func (s *Server) follow(u *User, from bookRow, block int) error {
	other := from.Recording
	if from.Format == "audio" {
		other = from.Of
	}
	if other == 0 {
		return nil
	}
	to, err := s.ownedID(u, other)
	if err != nil {
		return err
	}
	a, err := s.spans(from.ID)
	if err != nil {
		return err
	}
	b, err := s.spans(to.ID)
	if err != nil {
		return err
	}
	_, err = s.Store.DB.Exec("UPDATE books SET position = ? WHERE id = ?", samePlace(a, b, from.Blocks, to.Blocks, block), to.ID)
	return err
}

type span struct{ first, count int }

func (s *Server) spans(book int64) ([]span, error) {
	rows, err := s.Store.DB.Query("SELECT first, count FROM chapters WHERE book_id = ? ORDER BY n", book)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []span
	for rows.Next() {
		var c span
		if err := rows.Scan(&c.first, &c.count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// samePlace maps a place by chapter when both have the same number of them, and
// otherwise by how far through the whole it is.
func samePlace(a, b []span, total, otherTotal, at int) int {
	to := 0
	matched := false
	if len(a) == len(b) {
		for i, c := range a {
			if c.count > 0 && at >= c.first && at < c.first+c.count {
				to, matched = b[i].first+(at-c.first)*b[i].count/c.count, true
				break
			}
		}
	}
	if !matched && total > 0 {
		to = at * otherTotal / total
	}
	return max(0, min(to, otherTotal-1))
}
