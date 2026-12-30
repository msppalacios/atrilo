package book

import (
	"strings"
	"testing"
)

func TestFiction(t *testing.T) {
	book := func(subject string, paragraphs ...string) *Book {
		var blocks []Block
		for range 20 {
			for _, p := range paragraphs {
				blocks = append(blocks, Block{Kind: "p", Text: p})
			}
		}
		b := &Book{Chapters: []Chapter{{Blocks: blocks}}}
		if subject != "" {
			b.Subjects = strings.Split(subject, "|")
		}
		return b
	}
	talk := []string{"“Stay,” she said.", "He left the house.", "“No.”"}
	plain := []string{"Attention is a limited resource.", "The study had 40 subjects.", "Memory works by association."}
	for _, c := range []struct {
		name string
		b    *Book
		want bool
	}{
		{"subject says story", book("Whaling -- Fiction", plain...), true},
		{"science fiction", book("Science fiction", plain...), true},
		{"non-fiction", book("Non-Fiction", talk...), false},
		{"memoir with talk", book("Biography & Autobiography / Memoirs", talk...), false},
		{"no subject, dialogue", book("", talk...), true},
		{"no subject, plain", book("", plain...), false},
		{"too short to tell", &Book{}, true},
	} {
		if got := c.b.Fiction(); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
