package api

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSiteFiles(t *testing.T) {
	code := strings.Repeat("let a = 1;\n", 200)
	s := &Server{Web: fstest.MapFS{"index.html": {Data: []byte("<head></head>app")}, "assets/a.js": {Data: []byte(code)}}}
	get := func(path, accepts string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Accept-Encoding", accepts)
		w := httptest.NewRecorder()
		s.web().ServeHTTP(w, r)
		return w
	}
	if w := get("/assets/a.js", "gzip, br"); w.Header().Get("Content-Encoding") != "gzip" || w.Body.Len() >= len(code) {
		t.Errorf("not packed: %v", w.Header())
	} else if z, err := gzip.NewReader(w.Body); err != nil {
		t.Error(err)
	} else if b, _ := io.ReadAll(z); string(b) != code {
		t.Error("unpacks to something else")
	}
	if w := get("/assets/a.js", ""); w.Body.String() != code {
		t.Error("a browser that cannot unpack got packed bytes")
	}
	// A script from an older version is missing, not the page: a page in its
	// place would leave the app black.
	if w := get("/assets/old.js", "gzip"); w.Code != 404 {
		t.Errorf("missing file: %d", w.Code)
	}
	if w := get("/book/1", "gzip"); w.Code != 200 || !strings.Contains(w.Body.String(), "app") {
		t.Errorf("an address of the app's own: %d", w.Code)
	}
}
