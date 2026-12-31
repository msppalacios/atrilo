package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"atrilo/internal/audio"
)

func story(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container><rootfiles><rootfile full-path="c.opf"/></rootfiles></container>`,
		"c.opf":                  `<package><metadata><title>Story</title></metadata><manifest><item id="a" href="a.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="a"/></spine></package>`,
		"a.xhtml":                `<html><body><h1>One</h1><p>“Where is the boat?” asked Mira. “Gone,” said Tom.</p></body></html>`,
	} {
		f, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(body))
	}
	z.Close()
	return b.Bytes()
}

func TestCharacterVoices(t *testing.T) {
	s, someone := start(t)
	if s.Player.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	wav := append([]byte("RIFF\x24\x7d\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x80\x3e\x00\x00\x00\x7d\x00\x00\x02\x00\x10\x00data\x00\x7d\x00\x00"), make([]byte, 32000)...)
	var mu sync.Mutex
	said := map[string]string{} // words to voice
	asked := 0
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/audio/speech":
			var in struct{ Input, Voice string }
			body, _ := io.ReadAll(r.Body)
			json.Unmarshal(body, &in)
			said[in.Input] = in.Voice
			w.Header().Set("Content-Type", "audio/wav")
			w.Write(wav)
		case "/chat/completions":
			asked++
			answer := `Here: {"people":[{"name":"Mira","gender":"female","about":"Asks"},{"name":"Tom","gender":"male","about":"Answers"}],"lines":{"1":"Mira","2":"Tom"}}`
			chunk, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"delta": map[string]string{"content": answer}}}})
			w.Write([]byte("data: " + string(chunk) + "\n\n"))
		}
	}))
	defer model.Close()

	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	book := idOf(t, ana.do("POST", "/api/books?name=s.epub", story(t), 200))
	for _, kind := range []string{"chat", "voice"} {
		ana.do("PUT", "/api/services/"+kind, map[string]string{"provider": "openai", "url": model.URL, "key": "k", "model": "m1"}, 204)
	}
	ana.do("PUT", "/api/settings", map[string]string{"useService": "yes", "serviceVoice": "alloy"}, 204)
	at := "/api/books/" + book
	ana.do("PUT", at+"/reading", map[string]string{"cast": "on", "serviceVoice": "sage", "expressiveness": "expressive"}, 204)
	ana.do("PUT", at+"/reading", map[string]string{"cast": "maybe"}, 400)
	ana.do("PUT", at+"/reading", map[string]string{"size": "3"}, 400)

	play := func() {
		var played struct{ ID string }
		json.Unmarshal(ana.do("POST", "/api/play", map[string]any{"book": json.Number(book), "block": 0}, 200), &played)
		for range 100 {
			if strings.Contains(string(ana.do("GET", "/api/play/"+played.ID+"/marks", nil, 200)), `"done":true`) {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("too slow")
	}
	play()
	mu.Lock()
	narrator, mira, tom := said["asked Mira."], said["“Where is the boat?”"], said["“Gone,”"]
	mu.Unlock()
	if narrator != "sage" || mira == "" || tom == "" || mira == "sage" || tom == "sage" || mira == tom {
		t.Fatalf("voices: %v", said)
	}

	var cast struct{ People []character }
	json.Unmarshal(ana.do("GET", at+"/cast", nil, 200), &cast)
	if len(cast.People) != 2 || cast.People[0].Name != "Mira" || cast.People[0].Voice != mira {
		t.Fatalf("cast: %+v", cast.People)
	}
	// A hidden voice is given to nobody, and each reader hides their own.
	hide, _ := json.Marshal([]string{mira})
	ana.do("PUT", "/api/settings", map[string]string{"hiddenVoices": string(hide)}, 204)
	json.Unmarshal(ana.do("GET", at+"/cast", nil, 200), &cast)
	if cast.People[0].Voice == mira || cast.People[1].Voice == mira || cast.People[0].Voice == "" {
		t.Fatalf("a hidden voice is used: %+v", cast.People)
	}
	ana.do("PUT", "/api/settings", map[string]string{"hiddenVoices": strings.Repeat("x", 20_001)}, 400)
	ana.do("PUT", "/api/settings", map[string]string{"hiddenVoices": "[]"}, 204)
	json.Unmarshal(ana.do("GET", at+"/cast", nil, 200), &cast)
	who := json.Number(strconv.FormatInt(cast.People[1].ID, 10))
	ana.do("PATCH", at+"/cast/"+string(who), map[string]string{"voice": "coral"}, 204)
	// The reader says the first line is Tom's.
	ana.do("PUT", at+"/lines/1", map[string]any{"q": 1, "who": who}, 204)
	ana.do("PUT", at+"/lines/1", map[string]any{"q": 9, "who": who}, 404)
	if got := string(ana.do("GET", at+"/lines/1", nil, 200)); !strings.Contains(got, `"text":"“Where is the boat?”","who":`+string(who)) {
		t.Errorf("lines: %s", got)
	}
	play()
	mu.Lock()
	if said["“Where is the boat?”"] != "coral" || asked != 1 {
		t.Errorf("after the correction: %v, asked %d times", said, asked)
	}
	mu.Unlock()

	var saved struct{ ID string }
	json.Unmarshal(ana.do("POST", at+"/chapters/0/save", map[string]string{}, 200), &saved)
	for range 100 {
		if strings.Contains(string(ana.do("GET", "/api/play/"+saved.ID+"/marks", nil, 200)), `"done":true`) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if got := ana.do("GET", "/api/play/"+saved.ID+"/save.m4a", nil, 200); len(got) < 1000 || string(got[4:8]) != "ftyp" {
		t.Errorf("saved file of %d bytes", len(got))
	}

	var inv struct{ Invite string }
	json.Unmarshal(ana.do("POST", "/api/invites", nil, 200), &inv)
	ben := someone()
	ben.do("POST", "/api/join", map[string]string{"invite": inv.Invite, "name": "Ben", "password": "password2"}, 204)
	for _, path := range []string{"/reading", "/cast", "/lines/1"} {
		ben.do("GET", at+path, nil, 404)
	}
	ben.do("POST", at+"/chapters/0/save", map[string]string{}, 404)
	ben.do("GET", "/api/play/"+saved.ID+"/save.m4a", nil, 404)
	ben.do("PUT", at+"/reading", map[string]string{"cast": "off"}, 404)
	ben.do("PATCH", at+"/cast/"+string(who), map[string]string{"voice": "onyx"}, 404)
	ben.do("PUT", at+"/lines/1", map[string]any{"q": 1, "who": 0}, 404)
}

func TestReadingBeginsAtTheSpot(t *testing.T) {
	// Two shortened paragraphs that stand for the same block of the book.
	list := func() []audio.Block {
		return []audio.Block{{N: 3001, At: 40}, {N: 3002, At: 40}, {N: 3003, At: 44}}
	}
	if got := (spot{Line: 3002, Word: 7}).trim(list()); len(got) != 2 || got[0].N != 3002 || got[0].From != 7 || got[1].From != 0 {
		t.Errorf("trimmed to %+v", got)
	}
	if got := (spot{Line: 9, Word: 7}).trim(list()); len(got) != 3 || got[0].From != 0 {
		t.Errorf("a paragraph that is not there: %+v", got)
	}
	if got := (spot{}).trim(list()); len(got) != 3 {
		t.Errorf("no spot: %+v", got)
	}
}
