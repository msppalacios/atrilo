package api

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCleanBasePath(t *testing.T) {
	for in, want := range map[string]string{"": "", "/": "", "atrilo": "/atrilo", "/atrilo/": "/atrilo", "/a/b": "/a/b"} {
		if got, err := CleanBasePath(in); err != nil || got != want {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"/a b", `/a"><script>`, "/..", "/a//b", "http://x/a"} {
		if got, err := CleanBasePath(in); err == nil {
			t.Errorf("%q was accepted as %q", in, got)
		}
	}
}

func TestServedUnderABasePath(t *testing.T) {
	s, _ := start(t)
	s.BasePath = "/atrilo"
	s.Web = fstest.MapFS{"index.html": {Data: []byte(`<head></head><script src="./assets/a.js">`)}}
	h := httptest.NewServer(s.Handler())
	defer h.Close()
	jar, _ := cookiejar.New(nil)
	a := person{t, h.URL, &http.Client{Jar: jar}}

	page := string(a.do("GET", "/atrilo/book/3", nil, 200))
	for _, want := range []string{`name="atrilo-base" content="/atrilo"`, `src="/atrilo/assets/a.js"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s: %s", want, page)
		}
	}
	a.do("POST", "/atrilo/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	a.do("GET", "/atrilo/api/books", nil, 200)
	// The cookie is sent only to Atrilo, not to other apps on the same host.
	for path, want := range map[string]int{"/atrilo/x": 1, "/other": 0} {
		u, _ := url.Parse(h.URL + path)
		if got := len(jar.Cookies(u)); got != want {
			t.Errorf("%s gets %d cookies, want %d", path, got, want)
		}
	}
	stay := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := stay.Get(h.URL + "/atrilo")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.Header.Get("Location") != "/atrilo/" {
		t.Errorf("redirected to %q", res.Header.Get("Location"))
	}
}
