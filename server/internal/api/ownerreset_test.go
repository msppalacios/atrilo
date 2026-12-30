package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOwnerReset(t *testing.T) {
	s, someone := start(t)
	ana := someone()
	ana.do("POST", "/api/setup", map[string]string{"code": "ABCD-EFGH", "name": "Ana", "password": "password1"}, 204)
	code := strings.Repeat("k", 32)
	ask := func(code, password string) map[string]string {
		return map[string]string{"code": code, "password": password}
	}
	file := filepath.Join(s.Store.Dir, resetCode)

	// Nothing to reset with until the app has left a code.
	someone().do("POST", "/api/reset", ask(code, "password2"), 400)
	someone().do("POST", "/api/reset", ask("", "password2"), 400)
	if err := os.WriteFile(file, []byte(code+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	someone().do("POST", "/api/reset", ask("guess", "password2"), 400)

	// An old code is no good.
	then := time.Now().Add(-time.Hour)
	os.Chtimes(file, then, then)
	someone().do("POST", "/api/reset", ask(code, "password2"), 400)
	os.Chtimes(file, time.Now(), time.Now())

	p := someone()
	if got := string(p.do("POST", "/api/reset", ask(code, ""), 200)); !strings.Contains(got, `"Ana"`) {
		t.Fatalf("no name in %s", got)
	}
	p.do("POST", "/api/reset", ask(code, "password2"), 204)
	p.do("GET", "/api/books", nil, 200)
	ana.do("GET", "/api/books", nil, 401)
	ana.do("POST", "/api/login", map[string]string{"name": "Ana", "password": "password2"}, 204)
	// Used once.
	someone().do("POST", "/api/reset", ask(code, "password3"), 400)
}
