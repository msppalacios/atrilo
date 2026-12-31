package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"

	"atrilo/internal/ai"
	"atrilo/internal/audio"
	"atrilo/internal/store"
	"atrilo/internal/voice"
)

type builtin struct {
	w  *voice.Worker
	id string
}

func (b builtin) Key() string { return "kokoro:" + b.id }

func (b builtin) Say(ctx context.Context, text string) ([]int16, [][2]float64, error) {
	pcm, words, err := b.w.Say(ctx, text, b.id, 1)
	if err != nil {
		return nil, nil, err
	}
	out := make([][2]float64, len(words))
	for i, w := range words {
		out[i] = [2]float64{w.Start, w.End}
	}
	return pcm, out, nil
}

type remote struct {
	s     *Server
	u     *User
	svc   ai.Service
	voice string
	mine  bool
}

func (r remote) Key() string {
	key := r.svc.Provider + ":" + r.svc.URL + ":" + r.svc.Model + ":" + r.voice
	if r.svc.Manner != "" && r.svc.Expressive() {
		key += ":" + r.svc.Manner
	}
	return key
}

func (r remote) Say(ctx context.Context, text string) ([]int16, [][2]float64, error) {
	// Asked here, so that audio already made still plays when the allowance is
	// spent, and the built-in voice can read the rest.
	if err := r.s.allowed(ctx, r.u, r.svc, r.mine); err != nil {
		return nil, nil, err
	}
	sp, err := r.svc.Speak(ctx, text, r.voice)
	if err != nil {
		return nil, nil, err
	}
	r.s.count(r.u, "voice", len(text))
	pcm, err := r.s.Player.Decode(ctx, sp.Data)
	return pcm, sp.Words, err
}

var downloading sync.Mutex

// streamWords is about two and a half hours of speech.
const streamWords = 25000

// soundFile is a soundscape to be heard on its own.
func (s *Server) soundFile(w http.ResponseWriter, r *http.Request, u *User) error {
	level, err := strconv.Atoi(r.FormValue("level"))
	if err != nil {
		level = 100
	}
	f, err := audio.SoundFile(r.PathValue("id"), level)
	if err != nil {
		return errNotFound
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	// Hours long and already on hand here: not for a browser to keep.
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, "", time.Time{}, f)
	return nil
}

func (s *Server) voices(w http.ResponseWriter, r *http.Request, u *User) error {
	out := map[string]any{"sounds": audio.Sounds, "builtin": voice.Voices}
	problem := func(err error) string {
		if err != nil {
			return err.Error()
		}
		return ""
	}
	out["audioProblem"] = problem(s.Player.Ready())
	out["builtinProblem"] = problem(voice.Supported())
	installed := map[string]bool{}
	for _, v := range voice.Voices {
		installed[v.ID] = voice.Installed(s.VoiceDir, v.ID)
	}
	out["installed"] = installed
	if svc, info, err := s.serviceFor(u, "voice"); err == nil {
		out["service"] = info
		out["expressive"] = svc.Expressive()
		if list, err := svc.Voices(r.Context()); err != nil {
			out["serviceProblem"] = err.Error()
		} else {
			out["serviceVoices"] = list
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return reply(w, out)
}

// sample is what a service's voice says when someone wants to hear it.
const sample = "Call me Ishmael. Some years ago, never mind how long precisely."

// hearVoice is a sentence in a voice of the person's service. It is made once
// and kept with the rest of their speech, so hearing it again costs nothing.
func (s *Server) hearVoice(w http.ResponseWriter, r *http.Request, u *User) error {
	name := r.URL.Query().Get("voice")
	if name == "" || len(name) > 200 {
		return errNotFound
	}
	svc, info, err := s.serviceFor(u, "voice")
	if errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	} else if err != nil {
		return err
	}
	pcm, err := s.Player.Sentence(r.Context(), u.ID, remote{s, u, svc, name, info.Mine}, sample)
	if err != nil {
		return bad("%v", err)
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	return audio.WriteWAV(w, pcm)
}

func (s *Server) downloadVoice(w http.ResponseWriter, r *http.Request, _ *User) error {
	var in struct{ Voice string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	if _, known := voice.Find(in.Voice); !known {
		return errNotFound
	}
	downloading.Lock()
	defer downloading.Unlock()
	// Keep going if the person leaves the page: it is about 100 MB.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 30*time.Minute)
	defer cancel()
	if err := voice.Ensure(ctx, s.VoiceDir, in.Voice); err != nil {
		return bad("%v", err)
	}
	return ok(w)
}

// downloadProgress says how far the voice download under way has got.
func (s *Server) downloadProgress(w http.ResponseWriter, _ *http.Request, _ *User) error {
	done, total := voice.Progress()
	return reply(w, map[string]int64{"done": done, "total": total})
}

// voiceFor builds the voice chosen by these settings.
func (s *Server) voiceFor(u *User, set map[string]string) (audio.Voice, error) {
	local := set["voice"]
	if _, known := voice.Find(local); !known {
		local = voice.Voices[0].ID
	}
	var backup audio.Voice
	if voice.Supported() == nil && voice.Installed(s.VoiceDir, local) {
		backup = builtin{s.Worker, local}
	}
	if set["useService"] == "yes" {
		svc, info, err := s.serviceFor(u, "voice")
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		if err == nil {
			svc.Manner = set["expressiveness"]
			name := set["serviceVoice"]
			if name == "" {
				return nil, bad("choose a voice first")
			}
			v := audio.Voice(remote{s, u, svc, name, info.Mine})
			if backup != nil {
				v = audio.Fallback{Voice: v, Backup: backup}
			}
			return v, nil
		}
	}
	if backup == nil {
		if err := voice.Supported(); err != nil {
			return nil, bad("%v; or add a voice service in Settings", err)
		}
		return nil, fail{http.StatusConflict, "download the voice first"}
	}
	return backup, nil
}

func (s *Server) play(w http.ResponseWriter, r *http.Request, u *User) error {
	var in struct {
		Book  int64
		Block int
		Sound string
		Short bool
		spot
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	b, err := s.ownedID(u, in.Book)
	if err != nil {
		return err
	}
	if in.Short {
		// Asked before the model is: a missing voice should not cost anything.
		set, err := s.readingSettings(u, b.ID)
		if err != nil {
			return err
		}
		if _, err := s.voiceFor(u, set); err != nil {
			return err
		}
		list, more, err := s.playShort(r.Context(), u, b, in.Block)
		if err != nil {
			return err
		}
		list = in.trim(list)
		return s.read(w, u, b, list, in.Sound, func(owner int64, id string, blocks []audio.Block, v audio.Voice, sound string) (*audio.Job, error) {
			return s.Player.StartOn(owner, id, blocks, more, v, sound)
		})
	}
	// The stream runs on past the chapter, so a locked phone keeps playing
	// without asking for anything. The page starts another when it ends.
	blocks, err := s.blocksFrom(b.ID, in.Block, streamWords)
	if err != nil {
		return err
	}
	return s.read(w, u, b, in.trim(spoken(blocks)), in.Sound, s.Player.Start)
}

// spot is the word of a paragraph that reading begins at. In short, Line is the
// shortened paragraph: several can stand for one block of the book.
type spot struct{ Line, Word int }

// trim leaves what comes before the spot out. A paragraph that is not there
// changes nothing.
func (at spot) trim(list []audio.Block) []audio.Block {
	if at.Word <= 0 && at.Line <= 0 {
		return list
	}
	i := slices.IndexFunc(list, func(b audio.Block) bool { return b.N == at.Line })
	if i < 0 {
		return list
	}
	list = list[i:]
	list[0].From = at.Word
	return list
}

// openingWords is more than Prepare makes: about a minute of speech.
const openingWords = 150

// getReady makes the first sentences from a place before anyone asks to hear
// them, so that play is answered at once. Only with the built-in voice: a
// service is paid for what may never be heard.
func (s *Server) getReady(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct {
		Block int
		Short bool
		spot
	}
	if err := read(w, r, &in); err != nil {
		return err
	}
	set, err := s.readingSettings(u, b.ID)
	if err != nil {
		return err
	}
	v, err := s.voiceFor(u, set)
	if err != nil || b.Format == "audio" {
		return ok(w) // no voice yet: play itself says what is missing
	}
	if _, free := v.(builtin); !free {
		return ok(w)
	}
	if in.Short {
		n, err := s.chapterOf(b.ID, in.Block)
		if err != nil {
			return err
		}
		rows, err := s.short(r.Context(), u, b, n, false)
		if err != nil {
			return err
		}
		if len(rows) > 0 {
			s.Player.Prepare(u.ID, in.trim(shortFrom(rows, in.Block)), v)
		}
		return ok(w)
	}
	blocks, err := s.blocksFrom(b.ID, in.Block, openingWords)
	if err != nil {
		return err
	}
	s.Player.Prepare(u.ID, in.trim(spoken(blocks)), v)
	return ok(w)
}

// save makes one chapter into a file for listening without a connection.
func (s *Server) save(w http.ResponseWriter, r *http.Request, u *User) error {
	b, err := s.owned(r, u)
	if err != nil {
		return err
	}
	var in struct{ Sound string }
	if err := read(w, r, &in); err != nil {
		return err
	}
	blocks, err := s.blocks(b.ID, int(id(r, "n")))
	if err != nil {
		return err
	}
	blocks = slices.DeleteFunc(blocks, func(b blockRow) bool { return b.Kind == "img" })
	return s.read(w, u, b, spoken(blocks), in.Sound, s.Player.Save)
}

type begin func(owner int64, id string, blocks []audio.Block, v audio.Voice, sound string) (*audio.Job, error)

func spoken(blocks []blockRow) (list []audio.Block) {
	for _, bl := range blocks {
		list = append(list, audio.Block{N: bl.N, Text: bl.Text})
	}
	return list
}

func (s *Server) read(w http.ResponseWriter, u *User, b bookRow, list []audio.Block, sound string, start begin) error {
	if len(list) == 0 {
		return bad("there is nothing to read here")
	}
	set, err := s.readingSettings(u, b.ID)
	if err != nil {
		return err
	}
	if sound != "" && set["soundLevel"] != "" {
		sound += "@" + set["soundLevel"]
	}
	v, err := s.voiceFor(u, set)
	if err != nil {
		return err
	}
	if set["cast"] == "on" && b.Fiction {
		if err := s.addSpeakers(u, b, set, list); err != nil {
			return err
		}
	}
	sid := store.Token()
	if _, err := start(u.ID, sid, list, v, sound); err != nil {
		return bad("%v", err)
	}
	return reply(w, map[string]string{"id": sid})
}

func (s *Server) savedFile(w http.ResponseWriter, r *http.Request, u *User) error {
	j, err := s.job(r, u)
	if err != nil {
		return err
	}
	path, ready := j.Saved()
	if !ready {
		return errNotFound
	}
	w.Header().Set("Content-Type", "audio/mp4")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
	return nil
}

func (s *Server) job(r *http.Request, u *User) (*audio.Job, error) {
	j := s.Player.Job(u.ID, r.PathValue("sid"))
	if j == nil {
		return nil, errNotFound
	}
	return j, nil
}

func (s *Server) playlist(w http.ResponseWriter, r *http.Request, u *User) error {
	j, err := s.job(r, u)
	if err != nil {
		return err
	}
	list, err := j.Playlist(r.Context())
	if err != nil {
		return fail{http.StatusBadGateway, err.Error()}
	}
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(list)
	return nil
}

func (s *Server) marks(w http.ResponseWriter, r *http.Request, u *User) error {
	j, err := s.job(r, u)
	if err != nil {
		return err
	}
	from, _ := strconv.Atoi(r.URL.Query().Get("from"))
	marks, done, jerr := j.Snapshot(from)
	out := map[string]any{"marks": marks, "done": done}
	if jerr != nil {
		out["error"] = jerr.Error()
	}
	return reply(w, out)
}

func (s *Server) segmentFile(w http.ResponseWriter, r *http.Request, u *User) error {
	j, err := s.job(r, u)
	if err != nil {
		return err
	}
	path, valid := j.Segment(r.PathValue("seg"))
	if !valid {
		return errNotFound
	}
	w.Header().Set("Content-Type", "video/mp2t")
	w.Header().Set("Cache-Control", fmt.Sprintf("private, max-age=%d", 3600))
	http.ServeFile(w, r, path)
	return nil
}
