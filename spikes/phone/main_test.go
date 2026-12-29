package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, h http.Handler, path string) (int, string, string) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, w.Header().Get("Content-Type"), w.Body.String()
}

func TestNothingWithoutToken(t *testing.T) {
	h := newHandler("secret", io.Discard)
	for _, p := range []string{"/", "/index.html", "/audio/ch1.json", "/wrong/", "/live/off/0/index.m3u8"} {
		if code, _, _ := get(t, h, p); code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", p, code)
		}
	}
	if code, _, body := get(t, h, "/secret/"); code != 200 || !strings.Contains(body, "<audio") {
		t.Errorf("page: got %d", code)
	}
}

func TestLivePlaylistGrows(t *testing.T) {
	h := newHandler("s", io.Discard)
	at := func(age time.Duration) string {
		code, _, body := get(t, h, "/s/live/rain/"+strconv.FormatInt(time.Now().Add(-age).Unix(), 10)+"/index.m3u8")
		if code != 200 {
			t.Fatalf("got %d", code)
		}
		return body
	}
	early, later, end := at(0), at(2*time.Minute), at(time.Hour)
	if strings.Count(early, "#EXTINF") >= strings.Count(later, "#EXTINF") {
		t.Error("playlist did not grow")
	}
	if strings.Contains(later, "ENDLIST") || !strings.Contains(end, "ENDLIST") {
		t.Error("ENDLIST must appear only once everything is revealed")
	}
}

func TestSegmentsExist(t *testing.T) {
	h := newHandler("s", io.Discard)
	for _, sound := range []string{"off", "rain", "drift"} {
		for _, ch := range []string{"ch1", "ch2"} {
			code, _, body := get(t, h, "/s/audio/"+sound+"/"+ch+".m3u8")
			if code != 200 {
				t.Fatalf("%s %s: %d", sound, ch, code)
			}
			for line := range strings.Lines(body) {
				if line = strings.TrimSpace(line); line != "" && line[0] != '#' {
					if code, _, _ := get(t, h, "/s/audio/"+sound+"/"+line); code != 200 {
						t.Errorf("missing %s/%s", sound, line)
					}
				}
			}
		}
	}
}

func TestMediaTypes(t *testing.T) {
	h := newHandler("s", io.Discard)
	for path, want := range map[string]string{
		"/s/audio/rain/ch1.m3u8":   "application/vnd.apple.mpegurl",
		"/s/audio/rain/ch1-000.ts": "video/mp2t",
	} {
		if _, got, _ := get(t, h, path); got != want {
			t.Errorf("%s: got %q, want %q", path, got, want)
		}
	}
}
