package voice

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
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
	dec := json.NewDecoder(in)
	w := bufio.NewWriter(out)
	for {
		var q request
		if err := dec.Decode(&q); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		audio, words, err := e.say(context.Background(), q.Text, q.Voice, q.Speed)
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
}

// Worker starts the child when needed and stops it after a quiet spell.
type Worker struct {
	Dir string
	// Easy has speech made on fewer processors, so other work stays quick.
	Easy atomic.Bool

	mu    sync.Mutex
	cmd   *exec.Cmd
	in    io.WriteCloser
	out   *bufio.Reader
	timer *time.Timer
	// Idle is how long the model stays loaded after its last sentence.
	Idle time.Duration
}

const idle = 3 * time.Minute

// Say speaks one sentence. Only one sentence is made at a time.
func (w *Worker) Say(ctx context.Context, text, voice string, speed float64) ([]int16, []Word, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if w.cmd == nil {
		if err := w.start(); err != nil {
			return nil, nil, err
		}
	}
	w.timer.Stop()
	defer func() {
		if w.cmd != nil {
			w.timer.Reset(w.idle())
		}
	}()
	line, err := json.Marshal(request{text, voice, speed})
	if err != nil {
		return nil, nil, err
	}
	fail := func(err error) ([]int16, []Word, error) {
		w.stop()
		return nil, nil, errors.New("the built-in voice stopped: " + err.Error())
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
		return nil, nil, errors.New(r.Err)
	}
	pcm := make([]int16, r.Samples)
	if err := binary.Read(w.out, binary.LittleEndian, pcm); err != nil {
		return fail(err)
	}
	return pcm, r.Words, nil
}

func (w *Worker) start() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "voice-worker", "-dir", w.Dir)
	cmd.Stderr = os.Stderr
	// ONNX Runtime reports usage to Microsoft unless told not to before it loads.
	cmd.Env = append(os.Environ(), "ORT_DISABLE_TELEMETRY=1")
	if w.Easy.Load() {
		cmd.Env = append(cmd.Env, "ATRILO_VOICE_EASY=1")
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
	w.timer = time.AfterFunc(w.idle(), w.Close)
	return nil
}

func (w *Worker) stop() {
	if w.cmd == nil {
		return
	}
	w.timer.Stop()
	w.in.Close()
	w.cmd.Process.Kill()
	w.cmd.Wait()
	w.cmd = nil
}

// Close stops the child and frees its memory.
func (w *Worker) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stop()
}

func (w *Worker) idle() time.Duration {
	if w.Idle > 0 {
		return w.Idle
	}
	return idle
}
