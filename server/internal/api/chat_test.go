package api

import (
	"context"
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
		got, err := s.passages(context.Background(), bookRow{ID: id, Blocks: 40, Position: position, Shelf: shelf}, "lighthouse", "lighthouse", false)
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

func TestShortKeepsItsPlace(t *testing.T) {
	blocks := []blockRow{{N: 10, Kind: "h", Text: "One"}, {N: 11, Kind: "img", Src: "1.jpg"}, {N: 12, Kind: "p", Text: strings.Repeat("a ", 200)},
		{N: 13, Kind: "p", Text: strings.Repeat("b ", 200)}}
	rows := shortRows(2, strings.Repeat("a ", 100)+"\n\n"+strings.Repeat("b ", 50)+"\n\n"+strings.Repeat("b ", 50), blocks)
	if len(rows) != 3 || rows[0].N != 2000 || rows[2].N != 2002 {
		t.Fatalf("%+v", rows)
	}
	if rows[0].At != 10 || rows[1].At < 12 || rows[2].At != 13 {
		t.Errorf("places: %d %d %d", rows[0].At, rows[1].At, rows[2].At)
	}
	if got := shortFrom(rows, 13); len(got) == 0 || got[len(got)-1].N != 2002 {
		t.Errorf("from the end: %+v", got)
	}
	if got := shortFrom(rows, 10); len(got) != 3 {
		t.Errorf("from the start: %+v", got)
	}
}
