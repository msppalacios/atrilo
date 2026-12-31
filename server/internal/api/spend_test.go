package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSpentAllowance(t *testing.T) {
	asked := 0
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/key" {
			asked++
			w.Write([]byte(`{"data":{"limit":10,"limit_remaining":0}}`))
			return
		}
		t.Errorf("a spent key was used: %s", r.URL.Path)
	}))
	defer fake.Close()
	s, someone := start(t)
	ana, ben := someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	invite := string(ana.do("POST", "/api/invites", nil, 200))
	token := strings.Split(strings.Split(invite, `"invite":"`)[1], `"`)[0]
	ben.do("POST", "/api/join", map[string]string{"invite": token, "name": "Ben", "password": "password1"}, 204)

	ana.do("PUT", "/api/services/chat", map[string]any{"provider": "openrouter", "url": fake.URL, "key": "secret", "model": "m"}, 204)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	ana.do("POST", "/api/books/"+book+"/chat", map[string]string{"question": "Who?"}, 402)
	if got := string(ana.do("GET", "/api/usage", nil, 200)); !strings.Contains(got, `"used":10,"limit":10,"unit":"usd"`) {
		t.Errorf("no allowance shown: %s", got)
	}
	if got := string(ben.do("GET", "/api/usage", nil, 200)); strings.Contains(got, "usd") {
		t.Errorf("another person's allowance: %s", got)
	}
	// Days are added up for the owner, and a member sees only their own.
	for id, n := range map[int]int{1: 30, 2: 12} {
		if _, err := s.Store.DB.Exec("INSERT INTO usage(user_id, kind, day, amount) VALUES (?,'voice',?,?)", id, today()[:8]+"01", n); err != nil {
			t.Fatal(err)
		}
	}
	if got := string(ana.do("GET", "/api/usage", nil, 200)); !strings.Contains(got, `{"day":1,"kind":"voice","amount":42}`) {
		t.Errorf("days: %s", got)
	}
	if got := string(ben.do("GET", "/api/usage", nil, 200)); !strings.Contains(got, `{"day":1,"kind":"voice","amount":12}`) || strings.Contains(got, "Ana") {
		t.Errorf("days of others: %s", got)
	}
	if asked != 1 {
		t.Errorf("asked the service %d times", asked)
	}
}
