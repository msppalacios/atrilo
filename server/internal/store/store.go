// Package store keeps the whole library in one folder: a SQLite database, book
// files and a key. Copying the folder moves the library.
package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

type Store struct {
	DB   *sql.DB
	Dir  string
	aead cipher.AEAD
	lock *os.File
	id   string
}

// ID tells this library from another; it stays the same when the folder moves.
func (s *Store) ID() string { return s.id }

// ErrInUse means another process holds the library.
var ErrInUse = errors.New("another copy of Atrilo is already using")

// Open opens (or creates) the library in dir. Only one process may hold it.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dir, "books"), 0o700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("%w %s", ErrInUse, dir)
	}
	// Uploads cut off by a crash. Only one process holds the folder, so none is in use.
	if cut, err := filepath.Glob(filepath.Join(dir, "upload-*")); err == nil {
		for _, f := range cut {
			os.Remove(f)
		}
	}
	key, err := loadKey(filepath.Join(dir, "secret.key"))
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "foreign_keys(ON)", "synchronous(NORMAL)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "atrilo.db")+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("preparing database: %w", err)
	}
	// Columns added since the first release. A library that has them says so.
	for _, c := range []string{
		"books ADD COLUMN finished INTEGER NOT NULL DEFAULT 0",
		"books ADD COLUMN checked INTEGER NOT NULL DEFAULT 0", // fiction looked at
		"books ADD COLUMN colors INTEGER NOT NULL DEFAULT 0",  // cover colors, by the version that read them
		"reading_days ADD COLUMN seconds INTEGER NOT NULL DEFAULT 0",
		"reading_days ADD COLUMN book_id INTEGER NOT NULL DEFAULT 0",
		"users ADD COLUMN photo BLOB",
		"users ADD COLUMN photo_at INTEGER NOT NULL DEFAULT 0",
		"books ADD COLUMN was TEXT NOT NULL DEFAULT ''",          // title and author before the first change
		"underlines ADD COLUMN short INTEGER NOT NULL DEFAULT 0", // words of the book in short
		"sent ADD COLUMN short INTEGER NOT NULL DEFAULT 0",
		"reading_days ADD COLUMN goal INTEGER NOT NULL DEFAULT 0", // minutes aimed for that day
		"echoes ADD COLUMN note TEXT NOT NULL DEFAULT ''",
		"underlines ADD COLUMN color TEXT NOT NULL DEFAULT 'yellow'",
	} {
		if _, err := db.Exec("ALTER TABLE " + c); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return nil, fmt.Errorf("updating database: %w", err)
		}
	}
	return &Store{DB: db, Dir: dir, aead: aead, lock: lock, id: Hash("library\x00" + string(key))[:8]}, nil
}

func (s *Store) Close() error { return errors.Join(s.DB.Close(), s.lock.Close()) }

// BookDir is where one book's files live.
func (s *Store) BookDir(id int64) string {
	return filepath.Join(s.Dir, "books", fmt.Sprint(id))
}

func loadKey(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		if len(b) != 32 {
			return nil, fmt.Errorf("%s is damaged", path)
		}
		return b, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	b = make([]byte, 32)
	rand.Read(b)
	return b, os.WriteFile(path, b, 0o600)
}

// Seal encrypts a service key for storage.
func (s *Store) Seal(plain string) []byte {
	if plain == "" {
		return nil
	}
	nonce := make([]byte, s.aead.NonceSize())
	rand.Read(nonce)
	return s.aead.Seal(nonce, nonce, []byte(plain), nil)
}

// Unseal reverses Seal.
func (s *Store) Unseal(b []byte) (string, error) {
	if len(b) == 0 {
		return "", nil
	}
	n := s.aead.NonceSize()
	if len(b) < n {
		return "", errors.New("stored key is damaged")
	}
	out, err := s.aead.Open(nil, b[:n], b[n:], nil)
	return string(out), err
}

// Token returns a new random secret and Hash its stored form.
func Token() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func Hash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Key is the secret service keys are encrypted with.
func (s *Store) Key() ([]byte, error) { return loadKey(filepath.Join(s.Dir, "secret.key")) }

// SetKey replaces that secret, when a backup brings its own.
func (s *Store) SetKey(key []byte) error {
	block, err := aes.NewCipher(key)
	if err != nil || len(key) != 32 {
		return errors.New("the key in the backup is damaged")
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.Dir, "secret.key"), key, 0o600); err != nil {
		return err
	}
	s.aead, s.id = aead, Hash("library\x00" + string(key))[:8]
	return nil
}
