package audio

import (
	"strings"
	"unicode"
)

// Quotes numbers the quotation each word of a paragraph belongs to: 0 for
// narration, then 1, 2 and so on. Single quotation marks count only where the
// paragraph has no double ones.
func Quotes(text string) []int {
	words := strings.Fields(text)
	out := make([]int, len(words))
	open, shut := "“\"", "”\""
	if !strings.ContainsAny(text, open) {
		open, shut = "‘", "’"
	}
	n, inside := 0, false
	for i, w := range words {
		for j, r := range []rune(w) {
			switch {
			case !inside && strings.ContainsRune(open, r) && starts([]rune(w), j):
				n, inside = n+1, true
				out[i] = n
			case inside && strings.ContainsRune(shut, r) && ends([]rune(w), j):
				out[i] = n
				inside = false
			}
		}
		if inside {
			out[i] = n
		}
	}
	return out
}

// starts reports whether only punctuation comes before position j.
func starts(w []rune, j int) bool {
	for _, r := range w[:j] {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// ends reports that no letter follows position j directly, so that the
// apostrophe in "don’t" does not close a quotation.
func ends(w []rune, j int) bool {
	return j+1 >= len(w) || !unicode.IsLetter(w[j+1])
}

// parts cuts a sentence where the speaker changes.
func parts(s Sentence, quotes []int) []piece {
	words := strings.Fields(s.Text)
	var out []piece
	from := 0
	for i := 1; i <= len(words); i++ {
		if i < len(words) && quotes[s.From+i] == quotes[s.From+from] {
			continue
		}
		out = append(out, piece{Sentence{strings.Join(words[from:i], " "), s.From + from, s.From + i}, quotes[s.From+from]})
		from = i
	}
	return out
}

type piece struct {
	Sentence
	Quote int
}
