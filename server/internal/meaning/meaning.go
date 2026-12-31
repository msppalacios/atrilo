// Package meaning finds the passages of a book that are about a question, even
// when they share no word with it. A small model on this computer turns text
// into numbers that are close when the meaning is; nothing is sent anywhere.
package meaning

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"atrilo/internal/voice"

	ort "github.com/shota3506/onnxruntime-purego/onnxruntime"

	"atrilo/internal/child"
)

// The model is Snowflake's arctic-embed-xs (Apache-2.0), 23 MB.
const repo = "https://huggingface.co/Snowflake/snowflake-arctic-embed-xs/resolve/d8c86521100d3556476a063fc2342036d45c106f/"

var files = []voice.File{
	{URL: repo + "onnx/model_quantized.onnx", Sum: "e6aa5e656466a73d7c3111e9a3378bd13e5b93af30eaac2b3f13fd56692589a1", Name: "model.onnx"},
	{URL: repo + "vocab.txt", Sum: "07eced375cec144d27c900241f3e339478dec958f92fddbc551f295c992038a3", Name: "vocab.txt"},
}

// The model was taught to tell a question from a passage by this.
const asks = "Represent this sentence for searching relevant passages: "

// Vector says where a text lies among meanings. Each is of length one.
type Vector []float32

// Near is how close two meanings are: 1 is the same.
func (v Vector) Near(o Vector) (sum float32) {
	if len(v) != len(o) {
		return 0
	}
	for i := range v {
		sum += v[i] * o[i]
	}
	return sum
}

// Pack stores a vector in a byte for each number, which loses nothing that
// matters to a ranking.
func (v Vector) Pack() []byte {
	b := make([]byte, len(v))
	for i, x := range v {
		b[i] = byte(int8(max(-127, min(127, math.Round(float64(x)*254)))))
	}
	return b
}

// Unpack reverses Pack.
func Unpack(b []byte) Vector {
	v := make(Vector, len(b))
	for i, x := range b {
		v[i] = float32(int8(x)) / 254
	}
	return v
}

// Finder runs the model in a child process while there is something to do.
type Finder struct {
	Dir string // the model
	Lib string // where the voice may have put the runtime already

	get  sync.Mutex
	mu   sync.Mutex
	cmd  *child.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
	idle *time.Timer
}

// Ready gets the model if it is not here yet.
func (f *Finder) Ready(ctx context.Context) error {
	f.get.Lock()
	defer f.get.Unlock()
	if f.Dir == "" {
		return errors.New("no place for the model")
	}
	return voice.EnsureModel(ctx, f.Dir, f.Lib, files)
}

type ask struct {
	Texts []string `json:"texts"`
}

type told struct {
	Vectors []Vector `json:"vectors,omitempty"`
	Err     string   `json:"err,omitempty"`
}

// Question places a question among a book's passages.
func (f *Finder) Question(ctx context.Context, text string) (Vector, error) {
	v, err := f.Passages(ctx, []string{asks + text})
	if err != nil {
		return nil, err
	}
	return v[0], nil
}

// Passages places pieces of a book. A few at a time keep it quick to stop.
func (f *Finder) Passages(ctx context.Context, texts []string) ([]Vector, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.cmd == nil {
		if err := f.start(); err != nil {
			return nil, err
		}
	}
	f.idle.Stop()
	// A child that does not answer is ended, which ends the read below.
	child := f.cmd.Process
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { child.Kill() })
	defer stop()
	line, err := json.Marshal(ask{texts})
	if err != nil {
		return nil, err
	}
	var r told
	if _, err = f.in.Write(append(line, '\n')); err == nil {
		if line, err = f.out.ReadBytes('\n'); err == nil {
			err = json.Unmarshal(line, &r)
		}
	}
	if err != nil {
		f.stop()
		return nil, errors.Join(ctx.Err(), err)
	}
	f.idle.Reset(2 * time.Minute)
	if r.Err != "" || len(r.Vectors) != len(texts) {
		return nil, errors.New("finding by meaning: " + r.Err)
	}
	return r.Vectors, nil
}

func (f *Finder) start() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := child.Command(exe, "meaning-worker", "-dir", f.Dir)
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "ORT_DISABLE_TELEMETRY=1")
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
	f.cmd, f.in, f.out = cmd, in, bufio.NewReader(out)
	f.idle = time.AfterFunc(2*time.Minute, f.Close)
	return nil
}

func (f *Finder) stop() {
	if f.cmd == nil {
		return
	}
	f.idle.Stop()
	f.in.Close()
	f.cmd.Process.Kill()
	f.cmd.Wait()
	f.cmd = nil
}

// Close ends the child and frees its memory.
func (f *Finder) Close() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stop()
}

// Serve is the child's loop: a line of texts in, a line of vectors out.
func Serve(dir string, in io.Reader, out io.Writer) error {
	e, err := open(dir)
	if err != nil {
		return err
	}
	lines := make(chan ask)
	ended := make(chan error, 2)
	go func() {
		dec := json.NewDecoder(in)
		for {
			var q ask
			if err := dec.Decode(&q); err != nil {
				if errors.Is(err, io.EOF) {
					err = nil
				}
				ended <- err
				return
			}
			lines <- q
		}
	}()
	go func() {
		enc := json.NewEncoder(out)
		for q := range lines {
			var r told
			for _, t := range q.Texts {
				v, err := e.place(t)
				if err != nil {
					r = told{Err: err.Error()}
					break
				}
				r.Vectors = append(r.Vectors, v)
			}
			if err := enc.Encode(r); err != nil {
				ended <- err
				return
			}
		}
	}()
	return <-ended
}

type engine struct {
	rt      *ort.Runtime
	session *ort.Session
	tokens  tokenizer
}

func open(dir string) (*engine, error) {
	f, err := os.Open(filepath.Join(dir, "vocab.txt"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	e := &engine{}
	if e.tokens, err = readVocabulary(f); err != nil {
		return nil, err
	}
	if e.rt, err = ort.NewRuntime(filepath.Join(dir, voice.LibraryName()), 23); err != nil {
		return nil, err
	}
	env, err := e.rt.NewEnv("atrilo", ort.LoggingLevelError)
	if err != nil {
		return nil, err
	}
	// Half the computer: this runs beside the voice and whatever else is open.
	e.session, err = e.rt.NewSession(env, filepath.Join(dir, "model.onnx"), &ort.SessionOptions{IntraOpNumThreads: min(4, max(1, runtime.NumCPU()/2))})
	return e, err
}

// place runs the model on one text. Its first token stands for the whole.
func (e *engine) place(text string) (Vector, error) {
	ids := e.tokens.encode(text)
	ones := make([]int64, len(ids))
	for i := range ones {
		ones[i] = 1
	}
	// The engine reads its inputs where they lie, and Go cannot see that it does.
	var pins runtime.Pinner
	defer pins.Unpin()
	inputs := map[string]*ort.Value{}
	defer func() {
		for _, v := range inputs {
			if v != nil {
				v.Close()
			}
		}
	}()
	for name, data := range map[string][]int64{"input_ids": ids, "attention_mask": ones, "token_type_ids": make([]int64, len(ids))} {
		var err error
		pins.Pin(&data[0])
		if inputs[name], err = ort.NewTensorValue(e.rt, data, []int64{1, int64(len(ids))}); err != nil {
			return nil, err
		}
	}
	out, err := e.session.Run(context.Background(), inputs)
	if err != nil {
		return nil, err
	}
	defer func() {
		for _, v := range out {
			v.Close()
		}
	}()
	all, shape, err := ort.GetTensorData[float32](out[e.session.OutputNames()[0]])
	if err != nil {
		return nil, err
	}
	size := int(shape[len(shape)-1])
	if size <= 0 || len(all) < size {
		return nil, errors.New("the model answered in a shape that is not known")
	}
	v := append(Vector(nil), all[:size]...)
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	for i := range v {
		v[i] /= float32(math.Sqrt(max(sum, 1e-12)))
	}
	return v, nil
}
