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
	_, someone := start(t)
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
	if asked != 1 {
		t.Errorf("asked the service %d times", asked)
	}
}
