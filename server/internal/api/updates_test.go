package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdates(t *testing.T) {
	asked := 0
	releases := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Write([]byte(`{"tag_name":"v9.1.0"}`))
	}))
	defer releases.Close()
	s, someone := start(t)
	s.Releases, s.Version, s.Install = &Releases{Latest: releases.URL}, "1.0.0", "docker"

	someone().do("GET", "/api/updates", nil, 401)
	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	var invite struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &invite)
	ben := someone()
	ben.do("POST", "/api/join", map[string]string{"invite": invite.Invite, "name": "Ben", "password": "password2"}, 204)

	for range 2 {
		var got map[string]string
		json.Unmarshal(ana.do("GET", "/api/updates", nil, 200), &got)
		if got["latest"] != "9.1.0" || got["server"] != "1.0.0" || got["install"] != "docker" {
			t.Fatalf("owner: %v", got)
		}
	}
	var got map[string]string
	json.Unmarshal(ben.do("GET", "/api/updates", nil, 200), &got)
	if got["latest"] != "9.1.0" || got["install"] != "" || got["server"] != "" {
		t.Errorf("member: %v", got)
	}
	if asked != 1 {
		t.Errorf("asked %d times", asked)
	}
}
