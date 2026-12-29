package audio

import (
	"context"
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
	blocks := []Block{{0, "The first paragraph is here."}, {1, "And the second one follows it."}}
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
