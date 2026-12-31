package voice

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"atrilo/internal/child"
)

// The model lives in a child process, so a crash or memory spike there cannot
// take the library down, and closing it gives the memory back.

type request struct {
	Text  string  `json:"text"`
	Voice string  `json:"voice"`
	Speed float64 `json:"speed"`
}

type reply struct {
	Err     string `json:"err,omitempty"`
	Words   []Word `json:"words,omitempty"`
	Samples int    `json:"samples"`
}

// Serve is the child's loop: one JSON request per line, answered by one JSON
// line followed by 16-bit mono samples.
func Serve(dir string, in io.Reader, out io.Writer) error {
	e, err := open(dir)
	if err != nil {
		return err
	}
	// Read beside the work, so that the child ends with its parent even in the
	// middle of a sentence it will never finish.
	asked := make(chan request)
	ended := make(chan error, 1)
	go func() {
		dec := json.NewDecoder(in)
		for {
			var q request
			if err := dec.Decode(&q); err != nil {
				if errors.Is(err, io.EOF) {
					err = nil
				}
				ended <- err
				return
			}
			asked <- q
		}
	}()
	failed := make(chan error, 1)
	go func() { failed <- answer(e, asked, out) }()
	select {
	case err := <-ended:
		return err
	case err := <-failed:
		return err
	}
}

func answer(e *engine, asked <-chan request, out io.Writer) error {
	w := bufio.NewWriter(out)
	for q := range asked {
		late := time.AfterFunc(8*time.Second, func() { log.Printf("voice: 8 seconds into a sentence, at %v", e.at.Load()) })
		audio, words, err := e.say(context.Background(), q.Text, q.Voice, q.Speed)
		late.Stop()
		r := reply{Words: words, Samples: len(audio)}
		if err != nil {
			r, audio = reply{Err: err.Error()}, nil
		}
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		w.Write(append(line, '\n'))
		pcm := make([]int16, len(audio))
		for i, s := range audio {
			pcm[i] = int16(max(-1, min(1, s)) * 32767)
		}
		binary.Write(w, binary.LittleEndian, pcm)
		if err := w.Flush(); err != nil {
			return err
		}
	}
	return nil
}

// Worker starts the child when needed and stops it after a quiet spell.
type Worker struct {
	Dir string
	// single has speech made on one processor, after the usual way got stuck.
	single bool
	// Easy has speech made on fewer processors, so other work stays quick.
	Easy atomic.Bool
	// Idle is how long the model stays loaded after its last sentence.
	Idle time.Duration
	// Patience is the longest one sentence may take before the child is taken
	// to be stuck and is replaced.
	Patience time.Duration

	once sync.Once
	turn chan struct{} // held while the child is in use
	cmd  *child.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	// Stops the child once it has not been used for a while.
	timer *time.Timer
	// The running child, for Close to end one that is stuck.
	child atomic.Pointer[os.Process]
	// spawn makes the child's command. Nil is this program's own voice-worker.
	spawn func() (*child.Cmd, error)
}

const (
	idle     = 3 * time.Minute
	patience = 45 * time.Second
)

var errStuck = errors.New("the built-in voice did not answer")

type result struct {
	pcm   []int16
	words []Word
	err   error
}

// take waits for the child to be free, for as long as ctx allows.
func (w *Worker) take(ctx context.Context) error {
	w.once.Do(func() { w.turn = make(chan struct{}, 1) })
	select {
	case w.turn <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Say speaks one sentence. Only one sentence is made at a time. A caller that
// gives up gets away at once; the sentence under way is finished and dropped,
// which keeps the model loaded for whoever is next.
func (w *Worker) Say(ctx context.Context, text, voice string, speed float64) ([]int16, []Word, error) {
	if err := w.take(ctx); err != nil {
		return nil, nil, err
	}
	if err := ctx.Err(); err != nil {
		<-w.turn
		return nil, nil, err
	}
	done := make(chan result, 1)
	go func() {
		defer func() { <-w.turn }()
		r := w.say(text, voice, speed)
		if errors.Is(r.err, errStuck) {
			// Again, without the model's own threads: they are what can wait for
			// each other for good.
			log.Printf("voice: %v; starting it again on one processor", r.err)
			w.single = true
			r = w.say(text, voice, speed)
		}
		done <- r
	}()
	select {
	case r := <-done:
		return r.pcm, r.words, r.err
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	}
}

// say asks the child. The caller holds the turn.
func (w *Worker) say(text, voice string, speed float64) result {
	if w.cmd == nil {
		if err := w.start(); err != nil {
			return result{err: err}
		}
	}
	w.timer.Stop()
	limit := w.Patience
	if limit <= 0 {
		limit = patience
	}
	if w.single {
		limit *= 4
	}
	var stuck atomic.Bool
	watch := time.AfterFunc(limit, func() {
		stuck.Store(true)
		if p := w.child.Load(); p != nil {
			p.Kill()
		}
	})
	r := w.exchange(text, voice, speed)
	watch.Stop()
	if stuck.Load() {
		w.stop()
		return result{err: errStuck}
	}
	if w.cmd != nil {
		w.timer.Reset(w.idle())
	}
	return r
}

func (w *Worker) exchange(text, voice string, speed float64) result {
	line, err := json.Marshal(request{text, voice, speed})
	if err != nil {
		return result{err: err}
	}
	fail := func(err error) result {
		w.stop()
		return result{err: errors.New("the built-in voice stopped: " + err.Error())}
	}
	if _, err := w.in.Write(append(line, '\n')); err != nil {
		return fail(err)
	}
	raw, err := w.out.ReadBytes('\n')
	if err != nil {
		return fail(err)
	}
	var r reply
	if err := json.Unmarshal(raw, &r); err != nil {
		return fail(err)
	}
	if r.Err != "" {
		return result{err: errors.New(r.Err)}
	}
	pcm := make([]int16, r.Samples)
	if err := binary.Read(w.out, binary.LittleEndian, pcm); err != nil {
		return fail(err)
	}
	return result{pcm: pcm, words: r.Words}
}

func (w *Worker) command() (*child.Cmd, error) {
	if w.spawn != nil {
		return w.spawn()
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return child.Command(exe, "voice-worker", "-dir", w.Dir), nil
}

func (w *Worker) start() error {
	cmd, err := w.command()
	if err != nil {
		return err
	}
	cmd.Stderr = os.Stderr
	// ONNX Runtime reports usage to Microsoft unless told not to before it loads.
	cmd.Env = append(cmd.Environ(), "ORT_DISABLE_TELEMETRY=1")
	if w.Easy.Load() {
		cmd.Env = append(cmd.Env, "ATRILO_VOICE_EASY=1")
	}
	if w.single {
		cmd.Env = append(cmd.Env, "ATRILO_VOICE_THREADS=1")
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	w.cmd, w.in, w.out = cmd, in, bufio.NewReader(out)
	w.child.Store(cmd.Process)
	w.timer = time.AfterFunc(w.idle(), w.Close)
	return nil
}

// stop ends the child. The caller holds the turn.
func (w *Worker) stop() {
	if w.cmd == nil {
		return
	}
	w.timer.Stop()
	w.in.Close()
	w.cmd.Process.Kill()
	w.cmd.Wait()
	w.child.Store(nil)
	w.cmd = nil
}

// Close stops the child and frees its memory. A sentence under way gets a
// moment to finish.
func (w *Worker) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if w.take(ctx) != nil {
		if p := w.child.Load(); p != nil {
			p.Kill()
		}
		w.take(context.Background())
	}
	w.stop()
	<-w.turn
}

func (w *Worker) idle() time.Duration {
	if w.Idle > 0 {
		return w.Idle
	}
	return idle
}
