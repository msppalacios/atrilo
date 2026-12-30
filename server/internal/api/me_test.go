package api

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestProfileAndDetails(t *testing.T) {
	_, someone := start(t)
	ana, ben := someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	invite := string(ana.do("POST", "/api/invites", nil, 200))
	token := strings.Split(strings.Split(invite, `"invite":"`)[1], `"`)[0]
	ben.do("POST", "/api/join", map[string]string{"invite": token, "name": "Ben", "password": "password1"}, 204)

	var pic bytes.Buffer
	png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 30, 50)))

	ben.do("PATCH", "/api/me", map[string]string{"name": "ana"}, 400)
	ben.do("PATCH", "/api/me", map[string]string{"name": "Benito"}, 204)
	ana.do("PUT", "/api/me/photo", []byte("not a picture"), 400)
	ana.do("PUT", "/api/me/photo", pic.Bytes(), 204)
	ana.do("GET", "/api/people/1/photo", nil, 200)
	ben.do("GET", "/api/people/1/photo", nil, 404)
	ana.do("DELETE", "/api/me/photo", nil, 204)
	ana.do("GET", "/api/people/1/photo", nil, 404)

	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	ben.do("PUT", "/api/books/"+book+"/cover", pic.Bytes(), 404)
	ben.do("POST", "/api/books/"+book+"/original", nil, 404)
	ana.do("PATCH", "/api/books/"+book, map[string]string{"title": "Another"}, 204)
	ana.do("PUT", "/api/books/"+book+"/cover", pic.Bytes(), 204)
	ana.do("GET", "/api/books/"+book+"/cover", nil, 200)
	ana.do("POST", "/api/books/"+book+"/original", nil, 204)
	if got := string(ana.do("GET", "/api/books/"+book, nil, 200)); !strings.Contains(got, `"title":"Whale"`) {
		t.Errorf("not restored: %s", got)
	}
}
