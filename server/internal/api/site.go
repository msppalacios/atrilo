package api

import (
	"bytes"
	"compress/gzip"
	"errors"
	"html"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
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
	// Scripts and styles are packed the first time they are wanted: a phone away
	// from home gets a third of the bytes.
	var small sync.Map
	packed := func(name string) []byte {
		if e := path.Ext(name); e != ".js" && e != ".css" && e != ".svg" {
			return nil
		}
		if b, ok := small.Load(name); ok {
			return b.([]byte)
		}
		raw, err := fs.ReadFile(s.Web, name)
		if err != nil {
			return nil
		}
		var out bytes.Buffer
		z := gzip.NewWriter(&out)
		z.Write(raw)
		z.Close()
		small.Store(name, out.Bytes())
		return out.Bytes()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		_, err := fs.Stat(s.Web, name)
		if err != nil && strings.HasPrefix(name, "assets/") {
			// From an older version. The page in its place would be read as a script.
			http.NotFound(w, r)
			return
		}
		if err != nil || name == "" || name == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeContent(w, r, "index.html", time.Time{}, bytes.NewReader(page))
			return
		}
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		if b := packed(name); b != nil {
			w.Header().Set("Vary", "Accept-Encoding")
			if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Content-Type", mime.TypeByExtension(path.Ext(name)))
				w.Header().Set("Content-Length", strconv.Itoa(len(b)))
				if r.Method != http.MethodHead {
					w.Write(b)
				}
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}
