package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// The page colors itself from a few pixels of the cover, which only its owner gets.
func TestCoverPixels(t *testing.T) {
	_, someone := start(t)
	ana, ben := someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	var inv struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &inv)
	ben.do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Ben", "password": "password2"}, 204)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	ana.do("GET", "/api/books/"+book+"/cover/tiny", nil, 404)
	var pic bytes.Buffer
	jpeg.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 300, 450)), nil)
	ana.do("PUT", "/api/books/"+book+"/cover", pic.Bytes(), 204)
	if got := ana.do("GET", "/api/books/"+book+"/cover/tiny", nil, 200); len(got) != 60*90*3 {
		t.Fatal(len(got), "bytes")
	}
	ben.do("GET", "/api/books/"+book+"/cover/tiny", nil, 404)
}

// Hearing a service's voice again must not be paid for again.
func TestVoiceIsHeardOnce(t *testing.T) {
	s, ana := owner(t)
	if s.Player.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	var asked atomic.Int32
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(append([]byte("RIFF\x24\x7d\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80\x3e\x00\x00\x00\x7d\x00\x00\x02\x00\x10\x00data\x00\x7d\x00\x00"), make([]byte, 32000)...))
	}))
	defer service.Close()
	ana.do("GET", "/api/voices/hear?voice=alloy", nil, 404)
	ana.do("PUT", "/api/services/voice", map[string]string{"provider": "other", "url": service.URL, "key": "k", "model": "m1"}, 204)
	before := asked.Load()
	first := ana.do("GET", "/api/voices/hear?voice=alloy", nil, 200)
	if again := ana.do("GET", "/api/voices/hear?voice=alloy", nil, 200); !bytes.Equal(first, again) || len(first) < 1000 {
		t.Fatal(len(first), len(again))
	}
	if n := asked.Load() - before; n != 1 {
		t.Errorf("asked %d times", n)
	}
}
