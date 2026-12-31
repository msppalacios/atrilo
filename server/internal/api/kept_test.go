package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func owner(t *testing.T) (*Server, person) {
	s, someone := start(t)
	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	return s, ana
}

func TestBookmarksAreKept(t *testing.T) {
	_, ana := owner(t)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	mark := idOf(t, ana.do("POST", "/api/books/"+book+"/bookmarks", map[string]int{"block": 1}, 200))
	var kept []keptRow
	json.Unmarshal(ana.do("GET", "/api/kept", nil, 200), &kept)
	if len(kept) != 1 || kept[0].Kind != "bookmark" || kept[0].Place != 1 || kept[0].Chapter == "" || !strings.Contains(kept[0].Text, "whale") {
		t.Fatalf("%+v", kept)
	}
	ana.do("DELETE", "/api/bookmarks/"+mark, nil, 204)
	if got := string(ana.do("GET", "/api/kept", nil, 200)); strings.TrimSpace(got) != "[]" {
		t.Fatal(got)
	}
}

// Only time the page says was spent counts, and never more than has passed.
func TestReadingTime(t *testing.T) {
	s, ana := owner(t)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	save := func(spent int) {
		t.Helper()
		ana.do("PUT", "/api/books/"+book+"/position", map[string]int{"block": 1, "spent": spent}, 204)
	}
	total := func(want int) {
		t.Helper()
		var got struct{ Days []readingDay }
		json.Unmarshal(ana.do("GET", "/api/reading-days", nil, 200), &got)
		sum := 0
		for _, d := range got.Days {
			sum += d.Seconds
		}
		if sum != want {
			t.Errorf("%d seconds, want %d", sum, want)
		}
	}
	save(0)
	s.seen.Store(int64(1), time.Now().Add(-time.Minute))
	save(0) // open for a minute, and nothing read
	total(0)
	save(12)
	total(12)
	save(100) // straight after: no more than has passed
	total(13)
	save(-50)
	total(13)
}
