package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"atrilo/internal/audio"
	"atrilo/internal/reach"
	"atrilo/internal/store"
	"atrilo/internal/voice"
)

func epub(t *testing.T, title string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	// In a fixed order: the same book must be the same bytes every time.
	for _, f := range [][2]string{
		{"META-INF/container.xml", `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`},
		{"c.opf", `<package><metadata><title>` + title + `</title><creator>A</creator></metadata>
<manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`},
		{"a.xhtml", `<html><body><h1>One</h1><p>The whale is white and very large indeed.</p><p>The captain wants it.</p></body></html>`},
	} {
		name, body := f[0], f[1]
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	z.Close()
	return buf.Bytes()
}

type person struct {
	t    *testing.T
	url  string
	http *http.Client
}

func (p person) do(method, path string, body any, want int) []byte {
	p.t.Helper()
	var r io.Reader
	if raw, ok := body.([]byte); ok {
		r = bytes.NewReader(raw)
	} else if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, p.url+path, r)
	res, err := p.http.Do(req)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	if want != 0 && res.StatusCode != want {
		p.t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, want, out)
	}
	return out
}

func start(t *testing.T) (*Server, func() person) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	player, err := audio.NewPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(player.Close)
	s := &Server{Store: st, Player: player, Worker: &voice.Worker{}, VoiceDir: t.TempDir(), SetupCode: "ABCD-EFGH",
		Web: fstest.MapFS{"index.html": {Data: []byte("app")}}}
	h := httptest.NewServer(s.Handler())
	t.Cleanup(h.Close)
	return s, func() person {
		jar, _ := cookiejar.New(nil)
		return person{t, h.URL, &http.Client{Jar: jar}}
	}
}

func idOf(t *testing.T, raw []byte) string {
	t.Helper()
	var v struct{ ID int64 }
	if err := json.Unmarshal(raw, &v); err != nil || v.ID == 0 {
		t.Fatalf("no id in %s", raw)
	}
	return strconv.FormatInt(v.ID, 10)
}

func TestOwnerSetupAndSignIn(t *testing.T) {
	_, someone := start(t)
	a := someone()
	a.do("GET", "/api/books", nil, 401)
	a.do("POST", "/api/setup", map[string]string{"code": "WRONGWRO", "name": "Ana", "password": "password1"}, 400)
	a.do("POST", "/api/setup", map[string]string{"code": "abcdefgh", "name": "Ana", "password": "password1"}, 204)
	someone().do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Eve", "password": "password1"}, 409)
	a.do("GET", "/api/books", nil, 200)
	a.do("POST", "/api/logout", nil, 204)
	a.do("GET", "/api/books", nil, 401)
	a.do("POST", "/api/login", map[string]string{"name": "ana", "password": "wrong-password"}, 400)
	a.do("POST", "/api/login", map[string]string{"name": "ana", "password": "password1"}, 204)
	for range burst {
		someone().do("POST", "/api/login", map[string]string{"name": "ana", "password": "guess-guess"}, 0)
	}
	someone().do("POST", "/api/login", map[string]string{"name": "ana", "password": "password1"}, 429)
}

func TestOnePersonNeverSeesAnothers(t *testing.T) {
	_, someone := start(t)
	ana, ben := someone(), someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	var inv struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &inv)
	ben.do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Ben", "password": "password2"}, 204)
	someone().do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Cy", "password": "password3"}, 400)

	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	ana.do("POST", "/api/underlines", map[string]any{"book": json.Number(book), "block": 1, "text": "whale is white"}, 200)
	under := idOf(t, []byte(`{"id":1}`))
	// Underlining the same words again, or some of them, keeps one underline.
	for _, words := range []string{"whale is white", "is", "whale is"} {
		if got := idOf(t, ana.do("POST", "/api/underlines", map[string]any{"book": json.Number(book), "block": 1, "text": words}, 200)); got != under {
			t.Errorf("underlining %q again made %s", words, got)
		}
	}
	if kept := string(ana.do("GET", "/api/kept", nil, 200)); strings.Count(kept, `"underline"`) != 1 || !strings.Contains(kept, `"color":"yellow"`) {
		t.Errorf("kept should hold one yellow underline: %s", kept)
	}
	// A new color changes neither the words nor the note, and a note not the color.
	ana.do("PATCH", "/api/underlines/"+under, map[string]string{"note": "why white?"}, 204)
	ana.do("PATCH", "/api/underlines/"+under, map[string]string{"color": "green"}, 204)
	ana.do("PATCH", "/api/underlines/"+under, map[string]string{"color": "red;}"}, 400)
	ana.do("POST", "/api/underlines", map[string]any{"book": json.Number(book), "block": 1, "text": "whale", "color": "beige"}, 400)
	ben.do("PATCH", "/api/underlines/"+under, map[string]string{"color": "pink"}, 404)
	if kept := string(ana.do("GET", "/api/kept", nil, 200)); !strings.Contains(kept, `"note":"why white?","color":"green"`) {
		t.Errorf("the color and note were not both kept: %s", kept)
	}

	for _, path := range []string{"", "/cover", "/img/1.png", "/chapters/0", "/search?q=whale", "/messages"} {
		ben.do("GET", "/api/books/"+book+path, nil, 404)
	}
	ben.do("PATCH", "/api/books/"+book, map[string]string{"title": "x"}, 404)
	ben.do("DELETE", "/api/books/"+book, nil, 404)
	ben.do("PUT", "/api/books/"+book+"/position", map[string]int{"block": 1}, 404)
	ben.do("POST", "/api/books/"+book+"/chat", map[string]string{"question": "hi"}, 404)
	ben.do("POST", "/api/play", map[string]any{"book": json.Number(book)}, 404)
	ben.do("POST", "/api/underlines", map[string]any{"book": json.Number(book), "block": 1, "text": "whale"}, 404)
	ben.do("DELETE", "/api/underlines/"+under, nil, 404)
	ben.do("PATCH", "/api/underlines/"+under, map[string]string{"note": "x"}, 404)
	for _, path := range []string{"/api/books", "/api/kept", "/api/chats"} {
		if got := strings.TrimSpace(string(ben.do("GET", path, nil, 200))); got != "[]" {
			t.Errorf("ben sees %s: %s", path, got)
		}
	}
	ben.do("GET", "/api/people", nil, 403)
	ben.do("POST", "/api/invites", nil, 403)
}

func TestLibrary(t *testing.T) {
	_, someone := start(t)
	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	ana.do("POST", "/api/books?name=x.txt", []byte("not a book"), 415)
	first := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	if again := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200)); again != first {
		t.Error("the same file was imported twice")
	}
	if got := string(ana.do("GET", "/api/books/"+first+"/chapters/0", nil, 200)); !strings.Contains(got, "very large") {
		t.Errorf("chapter: %s", got)
	}
	if got := string(ana.do("GET", "/api/books/"+first+`/search?q=whales"+OR+(`, nil, 200)); !strings.HasPrefix(got, "[") {
		t.Errorf("search: %s", got)
	}
	ana.do("PUT", "/api/books/"+first+"/position", map[string]int{"block": 2}, 204)
	ana.do("PUT", "/api/books/"+first+"/position", map[string]int{"block": 99}, 400)
	ana.do("PUT", "/api/settings", map[string]string{"evil": "1"}, 400)
	ana.do("DELETE", "/api/books/"+first, nil, 204)
	ana.do("GET", "/api/books/"+first, nil, 404)
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	_, someone := start(t)
	a := someone()
	req, _ := http.NewRequest("POST", a.url+"/api/login", strings.NewReader(`{}`))
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := a.http.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Errorf("got %d", res.StatusCode)
	}
}

// TestChatAndListen runs a whole visit against a pretend model service.
func TestChatAndListen(t *testing.T) {
	s, someone := start(t)
	if s.Player.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	wav := func() []byte { // one second of silence
		b := []byte("RIFF\x24\x7d\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80\x3e\x00\x00\x00\x7d\x00\x00\x02\x00\x10\x00data\x00\x7d\x00\x00")
		return append(b, make([]byte, 32000)...)
	}()
	var asked string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/audio/speech":
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(wav)
		case "/chat/completions":
			asked = string(body)
			w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"It is white.\"}}]}\n\n"))
		default:
			w.Write([]byte(`{"data":[{"id":"m1"}]}`))
		}
	}))
	defer model.Close()

	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	book := idOf(t, ana.do("POST", "/api/books?name=a.epub", epub(t, "Whale"), 200))
	for _, kind := range []string{"chat", "voice"} {
		ana.do("PUT", "/api/services/"+kind, map[string]string{"provider": "other", "url": model.URL, "key": "secret-key", "model": "m1"}, 204)
	}
	if got := string(ana.do("GET", "/api/services", nil, 200)); strings.Contains(got, "secret-key") {
		t.Error("the key was sent back")
	}

	stream := string(ana.do("POST", "/api/books/"+book+"/chat", map[string]string{"question": "What colour is the whale?"}, 200))
	if !strings.Contains(stream, "It is white.") || !strings.Contains(stream, "event: done") {
		t.Fatalf("chat: %s", stream)
	}
	if !strings.Contains(asked, "very large indeed") || strings.Contains(asked, `"tools"`) {
		t.Errorf("sent to the model: %s", asked)
	}
	m := regexp.MustCompile(`event: done\ndata: {"id":(\d+)}`).FindStringSubmatch(stream)
	echo := idOf(t, ana.do("POST", "/api/echoes", map[string]any{"message": json.Number(m[1])}, 200))
	ana.do("PATCH", "/api/echoes/"+echo, map[string]string{"note": "remember this"}, 204)
	ben := someone()
	var inv struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &inv)
	ben.do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Ben", "password": "password2"}, 204)
	ben.do("PATCH", "/api/echoes/"+echo, map[string]string{"note": "not yours"}, 404)
	if got := string(ana.do("GET", "/api/kept", nil, 200)); !strings.Contains(got, `"note":"remember this"`) || !strings.Contains(got, "What colour") {
		t.Errorf("kept: %s", got)
	}

	ana.do("PUT", "/api/settings", map[string]string{"useService": "yes", "serviceVoice": "v"}, 204)
	var played struct{ ID string }
	json.Unmarshal(ana.do("POST", "/api/play", map[string]any{"book": json.Number(book), "chapter": 0, "block": 0, "sound": "shore"}, 200), &played)
	var list string
	for range 100 {
		list = string(ana.do("GET", "/api/play/"+played.ID+"/index.m3u8", nil, 200))
		if strings.Contains(list, "ENDLIST") {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !strings.Contains(list, "s00000.ts") {
		t.Fatalf("playlist: %s", list)
	}
	if n := len(ana.do("GET", "/api/play/"+played.ID+"/s00000.ts", nil, 200)); n < 1000 {
		t.Errorf("segment of %d bytes", n)
	}
	if got := string(ana.do("GET", "/api/play/"+played.ID+"/marks", nil, 200)); !strings.Contains(got, `"b":1`) {
		t.Errorf("marks: %s", got)
	}
	someone().do("GET", "/api/play/"+played.ID+"/index.m3u8", nil, 401)
	// A phone asks for a soundscape a stretch at a time.
	ask, _ := http.NewRequest("GET", ana.url+"/api/sounds/rain?level=40", nil)
	ask.Header.Set("Range", "bytes=6000000-6000999")
	got, err := ana.http.Do(ask)
	if err != nil {
		t.Fatal(err)
	}
	some, _ := io.ReadAll(got.Body)
	got.Body.Close()
	if got.StatusCode != http.StatusPartialContent || len(some) != 1000 {
		t.Fatalf("rain: %s, %d bytes", got.Status, len(some))
	}
	ana.do("GET", "/api/sounds/none", nil, 404)
	someone().do("GET", "/api/sounds/rain", nil, 401)
}

func TestOneKeyForChatAndVoice(t *testing.T) {
	_, someone := start(t)
	var keys []string
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keys = append(keys, r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/audio/speech": // this key may chat but not speak
			w.WriteHeader(http.StatusForbidden)
		case "/chat/completions":
			w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"OK\"}}]}\n\n"))
		default:
			w.Write([]byte(`{"data":[{"id":"m1"}]}`))
		}
	}))
	defer model.Close()

	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	in := func(key string) map[string]string {
		return map[string]string{"provider": "other", "url": model.URL, "key": key, "model": "m1", "voice": "v"}
	}
	check := func(kind, key string) string {
		body := in(key)
		body["kind"] = kind
		return string(ana.do("POST", "/api/services/check", body, 200))
	}
	ana.do("PUT", "/api/services/chat", in("first"), 204)
	// The second job takes the key already saved for the address.
	ana.do("PUT", "/api/services/voice", in(""), 204)
	if got := check("chat", ""); !strings.Contains(got, `"works":true`) {
		t.Errorf("chat: %s", got)
	}
	if got := check("voice", ""); !strings.Contains(got, `"works":false`) || !strings.Contains(got, "not allowed") {
		t.Errorf("voice: %s", got)
	}
	// A new key replaces it for both jobs.
	ana.do("PUT", "/api/services/voice", in("second"), 204)
	keys = nil
	check("chat", "")
	for _, k := range keys {
		if k != "Bearer second" {
			t.Errorf("chat used %q", k)
		}
	}
}

type fakePhone struct{ on, background bool }

func (f *fakePhone) Background() bool            { return f.background }
func (f *fakePhone) SetBackground(on bool) error { f.background = on; return nil }

func (f *fakePhone) State() reach.State {
	if !f.on {
		return reach.State{Step: "off"}
	}
	return reach.State{Step: "ready", Address: "https://atrilo.example.ts.net"}
}

func (f *fakePhone) Set(on bool) error { f.on = on; return nil }

// Only the owner can see or change the address for phones.
func TestPhoneAddress(t *testing.T) {
	s, someone := start(t)
	s.Phone = &fakePhone{}
	ana := someone()
	ana.do("POST", "/api/setup", map[string]any{"code": "ABCD-EFGH", "name": "Ana", "password": "correct horse"}, 204)
	ana.do("GET", "/api/phone/qr", nil, 404)
	ana.do("POST", "/api/phone", map[string]any{"on": true}, 200)
	if got := string(ana.do("GET", "/api/phone", nil, 200)); !strings.Contains(got, "example.ts.net") {
		t.Fatal(got)
	}
	if got := ana.do("GET", "/api/phone/qr", nil, 200); !bytes.HasPrefix(got, []byte("\x89PNG")) {
		t.Fatal("not a picture")
	}
	if got := string(ana.do("POST", "/api/background", map[string]any{"on": true}, 200)); !strings.Contains(got, "true") {
		t.Fatal(got)
	}
	someone().do("POST", "/api/background", map[string]any{"on": false}, 401)
	someone().do("GET", "/api/phone", nil, 401)
	someone().do("POST", "/api/phone", map[string]any{"on": false}, 401)
}
