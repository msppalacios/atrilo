package voice

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestWordSpans(t *testing.T) {
	ph := []rune("kˈɔːl mˌiː ˈɪʃmeɪl.")
	got := wordSpans([]string{"kˈɔːl", "mˈiː", "ˈɪʃmeɪl"}, ph)
	for i, want := range []string{"ɔːl", "iː", "ʃmeɪl"} {
		if s := got[i]; s[0] < 0 || !strings.Contains(string(ph[s[0]:s[1]]), want) {
			t.Errorf("word %d: got %v", i, s)
		}
	}
}

func TestPhonemizeKeepsPunctuation(t *testing.T) {
	if _, err := espeak(); err != nil {
		t.Skip(err)
	}
	got, err := phonemize(context.Background(), "Call me Ishmael. Some years ago, never mind!", "en-us")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, ".") != 1 || strings.Count(got, ",") != 1 || !strings.HasSuffix(got, "!") {
		t.Errorf("got %q", got)
	}
}

// TestSpeak needs the real model: set ATRILO_VOICE_DIR to a folder for it.
func TestSpeak(t *testing.T) {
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
	text := "Some years ago, never mind how long precisely, I thought I would sail about a little."
	audio, words, err := e.say(context.Background(), text, "af_heart", 1)
	if err != nil {
		t.Fatal(err)
	}
	secs := float64(len(audio)) / SampleRate
	if secs < 3 || secs > 10 || len(words) != len(strings.Fields(text)) {
		t.Fatalf("%.1fs, %d words", secs, len(words))
	}
	for i := 1; i < len(words); i++ {
		if words[i].Start < words[i-1].Start || words[i].End > secs+.1 {
			t.Errorf("word %d out of order: %+v", i, words[i-1:i+1])
		}
	}
	t.Logf("%.2fs %v", secs, words)
}
