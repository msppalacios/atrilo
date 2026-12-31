package voice

import (
	"context"
	"os"
	"runtime"
	"testing"
)

// The engine must keep hold of its inputs while Go is busy reusing memory.
// Needs the real model: set ATRILO_VOICE_DIR to a folder for it.
func TestSpeakWhileMemoryIsReused(t *testing.T) {
	dir := os.Getenv("ATRILO_VOICE_DIR")
	if dir == "" {
		t.Skip("set ATRILO_VOICE_DIR to test the real voice")
	}
	if err := Ensure(context.Background(), dir, "af_heart"); err != nil {
		t.Fatal(err)
	}
	e, err := open(dir)
	if err != nil {
		t.Fatal(err)
	}
	const line = "The ferry left at seven, and nobody on the quay waved."
	want, _, err := e.say(context.Background(), line, "af_heart", 1)
	if err != nil {
		t.Fatal(err)
	}
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		var kept [64][]float32
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			if i%2000 == 0 {
				runtime.GC()
			}
			kept[i%len(kept)] = make([]float32, 1+i%256)
			for k := range kept[i%len(kept)] {
				kept[i%len(kept)][k] = 1e-6
			}
		}
	}()
	defer func() { close(stop); <-stopped }()
	for range 3 {
		got, _, err := e.say(context.Background(), line, "af_heart", 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(want) {
			t.Fatalf("the same line came out %d samples long, want %d", len(got), len(want))
		}
	}
}
