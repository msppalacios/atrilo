package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"atrilo/internal/store"
)

func TestBackupComesBack(t *testing.T) {
	open := func() *Server {
		st, err := store.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		return &Server{Store: st}
	}
	old, new := open(), open()
	sealed := old.Store.Seal("a service key")
	for _, q := range []string{
		"INSERT INTO users(id, name, pass, owner) VALUES (1, 'ana', 'x', 1)",
		"INSERT INTO books(id, user_id, title, author, format, hash, blocks, words) VALUES (7, 1, 'T', 'A', 'epub', 'h', 1, 2)",
		"INSERT INTO blocks(book_id, n, kind, text) VALUES (7, 0, 'p', 'the ferry left')",
	} {
		if _, err := old.Store.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := old.Store.DB.Exec("INSERT INTO services(user_id, kind, provider, url, key) VALUES (1, 'chat', 'openai', 'u', ?)", sealed); err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	if err := old.writeBackup(&file); err != nil {
		t.Fatal(err)
	}
	var told []moving
	if err := os.MkdirAll(old.Store.BookDir(7), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old.Store.BookDir(7), "cover"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := old.writeLibrary(io.Discard, func(m moving) { told = append(told, m) }); err != nil {
		t.Fatal(err)
	}
	if len(told) != 2 || told[0] != (moving{true, 0, 1}) || told[1] != (moving{true, 1, 1}) {
		t.Fatalf("progress: %v", told)
	}
	take := func() error {
		return new.takeBackup(bytes.NewReader(file.Bytes()), int64(file.Len()), t.TempDir())
	}
	// Renames need one filesystem; the test's folders share it.
	if err := take(); err != nil {
		t.Fatal(err)
	}
	var found int
	if err := new.Store.DB.QueryRow("SELECT count(*) FROM blocks_fts WHERE blocks_fts MATCH 'ferry'").Scan(&found); err != nil || found != 1 {
		t.Fatalf("search after restore: %d %v", found, err)
	}
	var key []byte
	new.Store.DB.QueryRow("SELECT key FROM services").Scan(&key)
	if plain, err := new.Store.Unseal(key); err != nil || plain != "a service key" {
		t.Fatalf("service key: %q %v", plain, err)
	}
	// A library with an owner is never written over.
	if err := take(); err == nil {
		t.Fatal("restored over a library in use")
	}
}

func TestMoveAddress(t *testing.T) {
	for in, ok := range map[string]bool{
		"books.example.com": true, "https://books.example.com/atrilo/": true, "http://192.168.1.5:8484": true,
		"http://100.101.1.2:8484": true, "http://203.0.113.9:8484": false, "http://books.example.com": false,
		"ftp://x": false, "https://a:b@host": false,
	} {
		if _, err := moveTo(in); (err == nil) != ok {
			t.Errorf("%s: %v", in, err)
		}
	}
}

func TestSamePlace(t *testing.T) {
	text := []span{{0, 10}, {10, 30}}
	audio := []span{{0, 100}, {100, 600}}
	for at, want := range map[int]int{0: 0, 5: 50, 25: 400, 39: 680} {
		if got := samePlace(text, audio, 40, 700, at); got != want {
			t.Errorf("block %d: second %d, want %d", at, got, want)
		}
	}
	if got := samePlace(text, audio[:1], 40, 100, 20); got != 50 {
		t.Errorf("different chapters: %d", got)
	}
}

func TestAboutBackup(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := &Server{Store: st}
	for _, q := range []string{
		"INSERT INTO users(id, name, pass, owner) VALUES (1, 'ana', 'x', 1)",
		"INSERT INTO books(id, user_id, title, author, format, hash, blocks, words, added) VALUES (7, 1, 'T', 'A', 'epub', 'h', 1, 2, 100)",
		"INSERT INTO underlines(user_id, book_id, block, text, created) VALUES (1, 7, 0, 'old', 100)",
	} {
		if _, err := st.DB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	about := func() (out struct {
		Bytes, Last int64
		All, New    struct{ Books, Kept, Chats, Accounts int }
	}) {
		t.Helper()
		w := httptest.NewRecorder()
		if err := s.aboutBackup(w, nil, &User{ID: 1, Owner: true}); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if a := about(); a.Last != 0 || a.Bytes == 0 || a.All.Books != 1 || a.All.Kept != 1 || a.New != a.All {
		t.Fatalf("before a backup: %+v", a)
	}
	if err := s.backup(httptest.NewRecorder(), nil, &User{ID: 1, Owner: true}); err != nil {
		t.Fatal(err)
	}
	if a := about(); a.Last == 0 || a.New.Books != 0 || a.New.Kept != 0 || a.All.Books != 1 {
		t.Fatalf("after a backup: %+v", a)
	}
}
