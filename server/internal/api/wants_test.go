package api

import (
	"strings"
	"testing"
)

func TestWants(t *testing.T) {
	_, someone := start(t)
	ana, ben := someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	invite := string(ana.do("POST", "/api/invites", nil, 200))
	token := strings.Split(strings.Split(invite, `"invite":"`)[1], `"`)[0]
	ben.do("POST", "/api/join", map[string]string{"invite": token, "name": "Ben", "password": "password1"}, 204)

	ana.do("POST", "/api/wants", map[string]string{"title": "  "}, 400)
	ana.do("POST", "/api/wants", map[string]string{"title": "Middlemarch", "author": "George Eliot"}, 204)
	if got := string(ben.do("GET", "/api/wants", nil, 200)); strings.Contains(got, "Middlemarch") {
		t.Errorf("another person's list: %s", got)
	}
	ben.do("DELETE", "/api/wants/1", nil, 404)
	ana.do("POST", "/api/wants", map[string]string{"title": "whale"}, 204)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	if got := string(ana.do("GET", "/api/wants", nil, 200)); strings.Contains(got, "whale") {
		t.Errorf("still listed after the book arrived: %s", got)
	}
	if got := string(ana.do("GET", "/api/books/"+book, nil, 200)); !strings.Contains(got, `"shelf":"want"`) {
		t.Errorf("not on the shelf: %s", got)
	}
	ana.do("DELETE", "/api/wants/1", nil, 204)
}
