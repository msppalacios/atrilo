package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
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
