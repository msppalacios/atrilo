package voice

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"

	ort "github.com/shota3506/onnxruntime-purego/onnxruntime"
)

// SampleRate of everything Kokoro makes (mono).
const SampleRate = 24000

// Word is when one space-separated word of the input is spoken.
type Word struct {
	Start float64 `json:"s"`
	End   float64 `json:"e"`
}

type engine struct {
	dir     string
	rt      *ort.Runtime
	env     *ort.Env
	session *ort.Session
	vocab   map[rune]int64
	styles  map[string][]float32
	at      atomic.Value // what the sentence under way waits for, for the log
}

func open(dir string) (*engine, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "tokenizer.json"))
	if err != nil {
		return nil, err
	}
	var tok struct {
		Model struct {
			Vocab map[string]int64 `json:"vocab"`
		} `json:"model"`
	}
	if err := json.Unmarshal(raw, &tok); err != nil {
		return nil, err
	}
	e := &engine{dir: dir, vocab: map[rune]int64{}, styles: map[string][]float32{}}
	for k, v := range tok.Model.Vocab {
		if r := []rune(k); len(r) == 1 {
			e.vocab[r[0]] = v
		}
	}
	if e.rt, err = ort.NewRuntime(filepath.Join(dir, platform().lib), 23); err != nil {
		return nil, err
	}
	if e.env, err = e.rt.NewEnv("atrilo", ort.LoggingLevelWarning); err != nil {
		return nil, err
	}
	// All but one processor: speech is what the listener is waiting for. Easy
	// leaves most of the machine to other work.
	threads := min(max(1, runtime.NumCPU()-1), 16)
	if os.Getenv("ATRILO_VOICE_EASY") != "" {
		threads = max(1, runtime.NumCPU()/4)
	}
	if n, err := strconv.Atoi(os.Getenv("ATRILO_VOICE_THREADS")); err == nil && n > 0 {
		threads = n
	}
	e.session, err = e.rt.NewSession(e.env, filepath.Join(dir, "model.onnx"), &ort.SessionOptions{IntraOpNumThreads: threads})
	return e, err
}

func (e *engine) style(id string) ([]float32, error) {
	if s, ok := e.styles[id]; ok {
		return s, nil
	}
	if _, ok := Find(id); !ok {
		return nil, errors.New("unknown voice")
	}
	raw, err := os.ReadFile(filepath.Join(e.dir, id+".bin"))
	if err != nil {
		return nil, err
	}
	s := make([]float32, len(raw)/4)
	for i := range s {
		s[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
	}
	if len(s) < 256 {
		return nil, errors.New("the voice file is damaged")
	}
	e.styles[id] = s
	return s, nil
}

// say speaks one sentence and reports when each of its words is heard.
func (e *engine) say(ctx context.Context, text, id string, speed float64) ([]float32, []Word, error) {
	lang := "en-us"
	if strings.HasPrefix(id, "b") {
		lang = "en-gb"
	}
	fields := strings.Fields(text)
	e.at.Store("espeak-ng")
	ipa, err := phonemize(ctx, text, lang)
	if err != nil {
		return nil, nil, err
	}
	var ph []rune
	var ids []int64
	for _, r := range ipa {
		if n, ok := e.vocab[r]; ok {
			ph, ids = append(ph, r), append(ids, n)
		}
	}
	if len(ids) == 0 {
		return nil, make([]Word, len(fields)), nil
	}
	if len(ids) > 500 { // the model's limit: split near the middle
		if len(fields) < 2 {
			return nil, make([]Word, len(fields)), nil
		}
		half := len(fields) / 2
		a, wa, err := e.say(ctx, strings.Join(fields[:half], " "), id, speed)
		if err != nil {
			return nil, nil, err
		}
		b, wb, err := e.say(ctx, strings.Join(fields[half:], " "), id, speed)
		if err != nil {
			return nil, nil, err
		}
		off := float64(len(a)) / SampleRate
		for _, w := range wb {
			wa = append(wa, Word{w.Start + off, w.End + off})
		}
		return append(a, b...), wa, nil
	}
	style, err := e.style(id)
	if err != nil {
		return nil, nil, err
	}
	at := min(len(ids), len(style)/256-1) * 256

	tokens := append(append([]int64{0}, ids...), 0)
	speeds := []float32{float32(speed)}
	// The engine reads these where they lie, and Go cannot see that it does.
	// Unpinned, their memory can be reused in the middle of a sentence.
	var pins runtime.Pinner
	defer pins.Unpin()
	pins.Pin(&tokens[0])
	pins.Pin(&style[at])
	pins.Pin(&speeds[0])
	inputs := map[string]*ort.Value{}
	defer func() {
		for _, v := range inputs {
			if v != nil {
				v.Close()
			}
		}
	}()
	if inputs["input_ids"], err = ort.NewTensorValue(e.rt, tokens, []int64{1, int64(len(tokens))}); err != nil {
		return nil, nil, err
	}
	if inputs["style"], err = ort.NewTensorValue(e.rt, style[at:at+256], []int64{1, 256}); err != nil {
		return nil, nil, err
	}
	if inputs["speed"], err = ort.NewTensorValue(e.rt, speeds, []int64{1}); err != nil {
		return nil, nil, err
	}
	e.at.Store("the model")
	out, err := e.session.Run(ctx, inputs)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		for _, v := range out {
			v.Close()
		}
	}()
	names := e.session.OutputNames()
	if len(names) < 2 {
		return nil, nil, errors.New("the voice model gives no timing")
	}
	wave, _, err := ort.GetTensorData[float32](out[names[0]])
	if err != nil {
		return nil, nil, err
	}
	durations, err := durationsOf(out[names[1]])
	if err != nil {
		return nil, nil, err
	}
	audio := append([]float32(nil), wave...)

	// edges[i] is when token i starts; each duration unit is 600 samples.
	edges := make([]float64, len(durations)+1)
	for i, d := range durations {
		edges[i+1] = edges[i] + d*600/SampleRate
	}
	e.at.Store("espeak-ng, for the words")
	solo, err := runEspeak(ctx, soloLines(fields), lang)
	if err != nil {
		return nil, nil, err
	}
	words := make([]Word, len(fields))
	last := 0.0
	if len(solo) == len(fields) {
		for i, s := range wordSpans(solo, ph) {
			if s[0] >= 0 && s[1]+1 < len(edges) {
				words[i] = Word{edges[s[0]+1], edges[s[1]+1]}
				last = words[i].End
			} else {
				words[i] = Word{last, last}
			}
		}
	}
	return audio, words, nil
}

// soloLines makes one espeak line per word, so the output lines up with words.
func soloLines(fields []string) []string {
	out := make([]string, len(fields))
	for i, f := range fields {
		w := strings.TrimSpace(punct.ReplaceAllString(strings.ReplaceAll(f, "’", "'"), " "))
		if !speakRe.MatchString(w) {
			w = "a" // keeps the line; a lone symbol is silent in the sentence
		}
		out[i] = strings.ReplaceAll(w, " ", "")
	}
	return out
}

func durationsOf(v *ort.Value) ([]float64, error) {
	kind, err := v.GetTensorElementType()
	if err != nil {
		return nil, err
	}
	var out []float64
	switch kind {
	case ort.ONNXTensorElementDataTypeInt64:
		d, _, err := ort.GetTensorData[int64](v)
		if err != nil {
			return nil, err
		}
		for _, x := range d {
			out = append(out, float64(x))
		}
	case ort.ONNXTensorElementDataTypeFloat:
		d, _, err := ort.GetTensorData[float32](v)
		if err != nil {
			return nil, err
		}
		for _, x := range d {
			out = append(out, math.RoundToEven(float64(x)))
		}
	default:
		return nil, errors.New("unexpected timing type from the voice model")
	}
	return out, nil
}
