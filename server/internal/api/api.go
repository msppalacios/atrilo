// Package api is Atrilo's HTTP interface. Every route needs a signed-in person
// unless it is registered with public.
package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"atrilo/internal/audio"
	"atrilo/internal/meaning"
	"atrilo/internal/store"
	"atrilo/internal/voice"
)

// Server holds what the handlers share.
type Server struct {
	Store    *store.Store
	Player   *audio.Player
	Worker   *voice.Worker
	VoiceDir string
	// Finder finds passages by meaning. Nil finds them by their words alone.
	Finder *meaning.Finder
	Web    fs.FS
	// SetupCode must be typed to create the owner, so that whoever reaches a new
	// server first cannot take it.
	SetupCode string
	Version   string
	// BasePath is the path the site is under, such as "/atrilo", or empty.
	BasePath string
	Releases *Releases
	// Install is how this server was installed: docker, package or app.
	Install string
	// Address is where other devices reach this server, once that is known.
	Address atomic.Pointer[string]
	// Phone is the address for phones, where this server offers to make one.
	Phone Phone

	limiter limiter
	import1 sync.Mutex // one heavy import at a time
	// The move of this library to another server, while one runs.
	moveLock sync.Mutex
	// What the owner plays, for the menu of a desktop app.
	menu  sync.Mutex
	heard *listening
	pause int64
	moved atomic.Pointer[moving]
	// One lock for each chapter being shortened, so it is asked for once.
	shortening sync.Map
	studying   sync.Map // books whose passages are being placed
	seen       sync.Map // when each person's time was last counted
	plans      sync.Map // what each key had left when last asked
}

// User is the signed-in person.
type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Owner    bool   `json:"owner"`
	MayShare bool   `json:"mayShare"`
	Photo    int64  `json:"photo,omitempty"` // when it was last changed
	session  int64
}

type handler func(w http.ResponseWriter, r *http.Request, u *User) error

// fail is an error meant for the person, with its status.
type fail struct {
	code int
	msg  string
}

func (f fail) Error() string { return f.msg }

func bad(format string, a ...any) error {
	return fail{http.StatusBadRequest, fmt.Sprintf(format, a...)}
}

var (
	errNotFound = fail{http.StatusNotFound, "not found"}
	errOwner    = fail{http.StatusForbidden, "only the owner can do that"}
)

// Handler returns the whole site.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Signed out.
	public := func(pattern string, h func(http.ResponseWriter, *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) { respond(w, h(w, r)) })
	}
	public("GET /api/state", s.state)
	public("POST /api/setup", s.setup)
	public("POST /api/login", s.login)
	public("POST /api/join", s.join)
	// A new server takes a backup in place of its setup.
	public("POST /api/restore", s.restore)
	// A new password for the owner, asked for at the desktop app.
	public("POST /api/reset", s.ownerReset)

	// Signed in.
	in := func(pattern string, h handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			u, err := s.user(r)
			if err != nil {
				respond(w, err)
				return
			}
			respond(w, h(w, r, u))
		})
	}
	owner := func(pattern string, h handler) {
		in(pattern, func(w http.ResponseWriter, r *http.Request, u *User) error {
			if !u.Owner {
				return errOwner
			}
			return h(w, r, u)
		})
	}
	in("POST /api/logout", s.logout)
	in("GET /api/devices", s.devices)
	in("DELETE /api/devices/{id}", s.deleteDevice)
	in("PUT /api/password", s.password)
	in("PATCH /api/me", s.rename)
	in("PUT /api/me/photo", s.putPhoto)
	in("DELETE /api/me/photo", s.deletePhoto)
	in("GET /api/people/{id}/photo", s.photo)
	in("GET /api/settings", s.getSettings)
	in("PUT /api/settings", s.putSettings)
	in("GET /api/days", s.days)
	in("GET /api/reading-days", s.readingDays)
	owner("GET /api/backup", s.backup)
	owner("GET /api/backup/about", s.aboutBackup)
	owner("POST /api/move", s.move)
	owner("GET /api/move", s.moveProgress)
	in("GET /api/updates", s.updates)

	in("GET /api/books", s.books)
	in("POST /api/books", s.addBook)
	in("GET /api/books/{id}", s.getBook)
	in("PATCH /api/books/{id}", s.patchBook)
	in("DELETE /api/books/{id}", s.deleteBook)
	in("GET /api/books/{id}/cover", s.cover)
	in("GET /api/books/{id}/cover/tiny", s.coverTiny)
	in("PUT /api/books/{id}/cover", s.putCover)
	in("POST /api/books/{id}/original", s.original)
	in("GET /api/books/{id}/audio/{n}", s.track)
	in("PUT /api/books/{id}/recording", s.putRecording)
	in("DELETE /api/books/{id}/recording", s.unjoin)
	in("GET /api/books/{id}/img/{name}", s.image)
	in("GET /api/books/{id}/chapters/{n}", s.chapter)
	in("PUT /api/books/{id}/position", s.position)
	in("GET /api/books/{id}/search", s.search)

	in("GET /api/wants", s.wants)
	in("POST /api/wants", s.addWant)
	in("DELETE /api/wants/{id}", s.deleteWant)

	in("GET /api/others", s.others)
	in("GET /api/sent", s.received)
	in("POST /api/sent", s.sendKept)
	in("DELETE /api/sent/{id}", s.deleteSent)
	in("POST /api/sent/{id}/want", s.wantSent)

	in("GET /api/kept", s.kept)
	in("POST /api/underlines", s.addUnderline)
	in("PATCH /api/underlines/{id}", s.changeUnderline)
	in("DELETE /api/underlines/{id}", s.deleteUnderline)
	in("POST /api/echoes", s.addEcho)
	in("PATCH /api/echoes/{id}", s.noteEcho)
	in("DELETE /api/echoes/{id}", s.deleteEcho)

	in("GET /api/books/{id}/bookmarks", s.bookmarks)
	in("POST /api/books/{id}/bookmarks", s.addBookmark)
	in("DELETE /api/bookmarks/{id}", s.deleteBookmark)

	in("GET /api/chats", s.chats)
	in("GET /api/books/{id}/messages", s.messages)
	in("DELETE /api/books/{id}/messages", s.clearMessages)
	in("POST /api/books/{id}/study", s.getStudied)
	in("POST /api/books/{id}/chat", s.chat)
	in("POST /api/books/{id}/chapters/{n}/summary", s.summary)

	in("GET /api/services", s.services)
	owner("GET /api/local", s.local)
	in("GET /api/voices/storage", s.voiceStorage)
	owner("DELETE /api/voices/download", s.removeVoice)
	in("PUT /api/services/{kind}", s.putService)
	in("DELETE /api/services/{kind}", s.deleteService)
	in("POST /api/services/check", s.checkService)
	in("GET /api/usage", s.usage)

	in("GET /api/books/{id}/reading", s.reading)
	in("PUT /api/books/{id}/reading", s.putReading)
	in("GET /api/books/{id}/cast", s.cast)
	in("PATCH /api/books/{id}/cast/{person}", s.patchCast)
	in("GET /api/books/{id}/lines/{block}", s.lines)
	in("PUT /api/books/{id}/lines/{block}", s.putLine)
	in("GET /api/voices", s.voices)
	in("POST /api/problem", s.problem)
	in("POST /api/voices/download", s.downloadVoice)
	in("GET /api/voices/download", s.downloadProgress)
	in("GET /api/voices/hear", s.hearVoice)
	in("GET /api/sounds/{id}", s.soundFile)
	owner("GET /api/phone", s.phone)
	owner("POST /api/phone", s.setPhone)
	owner("GET /api/phone/qr", s.phoneCode)
	owner("GET /api/background", s.background)
	owner("POST /api/background", s.setBackground)
	in("POST /api/books/{id}/ready", s.getReady)
	in("POST /api/play", s.play)
	in("GET /api/play/{sid}/index.m3u8", s.playlist)
	in("GET /api/play/{sid}/marks", s.marks)
	in("GET /api/play/{sid}/save.m4a", s.savedFile)
	in("POST /api/books/{id}/chapters/{n}/save", s.save)
	in("GET /api/play/{sid}/{seg}", s.segmentFile)

	owner("GET /api/people", s.people)
	owner("POST /api/invites", s.invite)
	owner("PATCH /api/people/{id}", s.patchPerson)
	owner("DELETE /api/people/{id}", s.deletePerson)

	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, _ *http.Request) { respond(w, errNotFound) })
	mux.Handle("GET /", s.web())

	csrf := http.NewCrossOriginProtection()
	return s.mounted(headers(csrf.Handler(mux)))
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; "+
			"style-src 'self' 'unsafe-inline'; worker-src 'self' blob:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		return
	}
	var f fail
	if !errors.As(err, &f) {
		if errors.Is(err, sql.ErrNoRows) {
			f = errNotFound
		} else if errors.Is(err, syscall.ENOSPC) || strings.Contains(err.Error(), "disk is full") {
			log.Printf("error: %v", err)
			f = fail{http.StatusInsufficientStorage, "There is not enough free space. Free some and try again."}
		} else {
			log.Printf("error: %v", err)
			f = fail{http.StatusInternalServerError, "something went wrong; the details are in Atrilo's log"}
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(f.code)
	json.NewEncoder(w).Encode(map[string]string{"error": f.msg})
}

func reply(w http.ResponseWriter, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	return json.NewEncoder(w).Encode(v)
}

func read(w http.ResponseWriter, r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v); err != nil {
		return bad("that request does not make sense")
	}
	return nil
}

func id(r *http.Request, name string) int64 {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return -1
	}
	return n
}

// changed turns "no row was touched" into not found.
func changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

func today() string { return time.Now().Format("2006-01-02") }

func ok(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}
