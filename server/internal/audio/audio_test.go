package audio

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSentencesKeepEveryWord(t *testing.T) {
	text := `Call me Ishmael, said Mr. J. Smith of the sea, a long time ago. "Yes!" he went on; and then he was quiet for quite some time. ` + strings.Repeat("word ", 200)
	var got []string
	next := 0
	for _, s := range Sentences(text) {
		if s.From != next || len(strings.Fields(s.Text)) != s.To-s.From || len(s.Text) > 420 {
			t.Fatalf("bad sentence %+v", s)
		}
		next = s.To
		got = append(got, s.Text)
	}
	if strings.Join(got, " ") != strings.Join(strings.Fields(text), " ") {
		t.Error("words were lost")
	}
	if !strings.HasSuffix(got[0], "a long time ago.") {
		t.Errorf("split at an abbreviation: %q", got[0])
	}
}

type tone struct{ calls *int }

func (tone) Key() string { return "tone" }
func (v tone) Say(_ context.Context, text string) ([]int16, [][2]float64, error) {
	*v.calls++
	pcm := make([]int16, rate*4)
	for i := range pcm {
		pcm[i] = int16(8000 * ((i/60)%2*2 - 1))
	}
	return pcm, nil, nil
}

func TestStreamWithSoundscape(t *testing.T) {
	p, err := NewPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	calls := 0
	blocks := []Block{{N: 0, Text: "The first paragraph is here."}, {N: 1, Text: "And the second one follows it."}}
	for range 2 {
		j, err := p.Start(1, "a", blocks, tone{&calls}, "rain")
		if err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(20 * time.Second)
		for {
			marks, done, err := j.Snapshot(0)
			if done {
				if err != nil || len(marks) != 2 {
					t.Fatalf("%v %v", marks, err)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("too slow")
			}
			time.Sleep(50 * time.Millisecond)
		}
		list, err := j.Playlist(context.Background())
		if err != nil || !strings.Contains(string(list), "s00000.ts") || !strings.Contains(string(list), "ENDLIST") {
			t.Fatalf("%s %v", list, err)
		}
	}
	if calls != 2 {
		t.Errorf("speech was made %d times, want 2", calls)
	}
	if p.Job(2, "a") != nil {
		t.Error("another person can reach the stream")
	}
	if _, ok := p.Job(1, "a").Segment("../x.ts"); ok {
		t.Error("path escape")
	}
}

type broken struct{}

func (broken) Key() string { return "broken" }
func (broken) Say(context.Context, string) ([]int16, [][2]float64, error) {
	return nil, nil, errors.New("service down")
}

func TestSpeechIsKeptSmallPrivateAndCapped(t *testing.T) {
	p, err := NewPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	ctx := context.Background()
	calls := 0
	say := func(owner int64, v Voice, text string) []int16 {
		pcm, _, err := p.speak(ctx, owner, v, text)
		if err != nil {
			t.Fatal(err)
		}
		return pcm
	}
	made := say(1, tone{&calls}, "Once upon a time.")
	kept := say(1, tone{&calls}, "Once upon a time.")
	if calls != 1 || len(kept) != len(made) {
		t.Fatalf("made %d times, %d samples became %d", calls, len(made), len(kept))
	}
	files, _ := filepath.Glob(filepath.Join(p.speechDir(1), "*.opus"))
	if len(files) != 1 {
		t.Fatal("not saved as Opus", files)
	}
	if info, _ := os.Stat(files[0]); info.Size() > int64(len(made)*2/6) {
		t.Errorf("4 seconds took %d bytes", info.Size())
	}
	say(2, tone{&calls}, "Once upon a time.")
	if calls != 2 {
		t.Error("one person's speech was given to another")
	}
	// A failing voice is covered by the backup without being remembered as it.
	say(1, Fallback{Voice: broken{}, Backup: tone{&calls}}, "Another line.")
	if _, _, err := p.speak(ctx, 1, broken{}, "Another line."); err == nil {
		t.Error("the backup's speech was saved as the chosen voice")
	}

	old := time.Now().Add(-time.Hour)
	os.Chtimes(files[0], old, old)
	info, _ := os.Stat(files[0])
	p.Limit.Store(info.Size() * 5 / 2)
	p.Trim()
	if _, err := os.Stat(files[0]); err == nil {
		t.Error("the least recently heard sentence stayed")
	}
	p.Forget(1)
	if _, err := os.Stat(p.speechDir(1)); err == nil {
		t.Error("speech stayed after the person left")
	}
}

func TestMixAt(t *testing.T) {
	for in, want := range map[string]float64{"rain": -13.6, "rain@70": -13.6, "rain@100": -1.6, "rain@0": -41.6, "rain@loud": -13.6, "rain@900": -1.6} {
		if name, db := mixAt(in); name != "rain" || math.Abs(db-want) > 0.01 {
			t.Errorf("mixAt(%q) = %s, %.1f", in, name, db)
		}
	}
}

type stuck struct{}

func (stuck) Key() string { return "stuck" }
func (stuck) Say(ctx context.Context, _ string) ([]int16, [][2]float64, error) {
	time.Sleep(3 * time.Second) // does not listen to ctx
	return nil, nil, ctx.Err()
}

func TestAStuckStreamHoldsUpNothing(t *testing.T) {
	p, err := NewPlayer(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if p.Ready() != nil {
		t.Skip("no ffmpeg")
	}
	blocks := []Block{{N: 0, Text: "One."}}
	at := time.Now()
	for _, id := range []string{"a", "b", "c"} {
		if _, err := p.Start(1, id, blocks, stuck{}, ""); err != nil {
			t.Fatal(err)
		}
	}
	if p.Job(1, "a") != nil || p.Job(1, "c") == nil {
		t.Error("the wrong stream is current")
	}
	if d := time.Since(at); d > time.Second {
		t.Errorf("starting again took %v", d)
	}
}

func TestReadingBeginsAtAWord(t *testing.T) {
	text := "The first sentence is long enough to stand alone here. The second one is also long enough to stand. A third ends it."
	all := pieces(Block{Text: text})
	if len(all) < 2 {
		t.Fatalf("want several pieces, got %+v", all)
	}
	// At the start of a sentence: the same pieces, so what is kept is used again.
	got := pieces(Block{Text: text, From: all[1].From})
	if len(got) != len(all)-1 || got[0].Sentence != all[1].Sentence {
		t.Errorf("from a sentence: %+v", got)
	}
	// Inside one: only what is left of it, still counted from the paragraph's start.
	got = pieces(Block{Text: text, From: 3})
	if got[0].From != 3 || !strings.HasPrefix(got[0].Text, "is long") || got[0].To != all[0].To {
		t.Errorf("from inside a sentence: %+v", got[0])
	}
	if got := pieces(Block{Text: text, From: 999}); len(got) != 0 {
		t.Errorf("past the end: %+v", got)
	}
}
