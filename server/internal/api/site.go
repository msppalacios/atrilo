package api

import (
	"bytes"
	"errors"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var basePath = regexp.MustCompile(`^(/[A-Za-z0-9_~-][A-Za-z0-9._~-]*)+$`)

// CleanBasePath accepts "atrilo", "/atrilo/" and so on, and returns "/atrilo".
func CleanBasePath(p string) (string, error) {
	p = strings.Trim(p, "/")
	if p == "" {
		return "", nil
	}
	p = "/" + p
	if !basePath.MatchString(p) {
		return "", errors.New("the base path may hold only letters, digits and . _ ~ -, such as /atrilo")
	}
	return p, nil
}

// mounted serves the site under BasePath. Requests without it are served too,
// for proxies that remove it themselves.
func (s *Server) mounted(next http.Handler) http.Handler {
	if s.BasePath == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch rest, under := strings.CutPrefix(r.URL.Path, s.BasePath); {
		case under && rest == "":
			http.Redirect(w, r, s.BasePath+"/", http.StatusPermanentRedirect)
		case under && rest[0] == '/':
			inner := new(http.Request)
			*inner = *r
			inner.URL = new(url.URL)
			*inner.URL = *r.URL
			inner.URL.Path, inner.URL.RawPath = rest, ""
			next.ServeHTTP(w, inner)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

// web serves the built app, falling back to it for its own addresses.
func (s *Server) web() http.Handler {
	files := http.FileServerFS(s.Web)
	// The built page refers to its files as "./..."; its own addresses are
	// several folders deep, so they are made to start at the base path.
	page, _ := fs.ReadFile(s.Web, "index.html")
	page = bytes.ReplaceAll(page, []byte(`="./`), []byte(`="`+s.BasePath+`/`))
	page = bytes.Replace(page, []byte("<head>"), []byte("<head>\n    <meta name=\"atrilo-base\" content=\""+html.EscapeString(s.BasePath)+"\" />"), 1)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if _, err := fs.Stat(s.Web, name); err != nil || name == "" || name == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(page))
			return
		}
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
