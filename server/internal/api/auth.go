package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"atrilo/internal/store"
)

const (
	// Argon2id as recommended by OWASP: 19 MiB, 2 passes, 1 thread.
	argonMemory, argonTime = 19 * 1024, 2
)

// hashing passwords takes memory, so only a few run at once.
var hashing = make(chan struct{}, 4)

func hashPassword(pass string, salt []byte) string {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	key := argon2.IDKey([]byte(pass), salt, argonTime, argonMemory, 1, 32)
	return base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

func newHash(pass string) string {
	salt := make([]byte, 16)
	rand.Read(salt)
	return hashPassword(pass, salt)
}

func verify(pass, stored string) bool {
	s, _, _ := strings.Cut(stored, "$")
	salt, err := base64.RawStdEncoding.DecodeString(s)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashPassword(pass, salt)), []byte(stored)) == 1
}

// dummy makes a wrong name take as long as a wrong password.
var dummy = sync.OnceValue(func() string { return newHash("nobody") })

// limiter slows guessing: after a burst, one try every half minute per key.
type limiter struct {
	mu    sync.Mutex
	tries map[string]*bucket
}

type bucket struct {
	left float64
	at   time.Time
}

const burst = 8

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.tries == nil || len(l.tries) > 10000 {
		l.tries = map[string]*bucket{}
	}
	b := l.tries[key]
	now := time.Now()
	if b == nil {
		b = &bucket{burst, now}
		l.tries[key] = b
	}
	b.left = min(burst, b.left+now.Sub(b.at).Seconds()/30)
	b.at = now
	if b.left < 1 {
		return false
	}
	b.left--
	return true
}

var errSlow = fail{http.StatusTooManyRequests, "too many tries; wait a minute"}

func client(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	// A reverse proxy on this machine or its private network names the real
	// caller, last in the list. Nobody outside is believed.
	if peer := net.ParseIP(host); peer != nil && (peer.IsLoopback() || peer.IsPrivate()) {
		list := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if real := net.ParseIP(strings.TrimSpace(list[len(list)-1])); real != nil {
			return real.String()
		}
	}
	return host
}

type credentials struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Code     string `json:"code"`
	Invite   string `json:"invite"`
}

func (c *credentials) check() error {
	c.Name = strings.TrimSpace(c.Name)
	if n := utf8.RuneCountInString(c.Name); n < 1 || n > 40 {
		return bad("choose a name of up to 40 characters")
	}
	if n := len(c.Password); n < 8 || n > 200 {
		return bad("the password needs at least 8 characters")
	}
	return nil
}

// host is what holds the library: "mac" or "linux" for the desktop apps, which
// keep it on a person's own computer, and "" for a server. The screens take
// their words from this, never from the device that shows them.
func (s *Server) host() string {
	switch {
	case s.Install != "app":
		return ""
	case runtime.GOOS == "darwin":
		return "mac"
	}
	return "linux"
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) error {
	var users int
	if err := s.Store.DB.QueryRow("SELECT count(*) FROM users").Scan(&users); err != nil {
		return err
	}
	out := map[string]any{"setup": users == 0, "version": s.Version, "host": s.host()}
	if u, err := s.user(r); err == nil {
		out["user"] = u
	}
	return reply(w, out)
}

func (s *Server) setup(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := read(w, r, &c); err != nil {
		return err
	}
	if !s.limiter.allow("setup " + client(r)) {
		return errSlow
	}
	code := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(c.Code), "-", ""))
	if s.SetupCode == "" || subtle.ConstantTimeCompare([]byte(code), []byte(strings.ReplaceAll(s.SetupCode, "-", ""))) != 1 {
		return bad("that setup code is not right; it is printed where Atrilo was started")
	}
	if err := c.check(); err != nil {
		return err
	}
	res, err := s.Store.DB.Exec("INSERT INTO users(name, pass, owner) SELECT ?, ?, 1 WHERE NOT EXISTS (SELECT 1 FROM users)", c.Name, newHash(c.Password))
	if err := changed(res, err); err != nil {
		if errors.Is(err, errNotFound) {
			return fail{http.StatusConflict, "this library already has an owner"}
		}
		return err
	}
	uid, _ := res.LastInsertId()
	return s.startSession(w, r, uid)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := read(w, r, &c); err != nil {
		return err
	}
	name := strings.ToLower(strings.TrimSpace(c.Name))
	// Both limits must pass: per address, and per name across addresses.
	if !s.limiter.allow("login "+client(r)) || !s.limiter.allow("name "+name) {
		return errSlow
	}
	if len(c.Password) > 200 {
		return bad("wrong name or password")
	}
	var uid int64
	stored := ""
	if err := s.Store.DB.QueryRow("SELECT id, pass FROM users WHERE name = ?", strings.TrimSpace(c.Name)).Scan(&uid, &stored); err != nil {
		verify(c.Password, dummy())
		return bad("wrong name or password")
	}
	if !verify(c.Password, stored) {
		return bad("wrong name or password")
	}
	return s.startSession(w, r, uid)
}

func (s *Server) join(w http.ResponseWriter, r *http.Request) error {
	var c credentials
	if err := read(w, r, &c); err != nil {
		return err
	}
	if !s.limiter.allow("join " + client(r)) {
		return errSlow
	}
	if err := c.check(); err != nil {
		return err
	}
	hashed := newHash(c.Password)
	tx, err := s.Store.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec("DELETE FROM invites WHERE hash = ? AND expires > unixepoch()", store.Hash(c.Invite))
	if err := changed(res, err); err != nil {
		if errors.Is(err, errNotFound) {
			return bad("this invite has been used or has expired")
		}
		return err
	}
	res, err = tx.Exec("INSERT INTO users(name, pass) VALUES (?, ?)", c.Name, hashed)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return bad("that name is taken")
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	uid, _ := res.LastInsertId()
	return s.startSession(w, r, uid)
}

// cookie is named after the library, because browsers share cookies between the
// ports of one host.
func (s *Server) cookie(value string, age int) *http.Cookie {
	path := s.BasePath
	if path == "" {
		path = "/"
	}
	return &http.Cookie{Name: "atrilo-" + s.Store.ID(), Value: value, Path: path, MaxAge: age,
		HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

// secure reports whether the browser reached us over HTTPS.
func secure(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, uid int64) error {
	token := store.Token()
	if _, err := s.Store.DB.Exec("INSERT INTO sessions(hash, user_id, device) VALUES (?, ?, ?)", store.Hash(token), uid, device(r.UserAgent())); err != nil {
		return err
	}
	c := s.cookie(token, 180*24*3600)
	c.Secure = secure(r)
	http.SetCookie(w, c)
	return ok(w)
}

// device gives a session a name a person would recognize.
func device(agent string) string {
	what := "Browser"
	for _, k := range []string{"iPhone", "iPad", "Android", "Macintosh", "Linux", "Windows"} {
		if strings.Contains(agent, k) {
			what = k
			break
		}
	}
	if what == "Macintosh" {
		what = "Mac"
	}
	return what
}

func (s *Server) user(r *http.Request) (*User, error) {
	denied := fail{http.StatusUnauthorized, "sign in first"}
	c, err := r.Cookie(s.cookie("", 0).Name)
	if err != nil {
		return nil, denied
	}
	var u User
	var seen int64
	err = s.Store.DB.QueryRow(`SELECT u.id, u.name, u.owner, u.may_share, u.photo_at, s.id, s.seen FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.hash = ? AND s.seen > unixepoch() - 180*86400`, store.Hash(c.Value)).Scan(&u.ID, &u.Name, &u.Owner, &u.MayShare, &u.Photo, &u.session, &seen)
	if err != nil {
		return nil, denied
	}
	if time.Now().Unix()-seen > 3600 {
		s.Store.DB.Exec("UPDATE sessions SET seen = unixepoch() WHERE id = ?", u.session)
	}
	return &u, nil
}

func (s *Server) logout(w http.ResponseWriter, _ *http.Request, u *User) error {
	if _, err := s.Store.DB.Exec("DELETE FROM sessions WHERE id = ?", u.session); err != nil {
		return err
	}
	http.SetCookie(w, s.cookie("", -1))
	return ok(w)
}

func (s *Server) devices(w http.ResponseWriter, _ *http.Request, u *User) error {
	rows, err := s.Store.DB.Query("SELECT id, device, seen FROM sessions WHERE user_id = ? ORDER BY seen DESC", u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	type dev struct {
		ID      int64  `json:"id"`
		Name    string `json:"name"`
		Seen    int64  `json:"seen"`
		Current bool   `json:"current"`
	}
	out := []dev{}
	for rows.Next() {
		var d dev
		if err := rows.Scan(&d.ID, &d.Name, &d.Seen); err != nil {
			return err
		}
		d.Current = d.ID == u.session
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

func (s *Server) deleteDevice(w http.ResponseWriter, r *http.Request, u *User) error {
	if err := changed(s.Store.DB.Exec("DELETE FROM sessions WHERE id = ? AND user_id = ?", id(r, "id"), u.ID)); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) password(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct{ Old, New string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if !s.limiter.allow(fmt.Sprint("password ", u.ID)) {
		return errSlow
	}
	var stored string
	if err := s.Store.DB.QueryRow("SELECT pass FROM users WHERE id = ?", u.ID).Scan(&stored); err != nil {
		return err
	}
	if len(in.Old) > 200 || !verify(in.Old, stored) {
		return bad("the current password is not right")
	}
	if len(in.New) < 8 || len(in.New) > 200 {
		return bad("the password needs at least 8 characters")
	}
	if _, err := s.Store.DB.Exec("UPDATE users SET pass = ? WHERE id = ?", newHash(in.New), u.ID); err != nil {
		return err
	}
	// Other devices must sign in again.
	if _, err := s.Store.DB.Exec("DELETE FROM sessions WHERE user_id = ? AND id != ?", u.ID, u.session); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) people(w http.ResponseWriter, _ *http.Request, _ *User) error {
	rows, err := s.Store.DB.Query("SELECT id, name, owner, may_share, photo_at FROM users ORDER BY owner DESC, name")
	if err != nil {
		return err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Owner, &u.MayShare, &u.Photo); err != nil {
			return err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return reply(w, out)
}

func (s *Server) invite(w http.ResponseWriter, _ *http.Request, _ *User) error {
	token := store.Token()
	if _, err := s.Store.DB.Exec("DELETE FROM invites WHERE expires <= unixepoch()"); err != nil {
		return err
	}
	if _, err := s.Store.DB.Exec("INSERT INTO invites(hash, expires) VALUES (?, unixepoch() + 3*86400)", store.Hash(token)); err != nil {
		return err
	}
	out := map[string]string{"invite": token}
	if a := s.Address.Load(); a != nil {
		out["address"] = *a
	}
	return reply(w, out)
}

func (s *Server) patchPerson(w http.ResponseWriter, r *http.Request, _ *User) error {
	var in struct{ MayShare bool }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if err := changed(s.Store.DB.Exec("UPDATE users SET may_share = ? WHERE id = ? AND owner = 0", in.MayShare, id(r, "id"))); err != nil {
		return err
	}
	return ok(w)
}

func (s *Server) deletePerson(w http.ResponseWriter, r *http.Request, _ *User) error {
	uid := id(r, "id")
	books, err := s.bookIDs(uid)
	if err != nil {
		return err
	}
	if err := changed(s.Store.DB.Exec("DELETE FROM users WHERE id = ? AND owner = 0", uid)); err != nil {
		return err
	}
	s.removeBookFiles(books...)
	s.Player.Forget(uid)
	return ok(w)
}
