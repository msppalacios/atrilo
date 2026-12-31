package meaning

import (
	"bufio"
	"io"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// tokenizer splits text the way the model was taught to read it: lower case,
// no accents, words cut into the longest pieces its vocabulary has.
type tokenizer map[string]int64

const maxTokens = 512

func readVocabulary(r io.Reader) (tokenizer, error) {
	t := tokenizer{}
	sc := bufio.NewScanner(r)
	for n := int64(0); sc.Scan(); n++ {
		t[sc.Text()] = n
	}
	return t, sc.Err()
}

func (t tokenizer) encode(text string) []int64 {
	out := []int64{t["[CLS]"]}
	for _, w := range words(text) {
		out = append(out, t.pieces(w)...)
		if len(out) >= maxTokens-1 {
			out = out[:maxTokens-1]
			break
		}
	}
	return append(out, t["[SEP]"])
}

func words(text string) (out []string) {
	var sb strings.Builder
	end := func() {
		if sb.Len() > 0 {
			out = append(out, sb.String())
			sb.Reset()
		}
	}
	for _, r := range norm.NFD.String(strings.ToLower(text)) {
		switch {
		case unicode.IsSpace(r):
			end()
		case unicode.Is(unicode.Mn, r), unicode.IsControl(r):
		case unicode.IsPunct(r), unicode.IsSymbol(r), unicode.Is(unicode.Han, r):
			end()
			out = append(out, string(r))
		default:
			sb.WriteRune(r)
		}
	}
	end()
	return out
}

func (t tokenizer) pieces(word string) (out []int64) {
	unknown := []int64{t["[UNK]"]}
	runes := []rune(word)
	if len(runes) > 100 {
		return unknown
	}
	for from := 0; from < len(runes); {
		to := len(runes)
		for ; to > from; to-- {
			p := string(runes[from:to])
			if from > 0 {
				p = "##" + p
			}
			if n, ok := t[p]; ok {
				out = append(out, n)
				break
			}
		}
		if to == from {
			return unknown
		}
		from = to
	}
	return out
}
