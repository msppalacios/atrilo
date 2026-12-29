package audio

import (
	"slices"
	"testing"
)

func TestQuotes(t *testing.T) {
	for text, want := range map[string][]int{
		`No speech here.`:                   {0, 0, 0},
		`“Go,” she said. “Now go.”`:         {1, 0, 0, 2, 2},
		`"I don't," he said.`:               {1, 1, 0, 0},
		`‘I don’t know,’ said Tom.`:         {1, 1, 1, 0, 0},
		`He called it “the thing” and left`: {0, 0, 0, 1, 1, 0, 0},
		`“It goes on`:                       {1, 1, 1},
	} {
		if got := Quotes(text); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", text, got, want)
		}
	}
}
