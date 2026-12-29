// Package audio turns a chapter into one stream, sentence by sentence, with the
// soundscape already mixed in (iOS does not let a web page set volume).
package audio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

//go:embed sounds/*.mp3
var soundFiles embed.FS

// Sound is one soundscape.
type Sound struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
}

var Sounds = []Sound{
	{"shore", "Shore", "Waves on a beach."},
	{"rain", "Rain", "Steady rain."},
	{"drift", "Drift", "Soft, bright and slow."},
	{"hush", "Hush", "A low, quiet tone."},
	{"lamp", "Lamplight", "Warm and slow, for the evening."},
}

const rate = 24000 // cached speech: mono 16-bit

// ahead is how much audio is made beyond what the player has asked for.
const ahead = 120.0

const segment = 6

// Voice speaks one sentence as 24 kHz mono samples, with word times if known.
type Voice interface {
	// Key names the voice and model, so cached speech is never mixed up.
	Key() string
	Say(ctx context.Context, text string) ([]int16, [][2]float64, error)
}

// Block is a piece of text to read.
type Block struct {
	N    int
	Text string
}

// Mark says when a sentence, or a word of it, is heard. From and To count the
// space-separated words of the block.
type Mark struct {
	Block    int     `json:"b"`
	From, To int     `json:"-"`
	Start    float64 `json:"s"`
	End      float64 `json:"e"`
}

// MarshalJSON keeps the wire form short.
func (m Mark) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		B    int     `json:"b"`
		From int     `json:"f"`
		To   int     `json:"t"`
		S    float64 `json:"s"`
		E    float64 `json:"e"`
	}{m.Block, m.From, m.To, m.Start, m.End})
}

// Player owns the running streams and the speech cache.
type Player struct {
	dir    string
	ffmpeg string
	mu     sync.Mutex
	jobs   map[string]*Job
}

// Job is one stream being made.
type Job struct {
	ID    string
	Owner int64
	dir   string

	mu      sync.Mutex
	marks   []Mark
	err     error
	done    bool
	wanted  int // highest segment the player has asked for
	touched time.Time
	cancel  context.CancelFunc
	stopped chan struct{}
}

// Snapshot returns what is known so far, from mark index from on.
func (j *Job) Snapshot(from int) (marks []Mark, done bool, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.touched = time.Now()
	if from >= 0 && from < len(j.marks) {
		marks = append(marks, j.marks[from:]...)
	}
	return marks, j.done, j.err
}

// NewPlayer keeps its working files under dir.
func NewPlayer(dir string) (*Player, error) {
	os.RemoveAll(filepath.Join(dir, "play"))
	for _, d := range []string{"play", "speech", "sounds"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o700); err != nil {
			return nil, err
		}
	}
	for _, s := range Sounds {
		b, err := soundFiles.ReadFile("sounds/" + s.ID + ".mp3")
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, "sounds", s.ID+".mp3"), b, 0o600); err != nil {
			return nil, err
		}
	}
	p := &Player{dir: dir, jobs: map[string]*Job{}}
	p.ffmpeg = find("ffmpeg")
	go p.sweep()
	return p, nil
}

// find prefers a tool shipped next to the program.
func find(name string) string {
	if exe, err := os.Executable(); err == nil {
		if p := filepath.Join(filepath.Dir(exe), name); isFile(p) {
			return p
		}
	}
	for _, p := range []string{name, "/opt/homebrew/bin/" + name, "/usr/local/bin/" + name} {
		if found, err := exec.LookPath(p); err == nil {
			return found
		}
	}
	return ""
}

func isFile(p string) bool {
	s, err := os.Stat(p)
	return err == nil && !s.IsDir()
}

// Ready reports whether audio can be made at all.
func (p *Player) Ready() error {
	if p.ffmpeg == "" {
		return errors.New("listening needs FFmpeg (Linux: install the ffmpeg package; Mac: brew install ffmpeg)")
	}
	return nil
}

func (p *Player) sweep() {
	for range time.Tick(time.Minute) {
		p.mu.Lock()
		for id, j := range p.jobs {
			j.mu.Lock()
			old := time.Since(j.touched) > 30*time.Minute
			j.mu.Unlock()
			if old {
				p.drop(id)
			}
		}
		p.mu.Unlock()
	}
}

// drop stops a job and removes its files. p.mu is held.
func (p *Player) drop(id string) {
	if j := p.jobs[id]; j != nil {
		j.cancel()
		<-j.stopped
		delete(p.jobs, id)
		os.RemoveAll(j.dir)
	}
}

// Close stops everything.
func (p *Player) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for id := range p.jobs {
		p.drop(id)
	}
}

// Start begins a stream of blocks. A listener has one stream at a time.
func (p *Player) Start(owner int64, id string, blocks []Block, v Voice, sound string) (*Job, error) {
	if err := p.Ready(); err != nil {
		return nil, err
	}
	if sound != "" && !isSound(sound) {
		return nil, errors.New("unknown soundscape")
	}
	dir := filepath.Join(p.dir, "play", id)
	ctx, cancel := context.WithCancel(context.Background())
	j := &Job{ID: id, Owner: owner, dir: dir, touched: time.Now(), cancel: cancel, stopped: make(chan struct{})}
	p.mu.Lock()
	for other, o := range p.jobs {
		if o.Owner == owner {
			p.drop(other)
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		p.mu.Unlock()
		cancel()
		return nil, err
	}
	p.jobs[id] = j
	p.mu.Unlock()
	go func() {
		defer close(j.stopped)
		err := p.run(ctx, j, blocks, v, sound)
		j.mu.Lock()
		defer j.mu.Unlock()
		j.done = true
		if err != nil && ctx.Err() == nil {
			j.err = err
			log.Printf("audio: %v", err)
		}
	}()
	return j, nil
}

func isSound(id string) bool {
	for _, s := range Sounds {
		if s.ID == id {
			return true
		}
	}
	return false
}

// Job finds a stream belonging to owner.
func (p *Player) Job(owner int64, id string) *Job {
	p.mu.Lock()
	defer p.mu.Unlock()
	if j := p.jobs[id]; j != nil && j.Owner == owner {
		return j
	}
	return nil
}

// Playlist waits for the first piece and returns the stream's playlist.
func (j *Job) Playlist(ctx context.Context) ([]byte, error) {
	deadline := time.After(90 * time.Second)
	for {
		b, err := os.ReadFile(filepath.Join(j.dir, "index.m3u8"))
		if err == nil && bytes.Contains(b, []byte("#EXTINF")) {
			j.Snapshot(0)
			// Without this, players join a growing stream at its live edge.
			return bytes.Replace(b, []byte("#EXTM3U\n"), []byte("#EXTM3U\n#EXT-X-START:TIME-OFFSET=0\n"), 1), nil
		}
		if _, done, jerr := j.Snapshot(1 << 30); done {
			if jerr == nil {
				jerr = errors.New("there is nothing to read here")
			}
			return nil, jerr
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			return nil, errors.New("the voice took too long to start")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// Segment returns the path of one piece and lets production move on.
func (j *Job) Segment(name string) (string, bool) {
	digits, ok := strings.CutSuffix(strings.TrimPrefix(name, "s"), ".ts")
	n, err := strconv.Atoi(digits)
	if !ok || err != nil || n < 0 || name != fmt.Sprintf("s%05d.ts", n) {
		return "", false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	j.touched = time.Now()
	j.wanted = max(j.wanted, n)
	return filepath.Join(j.dir, name), true
}

func (p *Player) run(ctx context.Context, j *Job, blocks []Block, v Voice, sound string) error {
	args := []string{"-v", "error", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", "pipe:0"}
	filter := "[0:a]loudnorm=I=-18:TP=-2,aresample=44100,aformat=channel_layouts=stereo"
	if sound != "" {
		args = append(args, "-stream_loop", "-1", "-i", filepath.Join(p.dir, "sounds", sound+".mp3"))
		// The files sit at -20 LUFS; this puts them 16 dB under the voice.
		filter += "[v];[1:a]aresample=44100,volume=-13.6dB[b];[v][b]amix=inputs=2:duration=first:normalize=0"
	}
	args = append(args, "-filter_complex", filter+"[out]", "-map", "[out]", "-c:a", "aac", "-b:a", "112k",
		"-f", "hls", "-hls_time", strconv.Itoa(segment), "-hls_playlist_type", "event", "-hls_flags", "temp_file",
		"-hls_segment_filename", filepath.Join(j.dir, "s%05d.ts"), filepath.Join(j.dir, "index.m3u8"))
	cmd := exec.CommandContext(ctx, p.ffmpeg, args...)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	cmd.WaitDelay = 5 * time.Second
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	feedErr := p.feed(ctx, j, in, blocks, v)
	in.Close()
	if err := cmd.Wait(); err != nil && ctx.Err() == nil {
		return errors.Join(feedErr, fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(errOut.String())))
	}
	return feedErr
}

func (p *Player) feed(ctx context.Context, j *Job, out io.Writer, blocks []Block, v Voice) error {
	var made float64
	write := func(pcm []int16) error {
		made += float64(len(pcm)) / rate
		return binary.Write(out, binary.LittleEndian, pcm)
	}
	for _, b := range blocks {
		for _, s := range Sentences(b.Text) {
			// Wait until the listener is close enough to need more.
			for {
				j.mu.Lock()
				wanted := j.wanted
				j.mu.Unlock()
				if made < float64(wanted*segment)+ahead {
					break
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(time.Second):
				}
			}
			pcm, words, err := p.speak(ctx, v, s.Text)
			if err != nil {
				return err
			}
			dur := float64(len(pcm)) / rate
			j.mu.Lock()
			if len(words) == s.To-s.From {
				for i, w := range words {
					j.marks = append(j.marks, Mark{b.N, s.From + i, s.From + i + 1, made + w[0], made + w[1]})
				}
			} else {
				j.marks = append(j.marks, Mark{b.N, s.From, s.To, made, made + dur})
			}
			j.mu.Unlock()
			if err := write(pcm); err != nil {
				return err
			}
		}
		if err := write(make([]int16, rate*45/100)); err != nil { // a breath between paragraphs
			return err
		}
	}
	return nil
}

type spoken struct {
	Words [][2]float64 `json:"words,omitempty"`
}

// speak makes a sentence once and keeps it.
func (p *Player) speak(ctx context.Context, v Voice, text string) ([]int16, [][2]float64, error) {
	if !strings.ContainsFunc(text, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return make([]int16, rate/2), nil, nil // a scene break
	}
	h := sha256.Sum256([]byte(v.Key() + "\x00" + text))
	base := filepath.Join(p.dir, "speech", hex.EncodeToString(h[:]))
	if raw, err := os.ReadFile(base + ".pcm"); err == nil && len(raw) > 0 {
		pcm := make([]int16, len(raw)/2)
		binary.Read(bytes.NewReader(raw), binary.LittleEndian, pcm)
		var s spoken
		if meta, err := os.ReadFile(base + ".json"); err == nil {
			json.Unmarshal(meta, &s)
		}
		return pcm, s.Words, nil
	}
	pcm, words, err := v.Say(ctx, text)
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, pcm)
	meta, _ := json.Marshal(spoken{words})
	if err := os.WriteFile(base+".json", meta, 0o600); err != nil {
		return nil, nil, err
	}
	if err := os.WriteFile(base+".tmp", buf.Bytes(), 0o600); err != nil {
		return nil, nil, err
	}
	return pcm, words, os.Rename(base+".tmp", base+".pcm")
}

// Decode turns any audio a service sends into cached-speech samples.
func (p *Player) Decode(ctx context.Context, data []byte) ([]int16, error) {
	if err := p.Ready(); err != nil {
		return nil, err
	}
	// Only read from the pipe: a crafted reply must not make FFmpeg open anything else.
	cmd := exec.CommandContext(ctx, p.ffmpeg, "-v", "error", "-protocol_whitelist", "pipe", "-i", "pipe:0",
		"-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "pipe:1")
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return nil, errors.New("the service sent audio Atrilo cannot read")
	}
	pcm := make([]int16, len(out)/2)
	binary.Read(bytes.NewReader(out), binary.LittleEndian, pcm)
	return pcm, nil
}
