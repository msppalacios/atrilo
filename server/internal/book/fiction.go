package book

import (
	"regexp"
	"strings"
)

var (
	storySubject = regexp.MustCompile(`\b(fiction|novels?|novella|stories|fantasy|thrillers?|romance|fairy tales)\b`)
	factSubject  = regexp.MustCompile(`\b(non-?fiction|biography|autobiography|memoirs?|history|self-help|self-actualization|business|economics|psychology|science|philosophy|mathematics|cooking|cookery|health|computers|technology|politics|political|education|essays|reference|travel|religion)\b`)
	speechVerb   = regexp.MustCompile(`\b(said|says|asked|replied|answered|cried|whispered|shouted|muttered)\b`)
)

// Fiction tells a story from a book that explains something: by what the file
// says it is about, and failing that by how much of it is people talking. When
// in doubt the book counts as fiction, which only hides shortened chapters.
func (b *Book) Fiction() bool {
	subjects := strings.ToLower(strings.Join(b.Subjects, "\n"))
	switch {
	case strings.Contains(subjects, "nonfiction") || strings.Contains(subjects, "non-fiction"):
		return false
	// "Science fiction" and "History -- Fiction" are stories.
	case storySubject.MatchString(subjects):
		return true
	case factSubject.MatchString(subjects):
		return false
	}
	var paragraphs, spoken int
	for _, c := range b.Chapters {
		for _, bl := range c.Blocks {
			if bl.Kind != "p" {
				continue
			}
			paragraphs++
			if talks(bl.Text) {
				spoken++
			}
		}
	}
	// Stories run well past one paragraph in eight with someone speaking.
	return paragraphs < 40 || spoken*100 >= paragraphs*8
}

// talks reports whether a paragraph holds dialogue.
func talks(p string) bool {
	for _, q := range []string{"“", "\"", "‘", "«", "—", "– "} {
		if strings.HasPrefix(p, q) {
			return true
		}
	}
	return strings.ContainsAny(p, "”\"’»") && speechVerb.MatchString(p)
}
