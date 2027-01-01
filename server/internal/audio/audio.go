// Package audio turns a chapter into one stream, sentence by sentence, with the
// soundscape already mixed in (iOS does not let a web page set volume).
package audio

import (
	"bytes"
	"context"
	"embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"atrilo/internal/child"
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

// ahead is how many seconds of audio are made beyond what the player has asked
// for, unless the Player's Ahead says otherwise.
const ahead = 120.0

const segment = 4

// SoundFile is a soundscape to play on its own for a night, at a level of 100.
func SoundFile(id string, level int) (io.ReadSeeker, error) {
	if !isSound(id) {
		return nil, errors.New("unknown soundscape")
	}
	b, err := soundFiles.ReadFile("sounds/" + id + ".mp3")
	if err != nil {
		return nil, err
	}
	if level != 100 {
		b = quieter(b, level)
	}
	return &loop{one: b, len: night / int64(len(b)) * int64(len(b))}, nil
}

// Voice speaks one sentence as 24 kHz mono samples, with word times if known.
type Voice interface {
	// Key names the voice and model, so cached speech is never mixed up.
	Key() string
	Say(ctx context.Context, text string) ([]int16, [][2]float64, error)
}

// Block is a piece of text to read.
type Block struct {
	N int
	// At is the place in the book this stands for, where that is not N.
	At   int
	Text string
	// From is the word to begin at, counted as a Mark counts them.
	From int
	// Speaker gives the voice for the q-th quotation, or nil for the narrator's.
	// Nil when character voices are off.
	Speaker func(ctx context.Context, q int) Voice
}

// Mark says when a sentence, or a word of it, is heard. From and To count the
// space-separated words of the block.
type Mark struct {
	Block    int     `json:"b"`
	At       int     `json:"-"`
	From, To int     `json:"-"`
	Start    float64 `json:"s"`
	End      float64 `json:"e"`
}

// MarshalJSON keeps the wire form short.
func (m Mark) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		B    int     `json:"b"`
		At   int     `json:"a,omitempty"`
		From int     `json:"f"`
		To   int     `json:"t"`
		S    float64 `json:"s"`
		E    float64 `json:"e"`
	}{m.Block, m.At, m.From, m.To, m.Start, m.End})
}

// Player owns the running streams and the speech cache.
type Player struct {
	dir    string
	ffmpeg string
	mu     sync.Mutex
	jobs   map[string]*Job
	early  map[int64]context.CancelFunc
	ending sync.WaitGroup // streams dropped and not yet gone

	// Limit is the most the kept speech may take, in bytes.
	Limit atomic.Int64
	// Ahead is set once, before the first stream.
	Ahead float64
	added atomic.Int64 // sentences kept since the start
	trim  sync.Mutex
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
	whole   bool // one file of everything, for keeping on a device
	wanted  int  // highest segment the player has asked for
	touched time.Time
	began   time.Time
	heard   bool // its first piece has been handed out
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
	p := &Player{dir: dir, jobs: map[string]*Job{}, early: map[int64]context.CancelFunc{}}
	p.ffmpeg = find("ffmpeg")
	p.Limit.Store(DefaultCacheBytes)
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
		if runtime.GOOS == "darwin" {
			return errors.New("listening needs FFmpeg: run brew install ffmpeg")
		}
		return errors.New("listening needs FFmpeg: install the ffmpeg package")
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

// drop stops a job and removes its files. p.mu is held, so it does not wait:
// whatever a stream is stuck on must never hold up everyone else's.
func (p *Player) drop(id string) {
	if j := p.jobs[id]; j != nil {
		delete(p.jobs, id)
		j.cancel()
		p.ending.Add(1)
		go func() {
			defer p.ending.Done()
			<-j.stopped
			os.RemoveAll(j.dir)
		}()
	}
}

// Close stops everything, and waits a moment for it to have ended.
func (p *Player) Close() {
	p.mu.Lock()
	for id := range p.jobs {
		p.drop(id)
	}
	for owner := range p.early {
		p.unready(owner)
	}
	p.mu.Unlock()
	ended := make(chan struct{})
	go func() { p.ending.Wait(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
	}
}

// Start begins a stream of blocks. A listener has one stream at a time.
func (p *Player) Start(owner int64, id string, blocks []Block, v Voice, sound string) (*Job, error) {
	return p.start(owner, id, blocks, nil, v, sound, false)
}

// StartOn is Start for text that is still being written: more gives what comes
// after blocks, when the listener is close to it, and nothing at the end.
func (p *Player) StartOn(owner int64, id string, blocks []Block, more func(context.Context) ([]Block, error), v Voice, sound string) (*Job, error) {
	return p.start(owner, id, blocks, more, v, sound, false)
}

// Save makes one file of the blocks, as fast as the voice can. A listener has
// one of these at a time, beside their stream.
func (p *Player) Save(owner int64, id string, blocks []Block, v Voice, sound string) (*Job, error) {
	return p.start(owner, id, blocks, nil, v, sound, true)
}

// Saved is the finished file of a Save.
func (j *Job) Saved() (string, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.touched = time.Now()
	return filepath.Join(j.dir, savedName), j.whole && j.done && j.err == nil
}

const savedName = "save.m4a"

func (p *Player) start(owner int64, id string, blocks []Block, more func(context.Context) ([]Block, error), v Voice, sound string, whole bool) (*Job, error) {
	if err := p.Ready(); err != nil {
		return nil, err
	}
	if name, _ := mixAt(sound); name != "" && !isSound(name) {
		return nil, errors.New("unknown soundscape")
	}
	// A folder of its own: the last stream may still be clearing its up.
	dir, err := os.MkdirTemp(filepath.Join(p.dir, "play"), "")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &Job{ID: id, Owner: owner, dir: dir, touched: time.Now(), began: time.Now(), cancel: cancel, stopped: make(chan struct{}), whole: whole}
	if whole {
		j.wanted = 1 << 30
	}
	p.mu.Lock()
	for other, o := range p.jobs {
		if o.Owner == owner && o.whole == whole {
			p.drop(other)
		}
	}
	p.unready(owner)
	p.jobs[id] = j
	p.mu.Unlock()
	go func() {
		defer close(j.stopped)
		err := p.run(ctx, j, blocks, more, v, sound)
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

// The files sit at -20 LUFS; the usual level puts them 16 dB under the voice.
const usualLevel, usualDB = 70, -13.6

// mixAt splits "rain@40" into the soundscape and how loud it is under the voice,
// each step of the listener's 0 to 100 being 0.4 dB.
func mixAt(sound string) (name string, db float64) {
	name, at, _ := strings.Cut(sound, "@")
	level, err := strconv.Atoi(at)
	if err != nil {
		level = usualLevel
	}
	return name, usualDB + float64(min(100, max(0, level))-usualLevel)*0.4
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
	took := func() float64 { return time.Since(j.began).Seconds() }
	for {
		b, err := os.ReadFile(filepath.Join(j.dir, "index.m3u8"))
		if err == nil && bytes.Contains(b, []byte("#EXTINF")) {
			j.Snapshot(0)
			j.mu.Lock()
			if !j.heard {
				j.heard = true
				log.Printf("audio: the first sound was ready %.1f s after play", took())
			}
			j.mu.Unlock()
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
			log.Printf("audio: the player left %.1f s after play, before the first sound", took())
			return nil, ctx.Err()
		case <-deadline:
			log.Printf("audio: no sound %.1f s after play", took())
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

func (p *Player) run(ctx context.Context, j *Job, blocks []Block, more func(context.Context) ([]Block, error), v Voice, sound string) error {
	args := []string{"-v", "error", "-probesize", "32", "-analyzeduration", "0", "-f", "s16le", "-ar", strconv.Itoa(rate), "-ac", "1", "-i", "pipe:0"}
	// A voice alone needs one channel and half the data of a voice over a soundscape.
	filter, bitrate := "[0:a]loudnorm=I=-18:TP=-2,aresample=44100", "64k"
	if sound != "" {
		filter, bitrate = filter+",aformat=channel_layouts=stereo", "112k"
		name, db := mixAt(sound)
		args = append(args, "-stream_loop", "-1", "-i", filepath.Join(p.dir, "sounds", name+".mp3"))
		filter += fmt.Sprintf("[v];[1:a]aresample=44100,volume=%.1fdB[b];[v][b]amix=inputs=2:duration=first:normalize=0", db)
	}
	args = append(args, "-filter_complex", filter+"[out]", "-map", "[out]", "-c:a", "aac", "-b:a", bitrate)
	out := []string{"-f", "hls", "-hls_time", strconv.Itoa(segment), "-hls_playlist_type", "event", "-hls_flags", "temp_file",
		"-hls_segment_filename", filepath.Join(j.dir, "s%05d.ts"), filepath.Join(j.dir, "index.m3u8")}
	if j.whole {
		out = []string{"-movflags", "+faststart", "-f", "ipod", filepath.Join(j.dir, savedName)}
	}
	args = append(args, out...)
	cmd := child.CommandContext(ctx, p.ffmpeg, args...)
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
	feedErr := p.feed(ctx, j, in, blocks, more, v)
	in.Close()
	if err := cmd.Wait(); err != nil && ctx.Err() == nil {
		return errors.Join(feedErr, fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(errOut.String())))
	}
	return feedErr
}

// pieces splits a block into what is spoken in one go.
func pieces(b Block) []piece {
	var quotes []int
	if b.Speaker != nil {
		quotes = Quotes(b.Text)
	}
	var out []piece
	for _, s := range Sentences(b.Text) {
		if quotes == nil {
			out = append(out, piece{Sentence: s})
		} else {
			out = append(out, parts(s, quotes)...)
		}
	}
	if b.From <= 0 {
		return out
	}
	var rest []piece
	for _, s := range out {
		if s.To <= b.From {
			continue
		}
		if s.From < b.From {
			s.Text = strings.Join(strings.Fields(s.Text)[b.From-s.From:], " ")
			s.From = b.From
		}
		rest = append(rest, s)
	}
	return rest
}

// opening is how many seconds of speech Prepare makes: enough that a stream
// begins at once, and its next sentences are made while these are heard.
const opening = 20.0

// Prepare makes the first sentences of blocks and keeps them, so that pressing
// play is answered at once. It also has the voice loaded by then. A listener
// has one of these at a time; starting a stream ends it.
func (p *Player) Prepare(owner int64, blocks []Block, v Voice) {
	if p.Ready() != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.mu.Lock()
	p.unready(owner)
	p.early[owner] = cancel
	p.mu.Unlock()
	go func() {
		defer cancel()
		var made float64
		for _, b := range blocks {
			for _, s := range pieces(b) {
				if s.Quote > 0 { // who says it is worked out when it is played
					return
				}
				pcm, _, err := p.speak(ctx, owner, v, s.Text)
				if err != nil {
					if ctx.Err() == nil {
						log.Printf("audio: getting ready: %v", err)
					}
					return
				}
				if made += float64(len(pcm)) / rate; made >= opening {
					return
				}
			}
		}
	}()
}

// unready ends a Prepare. p.mu is held.
func (p *Player) unready(owner int64) {
	if cancel := p.early[owner]; cancel != nil {
		cancel()
		delete(p.early, owner)
	}
}

func (p *Player) feed(ctx context.Context, j *Job, out io.Writer, blocks []Block, more func(context.Context) ([]Block, error), v Voice) error {
	var made float64
	write := func(pcm []int16) error {
		made += float64(len(pcm)) / rate
		return binary.Write(out, binary.LittleEndian, pcm)
	}
	// Waits until the listener is close enough to need more.
	near := func(ahead float64) error {
		for {
			j.mu.Lock()
			wanted := j.wanted
			j.mu.Unlock()
			if made < float64(wanted*segment)+ahead {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
	}
	for i := 0; ; i++ {
		if i == len(blocks) {
			if more == nil {
				return nil
			}
			// A model is paid to write what comes next, so not long before it is due.
			if err := near(ahead); err != nil {
				return err
			}
			next, err := more(ctx)
			if err != nil || len(next) == 0 {
				return err
			}
			blocks, i = next, 0
		}
		b := blocks[i]
		for _, s := range pieces(b) {
			if err := near(max(p.Ahead, ahead)); err != nil {
				return err
			}
			reader := v
			if s.Quote > 0 {
				if other := b.Speaker(ctx, s.Quote); other != nil {
					reader = other
				}
			}
			pcm, words, err := p.speak(ctx, j.Owner, reader, s.Text)
			if err != nil {
				return err
			}
			dur := float64(len(pcm)) / rate
			j.mu.Lock()
			if len(words) == s.To-s.From {
				for i, w := range words {
					j.marks = append(j.marks, Mark{b.N, b.At, s.From + i, s.From + i + 1, made + w[0], made + w[1]})
				}
			} else {
				j.marks = append(j.marks, Mark{b.N, b.At, s.From, s.To, made, made + dur})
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
}

// Decode turns any audio a service sends into cached-speech samples.
func (p *Player) Decode(ctx context.Context, data []byte) ([]int16, error) {
	if err := p.Ready(); err != nil {
		return nil, err
	}
	// Only read from the pipe: a crafted reply must not make FFmpeg open anything else.
	cmd := child.CommandContext(ctx, p.ffmpeg, "-v", "error", "-protocol_whitelist", "pipe", "-i", "pipe:0",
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
