package audio

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Sentence is a run of a block's words, spoken in one go.
type Sentence struct {
	Text     string
	From, To int
}

var abbreviations = map[string]bool{"mr.": true, "mrs.": true, "ms.": true, "dr.": true, "st.": true, "prof.": true,
	"vs.": true, "etc.": true, "e.g.": true, "i.e.": true, "fig.": true, "no.": true, "capt.": true, "gen.": true}

// Sentences splits text by words, so word positions stay exact.
func Sentences(text string) []Sentence {
	words := strings.Fields(text)
	var out []Sentence
	from, length := 0, 0
	cut := func(to int) {
		out = append(out, Sentence{strings.Join(words[from:to], " "), from, to})
		from, length = to, 0
	}
	for i, w := range words {
		length += utf8.RuneCountInString(w) + 1
		if i == len(words)-1 {
			break
		}
		last, _ := utf8.DecodeLastRuneInString(strings.TrimRight(w, "\"'”’)]"))
		next, _ := utf8.DecodeRuneInString(strings.TrimLeft(words[i+1], "\"'“‘(["))
		ends := strings.ContainsRune(".!?…", last) && !unicode.IsLower(next) && !abbreviations[strings.ToLower(w)] &&
			!(len(w) == 2 && w[1] == '.') // an initial
		switch {
		case ends && length >= 40:
			cut(i + 1)
		case length >= 220 && strings.ContainsRune(";:,—", last), length >= 350:
			cut(i + 1)
		}
	}
	if len(words) > from {
		cut(len(words))
	}
	return out
}
