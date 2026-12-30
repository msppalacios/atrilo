package api

import (
	"strings"
	"testing"
)

func TestChatStopsAtTheReadersPlace(t *testing.T) {
	s, _ := start(t)
	res, err := s.Store.DB.Exec("INSERT INTO users(name, pass, owner) VALUES ('a', '', 1)")
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()
	res, err = s.Store.DB.Exec("INSERT INTO books(user_id, title, author, format, hash, blocks, words) VALUES (?, 't', 'a', 'epub', 'h', 40, 160)", uid)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	for n := range 40 {
		text := "The harbor was quiet."
		if n == 2 {
			text = "Mira found the lighthouse."
		}
		if n == 30 {
			text = "The lighthouse burned down."
		}
		if _, err := s.Store.DB.Exec("INSERT INTO blocks(book_id, n, kind, text) VALUES (?, ?, 'p', ?)", id, n, text); err != nil {
			t.Fatal(err)
		}
	}
	ask := func(position int, shelf string) string {
		got, err := s.passages(bookRow{ID: id, Blocks: 40, Position: position, Shelf: shelf}, "lighthouse", contextRunes("cloudflare"))
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	early := ask(16, "reading")
	if !strings.Contains(early, "found the lighthouse") || strings.Contains(early, "burned down") {
		t.Errorf("passages from a place in the middle: %s", early)
	}
	for _, got := range []string{ask(35, "reading"), ask(0, "finished")} {
		if !strings.Contains(got, "burned down") {
			t.Errorf("passages that should reach the end: %s", got)
		}
	}
}
