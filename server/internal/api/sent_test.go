package api

import (
	"strconv"
	"strings"
	"testing"
)

func TestSending(t *testing.T) {
	s, someone := start(t)
	ana, ben, cal := someone(), someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	for name, c := range map[string]person{"Ben": ben, "Cal": cal} {
		invite := string(ana.do("POST", "/api/invites", nil, 200))
		token := strings.Split(strings.Split(invite, `"invite":"`)[1], `"`)[0]
		c.do("POST", "/api/join", map[string]string{"invite": token, "name": name, "password": "password1"}, 204)
	}
	var benID int64
	s.Store.DB.QueryRow("SELECT id FROM users WHERE name = 'Ben'").Scan(&benID)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	bid, _ := strconv.Atoi(book)
	res, err := s.Store.DB.Exec("INSERT INTO underlines(user_id, book_id, block, text) VALUES (1, ?, 0, 'a line')", bid)
	if err != nil {
		t.Fatal(err)
	}
	line, _ := res.LastInsertId()

	cal.do("POST", "/api/sent", map[string]any{"to": benID, "kind": "underline", "id": line}, 404)
	ana.do("POST", "/api/sent", map[string]any{"to": benID, "kind": "underline", "id": line}, 204)
	if got := string(ben.do("GET", "/api/sent", nil, 200)); !strings.Contains(got, "a line") || !strings.Contains(got, `"from":"Ana"`) {
		t.Errorf("not received: %s", got)
	}
	if got := string(cal.do("GET", "/api/sent", nil, 200)); strings.Contains(got, "a line") {
		t.Errorf("someone else's line: %s", got)
	}
	ben.do("GET", "/api/books/"+book, nil, 404)
	cal.do("POST", "/api/sent/1/want", nil, 404)
	cal.do("DELETE", "/api/sent/1", nil, 404)
	ben.do("POST", "/api/sent/1/want", nil, 204)
	ben.do("POST", "/api/sent/1/want", nil, 204)
	if got := string(ben.do("GET", "/api/wants", nil, 200)); strings.Count(got, "Whale") != 1 || !strings.Contains(got, "From Ana’s Highlight") {
		t.Errorf("want to read: %s", got)
	}
	ben.do("DELETE", "/api/sent/1", nil, 204)
}
