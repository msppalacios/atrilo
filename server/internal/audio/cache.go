package audio

// The speech cache: a sentence is made once and kept, packed small. Each person
// has their own, so nobody can learn what another has listened to.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"atrilo/internal/child"
)

// DefaultCacheBytes holds roughly 180 hours of speech.
const DefaultCacheBytes = 2 << 30

// trimEvery is how many new sentences pass between size checks.
const trimEvery = 200

// Fallback speaks with Backup when the voice fails.
type Fallback struct {
	Voice
	Backup Voice
}

type spoken struct {
	Words [][2]float64 `json:"words,omitempty"`
}

// Opus at 24 kbit/s is what Xiph recommends for mono audiobooks. FLAC is for an
// FFmpeg built without Opus.
var codecs = []struct {
	ext  string
	args []string
}{
	{".opus", []string{"-c:a", "libopus", "-b:a", "24k", "-f", "ogg"}},
	{".flac", []string{"-c:a", "flac", "-f", "flac"}},
}

func (p *Player) speak(ctx context.Context, owner int64, v Voice, text string) ([]int16, [][2]float64, error) {
	if f, ok := v.(Fallback); ok {
		pcm, words, err := p.speak(ctx, owner, f.Voice, text)
		if err == nil || ctx.Err() != nil {
			return pcm, words, err
		}
		log.Printf("voice: the service did not read a sentence, so the built-in voice does: %v", err)
		// Kept under the backup's own name, so the chosen voice returns when it can.
		if pcm, words, berr := p.speak(ctx, owner, f.Backup, text); berr == nil {
			return pcm, words, nil
		}
		return nil, nil, err
	}
	if !strings.ContainsFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return make([]int16, rate/2), nil, nil // a scene break
	}
	h := sha256.Sum256([]byte(v.Key() + "\x00" + text))
	base := filepath.Join(p.speechDir(owner), hex.EncodeToString(h[:]))
	for _, c := range codecs {
		if _, err := os.Stat(base + c.ext); err != nil {
			continue
		}
		pcm, err := p.unpack(ctx, base+c.ext)
		if err != nil {
			break // damaged: make it again
		}
		var s spoken
		if meta, err := os.ReadFile(base + ".json"); err == nil {
			json.Unmarshal(meta, &s)
		}
		now := time.Now()
		os.Chtimes(base+c.ext, now, now) // recently heard is kept longest
		return pcm, s.Words, nil
	}
	pcm, words, err := v.Say(ctx, text)
	if err != nil {
		return nil, nil, err
	}
	// A full disk must not stop the listening, so a failure to keep it is only noted.
	if err := p.keep(ctx, base, pcm, words); err != nil && ctx.Err() == nil {
		log.Printf("audio: speech was not saved: %v", err)
	}
	if p.added.Add(1)%trimEvery == 0 {
		go p.Trim()
	}
	return pcm, words, nil
}

// Sentence speaks one sentence, or gives it as it was kept.
func (p *Player) Sentence(ctx context.Context, owner int64, v Voice, text string) ([]int16, error) {
	if err := p.Ready(); err != nil {
		return nil, err
	}
	pcm, _, err := p.speak(ctx, owner, v, text)
	return pcm, err
}

// WriteWAV writes speech as a file every browser plays.
func WriteWAV(w io.Writer, pcm []int16) error {
	size := uint32(len(pcm) * 2)
	head := []any{[]byte("RIFF"), 36 + size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16), []byte("data"), size}
	for _, part := range append(head, pcm) {
		if err := binary.Write(w, binary.LittleEndian, part); err != nil {
			return err
		}
	}
	return nil
}

func (p *Player) speechDir(owner int64) string {
	return filepath.Join(p.dir, "speech", strconv.FormatInt(owner, 10))
}

func (p *Player) keep(ctx context.Context, base string, pcm []int16, words [][2]float64) error {
	if err := os.MkdirAll(filepath.Dir(base), 0o700); err != nil {
		return err
	}
	var raw bytes.Buffer
	binary.Write(&raw, binary.LittleEndian, pcm)
	var failed error
	for _, c := range codecs {
		tmp, err := os.CreateTemp(filepath.Dir(base), "*.tmp")
		if err != nil {
			return err
		}
		args := append([]string{"-v", "error", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", "pipe:0"}, c.args...)
		cmd := child.CommandContext(ctx, p.ffmpeg, append(args, "pipe:1")...)
		cmd.Stdin = bytes.NewReader(raw.Bytes())
		cmd.Stdout = tmp
		err = cmd.Run()
		if cerr := tmp.Close(); err == nil {
			err = cerr
		}
		if err == nil {
			meta, _ := json.Marshal(spoken{words})
			if err = os.WriteFile(base+".json", meta, 0o600); err == nil {
				err = os.Rename(tmp.Name(), base+c.ext)
			}
		}
		if err == nil {
			return nil
		}
		os.Remove(tmp.Name())
		failed = err
	}
	return failed
}

func (p *Player) unpack(ctx context.Context, path string) ([]int16, error) {
	out, err := child.CommandContext(ctx, p.ffmpeg, "-v", "error", "-i", path,
		"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "pipe:1").Output()
	if err != nil || len(out) == 0 {
		return nil, errors.New("saved speech cannot be read")
	}
	pcm := make([]int16, len(out)/2)
	binary.Read(bytes.NewReader(out), binary.LittleEndian, pcm)
	return pcm, nil
}

// Trim drops the least recently heard speech once the cache is over its limit.
func (p *Player) Trim() {
	p.trim.Lock()
	defer p.trim.Unlock()
	type file struct {
		path string
		size int64
		used time.Time
	}
	var files []file
	var total int64
	filepath.WalkDir(filepath.Join(p.dir, "speech"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) == ".json" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		// Left over from a stop part way through.
		if filepath.Ext(path) == ".tmp" {
			if time.Since(info.ModTime()) > time.Hour {
				os.Remove(path)
			}
			return nil
		}
		files = append(files, file{path, info.Size(), info.ModTime()})
		total += info.Size()
		return nil
	})
	limit := p.Limit.Load()
	if total <= limit {
		return
	}
	slices.SortFunc(files, func(a, b file) int { return a.used.Compare(b.used) })
	for _, f := range files {
		if total <= limit*9/10 {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
			os.Remove(strings.TrimSuffix(f.path, filepath.Ext(f.path)) + ".json")
		}
	}
}

// Forget removes everything kept for a person.
func (p *Player) Forget(owner int64) {
	p.mu.Lock()
	for id, j := range p.jobs {
		if j.Owner == owner {
			p.drop(id)
		}
	}
	p.mu.Unlock()
	os.RemoveAll(p.speechDir(owner))
}
