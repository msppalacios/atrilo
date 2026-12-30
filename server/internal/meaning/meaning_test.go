package meaning

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	tk, err := readVocabulary(strings.NewReader("[PAD]\n[UNK]\n[CLS]\n[SEP]\nwhale\n##s\n,\ncafe"))
	if err != nil {
		t.Fatal(err)
	}
	if got := tk.encode("Whales, Café zzz"); !slices.Equal(got, []int64{2, 4, 5, 6, 7, 1, 3}) {
		t.Error(got)
	}
}

func TestPackKeepsTheOrder(t *testing.T) {
	a, b := Vector{0.3, -0.2, 0.1}, Vector{0.31, -0.18, 0.12}
	if d := Unpack(a.Pack()).Near(b) - a.Near(b); d > 0.01 || d < -0.01 {
		t.Error(d)
	}
}

// Needs the real model: set ATRILO_MEANING_DIR to a folder for it.
func TestMeaning(t *testing.T) {
	dir := os.Getenv("ATRILO_MEANING_DIR")
	if dir == "" {
		t.Skip("set ATRILO_MEANING_DIR to test the real model")
	}
	f := &Finder{Dir: dir}
	if err := f.Ready(context.Background()); err != nil {
		t.Fatal(err)
	}
	e, err := open(dir)
	if err != nil {
		t.Fatal(err)
	}
	place := func(s string) Vector {
		v, err := e.place(s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	q := place(asks + "Why was he so worried about money?")
	near := q.Near(place("The rent was three weeks late, and the bank had written again. He lay awake adding up what he owed."))
	far := q.Near(place("The garden was full of bees that summer, and the children slept with the windows open."))
	t.Log(near, far)
	if near <= far {
		t.Errorf("the wrong passage is closer: %v %v", near, far)
	}
}
