package api

import (
	"testing"

	"atrilo/internal/store"
)

func TestMenuHearsOnlyTheOwner(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, q := range []string{
		"INSERT INTO users(id, name, pass, owner) VALUES (1, 'ana', 'x', 1), (2, 'bo', 'x', 0)",
		"INSERT INTO books(id, user_id, title, author, format, hash, blocks, words) VALUES (7, 1, 'Mine', 'A', 'epub', 'h', 1, 2), (8, 2, 'Theirs', 'A', 'epub', 'i', 1, 2)",
	} {
		if _, err := st.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	s := &Server{Store: st}
	owner, other := &User{ID: 1, Owner: true}, &User{ID: 2}
	if s.hear(other, 8, "iPhone", true) || s.Now() != nil {
		t.Fatal("someone else's book reached the menu")
	}
	s.hear(owner, 7, "Mozilla (iPhone)", true)
	now := s.Now()
	if now == nil || now.Title != "Mine" || now.Device != "a phone" || !now.Playing {
		t.Fatalf("now: %+v", now)
	}
	s.Pause()
	if !s.hear(owner, 7, "Mozilla (iPhone)", true) {
		t.Fatal("the pause was not passed on")
	}
	if s.hear(owner, 7, "Mozilla (iPhone)", true) {
		t.Fatal("the pause was passed on twice")
	}
}
