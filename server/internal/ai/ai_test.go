package ai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func fake(t *testing.T) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer k" {
			w.WriteHeader(401)
			return
		}
		w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\ndata: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\ndata: [DONE]\n"))
	}))
	t.Cleanup(s.Close)
	return s
}

func TestChatStreams(t *testing.T) {
	srv := fake(t)
	got, err := Service{URL: srv.URL, Key: "k", Local: true}.Chat(context.Background(), nil, nil)
	if err != nil || got != "Hello" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := (Service{URL: srv.URL, Key: "no", Local: true}).Chat(context.Background(), nil, nil); err == nil || !strings.Contains(err.Error(), "refused the key") {
		t.Errorf("got %v", err)
	}
}

func TestMembersCannotReachLocalAddresses(t *testing.T) {
	srv := fake(t)
	for _, u := range []string{srv.URL, "https://127.0.0.1:1/v1", "https://192.168.1.1/v1", "https://100.100.1.1/v1", "https://[::1]:1/v1"} {
		if _, err := (Service{URL: u, Key: "k"}).Chat(context.Background(), nil, nil); err == nil {
			t.Errorf("%s was allowed", u)
		}
	}
}

func TestWordTimes(t *testing.T) {
	got := wordTimes([]string{"a", "b", " ", "c"}, []float64{0, 1, 2, 3}, []float64{1, 2, 3, 4})
	if len(got) != 2 || got[0] != [2]float64{0, 2} || got[1] != [2]float64{3, 4} {
		t.Errorf("got %v", got)
	}
}

func TestModelsSayWhatIsFree(t *testing.T) {
	answer := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, answer) }))
	defer srv.Close()
	list := func(provider, kind, body string) (out []string) {
		answer = body
		models, err := Service{Provider: provider, URL: srv.URL + "/v1", Local: true}.Models(context.Background(), kind)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range models {
			out = append(out, m.ID+" "+m.Plan)
		}
		return out
	}
	for _, c := range []struct {
		provider, kind, body string
		want                 []string
	}{
		{"google", "chat", `{"data":[{"id":"models/gemini-4-neon"},{"id":"models/gemini-9"},{"id":"models/gemini-3.8-flash-tts"},{"id":"models/gemini-3.6-flash"},{"id":"models/gemini-3.8-flash"}]}`,
			[]string{"gemini-3.8-flash free", "gemini-3.6-flash free", "gemini-9 ", "gemini-4-neon paid"}},
		{"openrouter", "chat", `{"data":[{"id":"openrouter/auto","pricing":{"prompt":"-1","completion":"-1"}},{"id":"a/b","pricing":{"prompt":"0.1","completion":"0"}},{"id":"a/c:free","pricing":{"prompt":"0","completion":"0"}}]}`,
			[]string{"a/c:free free", "openrouter/auto paid", "a/b paid"}},
		{"cloudflare", "chat", `{"result":[{"id":"1","name":"@cf/zai-org/glm-5.3","task":{"name":"Text Generation"}},{"id":"2","name":"@cf/deepgram/aura-2-en","task":{"name":"Text-to-Speech"}},{"id":"3","name":"` + CloudflareModel + `","task":{"name":"Text Generation"}}]}`,
			[]string{CloudflareModel + " free", "@cf/zai-org/glm-5.3 paid"}},
		{"cloudflare", "voice", `{"result":[{"id":"1","name":"@cf/zai-org/glm-5.3"},{"id":"2","name":"@cf/deepgram/aura-2-en"}]}`, []string{"@cf/deepgram/aura-2-en "}},
		{"elevenlabs", "voice", `[{"model_id":"eleven_flash","name":"Flash","can_do_text_to_speech":true},{"model_id":"eleven_sts","can_do_text_to_speech":false}]`, []string{"eleven_flash "}},
	} {
		if got := list(c.provider, c.kind, c.body); !slices.Equal(got, c.want) {
			t.Errorf("%s %s: %q, want %q", c.provider, c.kind, got, c.want)
		}
	}
}
